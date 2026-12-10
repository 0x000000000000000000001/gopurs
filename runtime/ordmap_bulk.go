package gopurs_runtime

import (
	"math"
	"math/bits"
	"slices"
	"unsafe"
)

func OrdMapFromIntArraySet(xs []int64) Value {
	n := len(xs)
	if n == 0 {
		return OrdMapEmptyVal
	}
	minV, maxV := xs[0], xs[0]
	for i := 1; i < n; i++ {
		v := xs[i]
		if v < minV {
			minV = v
		} else if v > maxV {
			maxV = v
		}
	}
	if minV > math.MinInt64+64 && maxV < math.MaxInt64-64 {
		base := minV &^ 63
		span := uint64(maxV) - uint64(base)
		if span <= 16384 && span <= uint64(n)*8+128 {
			words := make([]uint64, int(span>>6)+1)
			for _, x := range xs {
				off := uint64(x) - uint64(base)
				words[off>>6] |= uint64(1) << (off & 63)
			}
			cnt := 0
			for _, w := range words {
				cnt += bits.OnesCount64(w)
			}
			return OrdMapVal(&OrdMap{
				intFlat: &ordIntFlat{bits: words, base: base},
				size:    cnt,
				setOnly: true,
			})
		}
	}
	sorted := make([]int64, n)
	copy(sorted, xs)
	slices.Sort(sorted)
	w := 1
	for i := 1; i < n; i++ {
		if sorted[i] != sorted[w-1] {
			sorted[w] = sorted[i]
			w++
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(sorted[:w], nil))
}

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

func OrdMapUnionInt(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	if a.setOnly && b.setOnly {
		if a.intFlat != nil && a.intFlat.bits != nil && b.intFlat != nil && b.intFlat.bits != nil {
			ab, bb := a.intFlat.base, b.intFlat.base
			aw, bw := a.intFlat.bits, b.intFlat.bits
			aEnd := ab + int64(len(aw))<<6
			bEnd := bb + int64(len(bw))<<6
			lo := ab
			if bb < lo {
				lo = bb
			}
			hi := aEnd
			if bEnd > hi {
				hi = bEnd
			}
			totalWords := (uint64(hi) - uint64(lo)) >> 6
			if totalWords <= 258 {
				out := make([]uint64, int(totalWords))
				aOff := int((uint64(ab) - uint64(lo)) >> 6)
				copy(out[aOff:], aw)
				bOff := int((uint64(bb) - uint64(lo)) >> 6)
				for i, w := range bw {
					out[bOff+i] |= w
				}
				cnt := 0
				for _, w := range out {
					cnt += bits.OnesCount64(w)
				}
				return OrdMapVal(&OrdMap{
					intFlat: &ordIntFlat{bits: out, base: lo},
					size:    cnt,
					setOnly: true,
				})
			}
		}
		ka := collectOrdMapIntKeys(a)
		kb := collectOrdMapIntKeys(b)
		rk := make([]int64, 0, len(ka)+len(kb))
		i, j := 0, 0
		for i < len(ka) && j < len(kb) {
			if ka[i] < kb[j] {
				rk = append(rk, ka[i])
				i++
			} else if ka[i] > kb[j] {
				rk = append(rk, kb[j])
				j++
			} else {
				rk = append(rk, ka[i])
				i++
				j++
			}
		}
		rk = append(rk, ka[i:]...)
		rk = append(rk, kb[j:]...)
		return OrdMapVal(ordIntFlatFromSorted(rk, nil))
	}
	ka, va := collectOrdMapInts(a)
	kb, vb := collectOrdMapInts(b)
	rk := make([]int64, 0, len(ka)+len(kb))
	rv := make([]Value, 0, len(ka)+len(kb))
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
		} else if ka[i] > kb[j] {
			rk = append(rk, kb[j])
			rv = append(rv, vb[j])
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
			j++
		}
	}
	rk = append(rk, ka[i:]...)
	rv = append(rv, va[i:]...)
	rk = append(rk, kb[j:]...)
	rv = append(rv, vb[j:]...)
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapUnionWithInt(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 {
		return bVal
	}
	if b.size == 0 {
		return aVal
	}
	ka, va := collectOrdMapInts(a)
	kb, vb := collectOrdMapInts(b)
	rk := make([]int64, 0, len(ka)+len(kb))
	rv := make([]Value, 0, len(ka)+len(kb))
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
		} else if ka[i] > kb[j] {
			rk = append(rk, kb[j])
			rv = append(rv, vb[j])
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, combine(va[i], vb[j]))
			i++
			j++
		}
	}
	rk = append(rk, ka[i:]...)
	rv = append(rv, va[i:]...)
	rk = append(rk, kb[j:]...)
	rv = append(rv, vb[j:]...)
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapIntersectionInt(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	if a.setOnly && b.setOnly {
		if a.intFlat != nil && a.intFlat.bits != nil && b.intFlat != nil && b.intFlat.bits != nil {
			ab, bb := a.intFlat.base, b.intFlat.base
			aw, bw := a.intFlat.bits, b.intFlat.bits
			aEnd := ab + int64(len(aw))<<6
			bEnd := bb + int64(len(bw))<<6
			lo := ab
			if bb > lo {
				lo = bb
			}
			hi := aEnd
			if bEnd < hi {
				hi = bEnd
			}
			if lo >= hi {
				return OrdMapEmptyVal
			}
			nWords := int((uint64(hi) - uint64(lo)) >> 6)
			aOff := int((uint64(lo) - uint64(ab)) >> 6)
			bOff := int((uint64(lo) - uint64(bb)) >> 6)
			out := make([]uint64, nWords)
			cnt := 0
			for i := 0; i < nWords; i++ {
				w := aw[aOff+i] & bw[bOff+i]
				out[i] = w
				cnt += bits.OnesCount64(w)
			}
			if cnt == 0 {
				return OrdMapEmptyVal
			}
			return OrdMapVal(&OrdMap{
				intFlat: &ordIntFlat{bits: out, base: lo},
				size:    cnt,
				setOnly: true,
			})
		}
		ka := collectOrdMapIntKeys(a)
		kb := collectOrdMapIntKeys(b)
		capHint := len(ka)
		if len(kb) < capHint {
			capHint = len(kb)
		}
		rk := make([]int64, 0, capHint)
		i, j := 0, 0
		for i < len(ka) && j < len(kb) {
			if ka[i] < kb[j] {
				i++
			} else if ka[i] > kb[j] {
				j++
			} else {
				rk = append(rk, ka[i])
				i++
				j++
			}
		}
		return OrdMapVal(ordIntFlatFromSorted(rk, nil))
	}
	ka, va := collectOrdMapInts(a)
	kb, _ := collectOrdMapInts(b)
	capHint := len(ka)
	if len(kb) < capHint {
		capHint = len(kb)
	}
	rk := make([]int64, 0, capHint)
	rv := make([]Value, 0, capHint)
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			i++
		} else if ka[i] > kb[j] {
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
			j++
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapIntersectionWithInt(aVal, bVal Value, combine func(Value, Value) Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return OrdMapEmptyVal
	}
	ka, va := collectOrdMapInts(a)
	kb, vb := collectOrdMapInts(b)
	capHint := len(ka)
	if len(kb) < capHint {
		capHint = len(kb)
	}
	rk := make([]int64, 0, capHint)
	rv := make([]Value, 0, capHint)
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			i++
		} else if ka[i] > kb[j] {
			j++
		} else {
			rk = append(rk, ka[i])
			rv = append(rv, combine(va[i], vb[j]))
			i++
			j++
		}
	}
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
}

