package gopurs_runtime

import (
	"slices"
	"sync"
)

func OrdMapLookupStrTyped[V any](k string, m Value, unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		switch om.typedKind {
		case ordTypedStrShort:
			if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
				return st.lookupTyped(k)
			}
		case ordTypedStrOA:
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				return oa.lookupTyped(k)
			}
		}
	}
	v, ok := OrdMapLookupStr(k, m)
	if !ok {
		var z V
		return z, false
	}
	return unboxV(v), true
}

// OrdMapLookupSlotStrPtr looks up string k in m without copying V.
// status: 0 = not found, 1 = found (ptr points into slot; mutable iff owned), 2 = boxed fallback.
func OrdMapLookupSlotStrPtr[V any](k string, m Value) (*V, bool, uint8) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedKind == ordTypedStrShort {
			if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
				if ptr := st.lookupPtr(k); ptr != nil {
					return ptr, om.tx != 0, 1
				}
				return nil, false, 0
			}
		}
		if om.size == 0 {
			return nil, false, 0
		}
		return ordMapLookupSlotStrPtrSlow[V](k, om)
	}
	return nil, false, 2
}

//go:noinline
func ordMapLookupSlotStrPtrSlow[V any](k string, om *OrdMap) (*V, bool, uint8) {
	if om.typedKind == ordTypedStrOA {
		if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
			if ptr := oa.lookupPtr(k); ptr != nil {
				return ptr, om.tx != 0, 1
			}
			return nil, false, 0
		}
	}
	return nil, false, 2
}

func OrdMapLookupSlotStrTyped[V any](k string, m Value, unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		switch om.typedKind {
		case ordTypedStrShort:
			if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
				ptr, v, found := st.lookupSlotTyped(k)
				if om.tx == 0 {
					ptr = nil
				}
				return ptr, v, found
			}
		case ordTypedStrOA:
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				if om.tx != 0 {
					return oa.lookupSlotTyped(k)
				}
				v, found := oa.lookupTyped(k)
				return nil, v, found
			}
		}
	}
	v, ok := OrdMapLookupStr(k, m)
	if !ok {
		var z V
		return nil, z, false
	}
	return nil, unboxV(v), true
}

func OrdMapInsertStrTyped[V any](k string, v V, m Value, boxV func(V) Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.typedOA != nil {
				switch om.typedKind {
				case ordTypedStrShort:
					if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
						inserted, spilled := st.insertTyped(k, v)
						if !spilled {
							if inserted {
								om.size++
							}
							om.setOnly = false
							return m
						}
						oa := st.toTypedOA()
						if oa.insertTyped(k, v) {
							om.size++
						}
						om.typedOA = oa
						om.typedKind = ordTypedStrOA
						om.setOnly = false
						return m
					}
				case ordTypedStrOA:
					if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
						if oa.insertTyped(k, v) {
							om.size++
						}
						om.setOnly = false
						return m
					}
				}
			} else if om.size == 0 && om.strOA == nil && om.strShort == nil && om.valRoot == nil && !om.orderedUsed {
				if len(k) <= 7 {
					st := newOrdStrShortTyped[V](16, boxV)
					st.insertTyped(k, v)
					om.typedOA = st
					om.typedKind = ordTypedStrShort
				} else {
					oa := newOrdStrTypedOA[V](16, boxV)
					oa.insertTyped(k, v)
					om.typedOA = oa
					om.typedKind = ordTypedStrOA
				}
				om.size = 1
				om.setOnly = false
				return m
			}
		}
	}
	return OrdMapInsertStr(k, boxV(v), m)
}

type OrdMapStrTypedTx[V any] struct {
	oa       *ordStrTypedOA[V]
	fallback *OrdMapStrTx
	boxV     func(V) Value
}

