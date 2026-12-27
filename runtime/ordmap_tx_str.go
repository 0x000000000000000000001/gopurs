package gopurs_runtime

import "unsafe"

const (
	ordIntTxEmpty     uint8 = 0
	ordIntTxSmallBits uint8 = 1 // setOnly keys in [0, 1024), inline stack bitset
	ordIntTxAsc       uint8 = 2 // strictly ascending keys in ascKeys/ascVals
	ordIntTxTree      uint8 = 3 // persistent COW B-tree
	ordIntTxDense     uint8 = 4 // contiguous keys [denseBase, denseBase+len(ascVals)), owned ascVals
	ordIntTxFlat      uint8 = 5 // sorted immutable ascKeys + owned ascVals (in-place updates)
)

// --- Public String-keyed OrdMap API ---

func OrdMapLookupStr(k string, m Value) (Value, bool) {
	if m.Type == TypeOrdMapStrTree {
		return ordStrTreeLookup((*ordStrTreeNode)(m.UnsafePtr), k)
	}
	if m.Type == TypeOrdMapTinyStrInt {
		return ordStrTinyIntLookup(m, k)
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.strShort != nil {
			return om.strShort.lookup(k)
		}
		if om.strOA != nil {
			return om.strOA.lookup(k)
		}
		if om.typedOA != nil {
			return om.typedOA.lookupStr(k)
		}
		if om.size == 0 {
			return Value{}, false
		}
		if om.valRoot != nil {
			return om.valRoot.lookupStr(k)
		}
		return Value{}, false
	}
	return ordMapLookupStrSlow(k, m)
}

//go:noinline
func ordMapLookupStrSlow(k string, m Value) (Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.strOA != nil {
		return om.strOA.lookup(k)
	}
	if om.valRoot != nil {
		return om.valRoot.lookupStr(k)
	}
	return Value{}, false
}

type ordMapSmallStr1 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [1]ordStrEntry
}

type ordMapSmallStr2 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [2]ordStrEntry
}

type ordMapSmallStr4 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [4]ordStrEntry
}

func makeOrdMapSmallStr(entries []ordStrEntry) Value {
	n := len(entries)
	switch n {
	case 1:
		box := new(ordMapSmallStr1)
		box.entries[0] = entries[0]
		box.oa.entries = box.entries[:1]
		box.oa.size = 1
		box.m.strOA = &box.oa
		box.m.size = 1
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	case 2:
		box := new(ordMapSmallStr2)
		box.entries[0] = entries[0]
		box.entries[1] = entries[1]
		box.oa.entries = box.entries[:2]
		box.oa.size = 2
		box.m.strOA = &box.oa
		box.m.size = 2
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	default:
		box := new(ordMapSmallStr4)
		copy(box.entries[:n], entries)
		box.oa.entries = box.entries[:n]
		box.oa.size = n
		box.m.strOA = &box.oa
		box.m.size = n
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	}
}

func OrdMapInsertStrIfAbsent(k string, v Value, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.strShort != nil && len(k) <= 7 {
			if om.strShort.insertIfAbsent(k, v) {
				om.size = om.strShort.size
				om.setOnly = om.strShort.valKind == ordStrShortValUnit
				return m, true
			}
			return m, false
		}
	}
	return ordMapInsertStrIfAbsentSlow(k, v, m)
}

//go:noinline
func (m *ordStrShortMap) insertPackedIntGrow(om *OrdMap, pk uint64, v int64) {
	nextCap := len(m.intSlots) << 1
	if len(m.intSlots) < 256 {
		nextCap = len(m.intSlots) << 2
	}
	m.rehash(nextCap)
	slots := m.intSlots
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	for slots[idx].pk != 0 {
		idx = (idx + 1) & mask
	}
	slots[idx] = ordStrShortIntSlot{pk: pk, val: v}
	m.size++
	om.size = m.size
	om.setOnly = false
}