func OrdMapDifferenceInt(aVal, bVal Value) Value {
	a, b := AsOrdMap(aVal), AsOrdMap(bVal)
	if a.size == 0 || b.size == 0 {
		return aVal
	}
	if a.setOnly && b.setOnly {
		if a.intFlat != nil && a.intFlat.bits != nil && b.intFlat != nil && b.intFlat.bits != nil {
			ab, bb := a.intFlat.base, b.intFlat.base
			aw, bw := a.intFlat.bits, b.intFlat.bits
			aEnd := ab + int64(len(aw))<<6
			bEnd := bb + int64(len(bw))<<6
			out := make([]uint64, len(aw))
			copy(out, aw)
			lo := ab
			if bb > lo {
				lo = bb
			}
			hi := aEnd
			if bEnd < hi {
				hi = bEnd
			}
			if lo < hi {
				nWords := int((uint64(hi) - uint64(lo)) >> 6)
				aOff := int((uint64(lo) - uint64(ab)) >> 6)
				bOff := int((uint64(lo) - uint64(bb)) >> 6)
				for i := 0; i < nWords; i++ {
					out[aOff+i] &^= bw[bOff+i]
				}
			}
			cnt := 0
			for _, w := range out {
				cnt += bits.OnesCount64(w)
			}
			if cnt == 0 {
				return OrdMapEmptyVal
			}
			return OrdMapVal(&OrdMap{
				intFlat: &ordIntFlat{bits: out, base: ab},
				size:    cnt,
				setOnly: true,
			})
		}
		ka := collectOrdMapIntKeys(a)
		kb := collectOrdMapIntKeys(b)
		rk := make([]int64, 0, len(ka))
		i, j := 0, 0
		for i < len(ka) && j < len(kb) {
			if ka[i] < kb[j] {
				rk = append(rk, ka[i])
				i++
			} else if ka[i] > kb[j] {
				j++
			} else {
				i++
				j++
			}
		}
		rk = append(rk, ka[i:]...)
		return OrdMapVal(ordIntFlatFromSorted(rk, nil))
	}
	ka, va := collectOrdMapInts(a)
	kb, _ := collectOrdMapInts(b)
	rk := make([]int64, 0, len(ka))
	rv := make([]Value, 0, len(ka))
	i, j := 0, 0
	for i < len(ka) && j < len(kb) {
		if ka[i] < kb[j] {
			rk = append(rk, ka[i])
			rv = append(rv, va[i])
			i++
		} else if ka[i] > kb[j] {
			j++
		} else {
			i++
			j++
		}
	}
	rk = append(rk, ka[i:]...)
	rv = append(rv, va[i:]...)
	return OrdMapVal(ordIntFlatFromSorted(rk, rv))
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

func OrdMapFoldlInt(m Value, z int64, f func(int64, Value) int64) int64 {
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
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, _, v Value) Value { return f(acc, v) })
}

func OrdMapFoldlWithKeyVal(m Value, z Value, f func(Value, Value, Value) Value) Value {
	return AsOrdMap(m).FoldlWithKey(z, f)
}

func OrdMapFoldlKeysInt(m Value, z int64, f func(int64, Value) int64) int64 {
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
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, k, _ Value) Value { return f(acc, k) })
}

func OrdMapFoldlWithKeyInt(m Value, z int64, f func(Value, int64, Value) int64) int64 {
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

func OrdMapFoldlWithKeyTupleIntStrInt(m Value, z int64, extract func(Value) (int64, string), f func(int64, string, int64, Value) int64) int64 {
	om := AsOrdMap(m)
	if om.size == 0 {
		return z
	}
	if om.tupleIS != nil {
		acc := z
		for _, ei := range om.tupleIS.ensureSorted() {
			acc = f(om.tupleIS.k0s[ei], om.tupleIS.k1s[ei], acc, om.tupleIS.vals[ei])
		}
		return acc
	}
	if om.valRoot != nil {
		return om.valRoot.foldlWithKeyInt(z, func(k Value, acc int64, v Value) int64 {
			k0, k1 := extract(k)
			return f(k0, k1, acc, v)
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
