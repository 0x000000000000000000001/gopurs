package gopurs_runtime

import (
	"slices"
	"sync"
)

func OrdMapLookupIntTyped[V any](k int64, m Value, unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		switch om.typedKind {
		case ordTypedIntBitDense:
			if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				return d.lookupTyped(k)
			}
		case ordTypedIntDense:
			if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
				if i := uint64(k - d.base); i < uint64(len(d.vals)) {
					return d.vals[i], true
				}
				var z V
				return z, false
			}
		case ordTypedIntOA:
			if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
				return oa.lookupTyped(k)
			}
		case ordTypedIntBTree:
			if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
				return bt.lookupTyped(k)
			}
		}
	}
	return ordMapLookupIntTypedSlow(k, m, unboxV)
}

//go:noinline
func ordMapLookupIntTypedSlow[V any](k int64, m Value, unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
			return bt.lookupTyped(k)
		}
	}
	v, ok := OrdMapLookupInt(k, m)
	if !ok {
		var z V
		return z, false
	}
	return unboxV(v), true
}

// OrdMapLookupSlotIntPtr looks up k in m without copying V.
// status: 0 = not found, 1 = found (ptr points into slot; mutable iff owned), 2 = boxed fallback.
func OrdMapLookupSlotIntPtr[V any](k int64, m Value) (*V, bool, uint8) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedKind == ordTypedIntBitDense {
			if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				if ptr, found := d.lookupSlotPtrTyped(k); found {
					return ptr, om.tx != 0, 1
				}
				return nil, false, 0
			}
		}
		if om.size == 0 {
			return nil, false, 0
		}
		return ordMapLookupSlotIntPtrSlow[V](k, om)
	}
	return nil, false, 2
}

//go:noinline
func ordMapLookupSlotIntPtrSlow[V any](k int64, om *OrdMap) (*V, bool, uint8) {
	switch om.typedKind {
	case ordTypedIntOA:
		if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
			if ptr := oa.lookupPtr(k); ptr != nil {
				return ptr, om.tx != 0, 1
			}
			return nil, false, 0
		}
	case ordTypedIntDense:
		if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
			if ptr := d.lookupPtr(k); ptr != nil {
				return ptr, om.tx != 0, 1
			}
			return nil, false, 0
		}
	case ordTypedIntBTree:
		if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
			if ptr := bt.lookupPtr(k); ptr != nil {
				return ptr, om.tx != 0, 1
			}
			return nil, false, 0
		}
	}
	return nil, false, 2
}

func OrdMapLookupSlotIntTyped[V any](k int64, m Value, unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		switch om.typedKind {
		case ordTypedIntBitDense:
			if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				ptr, v, found := d.lookupSlotTyped(k)
				if om.tx == 0 {
					ptr = nil
				}
				return ptr, v, found
			}
		case ordTypedIntOA:
			if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
				ptr, v, found := oa.lookupSlotTyped(k)
				if om.tx == 0 {
					ptr = nil
				}
				return ptr, v, found
			}
		case ordTypedIntDense:
			if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
				if i := uint64(k - d.base); i < uint64(len(d.vals)) {
					if om.tx != 0 {
						return &d.vals[i], d.vals[i], true
					}
					return nil, d.vals[i], true
				}
				var z V
				return nil, z, false
			}
		case ordTypedIntBTree:
			if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
				if om.tx != 0 {
					return bt.lookupSlotTyped(k)
				}
				v, found := bt.lookupTyped(k)
				return nil, v, found
			}
		}
	}
	return ordMapLookupSlotIntTypedSlow(k, m, unboxV)
}

//go:noinline
func ordMapLookupSlotIntTypedSlow[V any](k int64, m Value, unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
			ptr, v, found := d.lookupSlotTyped(k)
			if om.tx == 0 {
				ptr = nil
			}
			return ptr, v, found
		}
		if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
			if om.tx != 0 {
				return bt.lookupSlotTyped(k)
			}
			v, found := bt.lookupTyped(k)
			return nil, v, found
		}
	}
	v, ok := OrdMapLookupInt(k, m)
	if !ok {
		var z V
		return nil, z, false
	}
	return nil, unboxV(v), true
}

