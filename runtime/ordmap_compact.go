package gopurs_runtime

import (
	"encoding/binary"
	"math/bits"
	"slices"
	"sync"
	"unsafe"
)

// ============================================================================
// Compact Short-String (<= 7 bytes) and Pointer-Free Int->Int Open-Addressed Maps
// ============================================================================

// packStr7Raw packs a string of length 0..7 into the low 8*len(s) bits of a
// uint64 with all upper bits zero. Small enough to inline everywhere.
func packStr7Raw(s string) uint64 {
	var v uint64
	for i := 0; i < len(s); i++ {
		v |= uint64(s[i]) << (uint(i) * 8)
	}
	return v
}

// packStr7 losslessly and injectively encodes any string of length 0..7 into a
// non-zero uint64: byte 7 stores (len+1) in 1..8, and bytes 0..len-1 store the
// string bytes. 0 is strictly reserved for empty hash slots. Uses branchless
// overlapping 32-bit loads for all lengths 0..7 without any byte loop.
func packStr7(s string) uint64 {
	n := len(s)
	if n == 0 {
		return uint64(1) << 56
	}
	if n >= 4 {
		v := uint64(s[0]) | uint64(s[1])<<8 | uint64(s[2])<<16 | uint64(s[3])<<24
		if n > 4 {
			off := uint(n - 4)
			hi := uint64(s[off]) | uint64(s[off+1])<<8 | uint64(s[off+2])<<16 | uint64(s[off+3])<<24
			v |= hi << (off * 8)
		}
		return v | (uint64(n+1) << 56)
	}
	mid := uint(n >> 1)
	last := uint(n - 1)
	return uint64(s[0]) | (uint64(s[mid]) << (mid * 8)) | (uint64(s[last]) << (last * 8)) | (uint64(n+1) << 56)
}

// unpackStr7Buf writes the packed7 key bytes into caller stack storage buf and
// returns the key length (0..7) without allocating a Go string.
func unpackStr7Buf(pk uint64, buf *[8]byte) int {
	n := int((pk >> 56) - 1)
	if n > 0 {
		binary.LittleEndian.PutUint64(buf[:], pk)
	}
	return n
}

// unpackStr7 reconstructs the Go string from a non-zero packed7 key.
func unpackStr7(pk uint64) string {
	n := int((pk >> 56) - 1)
	if n == 0 {
		return ""
	}
	var buf [8]byte
	binary.LittleEndian.PutUint64(buf[:], pk)
	return string(buf[:n])
}

const (
	ordStrShortValUnit  uint8 = 0 // setOnly (pkeys + skeys, zero vals)
	ordStrShortValInt   uint8 = 1 // intSlots []ordStrShortIntSlot (16 B/slot, zero pointers)
	ordStrShortValBoxed uint8 = 2 // pkeys + skeys + vals
)

type ordStrShortIntSlot struct {
	pk  uint64 // 0 = empty, else packStr7(key)
	val int64
}

// ordStrShortMap stores string-keyed sets and maps whose keys are all <= 7
// bytes. For sets, probing touches only 8-byte pkeys on misses; for String->Int
// maps, intSlots packs (pk, int64) in a single pointer-free 16-byte slot
// without allocating string headers (keys are unpacked lazily on materialization).
// On the first insertion of any key with len > 7, callers spill to ordStrOAMap.
type ordStrShortMap struct {
	intSlots  []ordStrShortIntSlot
	pkeys     []uint64
	skeys     []string
	sidx      []uint16 // when non-nil (compact set), skeys[sidx[slot]] holds the string key
	vals      []Value
	mask      uint64
	shift     uint8
	valKind   uint8
	size      int
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func (m *ordStrShortMap) materializeSkeys() {
	if m.sidx == nil {
		return
	}
	full := make([]string, len(m.pkeys))
	for i, pk := range m.pkeys {
		if pk != 0 {
			full[i] = m.skeys[m.sidx[i]]
		}
	}
	m.skeys = full
	m.sidx = nil
}

func newOrdStrShortMap(capPow2 int, valKind uint8) *ordStrShortMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	m := &ordStrShortMap{
		mask:    uint64(n - 1),
		shift:   uint8(64 - bits.TrailingZeros(uint(n))),
		valKind: valKind,
	}
	switch valKind {
	case ordStrShortValInt:
		m.intSlots = make([]ordStrShortIntSlot, n)
	case ordStrShortValBoxed:
		m.pkeys = make([]uint64, n)
		m.skeys = make([]string, n)
		m.vals = make([]Value, n)
	default:
		m.pkeys = make([]uint64, n)
		m.skeys = make([]string, n)
	}
	return m
}

