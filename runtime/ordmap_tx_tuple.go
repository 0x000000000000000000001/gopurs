package gopurs_runtime

import "sync"

// --- Public Tuple (Int, String)-keyed OrdMap API (canonical ordTuple ordInt ordString) ---

func ordTupleIntStrCmp(a, b Value, extract func(Value) (int64, string)) int {
	a0, a1 := extract(a)
	b0, b1 := extract(b)
	if a0 < b0 {
		return -1
	}
	if a0 > b0 {
		return 1
	}
	if a1 < b1 {
		return -1
	}
	if a1 > b1 {
		return 1
	}
	return 0
}

func (m *OrdMap) lookupTupleIntStrSlow(k0 int64, k1 string, extract func(Value) (int64, string)) (Value, bool) {
	if m.valRoot == nil {
		return Value{}, false
	}
	cur := m.valRoot
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			m0, m1 := extract(cur.items[mid].Key)
			if k0 > m0 || (k0 == m0 && k1 > m1) {
				lo = mid + 1
			} else if k0 < m0 || k1 < m1 {
				hi = mid
			} else {
				return cur.items[mid].Val, true
			}
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func OrdMapLookupTupleIntStr(k0 int64, k1 string, m Value, extract func(Value) (int64, string)) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tupleIS != nil {
			return om.tupleIS.lookup(k0, k1)
		}
		if om.size == 0 {
			return Value{}, false
		}
		return om.lookupTupleIntStrSlow(k0, k1, extract)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.tupleIS != nil {
		return om.tupleIS.lookup(k0, k1)
	}
	return om.lookupTupleIntStrSlow(k0, k1, extract)
}

func OrdMapMemberTupleIntStr(k0 int64, k1 string, m Value, extract func(Value) (int64, string)) bool {
	_, ok := OrdMapLookupTupleIntStr(k0, k1, m, extract)
	return ok
}

func OrdMapInsertTupleIntStr(k0 int64, k1 string, keyVal, v, m Value, extract func(Value) (int64, string)) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		oa := newOrdTupleISOAMap(8)
		oa.put(k0, k1, keyVal, v)
		return OrdMapVal(&OrdMap{tupleIS: oa, size: 1})
	}
	if om.tupleIS != nil && om.size <= 32 {
		oa := om.tupleIS.clone()
		oa.put(k0, k1, keyVal, v)
		return OrdMapVal(&OrdMap{tupleIS: oa, size: oa.size})
	}
	root := om.materializeValRoot()
	cmp := func(a, b Value) int { return ordTupleIntStrCmp(a, b, extract) }
	nr, ns := ordValRootInsertCmp(root, om.size, keyVal, v, cmp, false, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteTupleIntStr(k0 int64, k1 string, keyVal, m Value, extract func(Value) (int64, string)) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tupleIS != nil {
		if _, ok := om.tupleIS.lookup(k0, k1); !ok {
			return m
		}
		if om.size <= 32 {
			oa := om.tupleIS.clone()
			oa.deleteKey(k0, k1)
			return OrdMapVal(&OrdMap{tupleIS: oa, size: oa.size})
		}
	}
	root := om.materializeValRoot()
	cmp := func(a, b Value) int { return ordTupleIntStrCmp(a, b, extract) }
	nr, ns, del := ordValRootDeleteCmp(root, om.size, keyVal, cmp, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapAlterTupleIntStr(k0 int64, k1 string, keyVal, m Value, extract func(Value) (int64, string), f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupTupleIntStr(k0, k1, m, extract)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertTupleIntStr(k0, k1, keyVal, nv, m, extract)
	}
	if ok {
		return OrdMapDeleteTupleIntStr(k0, k1, keyVal, m, extract)
	}
	return m
}

type OrdMapTupleIntStrTx struct {
	oa *ordTupleISOAMap
}

func OrdMapBeginTupleIntStrCap(m Value, capHint int, take bool, extract func(Value) (int64, string)) OrdMapTupleIntStrTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapTupleIntStrTx{oa: newOrdTupleISOAMap(capHint)}
	}
	if om.tupleIS != nil {
		if take {
			om.tupleIS.sortedOnce = sync.Once{}
			om.tupleIS.sortedIdx = nil
			return OrdMapTupleIntStrTx{oa: om.tupleIS}
		}
		return OrdMapTupleIntStrTx{oa: om.tupleIS.clone()}
	}
	items := collectOrdMapItems(om)
	hint := len(items)
	if capHint > hint {
		hint = capHint
	}
	oa := newOrdTupleISOAMap(hint)
	for _, it := range items {
		k0, k1 := extract(it.Key)
		oa.put(k0, k1, it.Key, it.Val)
	}
	return OrdMapTupleIntStrTx{oa: oa}
}