func OrdMapBeginStrTyped[V any](m Value, capHint int, take bool, boxV func(V) Value) OrdMapStrTypedTx[V] {
	om := rawOrdMap(m)
	if om.size == 0 {
		if capHint < 16 {
			capHint = 16
		}
		if capHint > 1024 {
			capHint = 1024
		}
		return OrdMapStrTypedTx[V]{oa: newOrdStrTypedOA[V](capHint*2, boxV), boxV: boxV}
	}
	if om.typedOA != nil {
		if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
			return OrdMapStrTypedTx[V]{oa: st.toTypedOA(), boxV: boxV}
		}
		if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
			if take {
				oa.boxedOnce = sync.Once{}
				oa.boxedMap = nil
				return OrdMapStrTypedTx[V]{oa: oa, boxV: boxV}
			}
			return OrdMapStrTypedTx[V]{oa: oa.cloneTyped(), boxV: boxV}
		}
	}
	fb := OrdMapBeginStrCap(m, capHint, take)
	return OrdMapStrTypedTx[V]{fallback: &fb, boxV: boxV}
}

func (b *OrdMapStrTypedTx[V]) Insert(k string, v V) {
	if b.oa != nil {
		b.oa.insertTyped(k, v)
		return
	}
	b.fallback.Insert(k, b.boxV(v))
}

func (b *OrdMapStrTypedTx[V]) Finish() Value {
	if b.oa != nil {
		if b.oa.size == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{typedOA: b.oa, typedKind: ordTypedStrOA, size: b.oa.size})
	}
	return b.fallback.Finish()
}

// OrdMapLookupSlotTupleIntIntPtr looks up (k0, k1) in m without copying V.
// status: 0 = not found, 1 = found (ptr points into slot; mutable iff owned), 2 = boxed fallback.
func OrdMapLookupSlotTupleIntIntPtr[V any](k0, k1 int64, m Value) (*V, bool, uint8) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedKind == ordTypedTupleIIOA {
			if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
				if ptr := oa.lookupPtr(k0, k1); ptr != nil {
					return ptr, om.tx != 0, 1
				}
				return nil, false, 0
			}
		}
		if om.size == 0 {
			return nil, false, 0
		}
	}
	return nil, false, 2
}

func OrdMapMapValuesTyped[V any](fn func(V) V, m Value, boxV func(V) Value, unboxV func(Value) V) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return m
		}
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBitDense[V]:
				if om.tx != 0 {
					oa.mapInPlace(fn)
					return m
				}
				cp := oa.mapClone(fn)
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedIntBitDense, size: om.size})
			case *ordIntTypedBTree[V]:
				if om.tx != 0 {
					mapOrdIntTypedBTValues(oa.root, fn)
					return m
				}
				cp := oa.cloneTyped()
				mapOrdIntTypedBTValues(cp.root, fn)
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedIntBTree, size: om.size, orderedUsed: true})
			case *ordIntTypedOA[V]:
				if om.tx != 0 {
					for i := range oa.slots {
						if oa.slots[i].Used == 1 {
							oa.slots[i].Val = fn(oa.slots[i].Val)
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				for i := range cp.slots {
					if cp.slots[i].Used == 1 {
						cp.slots[i].Val = fn(cp.slots[i].Val)
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedIntOA, size: om.size})
			case *ordStrShortTyped[V]:
				if om.tx != 0 {
					for i, pk := range oa.pkeys {
						if pk != 0 {
							oa.vals[i] = fn(oa.vals[i])
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				for i, pk := range cp.pkeys {
					if pk != 0 {
						cp.vals[i] = fn(cp.vals[i])
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedStrShort, size: om.size})
			case *ordStrTypedOA[V]:
				if om.tx != 0 {
					for i := range oa.slots {
						if oa.slots[i].Hash != 0 {
							oa.slots[i].Val = fn(oa.slots[i].Val)
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				for i := range cp.slots {
					if cp.slots[i].Hash != 0 {
						cp.slots[i].Val = fn(cp.slots[i].Val)
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedStrOA, size: om.size})
			case *ordIntTypedDense[V]:
				if om.tx != 0 {
					for i := range oa.vals {
						oa.vals[i] = fn(oa.vals[i])
					}
					return m
				}
				cp := oa.cloneTyped()
				for i := range cp.vals {
					cp.vals[i] = fn(cp.vals[i])
				}
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedIntDense, size: om.size})
			case *ordTupleIITypedOA[V]:
				if om.tx != 0 {
					if oa.hasZero {
						oa.zeroVal = fn(oa.zeroVal)
					}
					for i := range oa.slots {
						if (oa.slots[i].k0 | oa.slots[i].k1) != 0 {
							oa.slots[i].val = fn(oa.slots[i].val)
						}
					}
					return m
				}
				cp := oa.cloneTyped()
				if cp.hasZero {
					cp.zeroVal = fn(cp.zeroVal)
				}
				for i := range cp.slots {
					if (cp.slots[i].k0 | cp.slots[i].k1) != 0 {
						cp.slots[i].val = fn(cp.slots[i].val)
					}
				}
				return OrdMapVal(&OrdMap{typedOA: cp, typedKind: ordTypedTupleIIOA, boxTupleII: om.boxTupleII, size: om.size})
			}
		}
	}
	return OrdMapMapValues(func(v Value) Value { return boxV(fn(unboxV(v))) }, m)
}

func OrdMapOwnedIntBitDense[V any](m Value) ([]uint64, []V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedKind == ordTypedIntBitDense {
			if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				return d.bits, d.vals, true
			}
		}
	}
	return nil, nil, false
}

func OrdMapOwnedIntTypedSlots[V any](m Value) ([]OrdIntTypedSlot[V], bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
				return oa.slots, true
			}
		}
	}
	return nil, false
}

