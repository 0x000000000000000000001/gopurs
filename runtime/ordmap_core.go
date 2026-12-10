package gopurs_runtime

import "unsafe"

const (
	ordTypedNone uint8 = iota
	ordTypedIntOA
	ordTypedIntDense
	ordTypedIntBitDense
	ordTypedIntBTree
	ordTypedStrOA
	ordTypedStrShort
	ordTypedTupleIIOA
)

type OrdMap struct {
	intRoot     *ordIntNode
	valRoot     *ordValNode
	tupleIIRoot *ordTupleIINode
	intFlat     *ordIntFlat
	intOA       *ordIntOAMap
	intIntOA    *ordIntIntOAMap
	intIntDense *ordIntIntBitDense
	tupleIIOA   *ordTupleIIOAMap
	strOA       *ordStrOAMap
	strShort    *ordStrShortMap
	tupleIS     *ordTupleISOAMap
	typedOA     typedOAOps
	boxTupleII  func(int64, int64) Value
	tx          uint64
	size        int
	setOnly     bool
	orderedUsed bool
	freshOnly   bool
	typedKind   uint8
}

func (m *OrdMap) promoteIntOAToBTree() {
	if m.intOA == nil {
		return
	}
	idx := m.intOA.ensureSorted()
	slots := m.intOA.slots
	var root *ordIntNode
	sz := 0
	for _, si := range idx {
		s := &slots[si]
		root, sz = ordIntRootInsert(root, sz, s.key, s.val, m.tx)
	}
	m.intRoot = root
	m.size = sz
	m.intOA = nil
	m.orderedUsed = true
}

func (m *OrdMap) promoteTupleIIOAToBTree() {
	if m.tupleIIOA == nil {
		return
	}
	idx := m.tupleIIOA.ensureSorted()
	var root *ordTupleIINode
	sz := 0
	for _, si := range idx {
		k0, k1, origKey, val := m.tupleIIOA.entryAt(si)
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{k0, k1}, origKey, val, m.tx)
	}
	m.tupleIIRoot = root
	m.size = sz
	m.tupleIIOA = nil
	m.orderedUsed = true
}

func ordTupleIIKeyVal(orig Value, k ordTupleIIKey, box func(int64, int64) Value) Value {
	if orig.Type != 0 {
		return orig
	}
	if box != nil {
		return box(k.k0, k.k1)
	}
	return orig
}

// OrdMapEnterOwned starts a linear owned mutation session on a fresh OrdMap
// header with a unique tx token. The caller's original OrdMap is never mutated;
// shared B-tree nodes copy on first write (COW) and mutate in place afterward,
// while string OA maps clone once on entry and mutate in O(1) in place.
func OrdMapEnterOwned(m Value) Value {
	tx := nextOrdMapTx()
	if m.Type == TypeOrdMapTinyStrInt && m.UnsafePtr != nil && m.IntVal > 0 {
		ss := ordStrShortFromTinyInt(m)
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{strShort: ss, size: ss.size, tx: tx})}
	}
	om := rawOrdMap(m)
	if om.size == 0 {
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{tx: tx, freshOnly: true})}
	}
	cp := *om
	cp.tx = tx
	cp.freshOnly = false
	if cp.typedOA != nil {
		cp.typedOA = cp.typedOA.clone()
	}
	if cp.intOA != nil {
		cp.intOA = cp.intOA.clone()
	}
	if cp.intIntOA != nil {
		cp.intIntOA = cp.intIntOA.clone()
	}
	if cp.intIntDense != nil {
		cp.intIntDense = cp.intIntDense.clone()
	}
	if cp.tupleIIOA != nil {
		cp.tupleIIOA = cp.tupleIIOA.clone()
	}
	if cp.strShort != nil {
		cp.strShort = cp.strShort.clone()
	}
	if cp.strOA != nil {
		if cp.strOA.slots == nil && cp.strOA.size <= 4 {
			allShort := true
			allInt := true
			for i := range cp.strOA.entries {
				e := &cp.strOA.entries[i]
				if e.hash != 0 {
					if len(e.key) > 7 {
						allShort = false
						break
					}
					if e.val.Type != TypeInt {
						allInt = false
					}
				}
			}
			if allShort {
				vk := ordStrShortValBoxed
				if cp.setOnly {
					vk = ordStrShortValUnit
				} else if allInt {
					vk = ordStrShortValInt
				}
				ss := newOrdStrShortMap(16, vk)
				for i := range cp.strOA.entries {
					e := &cp.strOA.entries[i]
					if e.hash != 0 {
						ss.insert(e.key, e.val)
					}
				}
				cp.strShort = ss
				cp.strOA = nil
			} else {
				cp.strOA = cp.strOA.cloneForOwned()
			}
		} else {
			cp.strOA = cp.strOA.cloneForOwned()
		}
	}
	return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&cp)}
}

