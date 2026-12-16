package gopurs_runtime

import "math/bits"

func isOrdUnitVal(v Value) bool {
	return v == (Value{}) || (v.Type == TypeAny && v.UnsafePtr != nil && *(*any)(v.UnsafePtr) == nil)
}

// OrdMapIntTx is a single-goroutine transient builder for Int-keyed Maps/Sets.
// Starts in zero-alloc inline bitset mode for small Int sets [0..1023],
// flat ascending slice mode for sorted bulk loads, or COW B-tree for arbitrary keys.
type OrdMapIntTx struct {
	smallBits [16]uint64
	unitVal   Value
	ascKeys   []int64
	ascVals   []Value
	intRoot   *ordIntNode
	valRoot   *ordValNode
	denseBase int64
	size      int
	tx        uint64
	mode      uint8
}

func OrdMapBeginIntSingleton(k int64, v Value) OrdMapIntTx {
	if isOrdUnitVal(v) && uint64(k) < 1024 {
		var b OrdMapIntTx
		b.mode = ordIntTxSmallBits
		b.unitVal = v
		b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
		b.size = 1
		return b
	}
	return OrdMapIntTx{
		mode:    ordIntTxAsc,
		ascKeys: []int64{k},
		ascVals: []Value{v},
		size:    1,
	}
}

func OrdMapBeginInt(m Value) OrdMapIntTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapIntTx{mode: ordIntTxEmpty}
	}
	if om.size == 1 {
		var k int64
		var v Value
		ok := false
		if om.intFlat != nil {
			if om.intFlat.bits != nil {
				for wi, w := range om.intFlat.bits {
					if w != 0 {
						k = om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w))
						ok = true
						break
					}
				}
			} else if len(om.intFlat.keys) == 1 {
				k = om.intFlat.keys[0]
				if om.intFlat.vals != nil {
					v = om.intFlat.vals[0]
				}
				ok = true
			}
		} else if om.intOA != nil {
			for i := range om.intOA.slots {
				if om.intOA.slots[i].used == 1 {
					k, v, ok = om.intOA.slots[i].key, om.intOA.slots[i].val, true
					break
				}
			}
		} else if om.intRoot != nil && om.intRoot.leaf {
			k, v, ok = om.intRoot.keys[0], om.intRoot.vals[0], true
		} else if om.valRoot != nil && om.valRoot.leaf && om.valRoot.items[0].Key.Type == TypeInt {
			k, v, ok = om.valRoot.items[0].Key.IntVal, om.valRoot.items[0].Val, true
		}
		if ok {
			if isOrdUnitVal(v) && uint64(k) < 1024 {
				var b OrdMapIntTx
				b.mode = ordIntTxSmallBits
				b.unitVal = v
				b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
				b.size = 1
				return b
			}
			return OrdMapIntTx{
				mode:    ordIntTxAsc,
				ascKeys: []int64{k},
				ascVals: []Value{v},
				size:    1,
			}
		}
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil && om.intFlat.base == 0 && len(om.intFlat.bits) <= 16 {
			var b OrdMapIntTx
			b.mode = ordIntTxSmallBits
			copy(b.smallBits[:], om.intFlat.bits)
			b.size = om.size
			return b
		}
		if om.intFlat.vals != nil && len(om.intFlat.keys) > 0 && len(om.intFlat.keys) == len(om.intFlat.vals) {
			vals := make([]Value, len(om.intFlat.vals))
			copy(vals, om.intFlat.vals)
			if om.intFlat.dense {
				return OrdMapIntTx{
					mode:      ordIntTxDense,
					denseBase: om.intFlat.base,
					ascKeys:   om.intFlat.keys,
					ascVals:   vals,
					size:      om.size,
				}
			}
			return OrdMapIntTx{
				mode:    ordIntTxFlat,
				ascKeys: om.intFlat.keys,
				ascVals: vals,
				size:    om.size,
			}
		}
		tx := nextOrdMapTx()
		var root *ordIntNode
		if om.tx == 0 {
			root = om.getOrCacheIntRoot(m)
		} else {
			root = om.materializeIntRoot(tx)
		}
		return OrdMapIntTx{
			mode:    ordIntTxTree,
			intRoot: root,
			size:    om.size,
			tx:      tx,
		}
	}
	if om.intOA != nil {
		tx := nextOrdMapTx()
		var root *ordIntNode
		if om.tx == 0 {
			root = om.getOrCacheIntRoot(m)
		} else {
			root = om.materializeIntRoot(tx)
		}
		return OrdMapIntTx{
			mode:    ordIntTxTree,
			intRoot: root,
			size:    om.size,
			tx:      tx,
		}
	}
	return OrdMapIntTx{
		mode:    ordIntTxTree,
		intRoot: om.intRoot,
		valRoot: om.valRoot,
		size:    om.size,
		tx:      nextOrdMapTx(),
	}
}