func OrdMapOwnedStrShortTyped[V any](m Value) ([]uint64, []V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedKind == ordTypedStrShort {
			if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
				return st.pkeys, st.vals, true
			}
		}
	}
	return nil, nil, false
}

func OrdMapOwnedStrTypedSlots[V any](m Value) ([]OrdStrTypedSlot[V], bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.typedOA != nil {
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				return oa.slots, true
			}
		}
	}
	return nil, false
}

type OrdMapTypedIntItem[V any] struct {
	Key int64
	Val V
}

type OrdMapTypedStrItem[V any] struct {
	Key string
	Val V
}

func OrdMapItemsIntTyped[V any](m Value, unboxV func(Value) V) []OrdMapTypedIntItem[V] {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return nil
		}
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBitDense[V]:
				if oa.size == 0 {
					return nil
				}
				return oa.appendItems(make([]OrdMapTypedIntItem[V], 0, oa.size))
			case *ordIntTypedBTree[V]:
				if oa.size == 0 {
					return nil
				}
				return appendOrdIntTypedBTItems(oa.root, make([]OrdMapTypedIntItem[V], 0, oa.size))
			case *ordIntTypedDense[V]:
				if len(oa.vals) == 0 {
					return nil
				}
				out := make([]OrdMapTypedIntItem[V], len(oa.vals))
				for i, v := range oa.vals {
					out[i] = OrdMapTypedIntItem[V]{Key: oa.base + int64(i), Val: v}
				}
				return out
			case *ordIntTypedOA[V]:
				n := oa.size
				if n == 0 {
					return nil
				}
				type ki struct {
					k int64
					i uint32
				}
				var stackBuf [128]ki
				var order []ki
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]ki, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Used == 1 {
						order = append(order, ki{k: slots[i].Key, i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b ki) int {
					if a.k < b.k {
						return -1
					}
					if a.k > b.k {
						return 1
					}
					return 0
				})
				out := make([]OrdMapTypedIntItem[V], len(order))
				for j, entry := range order {
					s := &slots[entry.i]
					out[j] = OrdMapTypedIntItem[V]{Key: s.Key, Val: s.Val}
				}
				return out
			}
		}
	}
	raw := OrdMapItems(m)
	out := make([]OrdMapTypedIntItem[V], len(raw))
	for i, it := range raw {
		out[i] = OrdMapTypedIntItem[V]{Key: it.Key.IntVal, Val: unboxV(it.Val)}
	}
	return out
}