//go:noinline
func ordMapInsertPackedStrIntIfAbsentSlow(pk uint64, v int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if ss := om.strShort; om.tx != 0 && ss != nil && ss.intSlots != nil {
			slots := ss.intSlots
			mask := ss.mask
			idx := (pk * 0x9e3779b97f4a7c15) >> ss.shift
			for {
				sl := &slots[idx]
				if sl.pk == pk {
					return m, false
				}
				if sl.pk == 0 {
					ss.insertPackedIntGrow(om, pk, v)
					return m, true
				}
				idx = (idx + 1) & mask
			}
		}
	}
	return ordMapInsertStrIfAbsentSlow(unpackStr7(pk), Int(v), m)
}

func OrdMapInsertPackedStrIntIfAbsent(pk uint64, v int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if ss := om.strShort; om.tx != 0 && ss != nil && ss.intSlots != nil && (ss.size+1)*2 <= len(ss.intSlots) {
			base := unsafe.Pointer(unsafe.SliceData(ss.intSlots))
			mask := ss.mask
			for idx := ((pk * 0x9e3779b97f4a7c15) >> ss.shift) & mask; ; idx = (idx + 1) & mask {
				sl := (*ordStrShortIntSlot)(unsafe.Add(base, idx<<4))
				if sl.pk == pk {
					return m, false
				}
				if sl.pk == 0 {
					sl.pk = pk
					sl.val = v
					ss.size++
					om.size = ss.size
					om.setOnly = false
					return m, true
				}
			}
		}
	}
	return ordMapInsertPackedStrIntIfAbsentSlow(pk, v, m)
}

func OrdMapInsertStrIntIfAbsent(k string, v int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.strShort != nil && om.strShort.intSlots != nil && len(k) <= 7 {
			ss := om.strShort
			pk := packStr7(k)
			slots := ss.intSlots
			mask := ss.mask
			idx := (pk * 0x9e3779b97f4a7c15) >> ss.shift
			for {
				sl := &slots[idx]
				if sl.pk == pk {
					return m, false
				}
				if sl.pk == 0 {
					if (ss.size+1)*2 > len(slots) {
						ss.insertPackedIntGrow(om, pk, v)
						return m, true
					}
					sl.pk = pk
					sl.val = v
					ss.size++
					om.size = ss.size
					om.setOnly = false
					return m, true
				}
				idx = (idx + 1) & mask
			}
		}
	}
	return ordMapInsertStrIfAbsentSlow(k, Int(v), m)
}

//go:noinline
func ordMapInsertStrIfAbsentSlow(k string, v Value, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.strShort != nil {
				if om.strShort.has(k) {
					return m, false
				}
				om.strShort.materializeInto(om)
				om.strShort = nil
			}
			if om.strOA != nil {
				if om.strOA.putIfAbsent(k, v) {
					if om.strOA.sorted.Load() != nil {
						om.strOA.sorted.Store(nil)
					}
					om.size = om.strOA.size
					om.setOnly = false
					return m, true
				}
				return m, false
			}
			if om.size == 0 && om.typedOA == nil {
				if len(k) <= 7 {
					vk := ordStrShortValBoxed
					if isOrdUnitVal(v) {
						vk = ordStrShortValUnit
					} else if v.Type == TypeInt {
						vk = ordStrShortValInt
					}
					ss := newOrdStrShortMap(8, vk)
					ss.insert(k, v)
					om.strShort = ss
					om.strOA = nil
					om.intRoot = nil
					om.valRoot = nil
					om.tupleIIRoot = nil
					om.intFlat = nil
					om.intOA = nil
					om.intIntOA = nil
					om.intIntDense = nil
					om.tupleIIOA = nil
					om.tupleIS = nil
					om.size = 1
					om.setOnly = vk == ordStrShortValUnit
					return m, true
				}
				oa := newOrdStrOAMap(4)
				oa.putIfAbsent(k, v)
				om.strOA = oa
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.intIntOA = nil
				om.intIntDense = nil
				om.tupleIIOA = nil
				om.tupleIS = nil
				om.size = oa.size
				om.setOnly = false
				return m, true
			}
		}
	}
	if OrdMapMemberStr(k, m) {
		return m, false
	}
	return OrdMapInsertStr(k, v, m), true
}

