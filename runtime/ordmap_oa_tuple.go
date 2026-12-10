package gopurs_runtime

import (
	"math"
	"math/bits"
	"slices"
	"sync"
)

func ordTupleISHash32(k0 int64, k1 string) uint32 {
	h := uint64(k0)*0x9e3779b97f4a7c15 ^ uint64(ordStrHash32(k1))*0x100000001b3
	h ^= h >> 33
	r := uint32(h)
	if r == 0 {
		r = 1
	}
	return r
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