func OrdMapInsertIntTyped[V any](k int64, v V, m Value, boxV func(V) Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.typedOA != nil {
				switch om.typedKind {
				case ordTypedIntBitDense:
					if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
						inserted, spilled := d.insertTyped(k, v)
						if !spilled {
							if inserted {
								om.size++
							}
							om.setOnly = false
							return m
						}
						if om.orderedUsed {
							bt := d.toTypedBTree()
							if bt.insertTyped(k, v) {
								om.size++
							}
							om.typedOA = bt
							om.typedKind = ordTypedIntBTree
						} else {
							oa := d.toTypedOA()
							if oa.insertTyped(k, v) {
								om.size++
							}
							om.typedOA = oa
							om.typedKind = ordTypedIntOA
						}
						om.setOnly = false
						return m
					}
				case ordTypedIntOA:
					if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
						if oa.insertTyped(k, v) {
							om.size++
						}
						om.setOnly = false
						return m
					}
				case ordTypedIntBTree:
					if bt, ok := om.typedOA.(*ordIntTypedBTree[V]); ok {
						if bt.insertTyped(k, v) {
							om.size++
						}
						om.setOnly = false
						return m
					}
				case ordTypedIntDense:
					if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
						idx := uint64(k) - uint64(d.base)
						if idx < uint64(len(d.vals)) {
							d.vals[idx] = v
							om.setOnly = false
							return m
						}
						if idx == uint64(len(d.vals)) && len(d.vals) > 0 && k > d.base+int64(len(d.vals)-1) {
							d.vals = append(d.vals, v)
							om.size++
							om.setOnly = false
							return m
						}
						oa := d.toTypedOA()
						if oa.insertTyped(k, v) {
							om.size++
						}
						om.typedOA = oa
						om.typedKind = ordTypedIntOA
						om.setOnly = false
						return m
					}
				}
			} else if om.size == 0 && om.intOA == nil && om.intIntOA == nil && om.intIntDense == nil && om.intRoot == nil && om.valRoot == nil {
				d := newOrdIntTypedBitDense[V](k, boxV)
				d.insertTyped(k, v)
				om.typedOA = d
				om.typedKind = ordTypedIntBitDense
				om.size = 1
				om.setOnly = false
				return m
			}
		}
	}
	return OrdMapInsertInt(k, boxV(v), m)
}

type OrdMapIntTypedTx[V any] struct {
	dense     bool
	denseBase int64
	denseVals []V
	oa        *ordIntTypedOA[V]
	fallback  *OrdMapIntTx
	boxV      func(V) Value
}

func OrdMapBeginIntTyped[V any](m Value, capHint int, boxV func(V) Value) OrdMapIntTypedTx[V] {
	om := rawOrdMap(m)
	if om.size == 0 {
		if capHint < 16 {
			capHint = 16
		}
		if capHint > 4096 {
			capHint = 4096
		}
		return OrdMapIntTypedTx[V]{dense: true, denseVals: make([]V, 0, capHint), boxV: boxV}
	}
	if om.typedOA != nil {
		if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
			return OrdMapIntTypedTx[V]{oa: oa.cloneTyped(), boxV: boxV}
		}
		if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
			cp := make([]V, len(d.vals))
			copy(cp, d.vals)
			return OrdMapIntTypedTx[V]{dense: true, denseBase: d.base, denseVals: cp, boxV: boxV}
		}
		if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
			return OrdMapIntTypedTx[V]{oa: d.toTypedOA(), boxV: boxV}
		}
	}
	fb := OrdMapBeginInt(m)
	return OrdMapIntTypedTx[V]{fallback: &fb, boxV: boxV}
}

func (b *OrdMapIntTypedTx[V]) Insert(k int64, v V) {
	if b.dense {
		n := len(b.denseVals)
		if n == 0 {
			b.denseBase = k
			b.denseVals = append(b.denseVals, v)
			return
		}
		idx := uint64(k) - uint64(b.denseBase)
		if idx == uint64(n) && k > b.denseBase+int64(n-1) {
			b.denseVals = append(b.denseVals, v)
			return
		}
		if idx < uint64(n) {
			b.denseVals[idx] = v
			return
		}
		oa := newOrdIntTypedOA[V]((n+1)*2, b.boxV)
		for i, ev := range b.denseVals {
			oa.insertTyped(b.denseBase+int64(i), ev)
		}
		b.dense = false
		b.denseVals = nil
		b.oa = oa
		b.oa.insertTyped(k, v)
		return
	}
	if b.oa != nil {
		b.oa.insertTyped(k, v)
		return
	}
	b.fallback.Insert(k, b.boxV(v))
}

func (b *OrdMapIntTypedTx[V]) Finish() Value {
	if b.dense {
		if len(b.denseVals) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			typedOA:   &ordIntTypedDense[V]{base: b.denseBase, vals: b.denseVals, boxV: b.boxV},
			typedKind: ordTypedIntDense,
			size:      len(b.denseVals),
		})
	}
	if b.oa != nil {
		if b.oa.size == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{typedOA: b.oa, typedKind: ordTypedIntOA, size: b.oa.size})
	}
	return b.fallback.Finish()
}

