package gopurs_runtime

import (
	"sync/atomic"
	"unsafe"
)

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
	typedOA       typedOAOps
	boxTupleII    func(int64, int64) Value
	cachedValRoot atomic.Pointer[ordValNode]
	cachedIntRoot atomic.Pointer[ordIntNode]
	tx            uint64
	size          int
	setOnly       bool
	orderedUsed   bool
	freshOnly     bool
	typedKind     uint8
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

func (om *OrdMap) getOrCacheValRoot(m Value) *ordValNode {
	if root := om.cachedValRoot.Load(); root != nil {
		return root
	}
	var root *ordValNode
	if om.strOA != nil {
		root = om.materializeValRoot()
	} else {
		root = AsOrdMap(m).materializeValRoot()
	}
	if root != nil {
		om.cachedValRoot.Store(root)
	}
	return root
}

func (om *OrdMap) getOrCacheIntRoot(m Value) *ordIntNode {
	if root := om.cachedIntRoot.Load(); root != nil {
		return root
	}
	var root *ordIntNode
	if om.typedOA == nil {
		root = om.materializeIntRoot(0)
	} else {
		root = AsOrdMap(m).materializeIntRoot(0)
	}
	if root != nil {
		om.cachedIntRoot.Store(root)
	}
	return root
}

// OrdMapEnterOwned starts a linear owned mutation session on a fresh OrdMap
// header with a unique tx token. The caller's original OrdMap is never mutated;
// shared B-tree nodes copy on first write (COW) and mutate in place afterward.
// Persistent OA maps of size >= 32 promote once (lazily cached on the snapshot)
// to a COW B-tree so repeated persistent extensions stay O(log N) instead of
// copying the entire flat hash table on every transaction.
func OrdMapEnterOwned(m Value) Value {
	tx := nextOrdMapTx()
	if m.Type == TypeOrdMapStrTree {
		return ordStrTreeEnterOwned(m, tx)
	}
	if m.Type == TypeOrdMapTinyStrInt && m.UnsafePtr != nil && m.IntVal > 0 {
		ss := ordStrShortFromTinyInt(m)
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{strShort: ss, size: ss.size, tx: tx})}
	}
	om := rawOrdMap(m)
	if om.size == 0 {
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{tx: tx, freshOnly: true})}
	}
	if om.tx == 0 && om.size >= 32 {
		if om.strOA != nil || om.strShort != nil || (om.typedOA != nil && (om.typedKind == ordTypedStrOA || om.typedKind == ordTypedStrShort)) {
			if root := om.getOrCacheValRoot(m); root != nil {
				return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{
					valRoot:     root,
					tx:          tx,
					size:        om.size,
					setOnly:     om.setOnly,
					orderedUsed: om.orderedUsed,
				})}
			}
		}
		if om.intOA != nil || om.intIntOA != nil || om.intIntDense != nil || (om.typedOA != nil && (om.typedKind == ordTypedIntOA || om.typedKind == ordTypedIntDense || om.typedKind == ordTypedIntBitDense)) {
			if root := om.getOrCacheIntRoot(m); root != nil {
				return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{
					intRoot:     root,
					tx:          tx,
					size:        om.size,
					setOnly:     om.setOnly,
					orderedUsed: om.orderedUsed,
				})}
			}
		}
	}
	cp := OrdMap{
		intRoot:     om.intRoot,
		valRoot:     om.valRoot,
		tupleIIRoot: om.tupleIIRoot,
		intFlat:     om.intFlat,
		intOA:       om.intOA,
		intIntOA:    om.intIntOA,
		intIntDense: om.intIntDense,
		tupleIIOA:   om.tupleIIOA,
		strOA:       om.strOA,
		strShort:    om.strShort,
		tupleIS:     om.tupleIS,
		typedOA:     om.typedOA,
		boxTupleII:  om.boxTupleII,
		tx:          tx,
		size:        om.size,
		setOnly:     om.setOnly,
		orderedUsed: om.orderedUsed,
		freshOnly:   false,
		typedKind:   om.typedKind,
	}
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
				ss := newOrdStrShortMap(8, vk)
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
	if v.Type == TypeOrdMapStrTree && v.UnsafePtr != nil {
		return materializeStrTree(v)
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
	if v.Type == TypeOrdMapTinyStrInt || v.Type == TypeOrdMapStrTree {
		return v.IntVal
	}
	return int64(rawOrdMap(v).size)
}

func OrdMapIsEmpty(v Value) bool {
	if v.Type == TypeOrdMap && v.UnsafePtr != nil {
		return (*OrdMap)(v.UnsafePtr).size == 0
	}
	if v.Type == TypeOrdMapTinyStrInt || v.Type == TypeOrdMapStrTree {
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
	if k.Type == TypeString {
		ks := k.StrVal()
		if len(ks) <= 7 && v.Type == TypeInt {
			return Value{Type: TypeOrdMapTinyStrInt, IntVal: 1, UnsafePtr: unsafe.Pointer(&ordStrTinyInt{pk: packStr7(ks), val: v.IntVal})}
		}
		return Value{Type: TypeOrdMapStrTree, IntVal: 1, UnsafePtr: unsafe.Pointer(&ordStrTreeNode{key: ks, val: v, h: 1})}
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
