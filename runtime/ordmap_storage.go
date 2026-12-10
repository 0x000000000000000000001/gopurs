package gopurs_runtime

import (
	"encoding/binary"
	"math"
	"math/bits"
	"slices"
	"sync"
	"sync/atomic"
	"unsafe"
)

// ============================================================================
// Persistent Ordered Map (B-Tree with Inline Arrays & Transient COW Ownership)
// ============================================================================

const (
	ordMaxItems = 11
	ordMinItems = 5
	ordSplitMid = (ordMaxItems + 1) / 2 // 6: left=6, promoted=1, right=5
)

var ordMapTxSeq atomic.Uint64

func nextOrdMapTx() uint64 {
	return ordMapTxSeq.Add(1)
}

type ordIntNode struct {
	keys     [ordMaxItems + 1]int64
	vals     [ordMaxItems + 1]Value
	children [ordMaxItems + 2]*ordIntNode
	owner    uint64
	n        uint8
	leaf     bool
}

type OrdMapItem struct {
	Key Value
	Val Value
}

type ordValNode struct {
	items    [ordMaxItems + 1]OrdMapItem
	children [ordMaxItems + 2]*ordValNode
	owner    uint64
	n        uint8
	leaf     bool
}

type ordIntFlat struct {
	bits  []uint64 // non-nil when dense 64-aligned bitset (setOnly)
	keys  []int64  // non-nil when sorted flat int slice
	vals  []Value  // nil when setOnly
	base  int64
	dense bool // true iff keys != nil && keys[i] == base+int64(i) for all i
}

// ordStrHash32_4to8 hashes 4..8 byte buffers inline (leaf, Go inline cost < 80).
func ordStrHash32_4to8(b []byte) uint32 {
	n := len(b)
	w := uint64(binary.LittleEndian.Uint32(b)) | uint64(binary.LittleEndian.Uint32(b[n-4:]))<<32
	h := ((uint64(0x9e3779b97f4a7c15) ^ uint64(n)) ^ w) * 0x9e3779b185ebca87
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	if r := uint32(h ^ (h >> 33)); r != 0 {
		return r
	}
	return 1
}

// ordStrHash32_1to3 hashes 1..3 byte buffers inline (leaf, Go inline cost < 80).
func ordStrHash32_1to3(b []byte) uint32 {
	n := len(b)
	w := uint64(b[0]) | uint64(b[n>>1])<<8 | uint64(b[n-1])<<16
	h := ((uint64(0x9e3779b97f4a7c15) ^ uint64(n)) ^ w) * 0x9e3779b185ebca87
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	if r := uint32(h ^ (h >> 33)); r != 0 {
		return r
	}
	return 1
}

const ordStrHash32Empty uint32 = 0x3702a9e6 // ordStrHash32("")

// ordStrEq4to8 compares a string against a 4..8 byte buffer inline without
// calling runtime.memequal (checkptr/race-clean via binary.LittleEndian).
func ordStrEq4to8(a string, b []byte) bool {
	n := len(b)
	if len(a) != n {
		return false
	}
	ba := unsafe.Slice(unsafe.StringData(a), n)
	return binary.LittleEndian.Uint32(ba) == binary.LittleEndian.Uint32(b) &&
		binary.LittleEndian.Uint32(ba[n-4:]) == binary.LittleEndian.Uint32(b[n-4:])
}

// ordStrEq1to3 compares a string against a 1..3 byte buffer inline.
func ordStrEq1to3(a string, b []byte) bool {
	n := len(b)
	if len(a) != n {
		return false
	}
	return a[0] == b[0] && a[n>>1] == b[n>>1] && a[n-1] == b[n-1]
}

//go:noinline
func ordStrHash32Long(s string) uint32 {
	n := len(s)
	h := uint64(0x9e3779b97f4a7c15) ^ uint64(n)
	b := unsafe.Slice(unsafe.StringData(s), n)
	i := 0
	for ; i+8 <= n; i += 8 {
		h = (h ^ binary.LittleEndian.Uint64(b[i:])) * 0x9e3779b185ebca87
	}
	if i < n {
		h = (h ^ binary.LittleEndian.Uint64(b[n-8:])) * 0x9e3779b185ebca87
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	r := uint32(h)
	if r == 0 {
		return 1
	}
	return r
}

func ordStrHash32(s string) uint32 {
	n := len(s)
	if n >= 4 && n <= 8 {
		return ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(s), n))
	}
	if n > 0 && n < 4 {
		return ordStrHash32_1to3(unsafe.Slice(unsafe.StringData(s), n))
	}
	if n == 0 {
		return ordStrHash32Empty
	}
	return ordStrHash32Long(s)
}

func ordStrPrefix8(s string) uint64 {
	n := len(s)
	if n == 0 {
		return 0
	}
	b := unsafe.Slice(unsafe.StringData(s), n)
	if n >= 8 {
		return binary.BigEndian.Uint64(b)
	}
	if n >= 4 {
		p := uint64(binary.BigEndian.Uint32(b)) << 32
		if n >= 6 {
			p |= uint64(binary.BigEndian.Uint16(b[4:])) << 16
			if n == 7 {
				p |= uint64(b[6]) << 8
			}
		} else if n == 5 {
			p |= uint64(b[4]) << 24
		}
		return p
	}
	var p uint64
	for i := 0; i < n; i++ {
		p |= uint64(b[i]) << uint(56-i*8)
	}
	return p
}

