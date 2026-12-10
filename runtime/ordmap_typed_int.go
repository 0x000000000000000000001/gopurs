package gopurs_runtime

import (
	"math/bits"
	"sync"
)

type typedOAOps interface {
	clone() typedOAOps
	lookupInt(k int64) (Value, bool)
	memberInt(k int64) bool
	delInt(om *OrdMap, k int64) bool
	lookupStr(k string) (Value, bool)
	memberStr(k string) bool
	delStr(k string) bool
	lookupTupleII(k0, k1 int64) (Value, bool)
	memberTupleII(k0, k1 int64) bool
	delTupleII(k0, k1 int64) bool
	materializeInto(om *OrdMap)
	boxedOrdMap() *OrdMap
	sealOwned()
}

type OrdIntTypedSlot[V any] struct {
	Key  int64
	Val  V
	Used uint8
}

type ordIntTypedOA[V any] struct {
	slots     []OrdIntTypedSlot[V]
	mask      uint64
	shift     uint8
	findCount uint8
	minSlot   int32
	maxSlot   int32
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntTypedOA[V any](capPow2 int, boxV func(V) Value) *ordIntTypedOA[V] {
	n := 16
	for n < capPow2 {
		n <<= 1
	}
	return &ordIntTypedOA[V]{
		slots:   make([]OrdIntTypedSlot[V], n),
		mask:    uint64(n - 1),
		shift:   uint8(64 - bits.TrailingZeros(uint(n))),
		minSlot: -1,
		maxSlot: -1,
		boxV:    boxV,
	}
}

func (m *ordIntTypedOA[V]) cloneTyped() *ordIntTypedOA[V] {
	cp := make([]OrdIntTypedSlot[V], len(m.slots))
	copy(cp, m.slots)
	return &ordIntTypedOA[V]{
		slots:     cp,
		mask:      m.mask,
		shift:     m.shift,
		findCount: m.findCount,
		minSlot:   m.minSlot,
		maxSlot:   m.maxSlot,
		size:      m.size,
		boxV:      m.boxV,
	}
}

func (m *ordIntTypedOA[V]) clone() typedOAOps {
	return m.cloneTyped()
}

func (m *ordIntTypedOA[V]) rehash(newCap int) {
	slots := make([]OrdIntTypedSlot[V], newCap)
	mask := uint64(newCap - 1)
	shift := uint8(64 - bits.TrailingZeros(uint(newCap)))
	for i := range m.slots {
		s := &m.slots[i]
		if s.Used == 1 {
			idx := (uint64(s.Key) * 0x9e3779b97f4a7c15) >> shift
			for slots[idx].Used == 1 {
				idx = (idx + 1) & mask
			}
			slots[idx] = *s
		}
	}
	m.slots = slots
	m.mask = mask
	m.shift = shift
	m.minSlot = -1
	m.maxSlot = -1
}

func (m *ordIntTypedOA[V]) lookupTyped(k int64) (V, bool) {
	slots := m.slots
	if len(slots) == 0 {
		var z V
		return z, false
	}
	mask := uint64(len(slots) - 1)
	idx := ((uint64(k) * 0x9e3779b97f4a7c15) >> m.shift) & mask
	for {
		s := &slots[idx]
		if s.Used == 0 {
			var z V
			return z, false
		}
		if s.Key == k {
			return s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) lookupPtr(k int64) *V {
	slots := m.slots
	if len(slots) == 0 {
		return nil
	}
	mask := uint64(len(slots) - 1)
	idx := ((uint64(k) * 0x9e3779b97f4a7c15) >> m.shift) & mask
	for {
		s := &slots[idx]
		if s.Used == 0 {
			return nil
		}
		if s.Key == k {
			return &s.Val
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) lookupSlotTyped(k int64) (*V, V, bool) {
	slots := m.slots
	if len(slots) == 0 {
		var z V
		return nil, z, false
	}
	mask := uint64(len(slots) - 1)
	idx := ((uint64(k) * 0x9e3779b97f4a7c15) >> m.shift) & mask
	for {
		s := &slots[idx]
		if s.Used == 0 {
			var z V
			return nil, z, false
		}
		if s.Key == k {
			return &s.Val, s.Val, true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) insertTyped(k int64, v V) bool {
	slots := m.slots
	mask := m.mask
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
	for {
		s := &slots[idx]
		if s.Used == 0 {
			if (m.size+1)*2 > len(slots) {
				m.rehash(len(slots) * 2)
				slots = m.slots
				mask = m.mask
				idx = (uint64(k) * 0x9e3779b97f4a7c15) >> m.shift
				for slots[idx].Used == 1 {
					idx = (idx + 1) & mask
				}
				s = &slots[idx]
			}
			s.Key = k
			s.Val = v
			s.Used = 1
			m.size++
			if m.size == 1 {
				m.minSlot = int32(idx)
				m.maxSlot = int32(idx)
			} else {
				if m.minSlot >= 0 && k < slots[m.minSlot].Key {
					m.minSlot = int32(idx)
				}
				if m.maxSlot >= 0 && k > slots[m.maxSlot].Key {
					m.maxSlot = int32(idx)
				}
			}
			return true
		}
		if s.Key == k {
			s.Val = v
			return false
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) delInt(_ *OrdMap, k int64) bool {
	slots := m.slots
	mask := m.mask
	shift := m.shift
	idx := (uint64(k) * 0x9e3779b97f4a7c15) >> shift
	for {
		s := &slots[idx]
		if s.Used == 0 {
			return false
		}
		if s.Key == k {
			if int32(idx) == m.minSlot {
				m.minSlot = -1
			}
			if int32(idx) == m.maxSlot {
				m.maxSlot = -1
			}
			hole := idx
			next := (hole + 1) & mask
			for slots[next].Used == 1 {
				home := (uint64(slots[next].Key) * 0x9e3779b97f4a7c15) >> shift
				if ((hole - home) & mask) < ((next - home) & mask) {
					slots[hole] = slots[next]
					if int32(next) == m.minSlot {
						m.minSlot = int32(hole)
					}
					if int32(next) == m.maxSlot {
						m.maxSlot = int32(hole)
					}
					hole = next
				}
				next = (next + 1) & mask
			}
			slots[hole] = OrdIntTypedSlot[V]{}
			m.size--
			if m.size == 0 {
				m.minSlot = -1
				m.maxSlot = -1
			}
			return true
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordIntTypedOA[V]) lookupInt(k int64) (Value, bool) {
	v, ok := m.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return m.boxV(v), true
}

func (m *ordIntTypedOA[V]) memberInt(k int64) bool {
	_, ok := m.lookupTyped(k)
	return ok
}

func (m *ordIntTypedOA[V]) lookupStr(string) (Value, bool) { return Value{}, false }

func (m *ordIntTypedOA[V]) memberStr(string) bool { return false }

func (m *ordIntTypedOA[V]) delStr(string) bool { return false }

func (m *ordIntTypedOA[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }

func (m *ordIntTypedOA[V]) memberTupleII(int64, int64) bool { return false }

func (m *ordIntTypedOA[V]) delTupleII(int64, int64) bool { return false }

func (m *ordIntTypedOA[V]) toBoxedIntOA() *ordIntOAMap {
	oa := newOrdIntOAMap(len(m.slots))
	for i := range m.slots {
		s := &m.slots[i]
		if s.Used == 1 {
			oa.insert(s.Key, m.boxV(s.Val))
		}
	}
	return oa
}

func (m *ordIntTypedOA[V]) materializeInto(om *OrdMap) {
	om.intOA = m.toBoxedIntOA()
	om.size = m.size
	om.setOnly = false
}

func (m *ordIntTypedOA[V]) boxedOrdMap() *OrdMap {
	m.boxedOnce.Do(func() {
		if m.size == 0 {
			m.boxedMap = &ordMapEmptyInstance
			return
		}
		m.boxedMap = &OrdMap{intOA: m.toBoxedIntOA(), size: m.size}
	})
	return m.boxedMap
}

func (m *ordIntTypedOA[V]) sealOwned() {}

// ordIntTypedDense stores a contiguous-key Int->V map ([base, base+len(vals)))
// as a flat typed slice with O(1) bounds-checked indexing and zero hashing.
type ordIntTypedDense[V any] struct {
	base      int64
	vals      []V
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func (d *ordIntTypedDense[V]) cloneTyped() *ordIntTypedDense[V] {
	cp := make([]V, len(d.vals))
	copy(cp, d.vals)
	return &ordIntTypedDense[V]{base: d.base, vals: cp, boxV: d.boxV}
}

func (d *ordIntTypedDense[V]) clone() typedOAOps {
	return d.cloneTyped()
}

func (d *ordIntTypedDense[V]) lookupTyped(k int64) (V, bool) {
	if i := uint64(k - d.base); i < uint64(len(d.vals)) {
		return d.vals[i], true
	}
	var z V
	return z, false
}

func (d *ordIntTypedDense[V]) lookupPtr(k int64) *V {
	if i := uint64(k - d.base); i < uint64(len(d.vals)) {
		return &d.vals[i]
	}
	return nil
}

func (d *ordIntTypedDense[V]) lookupSlotTyped(k int64) (*V, V, bool) {
	if i := uint64(k - d.base); i < uint64(len(d.vals)) {
		return &d.vals[i], d.vals[i], true
	}
	var z V
	return nil, z, false
}

func (d *ordIntTypedDense[V]) toTypedOA() *ordIntTypedOA[V] {
	oa := newOrdIntTypedOA[V](len(d.vals)*2, d.boxV)
	for i, v := range d.vals {
		oa.insertTyped(d.base+int64(i), v)
	}
	return oa
}

func (d *ordIntTypedDense[V]) lookupInt(k int64) (Value, bool) {
	if i := uint64(k - d.base); i < uint64(len(d.vals)) {
		return d.boxV(d.vals[i]), true
	}
	return Value{}, false
}

func (d *ordIntTypedDense[V]) memberInt(k int64) bool {
	return uint64(k-d.base) < uint64(len(d.vals))
}

func (d *ordIntTypedDense[V]) delInt(om *OrdMap, k int64) bool {
	if uint64(k-d.base) >= uint64(len(d.vals)) {
		return false
	}
	if k == d.base {
		d.vals = d.vals[1:]
		d.base++
		return true
	}
	if k == d.base+int64(len(d.vals))-1 {
		var z V
		d.vals[len(d.vals)-1] = z
		d.vals = d.vals[:len(d.vals)-1]
		return true
	}
	oa := d.toTypedOA()
	deleted := oa.delInt(om, k)
	om.typedOA = oa
	om.typedKind = ordTypedIntOA
	return deleted
}

func (d *ordIntTypedDense[V]) lookupStr(string) (Value, bool) { return Value{}, false }

func (d *ordIntTypedDense[V]) memberStr(string) bool { return false }

func (d *ordIntTypedDense[V]) delStr(string) bool { return false }

func (d *ordIntTypedDense[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }

func (d *ordIntTypedDense[V]) memberTupleII(int64, int64) bool { return false }

func (d *ordIntTypedDense[V]) delTupleII(int64, int64) bool { return false }

func (d *ordIntTypedDense[V]) toBoxedFlat() *ordIntFlat {
	n := len(d.vals)
	ks := make([]int64, n)
	vs := make([]Value, n)
	for i, v := range d.vals {
		ks[i] = d.base + int64(i)
		vs[i] = d.boxV(v)
	}
	return &ordIntFlat{keys: ks, vals: vs, base: d.base, dense: true}
}

func (d *ordIntTypedDense[V]) materializeInto(om *OrdMap) {
	if len(d.vals) == 0 {
		om.size = 0
		return
	}
	om.intFlat = d.toBoxedFlat()
	om.size = len(d.vals)
	om.setOnly = false
}

func (d *ordIntTypedDense[V]) boxedOrdMap() *OrdMap {
	d.boxedOnce.Do(func() {
		if len(d.vals) == 0 {
			d.boxedMap = &ordMapEmptyInstance
			return
		}
		d.boxedMap = &OrdMap{intFlat: d.toBoxedFlat(), size: len(d.vals)}
	})
	return d.boxedMap
}

func (d *ordIntTypedDense[V]) sealOwned() {}

func (m *ordIntTypedOA[V]) promoteToBTree() *ordIntTypedBTree[V] {
	bt := newOrdIntTypedBTree[V](m.boxV)
	for i := range m.slots {
		s := &m.slots[i]
		if s.Used == 1 {
			bt.insertTyped(s.Key, s.Val)
		}
	}
	return bt
}

const (
	ordTypedBTMin = 7
	ordTypedBTMax = 2*ordTypedBTMin + 1 // 15
)

type ordIntTypedBTNode[V any] struct {
	keys     [ordTypedBTMax]int64
	vals     [ordTypedBTMax]V
	children [ordTypedBTMax + 1]*ordIntTypedBTNode[V]
	nextFree *ordIntTypedBTNode[V]
	n        uint8
	leaf     bool
}

type ordIntTypedBTree[V any] struct {
	root      *ordIntTypedBTNode[V]
	free      *ordIntTypedBTNode[V]
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntTypedBTree[V any](boxV func(V) Value) *ordIntTypedBTree[V] {
	return &ordIntTypedBTree[V]{boxV: boxV}
}

func (t *ordIntTypedBTree[V]) allocNode(leaf bool) *ordIntTypedBTNode[V] {
	if n := t.free; n != nil {
		t.free = n.nextFree
		n.nextFree = nil
		n.n = 0
		n.leaf = leaf
		return n
	}
	return &ordIntTypedBTNode[V]{leaf: leaf}
}

func (t *ordIntTypedBTree[V]) releaseNode(x *ordIntTypedBTNode[V]) {
	*x = ordIntTypedBTNode[V]{nextFree: t.free}
	t.free = x
}

func (t *ordIntTypedBTree[V]) sealOwned() {
	t.free = nil
}

func cloneOrdIntTypedBTNode[V any](n *ordIntTypedBTNode[V]) *ordIntTypedBTNode[V] {
	if n == nil {
		return nil
	}
	cp := &ordIntTypedBTNode[V]{
		n:    n.n,
		leaf: n.leaf,
	}
	copy(cp.keys[:n.n], n.keys[:n.n])
	copy(cp.vals[:n.n], n.vals[:n.n])
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			cp.children[i] = cloneOrdIntTypedBTNode(n.children[i])
		}
	}
	return cp
}

func (t *ordIntTypedBTree[V]) cloneTyped() *ordIntTypedBTree[V] {
	return &ordIntTypedBTree[V]{
		root: cloneOrdIntTypedBTNode(t.root),
		size: t.size,
		boxV: t.boxV,
	}
}

func (t *ordIntTypedBTree[V]) clone() typedOAOps {
	return t.cloneTyped()
}

func (t *ordIntTypedBTree[V]) findMin() (int64, V, bool) {
	n := t.root
	if n == nil || n.n == 0 {
		var z V
		return 0, z, false
	}
	for !n.leaf {
		n = n.children[0]
	}
	return n.keys[0], n.vals[0], true
}

func (t *ordIntTypedBTree[V]) findMax() (int64, V, bool) {
	n := t.root
	if n == nil || n.n == 0 {
		var z V
		return 0, z, false
	}
	for !n.leaf {
		n = n.children[n.n]
	}
	last := int(n.n) - 1
	return n.keys[last], n.vals[last], true
}

func (t *ordIntTypedBTree[V]) lookupTyped(k int64) (V, bool) {
	n := t.root
	for n != nil {
		lo, hi := 0, int(n.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if n.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(n.n) && n.keys[lo] == k {
			return n.vals[lo], true
		}
		if n.leaf {
			var z V
			return z, false
		}
		n = n.children[lo]
	}
	var z V
	return z, false
}

func (t *ordIntTypedBTree[V]) lookupPtr(k int64) *V {
	n := t.root
	for n != nil {
		lo, hi := 0, int(n.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if n.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(n.n) && n.keys[lo] == k {
			return &n.vals[lo]
		}
		if n.leaf {
			return nil
		}
		n = n.children[lo]
	}
	return nil
}

func (t *ordIntTypedBTree[V]) lookupSlotTyped(k int64) (*V, V, bool) {
	n := t.root
	for n != nil {
		lo, hi := 0, int(n.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if n.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(n.n) && n.keys[lo] == k {
			return &n.vals[lo], n.vals[lo], true
		}
		if n.leaf {
			var z V
			return nil, z, false
		}
		n = n.children[lo]
	}
	var z V
	return nil, z, false
}

func (t *ordIntTypedBTree[V]) splitChild(parent *ordIntTypedBTNode[V], i int) {
	y := parent.children[i]
	z := t.allocNode(y.leaf)
	z.n = ordTypedBTMin
	copy(z.keys[:ordTypedBTMin], y.keys[ordTypedBTMin+1:ordTypedBTMax])
	copy(z.vals[:ordTypedBTMin], y.vals[ordTypedBTMin+1:ordTypedBTMax])
	var zeroV V
	if !y.leaf {
		copy(z.children[:ordTypedBTMin+1], y.children[ordTypedBTMin+1:ordTypedBTMax+1])
		for j := ordTypedBTMin + 1; j <= ordTypedBTMax; j++ {
			y.children[j] = nil
		}
	}
	upK, upV := y.keys[ordTypedBTMin], y.vals[ordTypedBTMin]
	for j := ordTypedBTMin; j < ordTypedBTMax; j++ {
		y.vals[j] = zeroV
	}
	y.n = ordTypedBTMin
	copy(parent.children[i+2:parent.n+2], parent.children[i+1:parent.n+1])
	parent.children[i+1] = z
	copy(parent.keys[i+1:parent.n+1], parent.keys[i:parent.n])
	copy(parent.vals[i+1:parent.n+1], parent.vals[i:parent.n])
	parent.keys[i], parent.vals[i] = upK, upV
	parent.n++
}

func (t *ordIntTypedBTree[V]) insertTyped(k int64, v V) bool {
	if t.root == nil {
		r := t.allocNode(true)
		r.n = 1
		r.keys[0], r.vals[0] = k, v
		t.root = r
		t.size = 1
		return true
	}
	if t.root.n == ordTypedBTMax {
		nr := t.allocNode(false)
		nr.children[0] = t.root
		t.splitChild(nr, 0)
		t.root = nr
	}
	x := t.root
	for {
		lo, hi := 0, int(x.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if x.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(x.n) && x.keys[lo] == k {
			x.vals[lo] = v
			return false
		}
		if x.leaf {
			copy(x.keys[lo+1:x.n+1], x.keys[lo:x.n])
			copy(x.vals[lo+1:x.n+1], x.vals[lo:x.n])
			x.keys[lo], x.vals[lo] = k, v
			x.n++
			t.size++
			return true
		}
		if x.children[lo].n == ordTypedBTMax {
			t.splitChild(x, lo)
			if k == x.keys[lo] {
				x.vals[lo] = v
				return false
			}
			if k > x.keys[lo] {
				lo++
			}
		}
		x = x.children[lo]
	}
}

func (t *ordIntTypedBTree[V]) mergeChildren(x *ordIntTypedBTNode[V], i int) {
	c0, c1 := x.children[i], x.children[i+1]
	c0.keys[ordTypedBTMin], c0.vals[ordTypedBTMin] = x.keys[i], x.vals[i]
	copy(c0.keys[ordTypedBTMin+1:ordTypedBTMax], c1.keys[:ordTypedBTMin])
	copy(c0.vals[ordTypedBTMin+1:ordTypedBTMax], c1.vals[:ordTypedBTMin])
	if !c0.leaf {
		copy(c0.children[ordTypedBTMin+1:ordTypedBTMax+1], c1.children[:ordTypedBTMin+1])
	}
	c0.n = ordTypedBTMax
	copy(x.keys[i:x.n-1], x.keys[i+1:x.n])
	copy(x.vals[i:x.n-1], x.vals[i+1:x.n])
	copy(x.children[i+1:x.n], x.children[i+2:x.n+1])
	var zeroV V
	x.n--
	x.vals[x.n] = zeroV
	x.children[x.n+1] = nil
	t.releaseNode(c1)
}

func (t *ordIntTypedBTree[V]) fillChild(x *ordIntTypedBTNode[V], i int) int {
	var zeroV V
	if i > 0 && x.children[i-1].n > ordTypedBTMin {
		c, prev := x.children[i], x.children[i-1]
		copy(c.keys[1:c.n+1], c.keys[0:c.n])
		copy(c.vals[1:c.n+1], c.vals[0:c.n])
		if !c.leaf {
			copy(c.children[1:c.n+2], c.children[0:c.n+1])
			c.children[0] = prev.children[prev.n]
			prev.children[prev.n] = nil
		}
		c.keys[0], c.vals[0] = x.keys[i-1], x.vals[i-1]
		c.n++
		x.keys[i-1], x.vals[i-1] = prev.keys[prev.n-1], prev.vals[prev.n-1]
		prev.n--
		prev.vals[prev.n] = zeroV
		return i
	}
	if i < int(x.n) && x.children[i+1].n > ordTypedBTMin {
		c, next := x.children[i], x.children[i+1]
		c.keys[c.n], c.vals[c.n] = x.keys[i], x.vals[i]
		if !c.leaf {
			c.children[c.n+1] = next.children[0]
		}
		c.n++
		x.keys[i], x.vals[i] = next.keys[0], next.vals[0]
		copy(next.keys[0:next.n-1], next.keys[1:next.n])
		copy(next.vals[0:next.n-1], next.vals[1:next.n])
		if !next.leaf {
			copy(next.children[0:next.n], next.children[1:next.n+1])
			next.children[next.n] = nil
		}
		next.n--
		next.vals[next.n] = zeroV
		return i
	}
	if i < int(x.n) {
		t.mergeChildren(x, i)
		return i
	}
	t.mergeChildren(x, i-1)
	return i - 1
}

func (t *ordIntTypedBTree[V]) deleteMinNode(x *ordIntTypedBTNode[V]) (int64, V) {
	if x.leaf {
		k, v := x.keys[0], x.vals[0]
		copy(x.keys[0:x.n-1], x.keys[1:x.n])
		copy(x.vals[0:x.n-1], x.vals[1:x.n])
		var zeroV V
		x.n--
		x.vals[x.n] = zeroV
		return k, v
	}
	if x.children[0].n == ordTypedBTMin {
		t.fillChild(x, 0)
	}
	return t.deleteMinNode(x.children[0])
}

func (t *ordIntTypedBTree[V]) deleteMaxNode(x *ordIntTypedBTNode[V]) (int64, V) {
	if x.leaf {
		last := int(x.n) - 1
		k, v := x.keys[last], x.vals[last]
		var zeroV V
		x.n--
		x.vals[last] = zeroV
		return k, v
	}
	last := int(x.n)
	if x.children[last].n == ordTypedBTMin {
		last = t.fillChild(x, last)
	}
	return t.deleteMaxNode(x.children[last])
}

func (t *ordIntTypedBTree[V]) deleteNode(x *ordIntTypedBTNode[V], k int64) bool {
	lo, hi := 0, int(x.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if x.keys[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(x.n) && x.keys[lo] == k {
		if x.leaf {
			copy(x.keys[lo:x.n-1], x.keys[lo+1:x.n])
			copy(x.vals[lo:x.n-1], x.vals[lo+1:x.n])
			var zeroV V
			x.n--
			x.vals[x.n] = zeroV
			return true
		}
		if x.children[lo+1].n > ordTypedBTMin {
			sk, sv := t.deleteMinNode(x.children[lo+1])
			x.keys[lo], x.vals[lo] = sk, sv
			return true
		}
		if x.children[lo].n > ordTypedBTMin {
			pk, pv := t.deleteMaxNode(x.children[lo])
			x.keys[lo], x.vals[lo] = pk, pv
			return true
		}
		t.mergeChildren(x, lo)
		return t.deleteNode(x.children[lo], k)
	}
	if x.leaf {
		return false
	}
	if x.children[lo].n == ordTypedBTMin {
		lo = t.fillChild(x, lo)
	}
	return t.deleteNode(x.children[lo], k)
}

func (t *ordIntTypedBTree[V]) delInt(_ *OrdMap, k int64) bool {
	if t.root == nil {
		return false
	}
	deleted := t.deleteNode(t.root, k)
	if t.root.n == 0 {
		old := t.root
		if old.leaf {
			t.root = nil
		} else {
			t.root = old.children[0]
		}
		t.releaseNode(old)
	}
	if !deleted {
		return false
	}
	t.size--
	return true
}

func (t *ordIntTypedBTree[V]) lookupInt(k int64) (Value, bool) {
	v, ok := t.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return t.boxV(v), true
}

func (t *ordIntTypedBTree[V]) memberInt(k int64) bool {
	_, ok := t.lookupTyped(k)
	return ok
}

func (t *ordIntTypedBTree[V]) lookupStr(string) (Value, bool) { return Value{}, false }

func (t *ordIntTypedBTree[V]) memberStr(string) bool { return false }

func (t *ordIntTypedBTree[V]) delStr(string) bool { return false }

func (t *ordIntTypedBTree[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }

func (t *ordIntTypedBTree[V]) memberTupleII(int64, int64) bool { return false }

func (t *ordIntTypedBTree[V]) delTupleII(int64, int64) bool { return false }

func appendOrdIntTypedBTItems[V any](n *ordIntTypedBTNode[V], out []OrdMapTypedIntItem[V]) []OrdMapTypedIntItem[V] {
	if n == nil {
		return out
	}
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			out = append(out, OrdMapTypedIntItem[V]{Key: n.keys[i], Val: n.vals[i]})
		}
		return out
	}
	for i := 0; i < int(n.n); i++ {
		out = appendOrdIntTypedBTItems(n.children[i], out)
		out = append(out, OrdMapTypedIntItem[V]{Key: n.keys[i], Val: n.vals[i]})
	}
	return appendOrdIntTypedBTItems(n.children[n.n], out)
}

func appendOrdIntTypedBTValues[V any](n *ordIntTypedBTNode[V], out []V) []V {
	if n == nil {
		return out
	}
	if n.leaf {
		return append(out, n.vals[:n.n]...)
	}
	for i := 0; i < int(n.n); i++ {
		out = appendOrdIntTypedBTValues(n.children[i], out)
		out = append(out, n.vals[i])
	}
	return appendOrdIntTypedBTValues(n.children[n.n], out)
}

func mapOrdIntTypedBTValues[V any](n *ordIntTypedBTNode[V], fn func(V) V) {
	if n == nil {
		return
	}
	for i := 0; i < int(n.n); i++ {
		if !n.leaf {
			mapOrdIntTypedBTValues(n.children[i], fn)
		}
		n.vals[i] = fn(n.vals[i])
	}
	if !n.leaf {
		mapOrdIntTypedBTValues(n.children[n.n], fn)
	}
}

func (t *ordIntTypedBTree[V]) toBoxedIntRoot() *ordIntNode {
	if t.size == 0 {
		return nil
	}
	items := appendOrdIntTypedBTItems(t.root, make([]OrdMapTypedIntItem[V], 0, t.size))
	keys := make([]int64, len(items))
	vals := make([]Value, len(items))
	for i, it := range items {
		keys[i] = it.Key
		vals[i] = t.boxV(it.Val)
	}
	return ordIntBulkLoad(keys, vals).intRoot
}

func (t *ordIntTypedBTree[V]) materializeInto(om *OrdMap) {
	om.intRoot = t.toBoxedIntRoot()
	om.size = t.size
	om.setOnly = false
	om.orderedUsed = true
}

func (t *ordIntTypedBTree[V]) boxedOrdMap() *OrdMap {
	t.boxedOnce.Do(func() {
		if t.size == 0 {
			t.boxedMap = &ordMapEmptyInstance
			return
		}
		t.boxedMap = &OrdMap{intRoot: t.toBoxedIntRoot(), size: t.size, orderedUsed: true}
	})
	return t.boxedMap
}