func OrdMapFindMinIntTyped[V any](m Value, unboxV func(Value) V) (int64, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedKind == ordTypedIntBitDense {
			if oa, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				return oa.findMin()
			}
		}
		if om.size == 0 {
			var z V
			return 0, z, false
		}
	}
	return ordMapFindMinIntTypedSlow(m, unboxV)
}

//go:noinline
func ordMapFindMinIntTypedSlow[V any](m Value, unboxV func(Value) V) (int64, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBitDense[V]:
				return oa.findMin()
			case *ordIntTypedBTree[V]:
				return oa.findMin()
			case *ordIntTypedDense[V]:
				if len(oa.vals) == 0 {
					var z V
					return 0, z, false
				}
				return oa.base, oa.vals[0], true
			case *ordIntTypedOA[V]:
				if oa.size == 0 {
					var z V
					return 0, z, false
				}
				if oa.minSlot >= 0 {
					s := &oa.slots[oa.minSlot]
					return s.Key, s.Val, true
				}
				if om.tx != 0 {
					if oa.findCount < 255 {
						oa.findCount++
					}
					if len(oa.slots) > 256 || (len(oa.slots) >= 32 && oa.findCount >= 4) {
						bt := oa.promoteToBTree()
						om.typedOA = bt
						om.typedKind = ordTypedIntBTree
						om.orderedUsed = true
						return bt.findMin()
					}
				}
				if len(oa.slots) <= 256 {
					slots := oa.slots
					bestIdx := -1
					var bestKey int64
					for i := range slots {
						if slots[i].Used == 1 && (bestIdx < 0 || slots[i].Key < bestKey) {
							bestIdx = i
							bestKey = slots[i].Key
						}
					}
					if bestIdx < 0 {
						var z V
						return 0, z, false
					}
					if om.tx != 0 {
						oa.minSlot = int32(bestIdx)
					}
					return bestKey, slots[bestIdx].Val, true
				}
			}
		}
	}
	k, v, ok := OrdMapFindMinInt(m)
	if !ok {
		var z V
		return 0, z, false
	}
	return k, unboxV(v), true
}

func OrdMapFindMaxIntTyped[V any](m Value, unboxV func(Value) V) (int64, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedKind == ordTypedIntBitDense {
			if oa, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				return oa.findMax()
			}
		}
		if om.size == 0 {
			var z V
			return 0, z, false
		}
	}
	return ordMapFindMaxIntTypedSlow(m, unboxV)
}

//go:noinline
func ordMapFindMaxIntTypedSlow[V any](m Value, unboxV func(Value) V) (int64, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedOA != nil {
			switch oa := om.typedOA.(type) {
			case *ordIntTypedBitDense[V]:
				return oa.findMax()
			case *ordIntTypedBTree[V]:
				return oa.findMax()
			case *ordIntTypedDense[V]:
				if len(oa.vals) == 0 {
					var z V
					return 0, z, false
				}
				last := len(oa.vals) - 1
				return oa.base + int64(last), oa.vals[last], true
			case *ordIntTypedOA[V]:
				if oa.size == 0 {
					var z V
					return 0, z, false
				}
				if oa.maxSlot >= 0 {
					s := &oa.slots[oa.maxSlot]
					return s.Key, s.Val, true
				}
				if om.tx != 0 {
					if oa.findCount < 255 {
						oa.findCount++
					}
					if len(oa.slots) > 256 || (len(oa.slots) >= 32 && oa.findCount >= 4) {
						bt := oa.promoteToBTree()
						om.typedOA = bt
						om.typedKind = ordTypedIntBTree
						om.orderedUsed = true
						return bt.findMax()
					}
				}
				if len(oa.slots) <= 256 {
					slots := oa.slots
					bestIdx := -1
					var bestKey int64
					for i := range slots {
						if slots[i].Used == 1 && (bestIdx < 0 || slots[i].Key > bestKey) {
							bestIdx = i
							bestKey = slots[i].Key
						}
					}
					if bestIdx < 0 {
						var z V
						return 0, z, false
					}
					if om.tx != 0 {
						oa.maxSlot = int32(bestIdx)
					}
					return bestKey, slots[bestIdx].Val, true
				}
			}
		}
	}
	k, v, ok := OrdMapFindMaxInt(m)
	if !ok {
		var z V
		return 0, z, false
	}
	return k, unboxV(v), true
}