func OrdMapInsertStr(k string, v Value, m Value) Value {
	if m.Type == TypeOrdMapStrTree {
		root, inserted := (*ordStrTreeNode)(m.UnsafePtr).insert(k, v)
		sz := m.IntVal
		if inserted {
			sz++
		}
		return Value{Type: TypeOrdMapStrTree, IntVal: sz, UnsafePtr: unsafe.Pointer(root)}
	}
	if m.Type == TypeOrdMapTinyStrInt {
		return ordStrTinyIntInsert(m, k, v)
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.strShort != nil && len(k) <= 7 {
			if om.strShort.insert(k, v) {
				om.size = om.strShort.size
			}
			om.setOnly = om.strShort.valKind == ordStrShortValUnit
			return m
		}
		if om.tx == 0 && om.size == 0 {
			if len(k) <= 7 && v.Type == TypeInt {
				return Value{Type: TypeOrdMapTinyStrInt, IntVal: 1, UnsafePtr: unsafe.Pointer(&ordStrTinyInt{pk: packStr7(k), val: v.IntVal})}
			}
			return Value{Type: TypeOrdMapStrTree, IntVal: 1, UnsafePtr: unsafe.Pointer(&ordStrTreeNode{key: k, val: v, h: 1})}
		}
	}
	return ordMapInsertStrSlow(k, v, m)
}

