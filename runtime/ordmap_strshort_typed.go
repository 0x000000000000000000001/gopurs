package gopurs_runtime

import (
	"math/bits"
	"slices"
	"sync"
)

// ordStrShortTyped stores a typed Map String V whose keys all have byte length <= 7
// using packed uint64 keys in a power-of-2 open-addressed SoA table.
// Any insert with len(k) > 7 spills transparently to ordStrTypedOA[V].
type ordStrShortTyped[V any] struct {
	pkeys     []uint64
	skeys     []string
	vals      []V
	mask      uint64
	shift     uint8
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdStrShortTyped[V any](capPow2 int, boxV func(V) Value) *ordStrShortTyped[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordStrShortTyped[V]{
		pkeys: make([]uint64, n),
		skeys: make([]string, n),
		vals:  make([]V, n),
		mask:  uint64(n - 1),
		shift: uint8(64 - bits.TrailingZeros(uint(n))),
		boxV:  boxV,
	}
}

func (m *ordStrShortTyped[V]) cloneTyped() *ordStrShortTyped[V] {
	n := len(m.pkeys)
	pk := make([]uint64, n)
	sk := make([]string, n)
	vs := make([]V, n)
	copy(pk, m.pkeys)
	copy(sk, m.skeys)
	copy(vs, m.vals)
	return &ordStrShortTyped[V]{
		pkeys: pk,
		skeys: sk,
		vals:  vs,
		mask:  m.mask,
		shift: m.shift,
		size:  m.size,
		boxV:  m.boxV,
	}
}

func (m *ordStrShortTyped[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordStrShortTyped[V]) rehash(newCap int) {
	pkeys := make([]uint64, newCap)
	skeys := make([]string, newCap)
	vals := make([]V, newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i, pk := range m.pkeys {
		if pk != 0 {
			idx := (pk * 0x9e3779b97f4a7c15) >> shift
			for pkeys[idx] != 0 {
				idx = (idx + 1) & mask
			}
			pkeys[idx] = pk
			skeys[idx] = m.skeys[i]
			vals[idx] = m.vals[i]
		}
	}
	m.pkeys = pkeys
	m.skeys = skeys
	m.vals = vals
	m.mask = mask
	m.shift = shift
}

func (m *ordStrShortTyped[V]) lookupPtr(k string) *V {
	if len(k) > 7 {
		return nil
	}
	pk := packStr7(k)
	pkeys := m.pkeys
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	for {
		p := pkeys[idx]
		if p == pk {
			return &m.vals[idx]
		}
		if p == 0 {
			return nil
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortTyped[V]) lookupTyped(k string) (V, bool) {
	if ptr := m.lookupPtr(k); ptr != nil {
		return *ptr, true
	}
	var z V
	return z, false
}

func (m *ordStrShortTyped[V]) lookupSlotTyped(k string) (*V, V, bool) {
	if ptr := m.lookupPtr(k); ptr != nil {
		return ptr, *ptr, true
	}
	var z V
	return nil, z, false
}

func (m *ordStrShortTyped[V]) insertTyped(k string, v V) (inserted bool, spilled bool) {
	if len(k) > 7 {
		return false, true
	}
	pk := packStr7(k)
	pkeys := m.pkeys
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	for {
		p := pkeys[idx]
		if p == pk {
			m.vals[idx] = v
			return false, false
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
			m.vals[idx] = v
			m.size++
			return true, false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortTyped[V]) delStr(k string) bool {
	if len(k) > 7 || m.size == 0 {
		return false
	}
	pk := packStr7(k)
	pkeys := m.pkeys
	skeys := m.skeys
	vals := m.vals
	mask := m.mask
	shift := m.shift
	idx := (pk * 0x9e3779b97f4a7c15) >> shift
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
					vals[hole] = vals[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			var z V
			pkeys[hole] = 0
			skeys[hole] = ""
			vals[hole] = z
			m.size--
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrShortTyped[V]) toTypedOA() *ordStrTypedOA[V] {
	oa := newOrdStrTypedOA[V](len(m.pkeys), m.boxV)
	for i, pk := range m.pkeys {
		if pk != 0 {
			oa.insertTyped(m.skeys[i], m.vals[i])
		}
	}
	return oa
}

func (m *ordStrShortTyped[V]) toBoxedStrOA() *ordStrOAMap {
	oa := newOrdStrOAMap(m.size + 4)
	for i, pk := range m.pkeys {
		if pk != 0 {
			k := m.skeys[i]
			oa.putRaw(k, m.boxV(m.vals[i]), ordStrHash32(k))
		}
	}
	return oa
}

func (m *ordStrShortTyped[V]) lookupInt(k int64) (Value, bool) { return Value{}, false }
func (m *ordStrShortTyped[V]) memberInt(k int64) bool          { return false }
func (m *ordStrShortTyped[V]) delInt(om *OrdMap, k int64) bool { return false }

func (m *ordStrShortTyped[V]) lookupStr(k string) (Value, bool) {
	if ptr := m.lookupPtr(k); ptr != nil {
		return m.boxV(*ptr), true
	}
	return Value{}, false
}

func (m *ordStrShortTyped[V]) memberStr(k string) bool {
	return m.lookupPtr(k) != nil
}

func (m *ordStrShortTyped[V]) lookupTupleII(k0, k1 int64) (Value, bool) { return Value{}, false }
func (m *ordStrShortTyped[V]) memberTupleII(k0, k1 int64) bool          { return false }
func (m *ordStrShortTyped[V]) delTupleII(k0, k1 int64) bool             { return false }

func (m *ordStrShortTyped[V]) materializeInto(om *OrdMap) {
	om.strOA = m.toBoxedStrOA()
	om.size = om.strOA.size
	om.setOnly = false
}

func (m *ordStrShortTyped[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		oa := m.toBoxedStrOA()
		m.boxedMap = &OrdMap{strOA: oa, size: oa.size}
	})
	return m.boxedMap
}

func (m *ordStrShortTyped[V]) sealOwned() {}

func (m *ordStrShortTyped[V]) fillItems(dst []OrdMapTypedStrItem[V]) int {
	n := m.size
	if n == 0 {
		return 0
	}
	if n > len(dst) {
		return -1
	}
	type skIdx struct {
		sk uint64
		i  uint32
	}
	var stackBuf [64]skIdx
	var order []skIdx
	if n <= len(stackBuf) {
		order = stackBuf[:0]
	} else {
		order = make([]skIdx, 0, n)
	}
	for i, pk := range m.pkeys {
		if pk != 0 {
			order = append(order, skIdx{sk: ordStrShortSortKey(pk), i: uint32(i)})
		}
	}
	if len(order) <= 16 {
		for i := 1; i < len(order); i++ {
			cur := order[i]
			j := i - 1
			for j >= 0 && cur.sk < order[j].sk {
				order[j+1] = order[j]
				j--
			}
			order[j+1] = cur
		}
	} else {
		slices.SortFunc(order, func(a, b skIdx) int {
			if a.sk < b.sk {
				return -1
			}
			if a.sk > b.sk {
				return 1
			}
			return 0
		})
	}
	for j, e := range order {
		dst[j] = OrdMapTypedStrItem[V]{Key: m.skeys[e.i], Val: m.vals[e.i]}
	}
	return len(order)
}

func (m *ordStrShortTyped[V]) toItems() []OrdMapTypedStrItem[V] {
	if m.size == 0 {
		return nil
	}
	out := make([]OrdMapTypedStrItem[V], m.size)
	m.fillItems(out)
	return out
}

func (m *ordStrShortTyped[V]) toValues() []V {
	n := m.size
	if n == 0 {
		return []V{}
	}
	type skIdx struct {
		sk uint64
		i  uint32
	}
	var stackBuf [64]skIdx
	var order []skIdx
	if n <= len(stackBuf) {
		order = stackBuf[:0]
	} else {
		order = make([]skIdx, 0, n)
	}
	for i, pk := range m.pkeys {
		if pk != 0 {
			order = append(order, skIdx{sk: ordStrShortSortKey(pk), i: uint32(i)})
		}
	}
	if len(order) <= 16 {
		for i := 1; i < len(order); i++ {
			cur := order[i]
			j := i - 1
			for j >= 0 && cur.sk < order[j].sk {
				order[j+1] = order[j]
				j--
			}
			order[j+1] = cur
		}
	} else {
		slices.SortFunc(order, func(a, b skIdx) int {
			if a.sk < b.sk {
				return -1
			}
			if a.sk > b.sk {
				return 1
			}
			return 0
		})
	}
	out := make([]V, len(order))
	for j, e := range order {
		out[j] = m.vals[e.i]
	}
	return out
}