// OrdMapIsFreshOwned reports whether m is an owned transaction that started
// from an empty map (so no slot value can share backing storage with an older
// persistent map snapshot).
func OrdMapIsFreshOwned(m Value) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		return om.tx != 0 && om.freshOnly
	}
	return false
}

// OrdMapSealOwned seals a linear owned OrdMap back into a persistent immutable
// OrdMap in O(1) time. Future transactions receive a strictly newer tx token,
// so existing nodes automatically become persistent without any tree traversal.
func OrdMapSealOwned(m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			om.tx = 0
			om.freshOnly = false
			if om.typedOA != nil {
				om.typedOA.sealOwned()
			}
			if om.size == 0 {
				return OrdMapEmptyVal
			}
		}
	}
	return m
}

func (f *ordIntFlat) lookup(k int64, size int) (Value, bool) {
	if f.bits != nil {
		if k >= f.base {
			off := uint64(k) - uint64(f.base)
			wi := off >> 6
			if wi < uint64(len(f.bits)) && (f.bits[wi]>>(off&63))&1 != 0 {
				return Value{}, true
			}
		}
		return Value{}, false
	}
	if f.dense {
		if k >= f.base {
			idx := uint64(k) - uint64(f.base)
			if idx < uint64(size) {
				if f.vals == nil {
					return Value{}, true
				}
				return f.vals[idx], true
			}
		}
		return Value{}, false
	}
	ks := f.keys
	lo, hi := 0, len(ks)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if ks[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < len(ks) && ks[lo] == k {
		if f.vals == nil {
			return Value{}, true
		}
		return f.vals[lo], true
	}
	return Value{}, false
}

func ordIntFlatFromSorted(keys []int64, vals []Value) *OrdMap {
	n := len(keys)
	if n == 0 {
		return &ordMapEmptyInstance
	}
	base := keys[0]
	dense := uint64(keys[n-1])-uint64(base) == uint64(n-1)
	return &OrdMap{
		intFlat: &ordIntFlat{keys: keys, vals: vals, base: base, dense: dense},
		size:    n,
		setOnly: vals == nil,
	}
}

func (m *OrdMap) materializeIntRoot(tx uint64) *ordIntNode {
	if m == nil || m.size == 0 {
		return nil
	}
	if m.intRoot != nil {
		return m.intRoot
	}
	ks, vs := collectOrdMapInts(m)
	if len(ks) == 0 {
		return nil
	}
	r := ordIntBulkLoad(ks, vs).intRoot
	if tx != 0 {
		// Nodes from bulk load have owner=0 (shared-safe); COW will copy on write.
	}
	return r
}

func (m *OrdMap) materializeValRoot() *ordValNode {
	if m == nil || m.size == 0 {
		return nil
	}
	if m.valRoot != nil {
		return m.valRoot
	}
	items := collectOrdMapItems(m)
	if len(items) == 0 {
		return nil
	}
	return ordValBulkLoad(items).valRoot
}

var ordMapEmptyInstance = OrdMap{}

var OrdMapEmptyVal = Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&ordMapEmptyInstance)}

func OrdMapVal(m *OrdMap) Value {
	if m == nil || (m.size == 0 && m.tx == 0) {
		return OrdMapEmptyVal
	}
	return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(m)}
}

func rawOrdMap(v Value) *OrdMap {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return (*OrdMap)(v.UnsafePtr)
	}
	if v.Type == TypeOrdMapTinyStrInt && v.UnsafePtr != nil {
		return materializeTinyStrInt(v)
	}
	if v.Type == TypeAny {
		if m, ok := v.PtrVal().(*OrdMap); ok && m != nil {
			return m
		}
	}
	return &ordMapEmptyInstance
}

func AsOrdMap(v Value) *OrdMap {
	om := rawOrdMap(v)
	if om.typedOA != nil {
		if om.tx != 0 {
			om.typedOA.materializeInto(om)
			om.typedOA = nil
			om.typedKind = ordTypedNone
			return om
		}
		return om.typedOA.boxedOrdMap()
	}
	if om.strShort != nil {
		if om.tx != 0 {
			om.strShort.materializeInto(om)
			om.strShort = nil
			return om
		}
		return om.strShort.boxedOrdMap()
	}
	if om.intIntDense != nil {
		if om.tx != 0 {
			om.intIntDense.materializeInto(om)
			om.intIntDense = nil
			return om
		}
		return om.intIntDense.boxedOrdMap()
	}
	if om.intIntOA != nil {
		if om.tx != 0 {
			om.intIntOA.materializeInto(om)
			om.intIntOA = nil
			return om
		}
		return om.intIntOA.boxedOrdMap()
	}
	return om
}