func (b *OrdMapIntTx) Size() int {
	return b.size
}

func (b *OrdMapIntTx) spillToTree() {
	tx := nextOrdMapTx()
	var root *ordIntNode
	sz := 0
	switch b.mode {
	case ordIntTxSmallBits:
		ks := make([]int64, 0, b.size)
		for wi, w := range b.smallBits {
			base := int64(wi) << 6
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		if len(ks) > 0 {
			var vs []Value
			if b.unitVal != (Value{}) {
				vs = make([]Value, len(ks))
				for i := range vs {
					vs[i] = b.unitVal
				}
			}
			root = ordIntBulkLoad(ks, vs).intRoot
			sz = len(ks)
		}
		b.smallBits = [16]uint64{}
	case ordIntTxAsc, ordIntTxFlat:
		if len(b.ascKeys) > 0 {
			root = ordIntBulkLoad(b.ascKeys, b.ascVals).intRoot
			sz = len(b.ascKeys)
		}
		b.ascKeys = nil
		b.ascVals = nil
	case ordIntTxDense:
		n := len(b.ascVals)
		if n > 0 {
			ks := b.ascKeys
			if len(ks) != n {
				ks = make([]int64, n)
				for i := range ks {
					ks[i] = b.denseBase + int64(i)
				}
			}
			root = ordIntBulkLoad(ks, b.ascVals).intRoot
			sz = n
		}
		b.ascKeys = nil
		b.ascVals = nil
	}
	b.intRoot = root
	b.size = sz
	b.tx = tx
	b.mode = ordIntTxTree
}

func (b *OrdMapIntTx) LookupFast(k int64) (Value, bool, bool) {
	if b.mode == ordIntTxDense {
		if i := uint64(k - b.denseBase); i < uint64(len(b.ascVals)) {
			return b.ascVals[i], true, true
		}
		return Value{}, false, true
	}
	return Value{}, false, false
}

func (b *OrdMapIntTx) Lookup(k int64) (Value, bool) {
	if i := uint64(k - b.denseBase); b.mode == ordIntTxDense && i < uint64(len(b.ascVals)) {
		return b.ascVals[i], true
	}
	return b.lookupSlow(k)
}

//go:noinline
func (b *OrdMapIntTx) lookupSlow(k int64) (Value, bool) {
	if b.size == 0 || b.mode == ordIntTxDense {
		return Value{}, false
	}
	switch b.mode {
	case ordIntTxSmallBits:
		if uint64(k) < 1024 {
			if (b.smallBits[uint64(k)>>6]>>(uint64(k)&63))&1 != 0 {
				return b.unitVal, true
			}
		}
		return Value{}, false
	case ordIntTxAsc, ordIntTxFlat:
		ks := b.ascKeys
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
			return b.ascVals[lo], true
		}
		return Value{}, false
	default:
		if b.valRoot != nil {
			return b.valRoot.lookupCmp(Int(k), ordIntCmp)
		}
		if b.intRoot != nil {
			return b.intRoot.lookup(k)
		}
		return Value{}, false
	}
}

func (b *OrdMapIntTx) MemberFast(k int64) (bool, bool) {
	if b.mode == ordIntTxSmallBits && uint64(k) < 1024 {
		return (b.smallBits[uint64(k)>>6]>>(uint64(k)&63))&1 != 0, true
	}
	return false, false
}

func (b *OrdMapIntTx) Member(k int64) bool {
	if u := uint64(k); b.mode == ordIntTxSmallBits {
		return u < 1024 && (b.smallBits[u>>6]>>(u&63))&1 != 0
	}
	return b.memberSlow(k)
}

