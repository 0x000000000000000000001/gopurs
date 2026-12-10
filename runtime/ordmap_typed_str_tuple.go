package gopurs_runtime

import (
	"math/bits"
	"sync"
	"unsafe"
)

type OrdStrTypedSlot[V any] struct {
	Key  string
	Val  V
	Hash uint32 // 0 = empty
}

type ordStrTypedOA[V any] struct {
	slots     []OrdStrTypedSlot[V]
	mask      uint32
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdStrTypedOA[V any](capPow2 int, boxV func(V) Value) *ordStrTypedOA[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordStrTypedOA[V]{
		slots: make([]OrdStrTypedSlot[V], n),
		mask:  uint32(n - 1),
		boxV:  boxV,
	}
}

func (m *ordStrTypedOA[V]) cloneTyped() *ordStrTypedOA[V] {
	cp := make([]OrdStrTypedSlot[V], len(m.slots))
	copy(cp, m.slots)
	return &ordStrTypedOA[V]{
		slots: cp,
		mask:  m.mask,
		size:  m.size,
		boxV:  m.boxV,
	}
}

func (m *ordStrTypedOA[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordStrTypedOA[V]) rehash(newCap int) {
	slots := make([]OrdStrTypedSlot[V], newCap)
	mask := uint32(newCap - 1)
	for i := range m.slots {
		s := &m.slots[i]
		if s.Hash != 0 {
			idx := s.Hash & mask
			for slots[idx].Hash != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordStrTypedOA[V]) lookupTyped(k string) (V, bool) {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			var z V
			return z, false
		}
		if s.Hash == h && s.Key == k {
			return s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) lookupPtr(k string) *V {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			return nil
		}
		if s.Hash == h && s.Key == k {
			return &s.Val
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) lookupSlotTyped(k string) (*V, V, bool) {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			var z V
			return nil, z, false
		}
		if s.Hash == h && s.Key == k {
			return &s.Val, s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) insertTyped(k string, v V) bool {
	slots := m.slots
	mask := m.mask
	var h uint32
	if n := len(k); n >= 4 && n <= 8 {
		h = ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(k), n))
	} else {
		h = ordStrHash32(k)
	}
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) * 2)
				slots = m.slots
				mask = m.mask
				idx = h & mask
				for slots[idx].Hash != 0 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.Key = k
			s.Val = v
			s.Hash = h
			m.size++
			return true
		}
		if s.Hash == h && s.Key == k {
			s.Val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) delStr(k string) bool {
	slots := m.slots
	mask := m.mask
	h := ordStrHash32(k)
	idx := h & mask
	for {
		s := &slots[idx]
		if s.Hash == 0 {
			return false
		}
		if s.Hash == h && s.Key == k {
			hole := idx
			next := (hole + 1) & mask
			for slots[next].Hash != 0 {
				home := slots[next].Hash & mask
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = OrdStrTypedSlot[V]{}
			m.size--
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrTypedOA[V]) lookupStr(k string) (Value, bool) {
	v, ok := m.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return m.boxV(v), true
}

func (m *ordStrTypedOA[V]) memberStr(k string) bool {
	_, ok := m.lookupTyped(k)
	return ok
}

func (m *ordStrTypedOA[V]) lookupInt(int64) (Value, bool) { return Value{}, false }

func (m *ordStrTypedOA[V]) memberInt(int64) bool { return false }

func (m *ordStrTypedOA[V]) delInt(*OrdMap, int64) bool { return false }

func (m *ordStrTypedOA[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }

func (m *ordStrTypedOA[V]) memberTupleII(int64, int64) bool { return false }

func (m *ordStrTypedOA[V]) delTupleII(int64, int64) bool { return false }

func (m *ordStrTypedOA[V]) toBoxedStrOA() *ordStrOAMap {
	oa := newOrdStrOAMap(m.size)
	for i := range m.slots {
		s := &m.slots[i]
		if s.Hash != 0 {
			oa.putRaw(s.Key, m.boxV(s.Val), s.Hash)
		}
	}
	return oa
}

func (m *ordStrTypedOA[V]) materializeInto(om *OrdMap) {
	om.strOA = m.toBoxedStrOA()
	om.size = m.size
	om.setOnly = false
}

func (m *ordStrTypedOA[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{strOA: m.toBoxedStrOA(), size: m.size}
	})
	return m.boxedMap
}

func (m *ordStrTypedOA[V]) sealOwned() {}

type ordTupleIITypedSlot[V any] struct {
	k0  int64 // k0 == 0 && k1 == 0 means empty; (0,0) stored in hasZero/zeroVal
	k1  int64
	val V
}

type ordTupleIITypedOA[V any] struct {
	slots     []ordTupleIITypedSlot[V]
	mask      uint64
	shift     uint8
	size      int
	hasZero   bool
	zeroVal   V
	boxKey    func(int64, int64) Value
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdTupleIITypedOA[V any](capPow2 int, boxKey func(int64, int64) Value, boxV func(V) Value) *ordTupleIITypedOA[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordTupleIITypedOA[V]{
		slots:  make([]ordTupleIITypedSlot[V], n),
		mask:   uint64(n - 1),
		shift:  uint8(64 - bits.TrailingZeros(uint(n))),
		boxKey: boxKey,
		boxV:   boxV,
	}
}

func (m *ordTupleIITypedOA[V]) cloneTyped() *ordTupleIITypedOA[V] {
	cp := make([]ordTupleIITypedSlot[V], len(m.slots))
	copy(cp, m.slots)
	return &ordTupleIITypedOA[V]{
		slots:   cp,
		mask:    m.mask,
		shift:   m.shift,
		size:    m.size,
		hasZero: m.hasZero,
		zeroVal: m.zeroVal,
		boxKey:  m.boxKey,
		boxV:    m.boxV,
	}
}

func (m *ordTupleIITypedOA[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordTupleIITypedOA[V]) rehash(newCap int) {
	slots := make([]ordTupleIITypedSlot[V], newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.k0 != 0 || s.k1 != 0 {
			idx := ordTupleIIHash(s.k0, s.k1) >> shift
			for slots[idx].k0 != 0 || slots[idx].k1 != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
}

func (m *ordTupleIITypedOA[V]) lookupTyped(k0, k1 int64) (V, bool) {
	if p := m.lookupPtr(k0, k1); p != nil {
		return *p, true
	}
	var z V
	return z, false
}

func (m *ordTupleIITypedOA[V]) lookupPtr(k0, k1 int64) *V {
	if (k0 | k1) == 0 {
		if m.hasZero {
			return &m.zeroVal
		}
		return nil
	}
	slots := m.slots
	for idx := (uint64(k0)*0x9e3779b97f4a7c15 ^ uint64(k1)*0xbf58476d1ce4e5b9) >> m.shift; ; idx = (idx + 1) & m.mask {
		s := &slots[idx]
		if s.k0 == k0 && s.k1 == k1 {
			return &s.val
		}
		if (s.k0 | s.k1) == 0 {
			return nil
		}
	}
}

func (m *ordTupleIITypedOA[V]) lookupSlotTyped(k0, k1 int64) (*V, V, bool) {
	if p := m.lookupPtr(k0, k1); p != nil {
		return p, *p, true
	}
	var z V
	return nil, z, false
}

func (m *ordTupleIITypedOA[V]) insertTyped(k0, k1 int64, v V) bool {
	if (k0 | k1) == 0 {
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
	idx := ordTupleIIHash(k0, k1) >> m.shift
	for {
		s := &slots[idx]
		if s.k0 == k0 && s.k1 == k1 {
			s.val = v
			return false
		}
		if (s.k0 | s.k1) == 0 {
			if (m.size+1)*2 > len(slots) {
				nextCap := len(slots) << 1
				if len(slots) < 256 {
					nextCap = len(slots) << 2
				}
				m.rehash(nextCap)
				slots = m.slots
				mask = m.mask
				idx = ordTupleIIHash(k0, k1) >> m.shift
				for (slots[idx].k0 | slots[idx].k1) != 0 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.k0 = k0
			s.k1 = k1
			s.val = v
			m.size++
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIITypedOA[V]) delTupleII(k0, k1 int64) bool {
	if (k0 | k1) == 0 {
		if !m.hasZero {
			return false
		}
		m.hasZero = false
		var z V
		m.zeroVal = z
		m.size--
		return true
	}
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := ordTupleIIHash(k0, k1) >> shift
	for {
		s := &slots[idx]
		if (s.k0 | s.k1) == 0 {
			return false
		}
		if s.k0 == k0 && s.k1 == k1 {
			hole := idx
			next := (hole + 1) & mask
			for (slots[next].k0 | slots[next].k1) != 0 {
				home := ordTupleIIHash(slots[next].k0, slots[next].k1) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = ordTupleIITypedSlot[V]{}
			m.size--
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordTupleIITypedOA[V]) lookupTupleII(k0, k1 int64) (Value, bool) {
	v, ok := m.lookupTyped(k0, k1)
	if !ok {
		return Value{}, false
	}
	return m.boxV(v), true
}

func (m *ordTupleIITypedOA[V]) memberTupleII(k0, k1 int64) bool {
	_, ok := m.lookupTyped(k0, k1)
	return ok
}

func (m *ordTupleIITypedOA[V]) lookupInt(int64) (Value, bool) { return Value{}, false }

func (m *ordTupleIITypedOA[V]) memberInt(int64) bool { return false }

func (m *ordTupleIITypedOA[V]) delInt(*OrdMap, int64) bool { return false }

func (m *ordTupleIITypedOA[V]) lookupStr(string) (Value, bool) { return Value{}, false }

func (m *ordTupleIITypedOA[V]) memberStr(string) bool { return false }

func (m *ordTupleIITypedOA[V]) delStr(string) bool { return false }

func (m *ordTupleIITypedOA[V]) toBoxedTupleIIOA() *ordTupleIIOAMap {
	oa := newOrdTupleIIOAMap(len(m.slots))
	if m.hasZero {
		oa.insert(0, 0, Value{}, m.boxV(m.zeroVal))
	}
	for i := range m.slots {
		s := &m.slots[i]
		if (s.k0 | s.k1) != 0 {
			oa.insert(s.k0, s.k1, Value{}, m.boxV(s.val))
		}
	}
	return oa
}

func (m *ordTupleIITypedOA[V]) materializeInto(om *OrdMap) {
	om.tupleIIOA = m.toBoxedTupleIIOA()
	om.boxTupleII = m.boxKey
	om.size = m.size
	om.setOnly = false
}

func (m *ordTupleIITypedOA[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{tupleIIOA: m.toBoxedTupleIIOA(), boxTupleII: m.boxKey, size: m.size}
	})
	return m.boxedMap
}

func (m *ordTupleIITypedOA[V]) sealOwned() {}
