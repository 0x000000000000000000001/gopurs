package gopurs_runtime

import (
	"math/bits"
	"slices"
	"sync"
	"sync/atomic"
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

func ordPow2Slots(capHint int) int {
	sz := 16
	target := capHint * 2
	for sz < target {
		sz <<= 1
	}
	return sz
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
