package gopurs_runtime

import (
	"slices"
	"sort"
)

type stValSortSlice struct {
	xs      []Value
	compare func(Value, Value) Value
	toInt   func(Value) int64
}

func (s stValSortSlice) Len() int { return len(s.xs) }

func (s stValSortSlice) Less(i, j int) bool { return s.toInt(s.compare(s.xs[i], s.xs[j])) < 0 }

func (s stValSortSlice) Swap(i, j int) { s.xs[i], s.xs[j] = s.xs[j], s.xs[i] }

func STArraySortBy(compare func(Value, Value) Value, toInt func(Value) int64, arr Value) Value {
	st := asSTArray(arr)
	st.promoteToVals()
	sort.Stable(stValSortSlice{xs: st.Vals, compare: compare, toInt: toInt})
	return arr
}

func STArraySortInt(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		return arr
	case stArrayBytes:
		if len(st.Bytes) >= 2 {
			slices.Sort(st.Bytes)
		}
		return arr
	case stArrayInt32s:
		if len(st.Ints32) >= 2 {
			slices.Sort(st.Ints32)
		}
		return arr
	case stArrayInts:
		if len(st.Ints) >= 2 {
			slices.Sort(st.Ints)
		}
		return arr
	default:
		if len(st.Vals) >= 2 {
			slices.SortStableFunc(st.Vals, func(a, b Value) int {
				if a.IntVal < b.IntVal {
					return -1
				}
				if a.IntVal > b.IntVal {
					return 1
				}
				return 0
			})
		}
		return arr
	}
}

func STArraySortString(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		return arr
	case stArrayStrs:
		if len(st.Strs) >= 2 {
			slices.Sort(st.Strs)
		}
		return arr
	default:
		if len(st.Vals) >= 2 {
			slices.SortStableFunc(st.Vals, func(a, b Value) int {
				sa, sb := a.StrVal(), b.StrVal()
				if sa < sb {
					return -1
				}
				if sa > sb {
					return 1
				}
				return 0
			})
		}
		return arr
	}
}

func STArraySortFloat(arr Value) Value {
	st := asSTArray(arr)
	switch st.Kind {
	case stArrayEmpty:
		return arr
	case stArrayFloats:
		if len(st.Floats) >= 2 {
			slices.Sort(st.Floats)
		}
		return arr
	default:
		if len(st.Vals) >= 2 {
			slices.SortStableFunc(st.Vals, func(a, b Value) int {
				fa, fb := a.FloatVal(), b.FloatVal()
				if fa < fb {
					return -1
				}
				if fa > fb {
					return 1
				}
				return 0
			})
		}
		return arr
	}
}

func STArrayToAssocArray(arr Value) Value {
	st := asSTArray(arr)
	n := st.Len()
	res := make([]Value, n)
	for i := 0; i < n; i++ {
		v, _ := STArrayPeek(arr, int64(i))
		res[i] = RecordDict2("index", "value", Int(int64(i)), v)
	}
	return Array(res)
}

type ComparingKeyInt struct{ Project Value }

type ComparingKeyString struct{ Project Value }

type ComparingKeyFloat struct{ Project Value }

type SortKeyInt struct {
	K int64
	I int
}

type SortKeyString struct {
	K string
	I int
}

type SortKeyFloat struct {
	K float64
	I int
}

// StableSortSlice performs an O(N log N) stable bottom-up merge sort with
// 24-element insertion-sort runs and a single auxiliary buffer. Avoids
// slices.SortStableFunc's O(N log^2 N) in-place symMerge rotations.
func StableSortSlice[T any](s []T, cmp func(T, T) int) {
	n := len(s)
	if n < 2 {
		return
	}
	const run = 24
	if n <= run {
		for i := 1; i < n; i++ {
			v := s[i]
			j := i - 1
			for j >= 0 && cmp(s[j], v) > 0 {
				s[j+1] = s[j]
				j--
			}
			s[j+1] = v
		}
		return
	}
	buf := make([]T, n)
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := s[i]
			j := i - 1
			for j >= start && cmp(s[j], v) > 0 {
				s[j+1] = s[j]
				j--
			}
			s[j+1] = v
		}
	}
	src, dst := s, buf
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if cmp(src[mid-1], src[mid]) <= 0 {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if cmp(src[i], src[j]) <= 0 {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &s[0] {
		copy(s, src)
	}
}

// SortStableIntKeys performs an O(N log N) stable bottom-up merge sort with
// 16-element insertion-sort runs and a single auxiliary buffer.
func SortStableIntKeys(keys []SortKeyInt) {
	n := len(keys)
	if n < 2 {
		return
	}
	const run = 16
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := keys[i]
			j := i - 1
			for j >= start && keys[j].K > v.K {
				keys[j+1] = keys[j]
				j--
			}
			keys[j+1] = v
		}
	}
	if n <= run {
		return
	}
	aux := make([]SortKeyInt, n)
	src, dst := keys, aux
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if src[mid-1].K <= src[mid].K {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if src[i].K <= src[j].K {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &keys[0] {
		copy(keys, src)
	}
}

func SortStableStringKeys(keys []SortKeyString) {
	n := len(keys)
	if n < 2 {
		return
	}
	const run = 16
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := keys[i]
			j := i - 1
			for j >= start && keys[j].K > v.K {
				keys[j+1] = keys[j]
				j--
			}
			keys[j+1] = v
		}
	}
	if n <= run {
		return
	}
	aux := make([]SortKeyString, n)
	src, dst := keys, aux
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if src[mid-1].K <= src[mid].K {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if src[i].K <= src[j].K {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &keys[0] {
		copy(keys, src)
	}
}

func SortStableFloatKeys(keys []SortKeyFloat) {
	n := len(keys)
	if n < 2 {
		return
	}
	const run = 16
	for start := 0; start < n; start += run {
		end := start + run
		if end > n {
			end = n
		}
		for i := start + 1; i < end; i++ {
			v := keys[i]
			j := i - 1
			for j >= start && keys[j].K > v.K {
				keys[j+1] = keys[j]
				j--
			}
			keys[j+1] = v
		}
	}
	if n <= run {
		return
	}
	aux := make([]SortKeyFloat, n)
	src, dst := keys, aux
	for width := run; width < n; width <<= 1 {
		for left := 0; left < n; left += width << 1 {
			mid := left + width
			if mid >= n {
				copy(dst[left:n], src[left:n])
				break
			}
			right := mid + width
			if right > n {
				right = n
			}
			if !(src[mid-1].K > src[mid].K) {
				copy(dst[left:right], src[left:right])
				continue
			}
			i, j, k := left, mid, left
			for i < mid && j < right {
				if !(src[i].K > src[j].K) {
					dst[k] = src[i]
					i++
				} else {
					dst[k] = src[j]
					j++
				}
				k++
			}
			if i < mid {
				copy(dst[k:right], src[i:mid])
			} else if j < right {
				copy(dst[k:right], src[j:right])
			}
		}
		src, dst = dst, src
	}
	if &src[0] != &keys[0] {
		copy(keys, src)
	}
}
