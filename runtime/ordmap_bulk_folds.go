package gopurs_runtime

import (
	"math/bits"
	"slices"
)

func OrdMapFoldlInt(m Value, z int64, f func(int64, Value) int64) int64 {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlInt(z, f)
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.strShort != nil {
			return om.strShort.foldlInt(z, f)
		}
		if om.intIntDense != nil {
			return om.intIntDense.foldlInt(z, f)
		}
		if om.intIntOA != nil {
			return om.intIntOA.foldlInt(z, f)
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for i := 0; i < om.size; i++ {
				acc = f(acc, Value{})
			}
			return acc
		}
		if om.intFlat.vals == nil {
			for range om.intFlat.keys {
				acc = f(acc, Value{})
			}
		} else {
			for _, v := range om.intFlat.vals {
				acc = f(acc, v)
			}
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(acc, slots[si].val)
		}
		return acc
	}
	if om.tupleIIOA != nil {
		acc := z
		for _, si := range om.tupleIIOA.ensureSorted() {
			acc = f(acc, om.tupleIIOA.valAt(si))
		}
		return acc
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(acc, entries[ei].val)
		}
		return acc
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(acc, om.tupleIS.vals[ei])
		}
		return acc
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.foldlInt(z, f)
	}
	if om.intRoot != nil {
		return om.intRoot.foldlInt(z, f)
	}
	return om.valRoot.foldlInt(z, f)
}

func OrdMapFoldlVal(m Value, z Value, f func(Value, Value) Value) Value {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlVal(z, f)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, _, v Value) Value { return f(acc, v) })
}

func OrdMapFoldlWithKeyVal(m Value, z Value, f func(Value, Value, Value) Value) Value {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlWithKey(z, f)
	}
	return AsOrdMap(m).FoldlWithKey(z, f)
}

func OrdMapFoldlKeysInt(m Value, z int64, f func(int64, Value) int64) int64 {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlKeysInt(z, f)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				base := om.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(acc, Int(base+int64(tz)))
					w &= w - 1
				}
			}
			return acc
		}
		for _, k := range om.intFlat.keys {
			acc = f(acc, Int(k))
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(acc, Int(slots[si].key))
		}
		return acc
	}
	if om.tupleIIOA != nil {
		acc := z
		for _, si := range om.tupleIIOA.ensureSorted() {
			k0, k1, origKey, _ := om.tupleIIOA.entryAt(si)
			acc = f(acc, ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, om.boxTupleII))
		}
		return acc
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(acc, Str(entries[ei].key))
		}
		return acc
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(acc, om.tupleIS.origKeys[ei])
		}
		return acc
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.foldlKeysInt(z, om.boxTupleII, f)
	}
	if om.intRoot != nil {
		return om.intRoot.foldlKeysInt(z, f)
	}
	return om.valRoot.foldlKeysInt(z, f)
}

func OrdMapFoldlIntKeys(m Value, z int64, f func(int64, int64) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				base := om.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(acc, base+int64(tz))
					w &= w - 1
				}
			}
			return acc
		}
		for _, k := range om.intFlat.keys {
			acc = f(acc, k)
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(acc, slots[si].key)
		}
		return acc
	}
	if om.intRoot != nil {
		return om.intRoot.foldlIntKeysRaw(z, f)
	}
	return om.valRoot.foldlKeysInt(z, func(acc int64, k Value) int64 { return f(acc, k.IntVal) })
}

func OrdMapFoldlKeysVal(m Value, z Value, f func(Value, Value) Value) Value {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlKeysVal(z, f)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, k, _ Value) Value { return f(acc, k) })
}