func ordTupleISHash32(k0 int64, k1 string) uint32 {
	h := uint64(k0)*0x9e3779b97f4a7c15 ^ uint64(ordStrHash32(k1))*0x100000001b3
	h ^= h >> 33
	r := uint32(h)
	if r == 0 {
		r = 1
	}
	return r
}

func ordPow2Slots(capHint int) int {
	sz := 16
	target := capHint * 2
	for sz < target {
		sz <<= 1
	}
	return sz
}

// Compact AoS Open-Addressed IndexMap for String keys (immutable once published;
// entries[i].hash == 0 marks a deleted tombstone). Each slot packs
// (uint64(hash)<<32 | uint64(entryIdx+1)) so hash mismatches avoid touching
// entries, while hits read key and val in a single cache line.
// Lazy sortedIdx is race-safe via sync.Once.
type ordStrEntry struct {
	hash uint32
	key  string
	val  Value
}

type ordStrOAMap struct {
	entries []ordStrEntry
	slots   []uint64 // 0 = empty, else (uint64(hash)<<32 | uint64(idx+1))
	mask    uint32
	size    int
	sorted  atomic.Pointer[[]uint32]
}

func newOrdStrOAMap(capHint int) *ordStrOAMap {
	if capHint < 4 {
		capHint = 4
	}
	sz := ordPow2Slots(capHint)
	return &ordStrOAMap{
		entries: make([]ordStrEntry, 0, capHint),
		slots:   make([]uint64, sz),
		mask:    uint32(sz - 1),
	}
}

func ordStrBuildFromEntries(entries []ordStrEntry) *ordStrOAMap {
	sz := ordPow2Slots(len(entries))
	slots := make([]uint64, sz)
	mask := uint32(sz - 1)
	for i := range entries {
		h := entries[i].hash
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint64(h)<<32 | uint64(i+1)
	}
	return &ordStrOAMap{
		entries: entries,
		slots:   slots,
		mask:    mask,
		size:    len(entries),
	}
}

func (m *ordStrOAMap) clone() *ordStrOAMap {
	if m.slots == nil {
		return ordStrBuildFromEntries(append([]ordStrEntry(nil), m.entries...))
	}
	return &ordStrOAMap{
		entries: append([]ordStrEntry(nil), m.entries...),
		slots:   append([]uint64(nil), m.slots...),
		mask:    m.mask,
		size:    m.size,
	}
}

func (m *ordStrOAMap) cloneForOwned() *ordStrOAMap {
	if m.slots == nil {
		capEnt := 16
		if len(m.entries) > capEnt {
			capEnt = len(m.entries)
		}
		entries := make([]ordStrEntry, len(m.entries), capEnt)
		copy(entries, m.entries)
		sz := ordPow2Slots(capEnt)
		slots := make([]uint64, sz)
		mask := uint32(sz - 1)
		for i := range entries {
			h := entries[i].hash
			idx := h & mask
			for slots[idx] != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = uint64(h)<<32 | uint64(i+1)
		}
		return &ordStrOAMap{
			entries: entries,
			slots:   slots,
			mask:    mask,
			size:    len(entries),
		}
	}
	entries := make([]ordStrEntry, len(m.entries), cap(m.entries))
	copy(entries, m.entries)
	slots := make([]uint64, len(m.slots))
	copy(slots, m.slots)
	return &ordStrOAMap{
		entries: entries,
		slots:   slots,
		mask:    m.mask,
		size:    m.size,
	}
}