// OrdMapBorrowIntBitDense extracts a read-only view of any (owned or sealed)
// bitset-indexed dense typed Int OrdMap for zero-allocation ordered iteration.
func OrdMapBorrowIntBitDense[V any](m Value) (int64, []uint64, []V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.typedKind == ordTypedIntBitDense {
			if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				return d.base, d.bits, d.vals, true
			}
		}
	}
	return 0, nil, nil, false
}

// OrdIntDenseView is a read-only hoisted view of an immutable dense-keyed
// typed Int OrdMap (`base .. base+len(Vals)-1`).
type OrdIntDenseView[V any] struct {
	Vals []V
	Base int64
	Ok   bool
}

// OrdMapBorrowIntDense extracts a direct read-only slice view of a non-owned
// dense-keyed typed Int OrdMap for hoisting outside read-only lookup loops.
func OrdMapBorrowIntDense[V any](m Value) OrdIntDenseView[V] {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx == 0 && om.typedKind == ordTypedIntDense {
			if d, ok := om.typedOA.(*ordIntTypedDense[V]); ok {
				return OrdIntDenseView[V]{Vals: d.vals, Base: d.base, Ok: true}
			}
		}
	}
	return OrdIntDenseView[V]{}
}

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

func OrdMapLookupTupleIntIntTyped[V any](k0, k1 int64, m Value, extract func(Value) (int64, int64), unboxV func(Value) V) (V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
			return oa.lookupTyped(k0, k1)
		}
	}
	return ordMapLookupTupleIntIntTypedSlow(k0, k1, m, extract, unboxV)
}

//go:noinline
func ordMapLookupTupleIntIntTypedSlow[V any](k0, k1 int64, m Value, extract func(Value) (int64, int64), unboxV func(Value) V) (V, bool) {
	v, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	if !ok {
		var z V
		return z, false
	}
	return unboxV(v), true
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

func OrdMapLookupSlotTupleIntIntTyped[V any](k0, k1 int64, m Value, extract func(Value) (int64, int64), unboxV func(Value) V) (*V, V, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
			ptr, v, found := oa.lookupSlotTyped(k0, k1)
			if om.tx == 0 {
				ptr = nil
			}
			return ptr, v, found
		}
	}
	return ordMapLookupSlotTupleIntIntTypedSlow(k0, k1, m, extract, unboxV)
}

//go:noinline
func ordMapLookupSlotTupleIntIntTypedSlow[V any](k0, k1 int64, m Value, extract func(Value) (int64, int64), unboxV func(Value) V) (*V, V, bool) {
	v, ok := OrdMapLookupTupleIntInt(k0, k1, m, extract)
	if !ok {
		var z V
		return nil, z, false
	}
	return nil, unboxV(v), true
}

func OrdMapInsertTupleIntIntTyped[V any](k0, k1 int64, v V, m Value, boxKey func(int64, int64) Value, extract func(Value) (int64, int64), boxV func(V) Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.typedOA != nil {
				if oa, ok := om.typedOA.(*ordTupleIITypedOA[V]); ok {
					if oa.insertTyped(k0, k1, v) {
						om.size++
					}
					om.setOnly = false
					return m
				}
			} else if om.size == 0 && om.tupleIIOA == nil && om.tupleIIRoot == nil && om.valRoot == nil && !om.orderedUsed {
				oa := newOrdTupleIITypedOA[V](16, boxKey, boxV)
				oa.insertTyped(k0, k1, v)
				om.typedOA = oa
				om.typedKind = ordTypedTupleIIOA
				om.boxTupleII = boxKey
				om.size = 1
				om.setOnly = false
				return m
			}
		}
	}
	return OrdMapInsertTupleIntIntLazy(k0, k1, boxV(v), m, boxKey, extract)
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

// OrdMapDenseSlice returns the backing slice and base key when m is a dense
// flat Int-keyed OrdMap, allowing read-only loops to hoist the slice once.
func OrdMapDenseSlice(m Value) ([]Value, int64) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		if f := (*OrdMap)(m.UnsafePtr).intFlat; f != nil && f.dense && f.vals != nil {
			return f.vals, f.base
		}
	}
	return nil, 0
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
				oa := newOrdIntOAMap(16)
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
					oa := newOrdIntOAMap(16)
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
		root := om.materializeIntRoot(0)
		nr, ns := ordIntRootInsert(root, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intRoot != nil {
		nr, ns := ordIntRootInsert(om.intRoot, om.size, k, v, 0)
		return OrdMapVal(&OrdMap{intRoot: nr, size: ns})
	}
	if om.intFlat != nil {
		root := om.materializeIntRoot(0)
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