//go:noinline
func ordMapInsertStrSlow(k string, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		if om.strOA != nil {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			if om.strOA.sorted.Load() != nil {
				om.strOA.sorted.Store(nil)
			}
			om.strOA.putRaw(k, v, ordStrHash32(k))
			om.size = om.strOA.size
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			if len(k) <= 7 {
				vk := ordStrShortValBoxed
				if isOrdUnitVal(v) {
					vk = ordStrShortValUnit
				} else if v.Type == TypeInt {
					vk = ordStrShortValInt
				}
				ss := newOrdStrShortMap(8, vk)
				ss.insert(k, v)
				om.strShort = ss
				om.strOA = nil
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.intIntOA = nil
				om.intIntDense = nil
				om.tupleIIOA = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = vk == ordStrShortValUnit
				return m
			}
			oa := newOrdStrOAMap(4)
			oa.putRaw(k, v, ordStrHash32(k))
			om.strOA = oa
			om.intRoot = nil
			om.valRoot = nil
			om.tupleIIRoot = nil
			om.intFlat = nil
			om.intOA = nil
			om.intIntOA = nil
			om.intIntDense = nil
			om.tupleIIOA = nil
			om.tupleIS = nil
			om.size = oa.size
			om.setOnly = false
			return m
		}
		if om.valRoot != nil {
			om.valRoot, om.size = ordValRootInsertStr(om.valRoot, om.size, k, Str(k), v, om.tx)
			om.setOnly = false
			return m
		}
		oa := newOrdStrOAMap(4)
		oa.putRaw(k, v, ordStrHash32(k))
		om.strOA = oa
		om.size = oa.size
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		box := new(ordMapSmallStr1)
		box.entries[0] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
		box.oa.entries = box.entries[:1]
		box.oa.size = 1
		box.m.strOA = &box.oa
		box.m.size = 1
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	}
	if om.strOA != nil {
		if om.strOA.slots == nil && om.size < 4 {
			src := om.strOA.entries
			var tmp [4]ordStrEntry
			copy(tmp[:], src)
			for i := range src {
				if src[i].key == k {
					tmp[i].val = v
					return makeOrdMapSmallStr(tmp[:len(src)])
				}
			}
			tmp[len(src)] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
			return makeOrdMapSmallStr(tmp[:len(src)+1])
		}
		root := om.getOrCacheValRoot(m)
		nr, ns := ordValRootInsertStr(root, om.size, k, Str(k), v, 0)
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	if om.valRoot != nil && om.valRoot.leaf && int(om.valRoot.n) < 4 {
		vr := om.valRoot
		cnt := int(vr.n)
		allStr := true
		for i := 0; i < cnt; i++ {
			if vr.items[i].Key.Type != TypeString {
				allStr = false
				break
			}
		}
		if allStr {
			var tmp [4]ordStrEntry
			n := 0
			replaced := false
			for i := 0; i < cnt; i++ {
				ik := ordValStrKey(vr.items[i].Key)
				if ik == k {
					tmp[n] = ordStrEntry{hash: ordStrHash32(ik), key: ik, val: v}
					replaced = true
				} else {
					tmp[n] = ordStrEntry{hash: ordStrHash32(ik), key: ik, val: vr.items[i].Val}
				}
				n++
			}
			if !replaced {
				tmp[n] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
				n++
			}
			return makeOrdMapSmallStr(tmp[:n])
		}
	}
	nr, ns := ordValRootInsertStr(om.valRoot, om.size, k, Str(k), v, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteStr(k string, m Value) Value {
	if m.Type == TypeOrdMapStrTree {
		return ordStrTreeDelete(m, k)
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.strShort != nil {
				if om.strShort.del(k) {
					om.size--
				}
				return m
			}
			if om.typedOA != nil {
				if om.typedOA.delStr(k) {
					om.size--
				}
				return m
			}
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tx != 0 {
		if om.strOA != nil {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			if om.strOA.sorted.Load() != nil {
				om.strOA.sorted.Store(nil)
			}
			om.strOA.deleteKey(k)
			om.size = om.strOA.size
			return m
		}
		if om.valRoot != nil {
			nr, ns, del := ordValRootDeleteStr(om.valRoot, om.size, k, om.tx)
			if del {
				om.valRoot = nr
				om.size = ns
			}
			return m
		}
		return m
	}
	if om.strOA != nil {
		if _, ok := om.strOA.lookup(k); !ok {
			return m
		}
		root := om.materializeValRoot()
		nr, ns, del := ordValRootDeleteStr(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	if om.valRoot == nil {
		return m
	}
	nr, ns, del := ordValRootDeleteStr(om.valRoot, om.size, k, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

type OrdMapStrTx struct {
	oa   *ordStrOAMap
	root *ordValNode
	size int
	tx   uint64
}

func OrdMapBeginStr(m Value) OrdMapStrTx {
	return OrdMapBeginStrCap(m, 16, false)
}

func OrdMapBeginStrCap(m Value, capHint int, take bool) OrdMapStrTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		if capHint > 512 {
			capHint = 512
		}
		return OrdMapStrTx{oa: newOrdStrOAMap(capHint)}
	}
	if om.strOA != nil {
		if take {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			om.strOA.sorted.Store(nil)
			return OrdMapStrTx{oa: om.strOA, size: om.size}
		}
		return OrdMapStrTx{oa: om.strOA.clone(), size: om.size}
	}
	return OrdMapStrTx{root: om.valRoot, size: om.size, tx: nextOrdMapTx()}
}

func (b *OrdMapStrTx) Lookup(k string) (Value, bool) {
	if b.size == 0 {
		return Value{}, false
	}
	if b.oa != nil {
		return b.oa.lookup(k)
	}
	if b.root == nil {
		return Value{}, false
	}
	return b.root.lookupStr(k)
}

func (b *OrdMapStrTx) Insert(k string, v Value) {
	if b.oa != nil {
		b.oa.putRaw(k, v, ordStrHash32(k))
		b.size = b.oa.size
		return
	}
	b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), v, b.tx)
}

func (b *OrdMapStrTx) Delete(k string) {
	if b.size == 0 {
		return
	}
	if b.oa != nil {
		b.oa.deleteKey(k)
		b.size = b.oa.size
		return
	}
	b.root, b.size, _ = ordValRootDeleteStr(b.root, b.size, k, b.tx)
}

func (b *OrdMapStrTx) Alter(k string, f func(Value, bool) (Value, bool)) {
	if b.oa != nil {
		oldV, ok := b.oa.lookup(k)
		nv, keep := f(oldV, ok)
		if keep {
			b.oa.putRaw(k, nv, ordStrHash32(k))
		} else if ok {
			b.oa.deleteKey(k)
		}
		b.size = b.oa.size
		return
	}
	cur := b.root
	for cur != nil {
		i, found := cur.findStr(k)
		if found {
			nv, keep := f(cur.items[i].Val, true)
			if keep {
				if cur.owner == b.tx {
					cur.items[i].Val = nv
				} else {
					b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), nv, b.tx)
				}
			} else {
				b.root, b.size, _ = ordValRootDeleteStr(b.root, b.size, k, b.tx)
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
		b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), nv, b.tx)
	}
}

func (b *OrdMapStrTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	if b.oa != nil {
		return OrdMapVal(&OrdMap{strOA: b.oa, size: b.size})
	}
	return OrdMapVal(&OrdMap{valRoot: b.root, size: b.size})
}

func ordValStrKey(v Value) string {
	if v.Type == TypeString && v.UnsafePtr != nil {
		return unsafe.String((*byte)(v.UnsafePtr), int(v.IntVal))
	}
	return v.StrVal()
}

func (m *ordStrOAMap) putValNodeCombine(n *ordValNode, combine func(Value, Value) Value) {
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			it := &n.items[i]
			k := ordValStrKey(it.Key)
			m.putCombine(k, it.Val, ordStrHash32(k), combine, false)
		}
		return
	}
	for i := 0; i < cnt; i++ {
		m.putValNodeCombine(n.children[i], combine)
		it := &n.items[i]
		k := ordValStrKey(it.Key)
		m.putCombine(k, it.Val, ordStrHash32(k), combine, false)
	}
	m.putValNodeCombine(n.children[cnt], combine)
}