func (b *OrdMapTupleIntStrTx) Lookup(k0 int64, k1 string) (Value, bool) {
	if b.oa == nil || b.oa.size == 0 {
		return Value{}, false
	}
	return b.oa.lookup(k0, k1)
}

func (b *OrdMapTupleIntStrTx) Insert(k0 int64, k1 string, keyVal, v Value) {
	b.oa.put(k0, k1, keyVal, v)
}

func (b *OrdMapTupleIntStrTx) Delete(k0 int64, k1 string) {
	if b.oa == nil || b.oa.size == 0 {
		return
	}
	b.oa.deleteKey(k0, k1)
}

func (b *OrdMapTupleIntStrTx) Alter(k0 int64, k1 string, keyVal Value, f func(Value, bool) (Value, bool)) {
	b.oa.alter(k0, k1, keyVal, f)
}

func (b *OrdMapTupleIntStrTx) Finish() Value {
	if b.oa == nil || b.oa.size == 0 {
		return OrdMapEmptyVal
	}
	return OrdMapVal(&OrdMap{tupleIS: b.oa, size: b.oa.size})
}

// --- Public Tuple(Int, Int)-keyed OrdMap API (32-way COW B-tree) ---

func OrdMapLookupTupleIntInt(k0, k1 int64, m Value, extract func(Value) (int64, int64)) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			return om.typedOA.lookupTupleII(k0, k1)
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.tupleIIOA != nil {
		return om.tupleIIOA.lookup(k0, k1)
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.lookup(ordTupleIIKey{k0, k1})
	}
	if om.valRoot != nil {
		target := ordTupleIIKey{k0, k1}
		cur := om.valRoot
		for cur != nil {
			lo, hi := 0, int(cur.n)
			for lo < hi {
				mid := int(uint(lo+hi) >> 1)
				a0, a1 := extract(cur.items[mid].Key)
				if a0 < target.k0 || (a0 == target.k0 && a1 < target.k1) {
					lo = mid + 1
				} else {
					hi = mid
				}
			}
			if lo < int(cur.n) {
				a0, a1 := extract(cur.items[lo].Key)
				if a0 == target.k0 && a1 == target.k1 {
					return cur.items[lo].Val, true
				}
			}
			if cur.leaf {
				return Value{}, false
			}
			cur = cur.children[lo]
		}
	}
	return Value{}, false
}

func OrdMapMemberTupleIntInt(k0, k1 int64, m Value, extract func(Value) (int64, int64)) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			return om.typedOA.memberTupleII(k0, k1)
		}
	}
	_, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	return ok
}