func OrdMapSize(v Value) int64 {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return int64((*OrdMap)(v.UnsafePtr).size)
	}
	if v.Type == TypeOrdMapTinyStrInt {
		return v.IntVal
	}
	return int64(rawOrdMap(v).size)
}

func OrdMapIsEmpty(v Value) bool {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return (*OrdMap)(v.UnsafePtr).size == 0
	}
	if v.Type == TypeOrdMapTinyStrInt {
		return v.IntVal == 0
	}
	return rawOrdMap(v).size == 0
}

func OrdMapSingleton(k, v Value) Value {
	if k.Type == TypeInt {
		root := &ordIntNode{n: 1, leaf: true}
		root.keys[0] = k.IntVal
		root.vals[0] = v
		return OrdMapVal(&OrdMap{intRoot: root, size: 1})
	}
	root := &ordValNode{n: 1, leaf: true}
	root.items[0] = OrdMapItem{Key: k, Val: v}
	return OrdMapVal(&OrdMap{valRoot: root, size: 1})
}

func OrdMapSingletonVal(k, v Value) Value {
	root := &ordValNode{n: 1, leaf: true}
	root.items[0] = OrdMapItem{Key: k, Val: v}
	return OrdMapVal(&OrdMap{valRoot: root, size: 1})
}

// --- ordIntNode methods ---

func (n *ordIntNode) writable(tx uint64) *ordIntNode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordIntNode) find(k int64) (int, bool) {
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
		return lo, true
	}
	return lo, false
}