func (m *ordStrShortMap) clone() *ordStrShortMap {
	cp := &ordStrShortMap{
		mask:    m.mask,
		shift:   m.shift,
		valKind: m.valKind,
		size:    m.size,
	}
	if m.intSlots != nil {
		cp.intSlots = append([]ordStrShortIntSlot(nil), m.intSlots...)
	}
	if m.pkeys != nil {
		cp.pkeys = append([]uint64(nil), m.pkeys...)
	}
	if m.skeys != nil {
		cp.skeys = append([]string(nil), m.skeys...)
	}
	if m.sidx != nil {
		cp.sidx = append([]uint16(nil), m.sidx...)
	}
	if m.vals != nil {
		cp.vals = append([]Value(nil), m.vals...)
	}
	return cp
}

func (m *ordStrShortMap) upgradeToBoxed() {
	if m.valKind == ordStrShortValBoxed {
		return
	}
	if m.valKind == ordStrShortValInt {
		n := len(m.intSlots)
		pkeys := make([]uint64, n)
		skeys := make([]string, n)
		vals := make([]Value, n)
		for i, sl := range m.intSlots {
			if sl.pk != 0 {
				pkeys[i] = sl.pk
				skeys[i] = unpackStr7(sl.pk)
				vals[i] = Int(sl.val)
			}
		}
		m.intSlots = nil
		m.pkeys = pkeys
		m.skeys = skeys
		m.vals = vals
		m.valKind = ordStrShortValBoxed
		return
	}
	m.materializeSkeys()
	m.vals = make([]Value, len(m.pkeys))
	m.valKind = ordStrShortValBoxed
}

func (m *ordStrShortMap) rehash(newCap int) {
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	switch m.valKind {
	case ordStrShortValInt:
		ns := make([]ordStrShortIntSlot, newCap)
		for _, sl := range m.intSlots {
			if sl.pk != 0 {
				idx := (sl.pk * 0x9e3779b97f4a7c15) >> shift
				for ns[idx].pk != 0 {
					idx = (idx + 1) & mask
				}
				ns[idx] = sl
			}
		}
		m.intSlots = ns
	case ordStrShortValBoxed:
		pkeys := make([]uint64, newCap)
		skeys := make([]string, newCap)
		vs := make([]Value, newCap)
		for i, pk := range m.pkeys {
			if pk != 0 {
				idx := (pk * 0x9e3779b97f4a7c15) >> shift
				for pkeys[idx] != 0 {
					idx = (idx + 1) & mask
				}
				pkeys[idx] = pk
				skeys[idx] = m.skeys[i]
				vs[idx] = m.vals[i]
			}
		}
		m.pkeys = pkeys
		m.skeys = skeys
		m.vals = vs
	default:
		m.materializeSkeys()
		pkeys := make([]uint64, newCap)
		skeys := make([]string, newCap)
		for i, pk := range m.pkeys {
			if pk != 0 {
				idx := (pk * 0x9e3779b97f4a7c15) >> shift
				for pkeys[idx] != 0 {
					idx = (idx + 1) & mask
				}
				pkeys[idx] = pk
				skeys[idx] = m.skeys[i]
			}
		}
		m.pkeys = pkeys
		m.skeys = skeys
	}
	m.mask = mask
	m.shift = shift
}

