package gopurs_runtime

import (
	"math/bits"
	"unsafe"
)

func OrdMapFromStrArraySet(xs []string) Value {
	n := len(xs)
	if n == 0 {
		return OrdMapEmptyVal
	}
	allShort := true
	for _, s := range xs {
		if len(s) > 7 {
			allShort = false
			break
		}
	}
	if allShort {
		sz := ordPow2Slots(n)
		pkeys := make([]uint64, sz)
		mask := uint64(sz - 1)
		shift := uint8(64 - bits.TrailingZeros(uint(sz)))
		cnt := 0
		if n <= 65535 {
			// Compact pointer-free index table (uint16) referencing a dense copy of
			// xs: cuts GC-scanned memory by ~65% and avoids per-slot GC write barriers.
			svals := make([]string, n)
			copy(svals, xs)
			sidx := make([]uint16, sz)
			for i, s := range xs {
				pk := packStr7(s)
				idx := (pk * 0x9e3779b97f4a7c15) >> shift
				for {
					p := pkeys[idx]
					if p == 0 {
						pkeys[idx] = pk
						sidx[idx] = uint16(i)
						cnt++
						break
					}
					if p == pk {
						break
					}
					idx = (idx + 1) & mask
				}
			}
			ss := &ordStrShortMap{
				pkeys:   pkeys,
				skeys:   svals,
				sidx:    sidx,
				mask:    mask,
				shift:   shift,
				valKind: ordStrShortValUnit,
				size:    cnt,
			}
			return OrdMapVal(&OrdMap{strShort: ss, size: cnt, setOnly: true})
		}
		skeys := make([]string, sz)
		for _, s := range xs {
			pk := packStr7(s)
			idx := (pk * 0x9e3779b97f4a7c15) >> shift
			for {
				p := pkeys[idx]
				if p == 0 {
					pkeys[idx] = pk
					skeys[idx] = s
					cnt++
					break
				}
				if p == pk {
					break
				}
				idx = (idx + 1) & mask
			}
		}
		ss := &ordStrShortMap{
			pkeys:   pkeys,
			skeys:   skeys,
			mask:    mask,
			shift:   shift,
			valKind: ordStrShortValUnit,
			size:    cnt,
		}
		return OrdMapVal(&OrdMap{strShort: ss, size: cnt, setOnly: true})
	}
	sz := ordPow2Slots(n)
	entries := make([]ordStrEntry, 0, n)
	slots := make([]uint64, sz)
	mask := uint32(sz - 1)
	for _, s := range xs {
		ls := len(s)
		var h uint32
		if ls >= 4 && ls <= 8 {
			kb := unsafe.Slice(unsafe.StringData(s), ls)
			h = ordStrHash32_4to8(kb)
			htag := uint64(h) << 32
			idx := h & mask
			for {
				sl := slots[idx]
				if sl == 0 {
					entries = append(entries, ordStrEntry{hash: h, key: s})
					slots[idx] = htag | uint64(len(entries))
					break
				}
				if (sl&0xffffffff00000000) == htag && ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					break
				}
				idx = (idx + 1) & mask
			}
			continue
		}
		h = ordStrHash32(s)
		htag := uint64(h) << 32
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				entries = append(entries, ordStrEntry{hash: h, key: s})
				slots[idx] = htag | uint64(len(entries))
				break
			}
			if (sl&0xffffffff00000000) == htag && entries[uint32(sl)-1].key == s {
				break
			}
			idx = (idx + 1) & mask
		}
	}
	oa := &ordStrOAMap{entries: entries, slots: slots, mask: mask, size: len(entries)}
	return OrdMapVal(&OrdMap{strOA: oa, size: oa.size, setOnly: true})
}

func ordValRootInsertOrdMapStr(root *ordValNode, size int, src *OrdMap, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, int) {
	if src.strOA != nil {
		entries := src.strOA.entries
		for i := range entries {
			if entries[i].hash != 0 {
				k := entries[i].key
				root, size = ordValRootInsertWithStr(root, size, k, Str(k), entries[i].val, combine, swapCombine, replaceOnFound, tx)
			}
		}
		return root, size
	}
	if src.valRoot != nil {
		visitOrdValNode(src.valRoot, func(it OrdMapItem) {
			root, size = ordValRootInsertWithStr(root, size, it.Key.StrVal(), it.Key, it.Val, combine, swapCombine, replaceOnFound, tx)
		})
	}
	return root, size
}

