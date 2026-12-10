package gopurs_runtime

import (
	"math"
	"math/bits"
	"slices"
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