func ordMapInsertTupleIntInt(k0, k1 int64, keyVal, v, m Value, boxKey func(int64, int64) Value, extract func(Value) (int64, int64)) Value {
	om := AsOrdMap(m)
	k := ordTupleIIKey{k0, k1}
	box := boxKey
	if box == nil {
		box = om.boxTupleII
	}
	if om.tx != 0 {
		if box != nil {
			om.boxTupleII = box
		}
		if om.tupleIIOA != nil {
			if om.tupleIIOA.insert(k0, k1, keyVal, v) {
				om.size++
			}
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			if !om.orderedUsed {
				var oa *ordTupleIIOAMap
				if keyVal.Type == 0 && v.Type == TypeInt {
					oa = newOrdTupleIIOAMapInt(16)
				} else {
					oa = newOrdTupleIIOAMap(16)
				}
				oa.insert(k0, k1, keyVal, v)
				om.tupleIIOA = oa
				om.tupleIIRoot = nil
				om.intRoot = nil
				om.valRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.strOA = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = false
				return m
			}
			root := &ordTupleIINode{n: 1, leaf: true, owner: om.tx}
			root.keys[0] = k
			root.origKeys[0] = keyVal
			root.vals[0] = v
			om.tupleIIRoot = root
			om.intRoot = nil
			om.valRoot = nil
			om.intFlat = nil
			om.intOA = nil
			om.strOA = nil
			om.tupleIS = nil
			om.size = 1
			om.setOnly = false
			return m
		}
		if om.tupleIIRoot != nil {
			om.tupleIIRoot, om.size = ordTupleIIRootInsert(om.tupleIIRoot, om.size, k, keyVal, v, om.tx)
			om.setOnly = false
			return m
		}
		items := collectOrdMapItems(om)
		var root *ordTupleIINode
		sz := 0
		for _, it := range items {
			a0, a1 := extract(it.Key)
			root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, om.tx)
		}
		root, sz = ordTupleIIRootInsert(root, sz, k, keyVal, v, om.tx)
		om.tupleIIRoot = root
		om.intRoot = nil
		om.valRoot = nil
		om.intFlat = nil
		om.intOA = nil
		om.tupleIIOA = nil
		om.strOA = nil
		om.tupleIS = nil
		om.size = sz
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		root := &ordTupleIINode{n: 1, leaf: true}
		root.keys[0] = k
		root.origKeys[0] = keyVal
		root.vals[0] = v
		return OrdMapVal(&OrdMap{tupleIIRoot: root, boxTupleII: box, size: 1})
	}
	if om.tupleIIRoot != nil {
		nr, ns := ordTupleIIRootInsert(om.tupleIIRoot, om.size, k, keyVal, v, 0)
		return OrdMapVal(&OrdMap{tupleIIRoot: nr, boxTupleII: box, size: ns})
	}
	items := collectOrdMapItems(om)
	var root *ordTupleIINode
	sz := 0
	tx := nextOrdMapTx()
	for _, it := range items {
		a0, a1 := extract(it.Key)
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, tx)
	}
	root, sz = ordTupleIIRootInsert(root, sz, k, keyVal, v, tx)
	return OrdMapVal(&OrdMap{tupleIIRoot: root, boxTupleII: box, size: sz})
}

func OrdMapInsertTupleIntInt(k0, k1 int64, keyVal, v, m Value, extract func(Value) (int64, int64)) Value {
	return ordMapInsertTupleIntInt(k0, k1, keyVal, v, m, nil, extract)
}

func OrdMapInsertTupleIntIntLazy(k0, k1 int64, v, m Value, boxKey func(int64, int64) Value, extract func(Value) (int64, int64)) Value {
	return ordMapInsertTupleIntInt(k0, k1, Value{}, v, m, boxKey, extract)
}

func OrdMapDeleteTupleIntInt(k0, k1 int64, m Value, extract func(Value) (int64, int64)) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if om.typedOA.delTupleII(k0, k1) {
				om.size--
			}
			return m
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	k := ordTupleIIKey{k0, k1}
	if om.tx != 0 {
		if om.tupleIIOA != nil {
			if om.tupleIIOA.del(k0, k1) {
				om.size--
			}
			return m
		}
		if om.tupleIIRoot != nil {
			nr, ns, del := ordTupleIIRootDelete(om.tupleIIRoot, om.size, k, om.tx)
			if del {
				om.tupleIIRoot = nr
				om.size = ns
			}
			return m
		}
		if _, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract); !ok {
			return m
		}
		items := collectOrdMapItems(om)
		var root *ordTupleIINode
		sz := 0
		for _, it := range items {
			a0, a1 := extract(it.Key)
			if a0 == k0 && a1 == k1 {
				continue
			}
			root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, om.tx)
		}
		om.tupleIIRoot = root
		om.intRoot = nil
		om.valRoot = nil
		om.intFlat = nil
		om.intOA = nil
		om.tupleIIOA = nil
		om.strOA = nil
		om.tupleIS = nil
		om.size = sz
		om.setOnly = false
		return m
	}
	if om.tupleIIRoot != nil {
		nr, ns, del := ordTupleIIRootDelete(om.tupleIIRoot, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{tupleIIRoot: nr, boxTupleII: om.boxTupleII, size: ns})
	}
	if _, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract); !ok {
		return m
	}
	items := collectOrdMapItems(om)
	var root *ordTupleIINode
	sz := 0
	tx := nextOrdMapTx()
	for _, it := range items {
		a0, a1 := extract(it.Key)
		if a0 == k0 && a1 == k1 {
			continue
		}
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, tx)
	}
	return OrdMapVal(&OrdMap{tupleIIRoot: root, boxTupleII: om.boxTupleII, size: sz})
}

func OrdMapAlterTupleIntInt(k0, k1 int64, keyVal, m Value, extract func(Value) (int64, int64), f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertTupleIntInt(k0, k1, keyVal, nv, m, extract)
	}
	if ok {
		return OrdMapDeleteTupleIntInt(k0, k1, m, extract)
	}
	return m
}