func (m *ordStrOAMap) grow() {
	nsz := len(m.slots)
	if m.size*2 >= nsz {
		nsz <<= 1
		if nsz < 16 {
			nsz = 16
		}
	}
	// Compact tombstones and grow entries capacity in lockstep with slots
	// so append does not trigger extra intermediate slice reallocations.
	wantCap := nsz >> 1
	if wantCap < m.size+8 {
		wantCap = m.size + 8
	}
	if m.size < len(m.entries) {
		ne := make([]ordStrEntry, 0, wantCap)
		for i := range m.entries {
			if m.entries[i].hash != 0 {
				ne = append(ne, m.entries[i])
			}
		}
		m.entries = ne
	} else if cap(m.entries) < wantCap {
		ne := make([]ordStrEntry, len(m.entries), wantCap)
		copy(ne, m.entries)
		m.entries = ne
	}
	slots := make([]uint64, nsz)
	mask := uint32(nsz - 1)
	for i := range m.entries {
		h := m.entries[i].hash
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint64(h)<<32 | uint64(i+1)
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordStrOAMap) lookup(k string) (Value, bool) {
	if m.slots == nil {
		for i := range m.entries {
			if m.entries[i].hash != 0 && m.entries[i].key == k {
				return m.entries[i].val, true
			}
		}
		return Value{}, false
	}
	n := len(k)
	var h uint32
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h = ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		entries := m.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return Value{}, false
			}
			if (sl & 0xffffffff00000000) == htag {
				e := &entries[uint32(sl)-1]
				if ordStrEq4to8(e.key, kb) {
					return e.val, true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h = ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return Value{}, false
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				return e.val, true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putRaw(k string, v Value, h uint32) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				if e.val.UnsafePtr == nil && v.UnsafePtr == nil {
					e.val.Type = v.Type
					e.val.IntVal = v.IntVal
				} else {
					e.val = v
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putIfAbsent(k string, v Value) bool {
	if m.slots == nil {
		m.grow()
	}
	n := len(k)
	var h uint32
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h = ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		entries := m.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				if len(entries)*2 >= len(slots) {
					m.grow()
					slots = m.slots
					mask = m.mask
					entries = m.entries
					idx = h & mask
					for slots[idx] != 0 {
						idx = (idx + 1) & mask
					}
				}
				m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
				slots[idx] = htag | uint64(len(m.entries))
				m.size++
				return true
			}
			if (sl & 0xffffffff00000000) == htag {
				if ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					return false
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h = ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return true
		}
		if (sl & 0xffffffff00000000) == htag {
			if entries[uint32(sl)-1].key == k {
				return false
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putCombine(k string, v Value, h uint32, combine func(Value, Value) Value, newFirst bool) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	kn := len(k)
	kp := unsafe.StringData(k)
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			ek := e.key
			eq := len(ek) == kn
			if eq && kn > 0 {
				ep := unsafe.StringData(ek)
				if ep != kp {
					if kn <= 8 {
						if kn >= 4 {
							p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
							off := uintptr(kn - 4)
							eq = *(*uint32)(p1) == *(*uint32)(p2) &&
								*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
						} else {
							ba := unsafe.Slice(ep, kn)
							bb := unsafe.Slice(kp, kn)
							eq = ba[0] == bb[0] && ba[kn>>1] == bb[kn>>1] && ba[kn-1] == bb[kn-1]
						}
					} else {
						eq = ek == k
					}
				}
			}
			if eq {
				var nv Value
				if combine == nil {
					if !newFirst {
						return
					}
					nv = v
				} else if newFirst {
					nv = combine(v, e.val)
				} else {
					nv = combine(e.val, v)
				}
				if e.val.UnsafePtr == nil && nv.UnsafePtr == nil {
					e.val.Type = nv.Type
					e.val.IntVal = nv.IntVal
				} else {
					e.val = nv
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putCombineIntAdd(k string, v Value, h uint32) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	kn := len(k)
	kp := unsafe.StringData(k)
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			ek := e.key
			eq := len(ek) == kn
			if eq && kn > 0 {
				ep := unsafe.StringData(ek)
				if ep != kp {
					if kn <= 8 {
						if kn >= 4 {
							p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
							off := uintptr(kn - 4)
							eq = *(*uint32)(p1) == *(*uint32)(p2) &&
								*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
						} else {
							ba := unsafe.Slice(ep, kn)
							bb := unsafe.Slice(kp, kn)
							eq = ba[0] == bb[0] && ba[kn>>1] == bb[kn>>1] && ba[kn-1] == bb[kn-1]
						}
					} else {
						eq = ek == k
					}
				}
			}
			if eq {
				e.val.Type = TypeInt
				e.val.IntVal = int64(int32(e.val.IntVal + v.IntVal))
				e.val.UnsafePtr = nil
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) deleteKey(k string) bool {
	if m.size == 0 {
		return false
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return false
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				e.hash = 0
				e.val = Value{}
				slots[idx] = uint64(uint32(sl)) // clear high hash tag so deleted slot never matches htag
				m.size--
				return true
			}
		}
		idx = (idx + 1) & mask
	}
}

type ordStrPKey struct {
	p uint64
	i uint32
}

func ordStrSortPKeys(pks []ordStrPKey, entries []ordStrEntry, depth int) {
	for len(pks) > 16 {
		if depth <= 0 {
			slices.SortFunc(pks, func(a, b ordStrPKey) int {
				if a.p < b.p {
					return -1
				}
				if a.p > b.p {
					return 1
				}
				ka, kb := entries[a.i].key, entries[b.i].key
				if ka < kb {
					return -1
				}
				if ka > kb {
					return 1
				}
				return 0
			})
			return
		}
		depth--
		mid := len(pks) >> 1
		last := len(pks) - 1
		if pks[mid].p < pks[0].p {
			pks[0], pks[mid] = pks[mid], pks[0]
		}
		if pks[last].p < pks[0].p {
			pks[0], pks[last] = pks[last], pks[0]
		}
		if pks[last].p < pks[mid].p {
			pks[mid], pks[last] = pks[last], pks[mid]
		}
		piv := pks[mid]
		pivKey := entries[piv.i].key
		i, j := 0, last
		for {
			for pks[i].p < piv.p || (pks[i].p == piv.p && entries[pks[i].i].key < pivKey) {
				i++
			}
			for piv.p < pks[j].p || (piv.p == pks[j].p && pivKey < entries[pks[j].i].key) {
				j--
			}
			if i >= j {
				break
			}
			pks[i], pks[j] = pks[j], pks[i]
			i++
			j--
		}
		left := pks[:j+1]
		right := pks[j+1:]
		if len(left) < len(right) {
			ordStrSortPKeys(left, entries, depth)
			pks = right
		} else {
			ordStrSortPKeys(right, entries, depth)
			pks = left
		}
	}
	for i := 1; i < len(pks); i++ {
		cur := pks[i]
		j := i - 1
		for j >= 0 && (cur.p < pks[j].p || (cur.p == pks[j].p && entries[cur.i].key < entries[pks[j].i].key)) {
			pks[j+1] = pks[j]
			j--
		}
		pks[j+1] = cur
	}
}

func (m *ordStrOAMap) ensureSorted() []uint32 {
	if p := m.sorted.Load(); p != nil {
		return *p
	}
	entries := m.entries
	pks := make([]ordStrPKey, 0, m.size)
	for i := range entries {
		if entries[i].hash != 0 {
			pks = append(pks, ordStrPKey{p: ordStrPrefix8(entries[i].key), i: uint32(i)})
		}
	}
	ordStrSortPKeys(pks, entries, 2*bits.Len(uint(len(pks))+1))
	idx := make([]uint32, len(pks))
	for i, pk := range pks {
		idx[i] = pk.i
	}
	m.sorted.Store(&idx)
	return idx
}

// Compact SoA Open-Addressed IndexMap for canonical (Tuple Int String) keys.
type ordTupleISOAMap struct {
	hashes     []uint32
	k0s        []int64
	k1s        []string
	origKeys   []Value
	vals       []Value
	slots      []uint64 // 0 = empty; else (uint64(h)<<32) | uint64(entryIdx+1)
	mask       uint32
	size       int
	sortedOnce sync.Once
	sortedIdx  []uint32
}

func newOrdTupleISOAMap(capHint int) *ordTupleISOAMap {
	if capHint < 4 {
		capHint = 4
	}
	sz := ordPow2Slots(capHint)
	return &ordTupleISOAMap{
		hashes:   make([]uint32, 0, capHint),
		k0s:      make([]int64, 0, capHint),
		k1s:      make([]string, 0, capHint),
		origKeys: make([]Value, 0, capHint),
		vals:     make([]Value, 0, capHint),
		slots:    make([]uint64, sz),
		mask:     uint32(sz - 1),
	}
}

func (m *ordTupleISOAMap) clone() *ordTupleISOAMap {
	return &ordTupleISOAMap{
		hashes:   append([]uint32(nil), m.hashes...),
		k0s:      append([]int64(nil), m.k0s...),
		k1s:      append([]string(nil), m.k1s...),
		origKeys: append([]Value(nil), m.origKeys...),
		vals:     append([]Value(nil), m.vals...),
		slots:    append([]uint64(nil), m.slots...),
		mask:     m.mask,
		size:     m.size,
	}
}

func (m *ordTupleISOAMap) grow() {
	nsz := len(m.slots)
	if m.size*2 >= nsz {
		if nsz < 256 {
			nsz <<= 2
		} else {
			nsz <<= 1
		}
		if nsz < 16 {
			nsz = 16
		}
	}
	if m.size < len(m.hashes) {
		nh := make([]uint32, 0, m.size+8)
		n0 := make([]int64, 0, m.size+8)
		n1 := make([]string, 0, m.size+8)
		nk := make([]Value, 0, m.size+8)
		nv := make([]Value, 0, m.size+8)
		for i, h := range m.hashes {
			if h != 0 {
				nh = append(nh, h)
				n0 = append(n0, m.k0s[i])
				n1 = append(n1, m.k1s[i])
				nk = append(nk, m.origKeys[i])
				nv = append(nv, m.vals[i])
			}
		}
		m.hashes = nh
		m.k0s = n0
		m.k1s = n1
		m.origKeys = nk
		m.vals = nv
	}
	slots := make([]uint64, nsz)
	mask := uint32(nsz - 1)
	for i, h := range m.hashes {
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = (uint64(h) << 32) | uint64(i+1)
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordTupleISOAMap) lookup(k0 int64, k1 string) (Value, bool) {
	h := ordTupleISHash32(k0, k1)
	hTop := uint64(h) << 32
	slots := m.slots
	mask := uint32(len(slots) - 1)
	k0s := m.k0s
	k1s := m.k1s
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return Value{}, false
		}
		if (sl & 0xffffffff00000000) == hTop {
			ei := uint32(sl) - 1
			if k0s[ei] == k0 && k1s[ei] == k1 {
				return m.vals[ei], true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleISOAMap) put(k0 int64, k1 string, keyVal, v Value) {
	if len(m.hashes)*2 >= len(m.slots) {
		m.grow()
	}
	h := ordTupleISHash32(k0, k1)
	hTop := uint64(h) << 32
	slots := m.slots
	mask := uint32(len(slots) - 1)
	k0s := m.k0s
	k1s := m.k1s
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			m.hashes = append(m.hashes, h)
			m.k0s = append(m.k0s, k0)
			m.k1s = append(m.k1s, k1)
			m.origKeys = append(m.origKeys, keyVal)
			m.vals = append(m.vals, v)
			slots[idx] = hTop | uint64(len(m.hashes))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == hTop {
			ei := uint32(sl) - 1
			if k0s[ei] == k0 && k1s[ei] == k1 {
				m.vals[ei] = v
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleISOAMap) deleteKey(k0 int64, k1 string) bool {
	if m.size == 0 {
		return false
	}
	h := ordTupleISHash32(k0, k1)
	hTop := uint64(h) << 32
	slots := m.slots
	mask := uint32(len(slots) - 1)
	k0s := m.k0s
	k1s := m.k1s
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return false
		}
		if (sl & 0xffffffff00000000) == hTop {
			ei := uint32(sl) - 1
			if k0s[ei] == k0 && k1s[ei] == k1 {
				m.hashes[ei] = 0
				slots[idx] = 1 // tombstone: non-zero for probing, top 32-bit hash == 0 never matches hTop
				m.origKeys[ei] = Value{}
				m.vals[ei] = Value{}
				m.size--
				return true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleISOAMap) alter(k0 int64, k1 string, keyVal Value, f func(Value, bool) (Value, bool)) {
	if len(m.hashes)*2 >= len(m.slots) {
		m.grow()
	}
	h := ordTupleISHash32(k0, k1)
	hTop := uint64(h) << 32
	slots := m.slots
	mask := uint32(len(slots) - 1)
	k0s := m.k0s
	k1s := m.k1s
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			nv, keep := f(Value{}, false)
			if keep {
				m.hashes = append(m.hashes, h)
				m.k0s = append(m.k0s, k0)
				m.k1s = append(m.k1s, k1)
				m.origKeys = append(m.origKeys, keyVal)
				m.vals = append(m.vals, nv)
				slots[idx] = hTop | uint64(len(m.hashes))
				m.size++
			}
			return
		}
		if (sl & 0xffffffff00000000) == hTop {
			ei := uint32(sl) - 1
			if k0s[ei] == k0 && k1s[ei] == k1 {
				nv, keep := f(m.vals[ei], true)
				if keep {
					m.vals[ei] = nv
				} else {
					m.hashes[ei] = 0
					slots[idx] = 1 // tombstone: non-zero for probing, top 32-bit hash == 0 never matches hTop
					m.origKeys[ei] = Value{}
					m.vals[ei] = Value{}
					m.size--
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

type ordTupleISPkey struct {
	p uint64
	i uint32
}

func sortOrdTupleISPkey(a []ordTupleISPkey, k1s []string) {
	for len(a) > 16 {
		mid := len(a) >> 1
		last := len(a) - 1
		less := func(x, y ordTupleISPkey) bool {
			if x.p != y.p {
				return x.p < y.p
			}
			return k1s[x.i] < k1s[y.i]
		}
		if less(a[mid], a[0]) {
			a[0], a[mid] = a[mid], a[0]
		}
		if less(a[last], a[0]) {
			a[0], a[last] = a[last], a[0]
		}
		if less(a[last], a[mid]) {
			a[mid], a[last] = a[last], a[mid]
		}
		piv := a[mid]
		i, j := 0, last
		for {
			for a[i].p < piv.p || (a[i].p == piv.p && k1s[a[i].i] < k1s[piv.i]) {
				i++
			}
			for piv.p < a[j].p || (piv.p == a[j].p && k1s[piv.i] < k1s[a[j].i]) {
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
			sortOrdTupleISPkey(left, k1s)
			a = right
		} else {
			sortOrdTupleISPkey(right, k1s)
			a = left
		}
	}
	for i := 1; i < len(a); i++ {
		cur := a[i]
		j := i - 1
		for j >= 0 && (cur.p < a[j].p || (cur.p == a[j].p && k1s[cur.i] < k1s[a[j].i])) {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = cur
	}
}

func (m *ordTupleISOAMap) ensureSorted() []uint32 {
	m.sortedOnce.Do(func() {
		n := m.size
		if n == 0 {
			return
		}
		if n == 1 {
			for i, h := range m.hashes {
				if h != 0 {
					m.sortedIdx = []uint32{uint32(i)}
					return
				}
			}
			return
		}
		k0s := m.k0s
		k1s := m.k1s
		minK0 := int64(math.MaxInt64)
		maxK0 := int64(math.MinInt64)
		for i, h := range m.hashes {
			if h != 0 {
				k0 := k0s[i]
				if k0 < minK0 {
					minK0 = k0
				}
				if k0 > maxK0 {
					maxK0 = k0
				}
			}
		}
		// General bounded-range counting/bucket sort on primary integer key k0:
		// avoids O(n log n) comparisons when k0 spans a compact range.
		if minK0 > math.MinInt64+64 && maxK0 < math.MaxInt64-64 {
			span := uint64(maxK0) - uint64(minK0)
			if span <= 4096 && span <= uint64(n)*8 {
				nb := int(span) + 1
				counts := make([]uint32, nb)
				for i, h := range m.hashes {
					if h != 0 {
						counts[uint64(k0s[i])-uint64(minK0)]++
					}
				}
				offsets := make([]uint32, nb+1)
				var sum uint32
				for b, c := range counts {
					offsets[b] = sum
					sum += c
				}
				offsets[nb] = sum
				idx := make([]uint32, sum)
				copy(counts, offsets[:nb])
				for i, h := range m.hashes {
					if h != 0 {
						b := uint64(k0s[i]) - uint64(minK0)
						pos := counts[b]
						idx[pos] = uint32(i)
						counts[b] = pos + 1
					}
				}
				var pks []ordTupleISPkey
				for b := 0; b < nb; b++ {
					lo, hi := offsets[b], offsets[b+1]
					blen := hi - lo
					if blen <= 1 {
						continue
					}
					if blen == 2 {
						ia, ib := idx[lo], idx[lo+1]
						if k1s[ib] < k1s[ia] {
							idx[lo], idx[lo+1] = ib, ia
						}
						continue
					}
					if blen <= 8 {
						for j := lo + 1; j < hi; j++ {
							cur := idx[j]
							curS := k1s[cur]
							p := j
							for p > lo && curS < k1s[idx[p-1]] {
								idx[p] = idx[p-1]
								p--
							}
							idx[p] = cur
						}
						continue
					}
					if uint32(cap(pks)) < blen {
						pks = make([]ordTupleISPkey, blen)
					} else {
						pks = pks[:blen]
					}
					for j := uint32(0); j < blen; j++ {
						ei := idx[lo+j]
						pks[j] = ordTupleISPkey{p: ordStrPrefix8(k1s[ei]), i: ei}
					}
					sortOrdTupleISPkey(pks, k1s)
					for j, pk := range pks {
						idx[lo+uint32(j)] = pk.i
					}
				}
				m.sortedIdx = idx
				return
			}
		}
		type skey struct {
			k0 int64
			p1 uint64
			i  uint32
		}
		sks := make([]skey, 0, n)
		for i, h := range m.hashes {
			if h != 0 {
				sks = append(sks, skey{k0: k0s[i], p1: ordStrPrefix8(k1s[i]), i: uint32(i)})
			}
		}
		slices.SortFunc(sks, func(a, b skey) int {
			if a.k0 < b.k0 {
				return -1
			}
			if a.k0 > b.k0 {
				return 1
			}
			if a.p1 < b.p1 {
				return -1
			}
			if a.p1 > b.p1 {
				return 1
			}
			ka, kb := k1s[a.i], k1s[b.i]
			if ka < kb {
				return -1
			}
			if ka > kb {
				return 1
			}
			return 0
		})
		idx := make([]uint32, len(sks))
		for i, sk := range sks {
			idx[i] = sk.i
		}
		m.sortedIdx = idx
	})
	return m.sortedIdx
}

type ordTupleIIKey struct {
	k0 int64
	k1 int64
}

type ordTupleIINode struct {
	keys     [ordMaxItems + 1]ordTupleIIKey
	origKeys [ordMaxItems + 1]Value
	vals     [ordMaxItems + 1]Value
	children [ordMaxItems + 2]*ordTupleIINode
	owner    uint64
	n        uint8
	leaf     bool
}

type ordIntOASlot struct {
	key  int64
	val  Value
	used uint8 // 0 = empty, 1 = occupied
}

type ordIntOAMap struct {
	slots      []ordIntOASlot
	mask       uint64
	shift      uint8
	size       int
	sortedOnce sync.Once
	sortedIdx  []uint32
}

func newOrdIntOAMap(capPow2 int) *ordIntOAMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordIntOAMap{
		slots: make([]ordIntOASlot, n),
		mask:  uint64(n - 1),
		shift: uint8(64 - bits.TrailingZeros(uint(n))),
	}
}

func (m *ordIntOAMap) clone() *ordIntOAMap {
	cp := make([]ordIntOASlot, len(m.slots))
	copy(cp, m.slots)
	return &ordIntOAMap{
		slots: cp,
		mask:  m.mask,
		shift: m.shift,
		size:  m.size,
	}
}

func (m *ordIntOAMap) rehash(newCap int) {
	slots := make([]ordIntOASlot, newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.used == 1 {
			idx := (uint64(s.key) * 0x9e3779b97f4a7c15) >> shift
			for slots[idx].used == 1 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
	if m.sortedIdx != nil {
		m.sortedIdx = nil
		m.sortedOnce = sync.Once{}
	}
}

func (m *ordIntOAMap) lookup(k int64) (Value, bool) {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return Value{}, false
		}
		if s.key == k {
			return s.val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntOAMap) insert(k int64, v Value) bool {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) << 1)
				slots = m.slots
				mask = m.mask
				idx = (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.key = k
			s.val = v
			s.used = 1
			m.size++
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		if s.key == k {
			s.val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntOAMap) del(k int64) bool {
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			return false
		}
		if s.key == k {
			// Knuth Algorithm R backward-shift deletion: zero tombstones,
			// preserving linear-probing invariants and keeping steady-state
			// delete+insert maps from ever rehashing or growing unboundedly.
			hole := idx
			next := (hole + 1) & mask
			for slots[next].used == 1 {
				home := (uint64(slots[next].key) * 0x9e3779b97f4a7c15) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordIntOASlot{}
			m.size--
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntOAMap) ensureSorted() []uint32 {
	m.sortedOnce.Do(func() {
		idx := make([]uint32, 0, m.size)
		slots := m.slots
		for i := range slots {
			if slots[i].used == 1 {
				idx = append(idx, uint32(i))
			}
		}
		slices.SortFunc(idx, func(a, b uint32) int {
			ka, kb := slots[a].key, slots[b].key
			if ka < kb {
				return -1
			}
			if ka > kb {
				return 1
			}
			return 0
		})
		m.sortedIdx = idx
	})
	return m.sortedIdx
}

type ordTupleIIOASlot struct {
	k0      int64
	k1      int64
	origKey Value
	val     Value
	used    uint8 // 0 = empty, 1 = occupied
}

// ordTupleIIIntSlot is a pointer-free (noscan, 32-byte) slot for
// (Int, Int) -> Int maps whose keys are boxed lazily on materialization.
type ordTupleIIIntSlot struct {
	k0   int64
	k1   int64
	val  int64
	used uint8 // 0 = empty, 1 = occupied
}

type ordTupleIIOAMap struct {
	intSlots   []ordTupleIIIntSlot
	slots      []ordTupleIIOASlot
	mask       uint64
	shift      uint8
	size       int
	sortedOnce sync.Once
	sortedIdx  []uint32
}

func newOrdTupleIIOAMap(capPow2 int) *ordTupleIIOAMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordTupleIIOAMap{
		slots: make([]ordTupleIIOASlot, n),
		mask:  uint64(n - 1),
		shift: uint8(64 - bits.TrailingZeros(uint(n))),
	}
}

func newOrdTupleIIOAMapInt(capPow2 int) *ordTupleIIOAMap {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordTupleIIOAMap{
		intSlots: make([]ordTupleIIIntSlot, n),
		mask:     uint64(n - 1),
		shift:    uint8(64 - bits.TrailingZeros(uint(n))),
	}
}

func (m *ordTupleIIOAMap) slotCount() int {
	if m.intSlots != nil {
		return len(m.intSlots)
	}
	return len(m.slots)
}

func (m *ordTupleIIOAMap) entryAt(si uint32) (int64, int64, Value, Value) {
	if m.intSlots != nil {
		s := &m.intSlots[si]
		return s.k0, s.k1, Value{}, Int(s.val)
	}
	s := &m.slots[si]
	return s.k0, s.k1, s.origKey, s.val
}

func (m *ordTupleIIOAMap) valAt(si uint32) Value {
	if m.intSlots != nil {
		return Int(m.intSlots[si].val)
	}
	return m.slots[si].val
}

func (m *ordTupleIIOAMap) upgradeToBoxed() {
	if m.intSlots == nil {
		return
	}
	slots := make([]ordTupleIIOASlot, len(m.intSlots))
	for i := range m.intSlots {
		s := &m.intSlots[i]
		if s.used == 1 {
			slots[i] = ordTupleIIOASlot{k0: s.k0, k1: s.k1, val: Int(s.val), used: 1}
		}
	}
	m.slots = slots
	m.intSlots = nil
}

func (m *ordTupleIIOAMap) clone() *ordTupleIIOAMap {
	if m.intSlots != nil {
		cp := make([]ordTupleIIIntSlot, len(m.intSlots))
		copy(cp, m.intSlots)
		return &ordTupleIIOAMap{
			intSlots: cp,
			mask:     m.mask,
			shift:    m.shift,
			size:     m.size,
		}
	}
	cp := make([]ordTupleIIOASlot, len(m.slots))
	copy(cp, m.slots)
	return &ordTupleIIOAMap{
		slots: cp,
		mask:  m.mask,
		shift: m.shift,
		size:  m.size,
	}
}

func ordTupleIIHash(k0, k1 int64) uint64 {
	return (uint64(k0) * 0x9e3779b97f4a7c15) ^ (uint64(k1) * 0xbf58476d1ce4e5b9)
}

func (m *ordTupleIIOAMap) rehash(newCap int) {
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	if m.intSlots != nil {
		slots := make([]ordTupleIIIntSlot, newCap)
		for i := range m.intSlots {
			s := &m.intSlots[i]
			if s.used == 1 {
				idx := ordTupleIIHash(s.k0, s.k1) >> shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				slots[idx] = *s
			}
		}
		m.intSlots = slots
	} else {
		slots := make([]ordTupleIIOASlot, newCap)
		for i := range m.slots {
			s := &m.slots[i]
			if s.used == 1 {
				idx := ordTupleIIHash(s.k0, s.k1) >> shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				slots[idx] = *s
			}
		}
		m.slots = slots
	}
	m.mask = mask
	m.shift = shift
	if m.sortedIdx != nil {
		m.sortedIdx = nil
		m.sortedOnce = sync.Once{}
	}
}

func (m *ordTupleIIOAMap) lookup(k0, k1 int64) (Value, bool) {
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	if m.intSlots != nil {
		slots := m.intSlots
		for {
			s := &slots[idx]
			if s.used == 0 {
				return Value{}, false
			}
			if s.k0 == k0 && s.k1 == k1 {
				return Int(s.val), true
			}
			idx = (idx + 1) & mask
		}
	}
	slots := m.slots
	for {
		s := &slots[idx]
		if s.used == 0 {
			return Value{}, false
		}
		if s.k0 == k0 && s.k1 == k1 {
			return s.val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIIOAMap) insert(k0, k1 int64, origKey, v Value) bool {
	if m.intSlots != nil {
		if origKey.Type == 0 && v.Type == TypeInt {
			slots := m.intSlots
			mask := m.mask
			idx := ordTupleIIHash(k0, k1) >> m.shift
			for {
				s := &slots[idx]
				if s.used == 0 {
					if (m.size+1)*2 > len(slots) {
						m.rehash(len(slots) << 1)
						slots = m.intSlots
						mask = m.mask
						idx = ordTupleIIHash(k0, k1) >> m.shift
						for slots[idx].used == 1 {
							idx = (idx + 1) & mask
						}
						s = &slots[idx]
					}
					s.k0 = k0
					s.k1 = k1
					s.val = v.IntVal
					s.used = 1
					m.size++
					if m.sortedIdx != nil {
						m.sortedIdx = nil
						m.sortedOnce = sync.Once{}
					}
					return true
				}
				if s.k0 == k0 && s.k1 == k1 {
					s.val = v.IntVal
					return false
				}
				idx = (idx + 1) & mask
			}
		}
		m.upgradeToBoxed()
	}
	slots := m.slots
	mask := m.mask
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) << 1)
				slots = m.slots
				mask = m.mask
				idx = ordTupleIIHash(k0, k1) >> m.shift
				for slots[idx].used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.k0 = k0
			s.k1 = k1
			s.origKey = origKey
			s.val = v
			s.used = 1
			m.size++
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		if s.k0 == k0 && s.k1 == k1 {
			if origKey.Type != 0 {
				s.origKey = origKey
			}
			s.val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIIOAMap) del(k0, k1 int64) bool {
	mask := m.mask
	shift := m.shift
	idx := ordTupleIIHash(k0, k1) >> shift
	if m.intSlots != nil {
		slots := m.intSlots
		for {
			s := &slots[idx]
			if s.used == 0 {
				return false
			}
			if s.k0 == k0 && s.k1 == k1 {
				hole := idx
				next := (hole + 1) & mask
				for slots[next].used == 1 {
					home := ordTupleIIHash(slots[next].k0, slots[next].k1) >> shift
					if ((hole - home) & mask) < ((next - home) & mask) {
						slots[hole] = slots[next]
						hole = next
					}
					next = (next + 1) & mask
				}
				slots[hole] = ordTupleIIIntSlot{}
				m.size--
				if m.sortedIdx != nil {
					m.sortedIdx = nil
					m.sortedOnce = sync.Once{}
				}
				return true
			}
			idx = (idx + 1) & mask
		}
	}
	slots := m.slots
	for {
		s := &slots[idx]
		if s.used == 0 {
			return false
		}
		if s.k0 == k0 && s.k1 == k1 {
			hole := idx
			next := (hole + 1) & mask
			for slots[next].used == 1 {
				home := ordTupleIIHash(slots[next].k0, slots[next].k1) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordTupleIIOASlot{}
			m.size--
			if m.sortedIdx != nil {
				m.sortedIdx = nil
				m.sortedOnce = sync.Once{}
			}
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIIOAMap) findMinEntry() (int64, int64, Value, Value, bool) {
	if m.size == 0 {
		return 0, 0, Value{}, Value{}, false
	}
	best := -1
	var bk0, bk1 int64
	if m.intSlots != nil {
		slots := m.intSlots
		for i := range slots {
			if slots[i].used == 1 && (best < 0 || slots[i].k0 < bk0 || (slots[i].k0 == bk0 && slots[i].k1 < bk1)) {
				best = i
				bk0, bk1 = slots[i].k0, slots[i].k1
			}
		}
		if best < 0 {
			return 0, 0, Value{}, Value{}, false
		}
		return bk0, bk1, Value{}, Int(slots[best].val), true
	}
	slots := m.slots
	for i := range slots {
		if slots[i].used == 1 && (best < 0 || slots[i].k0 < bk0 || (slots[i].k0 == bk0 && slots[i].k1 < bk1)) {
			best = i
			bk0, bk1 = slots[i].k0, slots[i].k1
		}
	}
	if best < 0 {
		return 0, 0, Value{}, Value{}, false
	}
	return bk0, bk1, slots[best].origKey, slots[best].val, true
}

func (m *ordTupleIIOAMap) findMaxEntry() (int64, int64, Value, Value, bool) {
	if m.size == 0 {
		return 0, 0, Value{}, Value{}, false
	}
	best := -1
	var bk0, bk1 int64
	if m.intSlots != nil {
		slots := m.intSlots
		for i := range slots {
			if slots[i].used == 1 && (best < 0 || slots[i].k0 > bk0 || (slots[i].k0 == bk0 && slots[i].k1 > bk1)) {
				best = i
				bk0, bk1 = slots[i].k0, slots[i].k1
			}
		}
		if best < 0 {
			return 0, 0, Value{}, Value{}, false
		}
		return bk0, bk1, Value{}, Int(slots[best].val), true
	}
	slots := m.slots
	for i := range slots {
		if slots[i].used == 1 && (best < 0 || slots[i].k0 > bk0 || (slots[i].k0 == bk0 && slots[i].k1 > bk1)) {
			best = i
			bk0, bk1 = slots[i].k0, slots[i].k1
		}
	}
	if best < 0 {
		return 0, 0, Value{}, Value{}, false
	}
	return bk0, bk1, slots[best].origKey, slots[best].val, true
}

func (m *ordTupleIIOAMap) ensureSorted() []uint32 {
	m.sortedOnce.Do(func() {
		idx := make([]uint32, 0, m.size)
		if m.intSlots != nil {
			slots := m.intSlots
			for i := range slots {
				if slots[i].used == 1 {
					idx = append(idx, uint32(i))
				}
			}
			slices.SortFunc(idx, func(a, b uint32) int {
				sa, sb := &slots[a], &slots[b]
				if sa.k0 < sb.k0 {
					return -1
				}
				if sa.k0 > sb.k0 {
					return 1
				}
				if sa.k1 < sb.k1 {
					return -1
				}
				if sa.k1 > sb.k1 {
					return 1
				}
				return 0
			})
			m.sortedIdx = idx
			return
		}
		slots := m.slots
		for i := range slots {
			if slots[i].used == 1 {
				idx = append(idx, uint32(i))
			}
		}
		slices.SortFunc(idx, func(a, b uint32) int {
			sa, sb := &slots[a], &slots[b]
			if sa.k0 < sb.k0 {
				return -1
			}
			if sa.k0 > sb.k0 {
				return 1
			}
			if sa.k1 < sb.k1 {
				return -1
			}
			if sa.k1 > sb.k1 {
				return 1
			}
			return 0
		})
		m.sortedIdx = idx
	})
	return m.sortedIdx
}