func OrdMapItemsStrTyped[V any](m Value, unboxV func(Value) V) []OrdMapTypedStrItem[V] {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return nil
		}
		if om.typedOA != nil {
			if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
				return st.toItems()
			}
			if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
				n := oa.size
				if n == 0 {
					return nil
				}
				type pk struct {
					p uint64
					i uint32
				}
				var stackBuf [128]pk
				var order []pk
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]pk, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Hash != 0 {
						order = append(order, pk{p: ordStrPrefix8(slots[i].Key), i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b pk) int {
					if a.p < b.p {
						return -1
					}
					if a.p > b.p {
						return 1
					}
					ka, kb := slots[a.i].Key, slots[b.i].Key
					if ka < kb {
						return -1
					}
					if ka > kb {
						return 1
					}
					return 0
				})
				out := make([]OrdMapTypedStrItem[V], len(order))
				for j, entry := range order {
					s := &slots[entry.i]
					out[j] = OrdMapTypedStrItem[V]{Key: s.Key, Val: s.Val}
				}
				return out
			}
		}
	}
	raw := OrdMapItems(m)
	out := make([]OrdMapTypedStrItem[V], len(raw))
	for i, it := range raw {
		out[i] = OrdMapTypedStrItem[V]{Key: it.Key.StrVal(), Val: unboxV(it.Val)}
	}
	return out
}

func OrdMapValuesTyped[V any](m Value, unboxV func(Value) V) []V {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.size == 0 {
			return []V{}
		}
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBitDense[V]:
				if oa.size == 0 {
					return []V{}
				}
				return oa.appendValues(make([]V, 0, oa.size))
			case *ordIntTypedBTree[V]:
				if oa.size == 0 {
					return []V{}
				}
				return appendOrdIntTypedBTValues(oa.root, make([]V, 0, oa.size))
			case *ordIntTypedDense[V]:
				if len(oa.vals) == 0 {
					return []V{}
				}
				out := make([]V, len(oa.vals))
				copy(out, oa.vals)
				return out
			case *ordIntTypedOA[V]:
				n := oa.size
				if n == 0 {
					return []V{}
				}
				type ki struct {
					k int64
					i uint32
				}
				var stackBuf [128]ki
				var order []ki
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]ki, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Used == 1 {
						order = append(order, ki{k: slots[i].Key, i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b ki) int {
					if a.k < b.k {
						return -1
					}
					if a.k > b.k {
						return 1
					}
					return 0
				})
				out := make([]V, len(order))
				for j, entry := range order {
					out[j] = slots[entry.i].Val
				}
				return out
			case *ordStrShortTyped[V]:
				return oa.toValues()
			case *ordStrTypedOA[V]:
				n := oa.size
				if n == 0 {
					return []V{}
				}
				type pk struct {
					p uint64
					i uint32
				}
				var stackBuf [128]pk
				var order []pk
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]pk, 0, n)
				}
				slots := oa.slots
				for i := range slots {
					if slots[i].Hash != 0 {
						order = append(order, pk{p: ordStrPrefix8(slots[i].Key), i: uint32(i)})
					}
				}
				slices.SortFunc(order, func(a, b pk) int {
					if a.p < b.p {
						return -1
					}
					if a.p > b.p {
						return 1
					}
					ka, kb := slots[a.i].Key, slots[b.i].Key
					if ka < kb {
						return -1
					}
					if ka > kb {
						return 1
					}
					return 0
				})
				out := make([]V, len(order))
				for j, entry := range order {
					out[j] = slots[entry.i].Val
				}
				return out
			case *ordTupleIITypedOA[V]:
				n := oa.size
				if n == 0 {
					return []V{}
				}
				type tki struct {
					k0 int64
					k1 int64
					i  int32
				}
				var stackBuf [128]tki
				var order []tki
				if n <= len(stackBuf) {
					order = stackBuf[:0]
				} else {
					order = make([]tki, 0, n)
				}
				if oa.hasZero {
					order = append(order, tki{k0: 0, k1: 0, i: -1})
				}
				slots := oa.slots
				for i := range slots {
					if (slots[i].k0 | slots[i].k1) != 0 {
						order = append(order, tki{k0: slots[i].k0, k1: slots[i].k1, i: int32(i)})
					}
				}
				slices.SortFunc(order, func(a, b tki) int {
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
				})
				out := make([]V, len(order))
				for j, entry := range order {
					if entry.i < 0 {
						out[j] = oa.zeroVal
					} else {
						out[j] = slots[entry.i].val
					}
				}
				return out
			}
		}
	}
	raw := OrdMapValues(m)
	out := make([]V, len(raw))
	for i, v := range raw {
		out[i] = unboxV(v)
	}
	return out
}