type OrdMapTupleIntIntTx struct {
	root       *ordTupleIINode
	boxTupleII func(int64, int64) Value
	size       int
	tx         uint64
}

func OrdMapBeginTupleIntInt(m Value, extract func(Value) (int64, int64)) OrdMapTupleIntIntTx {
	om := AsOrdMap(m)
	tx := nextOrdMapTx()
	if om.size == 0 {
		return OrdMapTupleIntIntTx{tx: tx}
	}
	if om.tupleIIRoot != nil {
		return OrdMapTupleIntIntTx{root: om.tupleIIRoot, boxTupleII: om.boxTupleII, size: om.size, tx: tx}
	}
	items := collectOrdMapItems(om)
	var root *ordTupleIINode
	sz := 0
	for _, it := range items {
		a0, a1 := extract(it.Key)
		root, sz = ordTupleIIRootInsert(root, sz, ordTupleIIKey{a0, a1}, it.Key, it.Val, tx)
	}
	return OrdMapTupleIntIntTx{root: root, boxTupleII: om.boxTupleII, size: sz, tx: tx}
}

func (b *OrdMapTupleIntIntTx) Lookup(k0, k1 int64) (Value, bool) {
	if b.size == 0 || b.root == nil {
		return Value{}, false
	}
	return b.root.lookup(ordTupleIIKey{k0, k1})
}

func (b *OrdMapTupleIntIntTx) Insert(k0, k1 int64, keyVal, v Value) {
	b.root, b.size = ordTupleIIRootInsert(b.root, b.size, ordTupleIIKey{k0, k1}, keyVal, v, b.tx)
}

func (b *OrdMapTupleIntIntTx) Delete(k0, k1 int64) {
	if b.size == 0 {
		return
	}
	b.root, b.size, _ = ordTupleIIRootDelete(b.root, b.size, ordTupleIIKey{k0, k1}, b.tx)
}

func (b *OrdMapTupleIntIntTx) Alter(k0, k1 int64, keyVal Value, f func(Value, bool) (Value, bool)) {
	k := ordTupleIIKey{k0, k1}
	cur := b.root
	for cur != nil {
		i, found := cur.find(k)
		if found {
			nv, keep := f(cur.vals[i], true)
			if keep {
				if cur.owner == b.tx {
					cur.origKeys[i] = keyVal
					cur.vals[i] = nv
				} else {
					b.root, b.size = ordTupleIIRootInsert(b.root, b.size, k, keyVal, nv, b.tx)
				}
			} else {
				b.root, b.size, _ = ordTupleIIRootDelete(b.root, b.size, k, b.tx)
			}
			return
		}
		if cur.leaf {
			break
		}
		cur = cur.children[i]
	}
	nv, keep := f(Value{}, false)
	if keep {
		b.root, b.size = ordTupleIIRootInsert(b.root, b.size, k, keyVal, nv, b.tx)
	}
}

func (b *OrdMapTupleIntIntTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	return OrdMapVal(&OrdMap{tupleIIRoot: b.root, boxTupleII: b.boxTupleII, size: b.size})
}

// --- Public Float64-keyed OrdMap API ---

func OrdMapLookupNum(k float64, m Value) (Value, bool) {
	om := AsOrdMap(m)
	if om.valRoot != nil {
		return om.valRoot.lookupCmp(Float(k), ordFloatCmp)
	}
	return Value{}, false
}

func OrdMapInsertNum(k float64, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		om.valRoot, om.size = ordValRootInsertCmp(om.valRoot, om.size, Float(k), v, ordFloatCmp, false, om.tx)
		om.intRoot = nil
		om.tupleIIRoot = nil
		om.intFlat = nil
		om.intOA = nil
		om.tupleIIOA = nil
		om.strOA = nil
		om.tupleIS = nil
		om.setOnly = false
		return m
	}
	nr, ns := ordValRootInsertCmp(om.valRoot, om.size, Float(k), v, ordFloatCmp, false, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteNum(k float64, m Value) Value {
	om := AsOrdMap(m)
	if om.valRoot == nil {
		return m
	}
	if om.tx != 0 {
		nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Float(k), ordFloatCmp, om.tx)
		if del {
			om.valRoot = nr
			om.size = ns
		}
		return m
	}
	nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Float(k), ordFloatCmp, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}