func OrdMapUnionStr(aVal, bVal Value) Value {
	if aVal.Type == TypeOrdMapStrTree && bVal.Type == TypeOrdMapStrTree {
		if aVal.IntVal == 0 {
			return bVal
		}
		if bVal.IntVal == 0 {
			return aVal
		}
		ar := (*ordStrTreeNode)(aVal.UnsafePtr)
		br := (*ordStrTreeNode)(bVal.UnsafePtr)
		if bVal.IntVal <= 4 || bVal.IntVal*4 <= aVal.IntVal {
			nr, ns := ordStrTreeInsertTree(ar, aVal.IntVal, br, nil, false, false)
			if nr == ar && ns == aVal.IntVal {
				return aVal
			}
			return Value{Type: TypeOrdMapStrTree, IntVal: ns, UnsafePtr: unsafe.Pointer(nr)}
		}
		if aVal.IntVal <= 4 || aVal.IntVal*4 <= bVal.IntVal {
			nr, ns := ordStrTreeInsertTree(br, bVal.IntVal, ar, nil, false, true)
			return Value{Type: TypeOrdMapStrTree, IntVal: ns, UnsafePtr: unsafe.Pointer(nr)}
		}
	}
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	// Asymmetric fast path: insert the smaller map into a persistent B-tree
	// so repeated folds of tiny maps into a growing map stay O(K log N) instead
	// of copying the entire open-addressing table (O(N^2)).
	if (b.size <= 4 || b.size*4 <= a.size) && (a.valRoot != nil || (a.strOA != nil && a.size >= 32)) {
		root := a.valRoot
		if root == nil {
			root = a.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, a.size, b, nil, false, false, tx)
		if a.valRoot != nil && newRoot == a.valRoot && size == a.size {
			return aVal
		}
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size, setOnly: a.setOnly && b.setOnly})
	}
	if (a.size <= 4 || a.size*4 <= b.size) && (b.valRoot != nil || (b.strOA != nil && b.size >= 32)) {
		root := b.valRoot
		if root == nil {
			root = b.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, b.size, a, nil, false, true, tx)
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size, setOnly: a.setOnly && b.setOnly})
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		out := newOrdStrOAMap(a.size + b.size)
		ae := a.strOA.entries
		if a.strOA.size == len(ae) {
			out.entries = append(out.entries, ae...)
			out.size = a.strOA.size
			for i := range out.entries {
				h := out.entries[i].hash
				idx := h & out.mask
				for out.slots[idx] != 0 {
					idx = (idx + 1) & out.mask
				}
				out.slots[idx] = uint64(h)<<32 | uint64(i+1)
			}
		} else {
			for i := range ae {
				if h := ae[i].hash; h != 0 {
					out.putRaw(ae[i].key, ae[i].val, h)
				}
			}
		}
		be := b.strOA.entries
		for i := range be {
			if h := be[i].hash; h != 0 {
				out.putCombine(be[i].key, be[i].val, h, nil, false)
			}
		}
		return OrdMapVal(&OrdMap{strOA: out, size: out.size, setOnly: a.setOnly && b.setOnly})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, len(ia)+len(ib))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			out = append(out, ia[i])
			i++
		} else if sa > sb {
			out = append(out, ib[j])
			j++
		} else {
			out = append(out, ia[i])
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	out = append(out, ib[j:]...)
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapUnionWithStr(aVal, bVal Value, combine func(Value, Value) Value) Value {
	if aVal.Type == TypeOrdMapStrTree && bVal.Type == TypeOrdMapStrTree {
		if aVal.IntVal == 0 {
			return bVal
		}
		if bVal.IntVal == 0 {
			return aVal
		}
		ar := (*ordStrTreeNode)(aVal.UnsafePtr)
		br := (*ordStrTreeNode)(bVal.UnsafePtr)
		if bVal.IntVal <= 4 || bVal.IntVal*4 <= aVal.IntVal {
			nr, ns := ordStrTreeInsertTree(ar, aVal.IntVal, br, combine, false, true)
			return Value{Type: TypeOrdMapStrTree, IntVal: ns, UnsafePtr: unsafe.Pointer(nr)}
		}
		if aVal.IntVal <= 4 || aVal.IntVal*4 <= bVal.IntVal {
			nr, ns := ordStrTreeInsertTree(br, bVal.IntVal, ar, combine, true, true)
			return Value{Type: TypeOrdMapStrTree, IntVal: ns, UnsafePtr: unsafe.Pointer(nr)}
		}
	}
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	if (b.size <= 4 || b.size*4 <= a.size) && (a.valRoot != nil || (a.strOA != nil && a.size >= 32)) {
		root := a.valRoot
		if root == nil {
			root = a.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, a.size, b, combine, false, true, tx)
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size})
	}
	if (a.size <= 4 || a.size*4 <= b.size) && (b.valRoot != nil || (b.strOA != nil && b.size >= 32)) {
		root := b.valRoot
		if root == nil {
			root = b.materializeValRoot()
		}
		tx := nextOrdMapTx()
		newRoot, size := ordValRootInsertOrdMapStr(root, b.size, a, combine, true, true, tx)
		return OrdMapVal(&OrdMap{valRoot: newRoot, size: size})
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		out := newOrdStrOAMap(a.size + b.size)
		ae := a.strOA.entries
		if a.strOA.size == len(ae) {
			out.entries = append(out.entries, ae...)
			out.size = a.strOA.size
			for i := range out.entries {
				h := out.entries[i].hash
				idx := h & out.mask
				for out.slots[idx] != 0 {
					idx = (idx + 1) & out.mask
				}
				out.slots[idx] = uint64(h)<<32 | uint64(i+1)
			}
		} else {
			for i := range ae {
				if h := ae[i].hash; h != 0 {
					out.putRaw(ae[i].key, ae[i].val, h)
				}
			}
		}
		be := b.strOA.entries
		for i := range be {
			if h := be[i].hash; h != 0 {
				out.putCombine(be[i].key, be[i].val, h, combine, false)
			}
		}
		return OrdMapVal(&OrdMap{strOA: out, size: out.size})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, len(ia)+len(ib))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			out = append(out, ia[i])
			i++
		} else if sa > sb {
			out = append(out, ib[j])
			j++
		} else {
			out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	out = append(out, ib[j:]...)
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapIntersectionStr(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		capHint := min(a.size, b.size)
		fe := make([]ordStrEntry, 0, capHint)
		ao, bo := a.strOA, b.strOA
		for i := range ao.entries {
			h := ao.entries[i].hash
			if h == 0 {
				continue
			}
			k := ao.entries[i].key
			htag := uint64(h) << 32
			idx := h & bo.mask
			for {
				sl := bo.slots[idx]
				if sl == 0 {
					break
				}
				if (sl&0xffffffff00000000) == htag && bo.entries[uint32(sl)-1].key == k {
					fe = append(fe, ao.entries[i])
					break
				}
				idx = (idx + 1) & bo.mask
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: a.setOnly && b.setOnly,
		})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, min(len(ia), len(ib)))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			i++
		} else if sa > sb {
			j++
		} else {
			out = append(out, ia[i])
			i++
			j++
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapIntersectionWithStr(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		capHint := min(a.size, b.size)
		fe := make([]ordStrEntry, 0, capHint)
		ao, bo := a.strOA, b.strOA
		for i := range ao.entries {
			h := ao.entries[i].hash
			if h == 0 {
				continue
			}
			k := ao.entries[i].key
			htag := uint64(h) << 32
			idx := h & bo.mask
			for {
				sl := bo.slots[idx]
				if sl == 0 {
					break
				}
				if (sl & 0xffffffff00000000) == htag {
					ei := uint32(sl) - 1
					if bo.entries[ei].key == k {
						fe = append(fe, ordStrEntry{hash: h, key: k, val: combine(ao.entries[i].val, bo.entries[ei].val)})
						break
					}
				}
				idx = (idx + 1) & bo.mask
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA: ordStrBuildFromEntries(fe),
			size:  len(fe),
		})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, min(len(ia), len(ib)))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			i++
		} else if sa > sb {
			j++
		} else {
			out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
			i++
			j++
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapDifferenceStr(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return aVal
	}
	if a.strOA != nil && b.strOA != nil && b.strOA.slots != nil {
		fe := make([]ordStrEntry, 0, a.size)
		ao, bo := a.strOA, b.strOA
		for i := range ao.entries {
			h := ao.entries[i].hash
			if h == 0 {
				continue
			}
			k := ao.entries[i].key
			htag := uint64(h) << 32
			found := false
			idx := h & bo.mask
			for {
				sl := bo.slots[idx]
				if sl == 0 {
					break
				}
				if (sl&0xffffffff00000000) == htag && bo.entries[uint32(sl)-1].key == k {
					found = true
					break
				}
				idx = (idx + 1) & bo.mask
			}
			if !found {
				fe = append(fe, ao.entries[i])
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: a.setOnly,
		})
	}
	ia, ib := collectOrdMapItems(a), collectOrdMapItems(b)
	out := make([]OrdMapItem, 0, len(ia))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		sa, sb := ia[i].Key.StrVal(), ib[j].Key.StrVal()
		if sa < sb {
			out = append(out, ia[i])
			i++
		} else if sa > sb {
			j++
		} else {
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapFilterWithKeyStr(m Value, pred func(string, Value) bool) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapEmptyVal
	}
	if om.strOA != nil {
		oa := om.strOA
		fe := make([]ordStrEntry, 0, oa.size)
		for i := range oa.entries {
			if oa.entries[i].hash == 0 {
				continue
			}
			if pred(oa.entries[i].key, oa.entries[i].val) {
				fe = append(fe, oa.entries[i])
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: om.setOnly,
		})
	}
	items := collectOrdMapItems(om)
	out := make([]OrdMapItem, 0, len(items))
	for _, it := range items {
		if pred(it.Key.StrVal(), it.Val) {
			out = append(out, it)
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func OrdMapFilterWithKey(m Value, pred func(Value, Value) bool) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapEmptyVal
	}
	if om.strOA != nil {
		oa := om.strOA
		fe := make([]ordStrEntry, 0, oa.size)
		for i := range oa.entries {
			if oa.entries[i].hash == 0 {
				continue
			}
			if pred(Str(oa.entries[i].key), oa.entries[i].val) {
				fe = append(fe, oa.entries[i])
			}
		}
		if len(fe) == 0 {
			return OrdMapEmptyVal
		}
		return OrdMapVal(&OrdMap{
			strOA:   ordStrBuildFromEntries(fe),
			size:    len(fe),
			setOnly: om.setOnly,
		})
	}
	if om.tupleIS != nil {
		oa := om.tupleIS
		fh := make([]uint32, 0, oa.size)
		f0 := make([]int64, 0, oa.size)
		f1 := make([]string, 0, oa.size)
		fk := make([]Value, 0, oa.size)
		fv := make([]Value, 0, oa.size)
		for i, h := range oa.hashes {
			if h == 0 {
				continue
			}
			if pred(oa.origKeys[i], oa.vals[i]) {
				fh = append(fh, h)
				f0 = append(f0, oa.k0s[i])
				f1 = append(f1, oa.k1s[i])
				fk = append(fk, oa.origKeys[i])
				fv = append(fv, oa.vals[i])
			}
		}
		if len(fh) == 0 {
			return OrdMapEmptyVal
		}
		sz := ordPow2Slots(len(fh))
		slots := make([]uint64, sz)
		mask := uint32(sz - 1)
		for i, h := range fh {
			idx := h & mask
			for slots[idx] != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = (uint64(h) << 32) | uint64(i+1)
		}
		return OrdMapVal(&OrdMap{
			tupleIS: &ordTupleISOAMap{hashes: fh, k0s: f0, k1s: f1, origKeys: fk, vals: fv, slots: slots, mask: mask, size: len(fh)},
			size:    len(fh),
		})
	}
	if om.intFlat != nil || om.intRoot != nil || om.intOA != nil {
		ks, vs := collectOrdMapInts(om)
		rk := make([]int64, 0, len(ks))
		rv := make([]Value, 0, len(ks))
		for i := range ks {
			if pred(Int(ks[i]), vs[i]) {
				rk = append(rk, ks[i])
				rv = append(rv, vs[i])
			}
		}
		return OrdMapVal(ordIntFlatFromSorted(rk, rv))
	}
	items := collectOrdMapItems(om)
	out := make([]OrdMapItem, 0, len(items))
	for _, it := range items {
		if pred(it.Key, it.Val) {
			out = append(out, it)
		}
	}
	return OrdMapVal(ordValBulkLoad(out))
}

func (m *OrdMap) UnionWithCmp(other *OrdMap, cmp func(Value, Value) int, combine func(Value, Value) Value, sameOrdering bool) *OrdMap {
	if m == nil || m.size == 0 {
		if other == nil {
			return &ordMapEmptyInstance
		}
		return other
	}
	if other == nil || other.size == 0 {
		return m
	}
	if sameOrdering {
		if m.valRoot != nil && other.valRoot != nil {
			if other.size <= 4 || other.size*4 <= m.size {
				tx := nextOrdMapTx()
				root, size := m.valRoot, m.size
				visitOrdValNode(other.valRoot, func(it OrdMapItem) {
					root, size = ordValRootInsertWithCmp(root, size, it.Key, it.Val, cmp, combine, false, false, tx)
				})
				return &OrdMap{valRoot: root, size: size}
			}
			if m.size <= 4 || m.size*4 <= other.size {
				tx := nextOrdMapTx()
				root, size := other.valRoot, other.size
				visitOrdValNode(m.valRoot, func(it OrdMapItem) {
					root, size = ordValRootInsertWithCmp(root, size, it.Key, it.Val, cmp, combine, true, true, tx)
				})
				return &OrdMap{valRoot: root, size: size}
			}
		}
		ia, ib := collectOrdMapItems(m), collectOrdMapItems(other)
		out := make([]OrdMapItem, 0, len(ia)+len(ib))
		i, j := 0, 0
		for i < len(ia) && j < len(ib) {
			c := cmp(ia[i].Key, ib[j].Key)
			if c < 0 {
				out = append(out, ia[i])
				i++
			} else if c > 0 {
				out = append(out, ib[j])
				j++
			} else {
				out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
				i++
				j++
			}
		}
		out = append(out, ia[i:]...)
		out = append(out, ib[j:]...)
		return ordValBulkLoad(out)
	}
	tx := nextOrdMapTx()
	root := m.materializeValRoot()
	size := m.size
	other.FoldlWithKey(Value{}, func(_, k, v Value) Value {
		if existing, ok := root.lookupCmp(k, cmp); ok {
			root, size = ordValRootInsertCmp(root, size, k, combine(existing, v), cmp, false, tx)
		} else {
			root, size = ordValRootInsertCmp(root, size, k, v, cmp, false, tx)
		}
		return Value{}
	})
	return &OrdMap{valRoot: root, size: size}
}

func (m *OrdMap) IntersectionWithCmp(other *OrdMap, cmp func(Value, Value) int, combine func(Value, Value) Value) *OrdMap {
	if m == nil || m.size == 0 || other == nil || other.size == 0 {
		return &ordMapEmptyInstance
	}
	ia, ib := collectOrdMapItems(m), collectOrdMapItems(other)
	out := make([]OrdMapItem, 0, min(len(ia), len(ib)))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		c := cmp(ia[i].Key, ib[j].Key)
		if c < 0 {
			i++
		} else if c > 0 {
			j++
		} else {
			out = append(out, OrdMapItem{Key: ia[i].Key, Val: combine(ia[i].Val, ib[j].Val)})
			i++
			j++
		}
	}
	return ordValBulkLoad(out)
}

func (m *OrdMap) DifferenceCmp(other *OrdMap, cmp func(Value, Value) int) *OrdMap {
	if m == nil || m.size == 0 || other == nil || other.size == 0 {
		return m
	}
	ia, ib := collectOrdMapItems(m), collectOrdMapItems(other)
	out := make([]OrdMapItem, 0, len(ia))
	i, j := 0, 0
	for i < len(ia) && j < len(ib) {
		c := cmp(ia[i].Key, ib[j].Key)
		if c < 0 {
			out = append(out, ia[i])
			i++
		} else if c > 0 {
			j++
		} else {
			i++
			j++
		}
	}
	out = append(out, ia[i:]...)
	return ordValBulkLoad(out)
}