func (b *OrdMapStrTx) UnionStr(otherVal Value) {
	if otherVal.UnsafePtr == nil || (otherVal.Type != TypeOrdMap && otherVal.Type != TypeOrdMapTinyStrInt && otherVal.Type != TypeOrdMapStrTree) {
		return
	}
	if otherVal.Type == TypeOrdMapStrTree {
		if oa := b.oa; oa != nil {
			(*ordStrTreeNode)(otherVal.UnsafePtr).putIntoOA(oa, nil)
			b.size = oa.size
			return
		}
	}
	if otherVal.Type == TypeOrdMapTinyStrInt {
		if oa := b.oa; oa != nil && oa.slots != nil {
			for p := (*ordStrTinyInt)(otherVal.UnsafePtr); p != nil; p = p.parent {
				k := unpackStr7(p.pk)
				oa.putCombine(k, Int(p.val), ordStrHash32(k), nil, false)
			}
			b.size = oa.size
			return
		}
	}
	other := AsOrdMap(otherVal)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombine(k, it.Val, ordStrHash32(k), nil, false)
			}
			b.size = oa.size
			return
		}
		if other.strOA != nil {
			entries := other.strOA.entries
			for i := range entries {
				if h := entries[i].hash; h != 0 {
					oa.putCombine(entries[i].key, entries[i].val, h, nil, false)
				}
			}
		} else if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, nil)
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, nil, false, false, b.tx)
}

func (b *OrdMapStrTx) UnionWithStr(otherVal Value, combine func(Value, Value) Value) {
	if otherVal.UnsafePtr == nil || (otherVal.Type != TypeOrdMap && otherVal.Type != TypeOrdMapTinyStrInt && otherVal.Type != TypeOrdMapStrTree) {
		return
	}
	if otherVal.Type == TypeOrdMapStrTree {
		if oa := b.oa; oa != nil {
			(*ordStrTreeNode)(otherVal.UnsafePtr).putIntoOA(oa, combine)
			b.size = oa.size
			return
		}
	}
	if otherVal.Type == TypeOrdMapTinyStrInt {
		if oa := b.oa; oa != nil && oa.slots != nil {
			for p := (*ordStrTinyInt)(otherVal.UnsafePtr); p != nil; p = p.parent {
				k := unpackStr7(p.pk)
				oa.putCombine(k, Int(p.val), ordStrHash32(k), combine, false)
			}
			b.size = oa.size
			return
		}
	}
	other := AsOrdMap(otherVal)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombine(k, it.Val, ordStrHash32(k), combine, false)
			}
			b.size = oa.size
			return
		}
		if other.strOA != nil {
			entries := other.strOA.entries
			for i := range entries {
				if h := entries[i].hash; h != 0 {
					oa.putCombine(entries[i].key, entries[i].val, h, combine, false)
				}
			}
		} else if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, combine)
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, combine, false, true, b.tx)
}

