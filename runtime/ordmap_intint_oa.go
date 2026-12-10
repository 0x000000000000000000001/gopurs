package gopurs_runtime

import (
	"math/bits"
	"slices"
	"sync"
)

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