func (m *ordStrShortMap) has(k string) bool {
	if len(k) > 7 {
		return false
	}
	pk := packStr7(k)
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	if m.intSlots != nil {
		slots := m.intSlots
		for {
			p := slots[idx].pk
			if p == pk {
				return true
			}
			if p == 0 {
				return false
			}
			idx = (idx + 1) & mask
		}
	}
	pkeys := m.pkeys
	for {
		p := pkeys[idx]
		if p == pk {
			return true
		}
		if p == 0 {
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortMap) lookup(k string) (Value, bool) {
	if len(k) > 7 {
		return Value{}, false
	}
	pk := packStr7(k)
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	if m.intSlots != nil {
		slots := m.intSlots
		for {
			sl := &slots[idx]
			if sl.pk == pk {
				return Int(sl.val), true
			}
			if sl.pk == 0 {
				return Value{}, false
			}
			idx = (idx + 1) & mask
		}
	}
	pkeys := m.pkeys
	for {
		p := pkeys[idx]
		if p == pk {
			if m.vals != nil {
				return m.vals[idx], true
			}
			return Value{}, true
		}
		if p == 0 {
			return Value{}, false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortMap) lookupPacked(pk uint64) (string, bool) {
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	if m.pkeys != nil {
		pkeys := m.pkeys
		for {
			p := pkeys[idx]
			if p == pk {
				if m.sidx != nil {
					return m.skeys[m.sidx[idx]], true
				}
				return m.skeys[idx], true
			}
			if p == 0 {
				return "", false
			}
			idx = (idx + 1) & mask
		}
	}
	slots := m.intSlots
	for {
		p := slots[idx].pk
		if p == pk {
			return unpackStr7(pk), true
		}
		if p == 0 {
			return "", false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortMap) insert(k string, v Value) bool {
	if m.valKind == ordStrShortValInt {
		if v.Type == TypeInt {
			pk := packStr7(k)
			slots := m.intSlots
			mask := m.mask
			idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
			for {
				sl := &slots[idx]
				if sl.pk == pk {
					sl.val = v.IntVal
					return false
				}
				if sl.pk == 0 {
					if (m.size+1)*2 > len(slots) {
						nextCap := len(slots) << 1
						if len(slots) < 256 {
							nextCap = len(slots) << 2
						}
						m.rehash(nextCap)
						slots = m.intSlots
						mask = m.mask
						idx = (pk * 0x9e3779b97f4a7c15) >> m.shift
						for slots[idx].pk != 0 {
							idx = (idx + 1) & mask
						}
						sl = &slots[idx]
					}
					sl.pk = pk
					sl.val = v.IntVal
					m.size++
					return true
				}
				idx = (idx + 1) & mask
			}
		}
		m.upgradeToBoxed()
	} else if m.valKind == ordStrShortValUnit && !isOrdUnitVal(v) {
		if v.Type == TypeInt && m.size == 0 {
			m.intSlots = make([]ordStrShortIntSlot, len(m.pkeys))
			m.pkeys = nil
			m.skeys = nil
			m.sidx = nil
			m.valKind = ordStrShortValInt
			return m.insert(k, v)
		}
		m.upgradeToBoxed()
	}
	m.materializeSkeys()
	pk := packStr7(k)
	pkeys := m.pkeys
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	for {
		p := pkeys[idx]
		if p == pk {
			if m.vals != nil {
				m.vals[idx] = v
			}
			return false
		}
		if p == 0 {
			if (m.size+1)*2 > len(pkeys) {
				m.rehash(len(pkeys) << 1)
				pkeys = m.pkeys
				mask = m.mask
				idx = (pk * 0x9e3779b97f4a7c15) >> m.shift
				for pkeys[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			pkeys[idx] = pk
			m.skeys[idx] = k
			if m.vals != nil {
				m.vals[idx] = v
			}
			m.size++
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortMap) insertIfAbsent(k string, v Value) bool {
	if m.valKind == ordStrShortValInt {
		pk := packStr7(k)
		slots := m.intSlots
		mask := m.mask
		idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
		for {
			sl := &slots[idx]
			if sl.pk == pk {
				return false
			}
			if sl.pk == 0 {
				if v.Type != TypeInt {
					m.upgradeToBoxed()
					return m.insert(k, v)
				}
				if (m.size+1)*2 > len(slots) {
					nextCap := len(slots) << 1
					if len(slots) < 256 {
						nextCap = len(slots) << 2
					}
					m.rehash(nextCap)
					slots = m.intSlots
					mask = m.mask
					idx = (pk * 0x9e3779b97f4a7c15) >> m.shift
					for slots[idx].pk != 0 {
						idx = (idx + 1) & mask
					}
					sl = &slots[idx]
				}
				sl.pk = pk
				sl.val = v.IntVal
				m.size++
				return true
			}
			idx = (idx + 1) & mask
		}
	}
	pk := packStr7(k)
	pkeys := m.pkeys
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	for {
		p := pkeys[idx]
		if p == pk {
			return false
		}
		if p == 0 {
			if m.valKind == ordStrShortValUnit && !isOrdUnitVal(v) {
				if v.Type == TypeInt && m.size == 0 {
					m.intSlots = make([]ordStrShortIntSlot, len(m.pkeys))
					m.pkeys = nil
					m.skeys = nil
					m.sidx = nil
					m.valKind = ordStrShortValInt
					return m.insert(k, v)
				}
				m.upgradeToBoxed()
			}
			m.materializeSkeys()
			if (m.size+1)*2 > len(pkeys) {
				m.rehash(len(pkeys) << 1)
				pkeys = m.pkeys
				mask = m.mask
				idx = (pk * 0x9e3779b97f4a7c15) >> m.shift
				for pkeys[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			pkeys[idx] = pk
			m.skeys[idx] = k
			if m.vals != nil {
				m.vals[idx] = v
			}
			m.size++
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortMap) del(k string) bool {
	if len(k) > 7 || m.size == 0 {
		return false
	}
	pk := packStr7(k)
	mask := m.mask
	shift := m.shift
	idx := (pk * 0x9e3779b97f4a7c15) >> shift
	if m.intSlots != nil {
		slots := m.intSlots
		for {
			p := slots[idx].pk
			if p == 0 {
				return false
			}
			if p == pk {
				hole := idx
				next := (hole + 1) & mask
				for slots[next].pk != 0 {
					home := (slots[next].pk * 0x9e3779b97f4a7c15) >> shift
					if ((hole - home) & mask) < ((next - home) & mask) {
						slots[hole] = slots[next]
						hole = next
					}
					next = (next + 1) & mask
				}
				slots[hole] = ordStrShortIntSlot{}
				m.size--
				return true
			}
			idx = (idx + 1) & mask
		}
	}
	m.materializeSkeys()
	pkeys := m.pkeys
	skeys := m.skeys
	for {
		p := pkeys[idx]
		if p == 0 {
			return false
		}
		if p == pk {
			hole := idx
			next := (hole + 1) & mask
			for pkeys[next] != 0 {
				home := (pkeys[next] * 0x9e3779b97f4a7c15) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					pkeys[hole] = pkeys[next]
					skeys[hole] = skeys[next]
					if m.vals != nil {
						m.vals[hole] = m.vals[next]
					}
					hole = next
				}
				next = (next + 1) & mask
			}
			pkeys[hole] = 0
			skeys[hole] = ""
			if m.vals != nil {
				m.vals[hole] = Value{}
			}
			m.size--
			return true
		}
		idx = (idx + 1) & mask
	}
}

// ordStrShortSortKey maps a packed7 key to an order-preserving uint64:
// bytes 0..6 are placed in big-endian bytes 7..1 and len (0..7) in byte 0.
// For any two byte strings a, b of len <= 7: sortKey(a) < sortKey(b) iff a < b.
func ordStrShortSortKey(pk uint64) uint64 {
	n := (pk >> 56) - 1
	be := bits.ReverseBytes64(pk & 0x00ffffffffffffff)
	return be | n
}

type ordStrShortSkv struct {
	sk  uint64
	val int64
}

func sortOrdStrShortSkv(a []ordStrShortSkv) {
	for len(a) > 16 {
		mid := len(a) >> 1
		last := len(a) - 1
		if a[mid].sk < a[0].sk {
			a[0], a[mid] = a[mid], a[0]
		}
		if a[last].sk < a[0].sk {
			a[0], a[last] = a[last], a[0]
		}
		if a[last].sk < a[mid].sk {
			a[mid], a[last] = a[last], a[mid]
		}
		piv := a[mid].sk
		i, j := 0, last
		for {
			for a[i].sk < piv {
				i++
			}
			for piv < a[j].sk {
				j--
			}
			if i >= j {
				break
			}
			a[i], a[j] = a[j], a[i]
			i++
			j--
		}
		left := a[:j+1]
		right := a[j+1:]
		if len(left) < len(right) {
			sortOrdStrShortSkv(left)
			a = right
		} else {
			sortOrdStrShortSkv(right)
			a = left
		}
	}
	for i := 1; i < len(a); i++ {
		cur := a[i]
		j := i - 1
		for j >= 0 && cur.sk < a[j].sk {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = cur
	}
}

func (m *ordStrShortMap) foldlInt(z int64, f func(int64, Value) int64) int64 {
	n := m.size
	if n == 0 {
		return z
	}
	if m.intSlots != nil {
		var stackBuf [256]ordStrShortSkv
		var order []ordStrShortSkv
		if n <= len(stackBuf) {
			order = stackBuf[:0]
		} else {
			order = make([]ordStrShortSkv, 0, n)
		}
		for _, sl := range m.intSlots {
			if sl.pk != 0 {
				order = append(order, ordStrShortSkv{sk: ordStrShortSortKey(sl.pk), val: sl.val})
			}
		}
		sortOrdStrShortSkv(order)
		acc := z
		for _, it := range order {
			acc = f(acc, Int(it.val))
		}
		return acc
	}
	type ski struct {
		sk uint64
		i  uint32
	}
	var stackBuf [256]ski
	var order []ski
	if n <= len(stackBuf) {
		order = stackBuf[:0]
	} else {
		order = make([]ski, 0, n)
	}
	for i, pk := range m.pkeys {
		if pk != 0 {
			order = append(order, ski{sk: ordStrShortSortKey(pk), i: uint32(i)})
		}
	}
	slices.SortFunc(order, func(a, b ski) int {
		if a.sk < b.sk {
			return -1
		}
		if a.sk > b.sk {
			return 1
		}
		return 0
	})
	acc := z
	if m.vals != nil {
		vs := m.vals
		for _, it := range order {
			acc = f(acc, vs[it.i])
		}
	} else {
		for range order {
			acc = f(acc, Value{})
		}
	}
	return acc
}

func (m *ordStrShortMap) toStrOAMap() *ordStrOAMap {
	oa := newOrdStrOAMap(m.size)
	if m.intSlots != nil {
		for _, sl := range m.intSlots {
			if sl.pk != 0 {
				k := unpackStr7(sl.pk)
				oa.putRaw(k, Int(sl.val), ordStrHash32(k))
			}
		}
		return oa
	}
	for i, pk := range m.pkeys {
		if pk != 0 {
			var k string
			if m.sidx != nil {
				k = m.skeys[m.sidx[i]]
			} else {
				k = m.skeys[i]
			}
			var v Value
			if m.vals != nil {
				v = m.vals[i]
			}
			oa.putRaw(k, v, ordStrHash32(k))
		}
	}
	return oa
}

func (m *ordStrShortMap) materializeInto(om *OrdMap) {
	om.strOA = m.toStrOAMap()
	om.size = m.size
	om.setOnly = m.valKind == ordStrShortValUnit
}

func (m *ordStrShortMap) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{
			strOA:   m.toStrOAMap(),
			size:    m.size,
			setOnly: m.valKind == ordStrShortValUnit,
		}
	})
	return m.boxedMap
}

// ============================================================================
// Pointer-Free 16-Byte Int -> Int Open-Addressed Map
// ============================================================================

type ordIntIntSlot struct {
	key int64 // 0 = empty; key 0 is stored in ordIntIntOAMap.hasZero/zeroVal
	val int64
}

// ordIntIntOAMap stores Int->Int maps in a pointer-free 16-byte-per-slot slice
// (noscan heap allocation, zero GC write barriers on insert and backward-shift
// delete). Spills automatically to boxed ordIntOAMap on any non-Int value.
type ordIntIntOAMap struct {
	slots     []ordIntIntSlot
	mask      uint64
	shift     uint8
	size      int
	hasZero   bool
	zeroVal   int64
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntIntOAMap(capPow2 int) *ordIntIntOAMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordIntIntOAMap{
		slots: make([]ordIntIntSlot, n),
		mask:  uint64(n - 1),
		shift: uint8(64 - bits.TrailingZeros(uint(n))),
	}
}

func (m *ordIntIntOAMap) clone() *ordIntIntOAMap {
	cp := make([]ordIntIntSlot, len(m.slots))
	copy(cp, m.slots)
	return &ordIntIntOAMap{
		slots:   cp,
		mask:    m.mask,
		shift:   m.shift,
		size:    m.size,
		hasZero: m.hasZero,
		zeroVal: m.zeroVal,
	}
}

func (m *ordIntIntOAMap) rehash(newCap int) {
	slots := make([]ordIntIntSlot, newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := m.slots[i]
		if s.key != 0 {
			idx := (uint64(s.key) * 0x9e3779b97f4a7c15) >> shift
			for slots[idx].key != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
}

func (m *ordIntIntOAMap) lookup(k int64) (int64, bool) {
	if k == 0 {
		return m.zeroVal, m.hasZero
	}
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		sk := s.key
		if sk == k {
			return s.val, true
		}
		if sk == 0 {
			return 0, false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntIntOAMap) insert(k, v int64) bool {
	if k == 0 {
		if m.hasZero {
			m.zeroVal = v
			return false
		}
		m.hasZero = true
		m.zeroVal = v
		m.size++
		return true
	}
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		sk := s.key
		if sk == k {
			s.val = v
			return false
		}
		if sk == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) << 1)
				slots = m.slots
				mask = m.mask
				idx = (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
				for slots[idx].key != 0 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.key = k
			s.val = v
			m.size++
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntIntOAMap) del(k int64) bool {
	if k == 0 {
		if !m.hasZero {
			return false
		}
		m.hasZero = false
		m.zeroVal = 0
		m.size--
		return true
	}
	slots := m.slots
	if len(slots) == 0 {
		return false
	}
	mask := uint64(len(slots) - 1)
	shift := m.shift
	idx := ((uint64(k) * 0x9e3779b97f4a7c15) >> shift) & mask
	for {
		sk := slots[idx].key
		if sk == k {
			hole := idx
			next := (hole + 1) & mask
			for {
				ns := slots[next]
				if ns.key == 0 {
					break
				}
				home := ((uint64(ns.key) * 0x9e3779b97f4a7c15) >> shift) & mask
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = ns
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordIntIntSlot{}
			m.size--
			return true
		}
		if sk == 0 {
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntIntOAMap) foldlInt(z int64, f func(int64, Value) int64) int64 {
	n := m.size
	if n == 0 {
		return z
	}
	var stackBuf [256]ordIntIntSlot
	var items []ordIntIntSlot
	if n <= len(stackBuf) {
		items = stackBuf[:0]
	} else {
		items = make([]ordIntIntSlot, 0, n)
	}
	if m.hasZero {
		items = append(items, ordIntIntSlot{key: 0, val: m.zeroVal})
	}
	for _, s := range m.slots {
		if s.key != 0 {
			items = append(items, s)
		}
	}
	slices.SortFunc(items, func(a, b ordIntIntSlot) int {
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	})
	acc := z
	for _, it := range items {
		acc = f(acc, Int(it.val))
	}
	return acc
}

func (m *ordIntIntOAMap) toBoxedIntOA() *ordIntOAMap {
	oa := newOrdIntOAMap(len(m.slots))
	if m.hasZero {
		oa.insert(0, Int(m.zeroVal))
	}
	for _, s := range m.slots {
		if s.key != 0 {
			oa.insert(s.key, Int(s.val))
		}
	}
	return oa
}

func (m *ordIntIntOAMap) materializeInto(om *OrdMap) {
	om.intOA = m.toBoxedIntOA()
	om.size = m.size
	om.setOnly = false
}

func (m *ordIntIntOAMap) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{intOA: m.toBoxedIntOA(), size: m.size}
	})
	return m.boxedMap
}

// ============================================================================
// Tiny Persistent Short-String (<= 7B) -> Int Map Tier (1..8 entries, 24 B/node)
// ============================================================================

// ordStrTinyInt stores a persistent immutable String(<=7B) -> Int map of depth
// 1..8 with strictly distinct packed keys along the chain. Stored directly in
// Value{Type: TypeOrdMapTinyStrInt, IntVal: depth, UnsafePtr: unsafe.Pointer(head)}.
type ordStrTinyInt struct {
	pk     uint64
	val    int64
	parent *ordStrTinyInt
}

func ordStrTinyIntLookup(m Value, k string) (Value, bool) {
	if len(k) > 7 {
		return Value{}, false
	}
	pk := packStr7(k)
	for p := (*ordStrTinyInt)(m.UnsafePtr); p != nil; p = p.parent {
		if p.pk == pk {
			return Int(p.val), true
		}
	}
	return Value{}, false
}

func ordStrTinyIntInsert(m Value, k string, v Value) Value {
	head := (*ordStrTinyInt)(m.UnsafePtr)
	if len(k) <= 7 && v.Type == TypeInt {
		pk := packStr7(k)
		if head == nil {
			return Value{Type: TypeOrdMapTinyStrInt, IntVal: 1, UnsafePtr: unsafe.Pointer(&ordStrTinyInt{pk: pk, val: v.IntVal})}
		}
		if head.pk == pk {
			return Value{Type: TypeOrdMapTinyStrInt, IntVal: m.IntVal, UnsafePtr: unsafe.Pointer(&ordStrTinyInt{pk: pk, val: v.IntVal, parent: head.parent})}
		}
		var prefix [8]*ordStrTinyInt
		np := 0
		for p := head; p != nil; p = p.parent {
			if p.pk == pk {
				cur := &ordStrTinyInt{pk: pk, val: v.IntVal, parent: p.parent}
				for i := np - 1; i >= 0; i-- {
					cur = &ordStrTinyInt{pk: prefix[i].pk, val: prefix[i].val, parent: cur}
				}
				return Value{Type: TypeOrdMapTinyStrInt, IntVal: m.IntVal, UnsafePtr: unsafe.Pointer(cur)}
			}
			if np < len(prefix) {
				prefix[np] = p
				np++
			}
		}
		if m.IntVal < 8 {
			return Value{Type: TypeOrdMapTinyStrInt, IntVal: m.IntVal + 1, UnsafePtr: unsafe.Pointer(&ordStrTinyInt{pk: pk, val: v.IntVal, parent: head})}
		}
	}
	return ordMapInsertStrSlow(k, v, OrdMapVal(materializeTinyStrInt(m)))
}

//go:noinline
func materializeTinyStrInt(v Value) *OrdMap {
	head := (*ordStrTinyInt)(v.UnsafePtr)
	if head == nil || v.IntVal <= 0 {
		return &ordMapEmptyInstance
	}
	var entries [8]ordStrEntry
	n := 0
	for p := head; p != nil && n < len(entries); p = p.parent {
		k := unpackStr7(p.pk)
		entries[n] = ordStrEntry{hash: ordStrHash32(k), key: k, val: Int(p.val)}
		n++
	}
	if n <= 4 {
		box := new(ordMapSmallStr4)
		copy(box.entries[:n], entries[:n])
		box.oa.entries = box.entries[:n]
		box.oa.size = n
		box.m.strOA = &box.oa
		box.m.size = n
		return &box.m
	}
	oa := newOrdStrOAMap(16)
	for i := 0; i < n; i++ {
		oa.putRaw(entries[i].key, entries[i].val, entries[i].hash)
	}
	return &OrdMap{strOA: oa, size: oa.size}
}

// ordStrShortFromTinyInt converts a TypeOrdMapTinyStrInt directly into an owned
// ordStrShortMap (intSlots, cap 32) without materializing intermediate strings or strOA.
func ordStrShortFromTinyInt(v Value) *ordStrShortMap {
	ss := newOrdStrShortMap(32, ordStrShortValInt)
	for p := (*ordStrTinyInt)(v.UnsafePtr); p != nil; p = p.parent {
		idx := (p.pk * 0x9e3779b97f4a7c15) >> ss.shift
		for {
			sl := &ss.intSlots[idx]
			if sl.pk == 0 {
				sl.pk = p.pk
				sl.val = p.val
				ss.size++
				break
			}
			if sl.pk == p.pk {
				sl.val = p.val
				break
			}
			idx = (idx + 1) & ss.mask
		}
	}
	return ss
}

// OrdStrShortView is a read-only hoisted view of an immutable short-string
// (<= 7B) set/map backed by ordStrShortMap.pkeys/skeys.
type OrdStrShortView struct {
	pkeys     []uint64
	pkeysBase unsafe.Pointer
	skeys     []string
	sidx      []uint16
	mask      uint64
	shift     uint8
}

// OrdMapBorrowStrShort extracts a direct read-only view of a non-owned
// short-string set/map for hoisting outside read-only lookup loops.
func OrdMapBorrowStrShort(m Value) (OrdStrShortView, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx == 0 && om.strShort != nil {
			ss := om.strShort
			if len(ss.pkeys) > 0 && (len(ss.sidx) == len(ss.pkeys) || len(ss.skeys) == len(ss.pkeys)) {
				return OrdStrShortView{
					pkeys:     ss.pkeys,
					pkeysBase: unsafe.Pointer(unsafe.SliceData(ss.pkeys)),
					skeys:     ss.skeys,
					sidx:      ss.sidx,
					mask:      ss.mask,
					shift:     ss.shift,
				}, true
			}
		}
	}
	return OrdStrShortView{}, false
}

// OrdStrShortPrep3 pre-packs loop-invariant (pre, suf) for repeated 3-part
// concatenation lookups where the middle piece is 1 byte (total len <= 7).
func OrdStrShortPrep3(pre, suf string) (uint64, uint, bool) {
	n := len(pre) + 1 + len(suf)
	if n > 7 {
		return 0, 0, false
	}
	pk := uint64(n+1) << 56
	var sh uint
	for i := range len(pre) {
		pk |= uint64(pre[i]) << sh
		sh += 8
	}
	midSh := sh
	sh += 8
	for i := range len(suf) {
		pk |= uint64(suf[i]) << sh
		sh += 8
	}
	return pk, midSh, true
}

// LookupPacked probes a hoisted OrdStrShortView with a pre-packed uint64 key.
func (v OrdStrShortView) LookupPacked(pk uint64) (string, bool) {
	if v.pkeysBase == nil {
		return "", false
	}
	for idx := (pk * 0x9e3779b97f4a7c15) >> v.shift; ; idx = (idx + 1) & v.mask {
		p := *(*uint64)(unsafe.Add(v.pkeysBase, idx<<3))
		if p == 0 {
			return "", false
		}
		if p == pk {
			if v.sidx != nil {
				return v.skeys[v.sidx[idx]], true
			}
			return v.skeys[idx], true
		}
	}
}