func (b *OrdMapStrTx) UnionWithStrIntAdd(otherVal Value) {
	if otherVal.UnsafePtr == nil || (otherVal.Type != TypeOrdMap && otherVal.Type != TypeOrdMapTinyStrInt && otherVal.Type != TypeOrdMapStrTree) {
		return
	}
	if otherVal.Type == TypeOrdMapStrTree {
		if oa := b.oa; oa != nil {
			(*ordStrTreeNode)(otherVal.UnsafePtr).putIntoOAIntAdd(oa)
			b.size = oa.size
			return
		}
	}
	if otherVal.Type == TypeOrdMapTinyStrInt {
		if oa := b.oa; oa != nil && oa.slots != nil {
			slots := oa.slots
			mask := oa.mask
			entries := oa.entries
			var buf [8]byte
			for p := (*ordStrTinyInt)(otherVal.UnsafePtr); p != nil; p = p.parent {
				kn := unpackStr7Buf(p.pk, &buf)
				var h uint32
				if kn >= 4 {
					h = ordStrHash32_4to8(buf[:kn])
				} else {
					h = ordStrHash32(unsafe.String(&buf[0], kn))
				}
				htag := uint64(h) << 32
				kp := &buf[0]
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						if len(entries)*2 >= len(slots) {
							oa.grow()
							slots = oa.slots
							mask = oa.mask
							entries = oa.entries
							idx = h & mask
							for slots[idx] != 0 {
								idx = (idx + 1) & mask
							}
						}
						k := string(buf[:kn])
						entries = append(entries, ordStrEntry{hash: h, key: k, val: Int(p.val)})
						oa.entries = entries
						slots[idx] = htag | uint64(len(entries))
						oa.size++
						break
					}
					if (sl & 0xffffffff00000000) == htag {
						e := &entries[uint32(sl)-1]
						ek := e.key
						eq := len(ek) == kn
						if eq && kn > 0 {
							ep := unsafe.StringData(ek)
							if kn >= 4 {
								p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
								off := uintptr(kn - 4)
								eq = *(*uint32)(p1) == *(*uint32)(p2) &&
									*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
							} else {
								ba := unsafe.Slice(ep, kn)
								for j := 0; j < kn; j++ {
									if ba[j] != buf[j] {
										eq = false
										break
									}
								}
							}
						}
						if eq {
							e.val = Int(IntAdd(e.val.IntVal, p.val))
							break
						}
					}
					idx = (idx + 1) & mask
				}
			}
			b.size = oa.size
			return
		}
	}
	other := AsOrdMap(otherVal)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if other.strOA != nil {
			src := other.strOA.entries
			slots := oa.slots
			mask := oa.mask
			entries := oa.entries
			for i := range src {
				h := src[i].hash
				if h == 0 {
					continue
				}
				k := src[i].key
				v := src[i].val
				htag := uint64(h) << 32
				kn := len(k)
				kp := unsafe.StringData(k)
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						if len(entries)*2 >= len(slots) {
							oa.grow()
							slots = oa.slots
							mask = oa.mask
							entries = oa.entries
							idx = h & mask
							for slots[idx] != 0 {
								idx = (idx + 1) & mask
							}
						}
						entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
						oa.entries = entries
						slots[idx] = htag | uint64(len(entries))
						oa.size++
						break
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
							break
						}
					}
					idx = (idx + 1) & mask
				}
			}
			b.size = oa.size
			return
		}
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombineIntAdd(k, it.Val, ordStrHash32(k))
			}
			b.size = oa.size
			return
		}
		if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, func(a, b Value) Value {
				return Int(IntAdd(a.IntVal, b.IntVal))
			})
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, func(a, b Value) Value {
		return Int(IntAdd(a.IntVal, b.IntVal))
	}, false, true, b.tx)
}

func OrdMapAlterStr(k string, m Value, f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupStr(k, m)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertStr(k, nv, m)
	}
	if ok {
		return OrdMapDeleteStr(k, m)
	}
	return m
}
