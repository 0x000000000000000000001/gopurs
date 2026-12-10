package gopurs_runtime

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
		if om.typedKind == ordTypedIntBitDense {
			if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
				ptr, v, found := d.lookupSlotTyped(k)
				if om.tx == 0 {
					ptr = nil
				}
				return ptr, v, found
			}
		} else if om.typedKind == ordTypedIntOA {
			if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
				ptr, v, found := oa.lookupSlotTyped(k)
				if om.tx == 0 {
					ptr = nil
				}
				return ptr, v, found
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