func OrdMapFoldlWithKeyInt(m Value, z int64, f func(Value, int64, Value) int64) int64 {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlWithKeyInt(z, f)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.intFlat != nil {
		acc := z
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				base := om.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(Int(base+int64(tz)), acc, Value{})
					w &= w - 1
				}
			}
			return acc
		}
		if om.intFlat.vals == nil {
			for _, k := range om.intFlat.keys {
				acc = f(Int(k), acc, Value{})
			}
		} else {
			for i, k := range om.intFlat.keys {
				acc = f(Int(k), acc, om.intFlat.vals[i])
			}
		}
		return acc
	}
	if om.intOA != nil {
		acc := z
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			acc = f(Int(slots[si].key), acc, slots[si].val)
		}
		return acc
	}
	if om.tupleIIOA != nil {
		acc := z
		for _, si := range om.tupleIIOA.ensureSorted() {
			k0, k1, origKey, val := om.tupleIIOA.entryAt(si)
			acc = f(ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, om.boxTupleII), acc, val)
		}
		return acc
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(Str(entries[ei].key), acc, entries[ei].val)
		}
		return acc
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(om.tupleIS.origKeys[ei], acc, om.tupleIS.vals[ei])
		}
		return acc
	}
	if om.tupleIIRoot != nil {
		return om.tupleIIRoot.foldlWithKeyInt(z, om.boxTupleII, f)
	}
	if om.intRoot != nil {
		return om.intRoot.foldlWithKeyInt(z, f)
	}
	return om.valRoot.foldlWithKeyInt(z, f)
}

func OrdMapFoldlWithKeyStrInt(m Value, z int64, f func(string, int64, Value) int64) int64 {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return z
		}
		return (*ordStrTreeNode)(m.UnsafePtr).foldlWithKeyStrInt(z, f)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.strOA != nil {
		acc := z
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			acc = f(entries[ei].key, acc, entries[ei].val)
		}
		return acc
	}
	if om.valRoot != nil {
		return om.valRoot.foldlWithKeyInt(z, func(k Value, acc int64, v Value) int64 {
			return f(k.StrVal(), acc, v)
		})
	}
	return z
}

// OrdMapFromPairsIntWith builds an Int-keyed OrdMap from n (k, v) pairs via
// index-tiebroken sort + linear dedup into a flat sorted slice.
func OrdMapFromPairsIntWith(n int, get func(int) (int64, Value), combine func(Value, Value) Value) Value {
	if n == 0 {
		return OrdMapEmptyVal
	}
	type pair struct {
		k   int64
		idx int
		v   Value
	}
	ps := make([]pair, n)
	for i := 0; i < n; i++ {
		ps[i].k, ps[i].v = get(i)
		ps[i].idx = i
	}
	slices.SortFunc(ps, func(a, b pair) int {
		if a.k < b.k {
			return -1
		}
		if a.k > b.k {
			return 1
		}
		if a.idx < b.idx {
			return -1
		}
		if a.idx > b.idx {
			return 1
		}
		return 0
	})
	ks := make([]int64, 0, n)
	vs := make([]Value, 0, n)
	ks = append(ks, ps[0].k)
	vs = append(vs, ps[0].v)
	for i := 1; i < n; i++ {
		last := len(ks) - 1
		if ps[i].k == ks[last] {
			if combine != nil {
				vs[last] = combine(ps[i].v, vs[last])
			} else {
				vs[last] = ps[i].v
			}
		} else {
			ks = append(ks, ps[i].k)
			vs = append(vs, ps[i].v)
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(ks, vs))
}

// OrdMapFromPairsStrWith builds a String-keyed OrdMap from n (k, v) pairs in O(N)
// into a compact SoA open-addressed IndexMap (lazily sorted on ordered folds).
func OrdMapFromPairsStrWith(n int, get func(int) (string, Value), combine func(Value, Value) Value) Value {
	if n == 0 {
		return OrdMapEmptyVal
	}
	oa := newOrdStrOAMap(n)
	for i := 0; i < n; i++ {
		k, v := get(i)
		oa.putCombine(k, v, ordStrHash32(k), combine, true)
	}
	return OrdMapVal(&OrdMap{strOA: oa, size: oa.size})
}