//go:noinline
func (b *OrdMapIntTx) memberSlow(k int64) bool {
	_, ok := b.Lookup(k)
	return ok
}

func (b *OrdMapIntTx) InsertDenseFast(k int64, v Value) bool {
	if i := uint64(k - b.denseBase); b.mode == ordIntTxDense && i < uint64(len(b.ascVals)) {
		b.ascVals[i] = v
		return true
	}
	return false
}

func (b *OrdMapIntTx) InsertSmallBitsFast(k int64, v Value) bool {
	if u := uint64(k); b.mode == ordIntTxSmallBits && u < 1024 && v == b.unitVal {
		w := b.smallBits[u>>6]
		b.size += int((^w >> (u & 63)) & 1)
		b.smallBits[u>>6] = w | (uint64(1) << (u & 63))
		return true
	}
	return false
}

func (b *OrdMapIntTx) Insert(k int64, v Value) {
	switch b.mode {
	case ordIntTxEmpty:
		if isOrdUnitVal(v) && uint64(k) < 1024 {
			b.mode = ordIntTxSmallBits
			b.unitVal = v
			b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
			b.size = 1
			return
		}
		b.mode = ordIntTxAsc
		b.ascKeys = append(b.ascKeys, k)
		b.ascVals = append(b.ascVals, v)
		b.size = 1
	case ordIntTxSmallBits:
		if uint64(k) < 1024 && (v == b.unitVal || isOrdUnitVal(v)) {
			wi := uint64(k) >> 6
			bit := uint64(1) << (uint64(k) & 63)
			if b.smallBits[wi]&bit == 0 {
				b.smallBits[wi] |= bit
				b.size++
			}
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxAsc:
		last := len(b.ascKeys) - 1
		if k > b.ascKeys[last] {
			b.ascKeys = append(b.ascKeys, k)
			b.ascVals = append(b.ascVals, v)
			b.size++
			return
		}
		if k == b.ascKeys[last] {
			b.ascVals[last] = v
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxDense:
		idx := uint64(k) - uint64(b.denseBase)
		if idx < uint64(len(b.ascVals)) {
			b.ascVals[idx] = v
			return
		}
		n := len(b.ascVals)
		if idx == uint64(n) && n > 0 && k > b.denseBase+int64(n-1) {
			b.ascVals = append(b.ascVals, v)
			b.ascKeys = nil
			b.size++
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxFlat:
		ks := b.ascKeys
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
			b.ascVals[lo] = v
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	default:
		if b.valRoot != nil {
			b.valRoot, b.size = ordValRootInsertCmp(b.valRoot, b.size, Int(k), v, ordIntCmp, false, b.tx)
			return
		}
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	}
}

func (b *OrdMapIntTx) Delete(k int64) {
	if b.size == 0 {
		return
	}
	switch b.mode {
	case ordIntTxSmallBits:
		if uint64(k) < 1024 {
			wi := uint64(k) >> 6
			bit := uint64(1) << (uint64(k) & 63)
			if b.smallBits[wi]&bit != 0 {
				b.smallBits[wi] &^= bit
				b.size--
			}
		}
	case ordIntTxDense:
		if uint64(k)-uint64(b.denseBase) >= uint64(len(b.ascVals)) {
			return
		}
		b.spillToTree()
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	case ordIntTxAsc, ordIntTxFlat:
		b.spillToTree()
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	default:
		if b.valRoot != nil {
			b.valRoot, b.size, _ = ordValRootDeleteCmp(b.valRoot, b.size, Int(k), ordIntCmp, b.tx)
			return
		}
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	}
}

func (b *OrdMapIntTx) Alter(k int64, f func(Value, bool) (Value, bool)) {
	if b.mode == ordIntTxTree && b.intRoot != nil && b.valRoot == nil {
		cur := b.intRoot
		for cur != nil {
			i, found := cur.find(k)
			if found {
				nv, keep := f(cur.vals[i], true)
				if keep {
					if cur.owner == b.tx {
						cur.vals[i] = nv
					} else {
						b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, nv, b.tx)
					}
				} else {
					b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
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
			b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, nv, b.tx)
		}
		return
	}
	oldV, ok := b.Lookup(k)
	nv, keep := f(oldV, ok)
	if keep {
		b.Insert(k, nv)
	} else if ok {
		b.Delete(k)
	}
}

func (b *OrdMapIntTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	switch b.mode {
	case ordIntTxSmallBits:
		hi := 15
		for hi > 0 && b.smallBits[hi] == 0 {
			hi--
		}
		words := make([]uint64, hi+1)
		copy(words, b.smallBits[:hi+1])
		return OrdMapVal(&OrdMap{
			intFlat: &ordIntFlat{bits: words, base: 0},
			size:    b.size,
			setOnly: true,
		})
	case ordIntTxDense:
		n := len(b.ascVals)
		ks := b.ascKeys
		if len(ks) != n {
			ks = make([]int64, n)
			for i := range ks {
				ks[i] = b.denseBase + int64(i)
			}
		}
		return OrdMapVal(&OrdMap{
			intFlat: &ordIntFlat{keys: ks, vals: b.ascVals, base: b.denseBase, dense: true},
			size:    n,
		})
	case ordIntTxAsc, ordIntTxFlat:
		return OrdMapVal(ordIntFlatFromSorted(b.ascKeys, b.ascVals))
	default:
		return OrdMapVal(&OrdMap{intRoot: b.intRoot, valRoot: b.valRoot, size: b.size})
	}
}

func OrdMapAlterInt(k int64, m Value, f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupInt(k, m)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertInt(k, nv, m)
	}
	if ok {
		return OrdMapDeleteInt(k, m)
	}
	return m
}

func OrdMapInsertInt(k int64, v Value, m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && v.Type == TypeInt {
			if om.intIntDense != nil {
				inserted, spilled := om.intIntDense.insert(k, v.IntVal)
				if !spilled {
					if inserted {
						om.size++
					}
					om.setOnly = false
					return m
				}
				oa := om.intIntDense.toIntIntOA()
				if oa.insert(k, v.IntVal) {
					om.size++
				}
				om.intIntOA = oa
				om.intIntDense = nil
				om.setOnly = false
				return m
			}
			if om.intIntOA != nil {
				if om.intIntOA.insert(k, v.IntVal) {
					om.size++
				}
				om.setOnly = false
				return m
			}
		}
	}
	return ordMapInsertIntSlow(k, v, m)
}

//go:noinline
func ordMapInsertIntSlow(k int64, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		if om.intOA != nil {
			if om.intOA.insert(k, v) {
				om.size++
			}
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			if v.Type == TypeInt {
				d := newOrdIntIntBitDense(k)
				d.insert(k, v.IntVal)
				om.intIntDense = d
				om.intIntOA = nil
				om.intOA = nil
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.tupleIIOA = nil
				om.intFlat = nil
				om.strOA = nil
				om.strShort = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = false
				return m
			}
			if !om.orderedUsed {
				oa := newOrdIntOAMap(4)
				oa.insert(k, v)
				om.intOA = oa
				om.intIntDense = nil
				om.intIntOA = nil
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.tupleIIOA = nil
				om.intFlat = nil
				om.strOA = nil
				om.strShort = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = false
				return m
			}
			root := &ordIntNode{n: 1, leaf: true, owner: om.tx}
			root.keys[0] = k
			root.vals[0] = v
			om.intRoot = root
			om.valRoot = nil
			om.tupleIIRoot = nil
			om.tupleIIOA = nil
			om.intFlat = nil
			om.strOA = nil
			om.tupleIS = nil
			om.size = 1
			om.setOnly = false
			return m
		}
		if om.intRoot != nil {
			om.intRoot, om.size = ordIntRootInsert(om.intRoot, om.size, k, v, om.tx)
			om.setOnly = false
			return m
		}
		if om.intFlat != nil {
			root := om.materializeIntRoot(om.tx)
			om.intRoot, om.size = ordIntRootInsert(root, om.size, k, v, om.tx)
			om.intFlat = nil
			om.setOnly = false
			return m
		}
		if om.valRoot != nil {
			if om.size == 1 && om.valRoot.leaf {
				if !om.orderedUsed {
					oa := newOrdIntOAMap(4)
					oa.insert(om.valRoot.items[0].Key.IntVal, om.valRoot.items[0].Val)
					oa.insert(k, v)
					om.intOA = oa
					om.valRoot = nil
					om.size = oa.size
					om.setOnly = false
					return m
				}
				root := &ordIntNode{n: 1, leaf: true, owner: om.tx}
				root.keys[0] = om.valRoot.items[0].Key.IntVal
				root.vals[0] = om.valRoot.items[0].Val
				om.intRoot, om.size = ordIntRootInsert(root, 1, k, v, om.tx)
				om.valRoot = nil
				om.setOnly = false
				return m
			}
			om.valRoot, om.size = ordValRootInsertCmp(om.valRoot, om.size, Int(k), v, ordIntCmp, false, om.tx)
			om.setOnly = false
			return m
		}
		om.intRoot, om.size = ordIntRootInsert(nil, 0, k, v, om.tx)
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		root := &ordIntNode{n: 1, leaf: true}
		root.keys[0] = k
		root.vals[0] = v
		return OrdMapVal(&OrdMap{intRoot: root, size: 1})
	}
	if om.intOA != nil {
		root := om.getOrCacheIntRoot(m)
		nr, ns := ordIntRootInsert(root, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intRoot != nil {
		nr, ns := ordIntRootInsert(om.intRoot, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intFlat != nil {
		root := om.getOrCacheIntRoot(m)
		nr, ns := ordIntRootInsert(root, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.valRoot != nil {
		// Promote a 1-element generic singleton (from Map.singleton / Set.singleton)
		// to an unboxed intRoot: a single entry has no ordering invariant yet.
		if om.size == 1 && om.valRoot.leaf {
			root := &ordIntNode{n: 1, leaf: true}
			root.keys[0] = om.valRoot.items[0].Key.IntVal
			root.vals[0] = om.valRoot.items[0].Val
			nr, ns := ordIntRootInsert(root, 1, k, v, 0)
			return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
		}
		nr, ns := ordValRootInsertCmp(om.valRoot, om.size, Int(k), v, ordIntCmp, false, 0)
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	nr, ns := ordIntRootInsert(nil, 0, k, v, 0)
	return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
}

func OrdMapDeleteInt(k int64, m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.intIntDense != nil {
				if om.intIntDense.del(k) {
					om.size--
				}
				return m
			}
			if om.intIntOA != nil {
				if om.intIntOA.del(k) {
					om.size--
				}
				return m
			}
			if om.typedOA != nil {
				if om.typedOA.delInt(om, k) {
					om.size--
				}
				return m
			}
		}
	}
	return ordMapDeleteIntSlow(k, m)
}

//go:noinline
func ordMapDeleteIntSlow(k int64, m Value) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tx != 0 {
		if om.intOA != nil {
			if om.intOA.del(k) {
				om.size--
			}
			return m
		}
		if om.intRoot != nil {
			nr, ns, del := ordIntRootDelete(om.intRoot, om.size, k, om.tx)
			if del {
				om.intRoot = nr
				om.size = ns
			}
			return m
		}
		if om.intFlat != nil {
			if _, ok := OrdMapLookupInt(k, m); !ok {
				return m
			}
			root := om.materializeIntRoot(om.tx)
			nr, ns, del := ordIntRootDelete(root, om.size, k, om.tx)
			if del {
				om.intRoot = nr
				om.size = ns
				om.intFlat = nil
				om.setOnly = false
			}
			return m
		}
		if om.valRoot != nil {
			nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Int(k), ordIntCmp, om.tx)
			if del {
				om.valRoot = nr
				om.size = ns
			}
			return m
		}
		return m
	}
	if om.intOA != nil {
		if _, ok := om.intOA.lookup(k); !ok {
			return m
		}
		root := om.materializeIntRoot(0)
		nr, ns, del := ordIntRootDelete(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intRoot != nil {
		nr, ns, del := ordIntRootDelete(om.intRoot, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intFlat != nil {
		if _, ok := OrdMapLookupInt(k, m); !ok {
			return m
		}
		root := om.materializeIntRoot(0)
		nr, ns, del := ordIntRootDelete(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.valRoot != nil {
		nr, ns, del := ordValRootDeleteCmp(om.valRoot, om.size, Int(k), ordIntCmp, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	return m
}