func (n *ordIntNode) lookup(k int64) (Value, bool) {
	cur := n
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if cur.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(cur.n) && cur.keys[lo] == k {
			return cur.vals[lo], true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (n *ordIntNode) insert(k int64, v Value, tx uint64) (*ordIntNode, int64, Value, *ordIntNode, bool) {
	i, found := n.find(k)
	nn := n.writable(tx)
	if found {
		nn.vals[i] = v
		return nn, 0, Value{}, nil, true
	}
	var replaced bool
	var splitK int64
	var splitV Value
	var rightChild *ordIntNode
	if nn.leaf {
		copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
		copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
		nn.keys[i] = k
		nn.vals[i] = v
		nn.n++
	} else {
		var childNew *ordIntNode
		childNew, splitK, splitV, rightChild, replaced = nn.children[i].insert(k, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
			copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.keys[i] = splitK
			nn.vals[i] = splitV
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		upK := nn.keys[ordSplitMid]
		upV := nn.vals[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordIntNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.keys[:rn], nn.keys[ordSplitMid+1:nn.n])
		copy(right.vals[:rn], nn.vals[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.vals[j] = Value{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, upK, upV, right, replaced
	}
	return nn, 0, Value{}, nil, replaced
}

func (n *ordIntNode) delete(k int64, tx uint64) (*ordIntNode, bool) {
	i, found := n.find(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.keys[i:nn.n-1], nn.keys[i+1:nn.n])
		copy(nn.vals[i:nn.n-1], nn.vals[i+1:nn.n])
		nn.n--
		nn.vals[nn.n] = Value{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predK, predV := nn.children[i].deleteMax(tx)
		nn.keys[i] = predK
		nn.vals[i] = predV
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].delete(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordIntNode) deleteMax(tx uint64) (*ordIntNode, int64, Value) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		k, v := nn.keys[last], nn.vals[last]
		nn.vals[last] = Value{}
		nn.n--
		return nn, k, v
	}
	lastChild := int(nn.n)
	childNew, k, v := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, k, v
}

func (n *ordIntNode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.keys[1:c.n+1], c.keys[:c.n])
		copy(c.vals[1:c.n+1], c.vals[:c.n])
		c.keys[0] = n.keys[i-1]
		c.vals[0] = n.vals[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.keys[i-1] = left.keys[leftLast]
		n.vals[i-1] = left.vals[leftLast]
		left.vals[leftLast] = Value{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.keys[c.n] = n.keys[i]
		c.vals[c.n] = n.vals[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.keys[i] = right.keys[0]
		n.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		right.n--
		right.vals[right.n] = Value{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.keys[ln] = n.keys[i-1]
		left.vals[ln] = n.vals[i-1]
		copy(left.keys[ln+1:ln+1+int(child.n)], child.keys[:child.n])
		copy(left.vals[ln+1:ln+1+int(child.n)], child.vals[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.keys[i-1:n.n-1], n.keys[i:n.n])
		copy(n.vals[i-1:n.n-1], n.vals[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.keys[cn] = n.keys[0]
		c.vals[cn] = n.vals[0]
		copy(c.keys[cn+1:cn+1+int(right.n)], right.keys[:right.n])
		copy(c.vals[cn+1:cn+1+int(right.n)], right.vals[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.keys[0:n.n-1], n.keys[1:n.n])
		copy(n.vals[0:n.n-1], n.vals[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func (n *ordIntNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.vals[i])
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordIntNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, Int(n.keys[i]))
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, f)
		acc = f(acc, Int(n.keys[i]))
	}
	return n.children[n.n].foldlKeysInt(acc, f)
}

func (n *ordIntNode) foldlIntKeysRaw(acc int64, f func(int64, int64) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.keys[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlIntKeysRaw(acc, f)
		acc = f(acc, n.keys[i])
	}
	return n.children[n.n].foldlIntKeysRaw(acc, f)
}

func (n *ordIntNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(Int(n.keys[i]), acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, f)
		acc = f(Int(n.keys[i]), acc, n.vals[i])
	}
	return n.children[n.n].foldlWithKeyInt(acc, f)
}

func (n *ordIntNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, Int(n.keys[i]), n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, f)
		acc = f(acc, Int(n.keys[i]), n.vals[i])
	}
	return n.children[n.n].foldlWithKey(acc, f)
}

func (n *ordIntNode) foldrWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, Int(n.keys[i]), n.vals[i])
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, Int(n.keys[i]), n.vals[i])
		acc = n.children[i].foldrWithKey(acc, f)
	}
	return acc
}

func (n *ordIntNode) mapValues(f func(Value) Value) *ordIntNode {
	if n == nil {
		return nil
	}
	nn := &ordIntNode{n: n.n, leaf: n.leaf}
	copy(nn.keys[:n.n], n.keys[:n.n])
	for i := 0; i < int(n.n); i++ {
		nn.vals[i] = f(n.vals[i])
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

// --- ordTupleIINode methods (32-way COW B-tree for Tuple Int Int keys) ---

func ordTupleIICmp(a, b ordTupleIIKey) int {
	if a.k0 < b.k0 {
		return -1
	}
	if a.k0 > b.k0 {
		return 1
	}
	if a.k1 < b.k1 {
		return -1
	}
	if a.k1 > b.k1 {
		return 1
	}
	return 0
}

func (n *ordTupleIINode) writable(tx uint64) *ordTupleIINode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordTupleIINode) find(k ordTupleIIKey) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		mk := n.keys[mid]
		if mk.k0 < k.k0 || (mk.k0 == k.k0 && mk.k1 < k.k1) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && n.keys[lo] == k {
		return lo, true
	}
	return lo, false
}

func (n *ordTupleIINode) lookup(k ordTupleIIKey) (Value, bool) {
	cur := n
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			mk := cur.keys[mid]
			if mk.k0 < k.k0 || (mk.k0 == k.k0 && mk.k1 < k.k1) {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(cur.n) && cur.keys[lo] == k {
			return cur.vals[lo], true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (n *ordTupleIINode) insert(k ordTupleIIKey, origKey, v Value, tx uint64) (*ordTupleIINode, ordTupleIIKey, Value, Value, *ordTupleIINode, bool) {
	i, found := n.find(k)
	nn := n.writable(tx)
	if found {
		if origKey.Type != 0 {
			nn.origKeys[i] = origKey
		}
		nn.vals[i] = v
		return nn, ordTupleIIKey{}, Value{}, Value{}, nil, true
	}
	var replaced bool
	var splitK ordTupleIIKey
	var splitOrig, splitV Value
	var rightChild *ordTupleIINode
	if nn.leaf {
		copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
		copy(nn.origKeys[i+1:nn.n+1], nn.origKeys[i:nn.n])
		copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
		nn.keys[i] = k
		nn.origKeys[i] = origKey
		nn.vals[i] = v
		nn.n++
	} else {
		var childNew *ordTupleIINode
		childNew, splitK, splitOrig, splitV, rightChild, replaced = nn.children[i].insert(k, origKey, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
			copy(nn.origKeys[i+1:nn.n+1], nn.origKeys[i:nn.n])
			copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.keys[i] = splitK
			nn.origKeys[i] = splitOrig
			nn.vals[i] = splitV
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		upK := nn.keys[ordSplitMid]
		upOrig := nn.origKeys[ordSplitMid]
		upV := nn.vals[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordTupleIINode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.keys[:rn], nn.keys[ordSplitMid+1:nn.n])
		copy(right.origKeys[:rn], nn.origKeys[ordSplitMid+1:nn.n])
		copy(right.vals[:rn], nn.vals[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.origKeys[j] = Value{}
			nn.vals[j] = Value{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, upK, upOrig, upV, right, replaced
	}
	return nn, ordTupleIIKey{}, Value{}, Value{}, nil, replaced
}

func (n *ordTupleIINode) delete(k ordTupleIIKey, tx uint64) (*ordTupleIINode, bool) {
	i, found := n.find(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.keys[i:nn.n-1], nn.keys[i+1:nn.n])
		copy(nn.origKeys[i:nn.n-1], nn.origKeys[i+1:nn.n])
		copy(nn.vals[i:nn.n-1], nn.vals[i+1:nn.n])
		nn.n--
		nn.origKeys[nn.n] = Value{}
		nn.vals[nn.n] = Value{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predK, predOrig, predV := nn.children[i].deleteMax(tx)
		nn.keys[i] = predK
		nn.origKeys[i] = predOrig
		nn.vals[i] = predV
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].delete(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordTupleIINode) deleteMax(tx uint64) (*ordTupleIINode, ordTupleIIKey, Value, Value) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		k, orig, v := nn.keys[last], nn.origKeys[last], nn.vals[last]
		nn.origKeys[last] = Value{}
		nn.vals[last] = Value{}
		nn.n--
		return nn, k, orig, v
	}
	lastChild := int(nn.n)
	childNew, k, orig, v := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, k, orig, v
}

func (n *ordTupleIINode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.keys[1:c.n+1], c.keys[:c.n])
		copy(c.origKeys[1:c.n+1], c.origKeys[:c.n])
		copy(c.vals[1:c.n+1], c.vals[:c.n])
		c.keys[0] = n.keys[i-1]
		c.origKeys[0] = n.origKeys[i-1]
		c.vals[0] = n.vals[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.keys[i-1] = left.keys[leftLast]
		n.origKeys[i-1] = left.origKeys[leftLast]
		n.vals[i-1] = left.vals[leftLast]
		left.origKeys[leftLast] = Value{}
		left.vals[leftLast] = Value{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.keys[c.n] = n.keys[i]
		c.origKeys[c.n] = n.origKeys[i]
		c.vals[c.n] = n.vals[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.keys[i] = right.keys[0]
		n.origKeys[i] = right.origKeys[0]
		n.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.origKeys[:right.n-1], right.origKeys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		right.n--
		right.origKeys[right.n] = Value{}
		right.vals[right.n] = Value{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.keys[ln] = n.keys[i-1]
		left.origKeys[ln] = n.origKeys[i-1]
		left.vals[ln] = n.vals[i-1]
		copy(left.keys[ln+1:ln+1+int(child.n)], child.keys[:child.n])
		copy(left.origKeys[ln+1:ln+1+int(child.n)], child.origKeys[:child.n])
		copy(left.vals[ln+1:ln+1+int(child.n)], child.vals[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.keys[i-1:n.n-1], n.keys[i:n.n])
		copy(n.origKeys[i-1:n.n-1], n.origKeys[i:n.n])
		copy(n.vals[i-1:n.n-1], n.vals[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.origKeys[n.n-1] = Value{}
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.keys[cn] = n.keys[0]
		c.origKeys[cn] = n.origKeys[0]
		c.vals[cn] = n.vals[0]
		copy(c.keys[cn+1:cn+1+int(right.n)], right.keys[:right.n])
		copy(c.origKeys[cn+1:cn+1+int(right.n)], right.origKeys[:right.n])
		copy(c.vals[cn+1:cn+1+int(right.n)], right.vals[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.keys[0:n.n-1], n.keys[1:n.n])
		copy(n.origKeys[0:n.n-1], n.origKeys[1:n.n])
		copy(n.vals[0:n.n-1], n.vals[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.origKeys[n.n-1] = Value{}
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func ordTupleIIRootInsert(root *ordTupleIINode, size int, k ordTupleIIKey, origKey, v Value, tx uint64) (*ordTupleIINode, int) {
	if root == nil {
		r := &ordTupleIINode{owner: tx, n: 1, leaf: true}
		r.keys[0] = k
		r.origKeys[0] = origKey
		r.vals[0] = v
		return r, 1
	}
	newRoot, splitK, splitOrig, splitV, rightNode, replaced := root.insert(k, origKey, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordTupleIINode{owner: tx, n: 1, leaf: false}
		nr.keys[0] = splitK
		nr.origKeys[0] = splitOrig
		nr.vals[0] = splitV
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordTupleIIRootDelete(root *ordTupleIINode, size int, k ordTupleIIKey, tx uint64) (*ordTupleIINode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.delete(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func (n *ordTupleIINode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.vals[i])
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordTupleIINode) foldlKeysInt(acc int64, box func(int64, int64) Value, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, box, f)
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
	}
	return n.children[n.n].foldlKeysInt(acc, box, f)
}

func (n *ordTupleIINode) foldlWithKeyInt(acc int64, box func(int64, int64) Value, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, box, f)
		acc = f(ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), acc, n.vals[i])
	}
	return n.children[n.n].foldlWithKeyInt(acc, box, f)
}

func (n *ordTupleIINode) foldlWithKey(acc Value, box func(int64, int64) Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, box, f)
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
	}
	return n.children[n.n].foldlWithKey(acc, box, f)
}

func (n *ordTupleIINode) foldrWithKey(acc Value, box func(int64, int64) Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, box, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		acc = n.children[i].foldrWithKey(acc, box, f)
	}
	return acc
}

func (n *ordTupleIINode) mapValues(f func(Value) Value) *ordTupleIINode {
	if n == nil {
		return nil
	}
	nn := &ordTupleIINode{n: n.n, leaf: n.leaf}
	copy(nn.keys[:n.n], n.keys[:n.n])
	copy(nn.origKeys[:n.n], n.origKeys[:n.n])
	for i := 0; i < int(n.n); i++ {
		nn.vals[i] = f(n.vals[i])
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

func collectOrdTupleIIItems(n *ordTupleIINode, box func(int64, int64) Value, items *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*items = append(*items, OrdMapItem{Key: ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), Val: n.vals[i]})
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIItems(n.children[i], box, items)
		*items = append(*items, OrdMapItem{Key: ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), Val: n.vals[i]})
	}
	collectOrdTupleIIItems(n.children[cnt], box, items)
}

func collectOrdTupleIIValues(n *ordTupleIINode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*out = append(*out, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIValues(n.children[i], out)
		*out = append(*out, n.vals[i])
	}
	collectOrdTupleIIValues(n.children[cnt], out)
}

func collectOrdTupleIIKeys(n *ordTupleIINode, box func(int64, int64) Value, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIKeys(n.children[i], box, out)
		*out = append(*out, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
	}
	collectOrdTupleIIKeys(n.children[cnt], box, out)
}

// --- ordValNode methods ---

func (n *ordValNode) writable(tx uint64) *ordValNode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordValNode) findCmp(k Value, cmp func(Value, Value) int) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		c := cmp(k, n.items[mid].Key)
		if c > 0 {
			lo = mid + 1
		} else if c < 0 {
			hi = mid
		} else {
			return mid, true
		}
	}
	return lo, false
}

func (n *ordValNode) findStr(k string) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		mk := StrValue(n.items[mid].Key)
		if mk < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && StrValue(n.items[lo].Key) == k {
		return lo, true
	}
	return lo, false
}

func (n *ordValNode) lookupCmp(k Value, cmp func(Value, Value) int) (Value, bool) {
	cur := n
	for cur != nil {
		i, found := cur.findCmp(k, cmp)
		if found {
			return cur.items[i].Val, true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[i]
	}
	return Value{}, false
}

func (n *ordValNode) lookupStr(k string) (Value, bool) {
	cur := n
	for cur != nil {
		i, found := cur.findStr(k)
		if found {
			return cur.items[i].Val, true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[i]
	}
	return Value{}, false
}

func (n *ordValNode) insertCmp(k, v Value, cmp func(Value, Value) int, replaceKey bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	nn := n.writable(tx)
	if found {
		if replaceKey {
			nn.items[i].Key = k
		}
		nn.items[i].Val = v
		return nn, OrdMapItem{}, nil, true
	}
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if nn.leaf {
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: k, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = nn.children[i].insertCmp(k, v, cmp, replaceKey, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func (n *ordValNode) insertStr(k string, kv, v Value, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findStr(k)
	nn := n.writable(tx)
	if found {
		nn.items[i].Val = v
		return nn, OrdMapItem{}, nil, true
	}
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if nn.leaf {
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: kv, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = nn.children[i].insertStr(k, kv, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func (n *ordValNode) deleteCmp(k Value, cmp func(Value, Value) int, tx uint64) (*ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.items[i:nn.n-1], nn.items[i+1:nn.n])
		nn.n--
		nn.items[nn.n] = OrdMapItem{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predItem := nn.children[i].deleteMax(tx)
		nn.items[i] = predItem
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].deleteCmp(k, cmp, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordValNode) deleteStr(k string, tx uint64) (*ordValNode, bool) {
	i, found := n.findStr(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.items[i:nn.n-1], nn.items[i+1:nn.n])
		nn.n--
		nn.items[nn.n] = OrdMapItem{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predItem := nn.children[i].deleteMax(tx)
		nn.items[i] = predItem
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].deleteStr(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordValNode) deleteMax(tx uint64) (*ordValNode, OrdMapItem) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		item := nn.items[last]
		nn.items[last] = OrdMapItem{}
		nn.n--
		return nn, item
	}
	lastChild := int(nn.n)
	childNew, item := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, item
}

func (n *ordValNode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.items[1:c.n+1], c.items[:c.n])
		c.items[0] = n.items[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.items[i-1] = left.items[leftLast]
		left.items[leftLast] = OrdMapItem{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.items[c.n] = n.items[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.items[i] = right.items[0]
		copy(right.items[:right.n-1], right.items[1:right.n])
		right.n--
		right.items[right.n] = OrdMapItem{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.items[ln] = n.items[i-1]
		copy(left.items[ln+1:ln+1+int(child.n)], child.items[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.items[i-1:n.n-1], n.items[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.items[n.n-1] = OrdMapItem{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.items[cn] = n.items[0]
		copy(c.items[cn+1:cn+1+int(right.n)], right.items[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.items[0:n.n-1], n.items[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.items[n.n-1] = OrdMapItem{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func (n *ordValNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.items[i].Val)
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordValNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Key)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, f)
		acc = f(acc, n.items[i].Key)
	}
	return n.children[n.n].foldlKeysInt(acc, f)
}

func (n *ordValNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(n.items[i].Key, acc, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, f)
		acc = f(n.items[i].Key, acc, n.items[i].Val)
	}
	return n.children[n.n].foldlWithKeyInt(acc, f)
}

func (n *ordValNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Key, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, f)
		acc = f(acc, n.items[i].Key, n.items[i].Val)
	}
	return n.children[n.n].foldlWithKey(acc, f)
}

func (n *ordValNode) foldrWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, n.items[i].Key, n.items[i].Val)
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, n.items[i].Key, n.items[i].Val)
		acc = n.children[i].foldrWithKey(acc, f)
	}
	return acc
}

func (n *ordValNode) mapValues(f func(Value) Value) *ordValNode {
	if n == nil {
		return nil
	}
	nn := &ordValNode{n: n.n, leaf: n.leaf}
	for i := 0; i < int(n.n); i++ {
		nn.items[i] = OrdMapItem{Key: n.items[i].Key, Val: f(n.items[i].Val)}
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

// --- Conversions between intRoot and valRoot (cold polymorphic fallback) ---

func ordIntNodeToVal(n *ordIntNode, tx uint64) *ordValNode {
	if n == nil {
		return nil
	}
	vn := &ordValNode{owner: tx, n: n.n, leaf: n.leaf}
	for i := 0; i < int(n.n); i++ {
		vn.items[i] = OrdMapItem{Key: Int(n.keys[i]), Val: n.vals[i]}
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			vn.children[i] = ordIntNodeToVal(n.children[i], tx)
		}
	}
	return vn
}

func ordIntCmp(a, b Value) int {
	if a.IntVal < b.IntVal {
		return -1
	}
	if a.IntVal > b.IntVal {
		return 1
	}
	return 0
}

func ordFloatCmp(a, b Value) int {
	fa, fb := a.FloatVal(), b.FloatVal()
	if fa < fb {
		return -1
	}
	if fa > fb {
		return 1
	}
	return 0
}

// --- High-level persistent & transient OrdMap operations ---

func ordIntRootInsert(root *ordIntNode, size int, k int64, v Value, tx uint64) (*ordIntNode, int) {
	if root == nil {
		r := &ordIntNode{owner: tx, n: 1, leaf: true}
		r.keys[0] = k
		r.vals[0] = v
		return r, 1
	}
	newRoot, splitK, splitV, rightNode, replaced := root.insert(k, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordIntNode{owner: tx, n: 1, leaf: false}
		nr.keys[0] = splitK
		nr.vals[0] = splitV
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordIntRootDelete(root *ordIntNode, size int, k int64, tx uint64) (*ordIntNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.delete(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func ordValRootInsertCmp(root *ordValNode, size int, k, v Value, cmp func(Value, Value) int, replaceKey bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: k, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertCmp(k, v, cmp, replaceKey, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordValRootInsertStr(root *ordValNode, size int, k string, kv, v Value, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: kv, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertStr(k, kv, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func visitOrdValNode(n *ordValNode, f func(OrdMapItem)) {
	if n == nil {
		return
	}
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			f(n.items[i])
		}
		return
	}
	for i := 0; i < int(n.n); i++ {
		visitOrdValNode(n.children[i], f)
		f(n.items[i])
	}
	visitOrdValNode(n.children[n.n], f)
}

func (n *ordValNode) insertWithStr(k string, kv, v Value, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findStr(k)
	if found {
		if combine == nil && !replaceOnFound {
			return n, OrdMapItem{}, nil, true
		}
		nn := n.writable(tx)
		if combine != nil {
			if swapCombine {
				nn.items[i].Val = combine(v, nn.items[i].Val)
			} else {
				nn.items[i].Val = combine(nn.items[i].Val, v)
			}
		} else {
			nn.items[i].Val = v
		}
		return nn, OrdMapItem{}, nil, true
	}
	var nn *ordValNode
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if n.leaf {
		nn = n.writable(tx)
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: kv, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = n.children[i].insertWithStr(k, kv, v, combine, swapCombine, replaceOnFound, tx)
		if childNew == n.children[i] && rightChild == nil {
			return n, OrdMapItem{}, nil, replaced
		}
		nn = n.writable(tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func ordValRootInsertWithStr(root *ordValNode, size int, k string, kv, v Value, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: kv, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertWithStr(k, kv, v, combine, swapCombine, replaceOnFound, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func (n *ordValNode) insertWithCmp(k, v Value, cmp func(Value, Value) int, combine func(Value, Value) Value, swapCombine, replaceKey bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	if found {
		nn := n.writable(tx)
		if replaceKey {
			nn.items[i].Key = k
		}
		if swapCombine {
			nn.items[i].Val = combine(v, nn.items[i].Val)
		} else {
			nn.items[i].Val = combine(nn.items[i].Val, v)
		}
		return nn, OrdMapItem{}, nil, true
	}
	var nn *ordValNode
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if n.leaf {
		nn = n.writable(tx)
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: k, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = n.children[i].insertWithCmp(k, v, cmp, combine, swapCombine, replaceKey, tx)
		nn = n.writable(tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func ordValRootInsertWithCmp(root *ordValNode, size int, k, v Value, cmp func(Value, Value) int, combine func(Value, Value) Value, swapCombine, replaceKey bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: k, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertWithCmp(k, v, cmp, combine, swapCombine, replaceKey, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordValRootDeleteCmp(root *ordValNode, size int, k Value, cmp func(Value, Value) int, tx uint64) (*ordValNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.deleteCmp(k, cmp, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func ordValRootDeleteStr(root *ordValNode, size int, k string, tx uint64) (*ordValNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.deleteStr(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

// --- Public Int-keyed OrdMap API ---

func OrdMapLookupInt(k int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.intIntDense != nil {
			v, ok := om.intIntDense.lookup(k)
			if !ok {
				return Value{}, false
			}
			return Int(v), true
		}
		if om.intIntOA != nil {
			v, ok := om.intIntOA.lookup(k)
			if !ok {
				return Value{}, false
			}
			return Int(v), true
		}
		if om.typedOA != nil {
			return om.typedOA.lookupInt(k)
		}
	}
	om := AsOrdMap(m)
	if om.intOA != nil {
		return om.intOA.lookup(k)
	}
	if om.intFlat != nil {
		return om.intFlat.lookup(k, om.size)
	}
	if om.intRoot != nil {
		return om.intRoot.lookup(k)
	}
	if om.valRoot != nil {
		return om.valRoot.lookupCmp(Int(k), ordIntCmp)
	}
	return Value{}, false
}

func OrdMapLookupIntFast(k int64, m Value) (Value, bool, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		if f := (*OrdMap)(m.UnsafePtr).intFlat; f != nil && f.dense && f.vals != nil {
			if i := uint64(k - f.base); i < uint64(len(f.vals)) {
				return f.vals[i], true, true
			}
			return Value{}, false, true
		}
	}
	return Value{}, false, false
}
