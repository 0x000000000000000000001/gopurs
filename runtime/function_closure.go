package gopurs_runtime

import (
	"math"
	"sync/atomic"
	"unsafe"
)

// Function data is immutable metadata owned by the callback, not a global
// registry. The ordinary entry remains callable through every Apply variant.
// Keeping a separate tag avoids depending on Go's closure memory layout.
type functionData struct {
	function   Value
	data       any
	nativeData any
}

func WithFunctionData(function Value, data any) Value {
	return WithFunctionDataPair(function, data, nil)
}

func WithFunctionDataPair(function Value, data any, nativeData any) Value {
	if function.Type == TypeFunctionData {
		function = (*functionData)(function.UnsafePtr).function
	}
	switch function.Type {
	case TypeFunc, TypeFunc2, TypeFunc3, TypeFunc4, TypeFunc5,
		TypeFunc6, TypeFunc7, TypeFunc8, TypeFunc9, TypeFunc10, TypeFunc11,
		TypeCountedIntIter, TypeIntAddFunc, TypeIntFnChain, TypeFuncCapInt:
	default:
		panic("WithFunctionData requires a function")
	}
	return Value{Type: TypeFunctionData, UnsafePtr: unsafe.Pointer(&functionData{function, data, nativeData})}
}

// MemoSuperclassThunk caches the result of a 1-arg superclass dictionary thunk
// (`\_ -> superclassDict`) after its first invocation. Uses an atomic pointer
// so concurrent readers are race-free and re-entrant initialization cannot deadlock.
func MemoSuperclassThunk(fn Value) Value {
	var cached atomic.Pointer[Value]
	return Func(func(arg Value) Value {
		if p := cached.Load(); p != nil {
			return *p
		}
		v := Apply(fn, arg)
		p := new(Value)
		*p = v
		cached.CompareAndSwap(nil, p)
		return v
	})
}

// Only an exact metadata type is recognized. Partial application returns the
// ordinary partial callback: metadata describing the full call no longer fits.
func FunctionData[T any](function Value) (T, bool) {
	if function.Type == TypeFunctionData && function.UnsafePtr != nil {
		fd := (*functionData)(function.UnsafePtr)
		if data, ok := fd.data.(T); ok {
			return data, true
		}
		if fd.nativeData != nil {
			data, ok := fd.nativeData.(T)
			return data, ok
		}
	}
	if function.Type == TypeIntFnChain && function.UnsafePtr != nil {
		buf := (*intFnChainBuf)(function.UnsafePtr)
		n := int(function.IntVal)
		var fn any = func(x int64) int64 {
			fns := buf.fns[:n]
			for _, f := range fns {
				x = f(x)
			}
			return x
		}
		if data, ok := fn.(T); ok {
			return data, true
		}
	}
	var zero T
	return zero, false
}

// Persistent copy-on-write flat buffer for composed Int -> Int function chains.
// Value{Type: TypeIntFnChain, IntVal: n, UnsafePtr: buf} owns the immutable
// prefix buf.fns[:n]. A linear append claims slot n via CAS(owner, n, n+1);
// any forked/shared append copies into a fresh buffer, keeping persistence and
// concurrent reads 100% race-free with O(log N) slice allocations.
type intFnChainBuf struct {
	fns   []func(int64) int64
	owner atomic.Int32
}

func ExtractIntFn(v Value) func(int64) int64 {
	return extractIntFn(v)
}

func extractIntFn(v Value) func(int64) int64 {
	if v.Type == TypeIntAddFunc {
		d := v.IntVal
		return func(x int64) int64 { return IntAdd(x, d) }
	}
	if fn, ok := FunctionData[func(int64) int64](v); ok {
		return fn
	}
	return func(x int64) int64 { return Apply(v, Int(x)).IntVal }
}

// ComposeIntFn composes two Int -> Int functions (outer(inner(x))) into a flat
// persistent copy-on-write chain so arbitrarily deep compositions execute in a
// tight loop without nested closures or per-stage Value boxing.
func ComposeIntFn(outer, inner Value) Value {
	if inner.Type == TypeIntFnChain && inner.UnsafePtr != nil {
		inBuf := (*intFnChainBuf)(inner.UnsafePtr)
		inN := int(inner.IntVal)
		if outer.Type == TypeIntFnChain && outer.UnsafePtr != nil {
			outBuf := (*intFnChainBuf)(outer.UnsafePtr)
			outN := int(outer.IntVal)
			total := inN + outN
			if total <= len(inBuf.fns) && inBuf.owner.CompareAndSwap(int32(inN), int32(total)) {
				copy(inBuf.fns[inN:total], outBuf.fns[:outN])
				return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(inBuf)}
			}
			newCap := total
			if newCap < 8 {
				newCap = 8
			}
			fns := make([]func(int64) int64, newCap)
			copy(fns[:inN], inBuf.fns[:inN])
			copy(fns[inN:total], outBuf.fns[:outN])
			nb := &intFnChainBuf{fns: fns}
			nb.owner.Store(int32(total))
			return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(nb)}
		}
		fo := extractIntFn(outer)
		if inN < len(inBuf.fns) && inBuf.owner.CompareAndSwap(int32(inN), int32(inN+1)) {
			inBuf.fns[inN] = fo
			return Value{Type: TypeIntFnChain, IntVal: int64(inN + 1), UnsafePtr: unsafe.Pointer(inBuf)}
		}
		newCap := inN * 2
		if newCap < 8 {
			newCap = 8
		}
		fns := make([]func(int64) int64, newCap)
		copy(fns[:inN], inBuf.fns[:inN])
		fns[inN] = fo
		nb := &intFnChainBuf{fns: fns}
		nb.owner.Store(int32(inN + 1))
		return Value{Type: TypeIntFnChain, IntVal: int64(inN + 1), UnsafePtr: unsafe.Pointer(nb)}
	}
	fi := extractIntFn(inner)
	if outer.Type == TypeIntFnChain && outer.UnsafePtr != nil {
		outBuf := (*intFnChainBuf)(outer.UnsafePtr)
		outN := int(outer.IntVal)
		total := 1 + outN
		newCap := total * 2
		if newCap < 8 {
			newCap = 8
		}
		fns := make([]func(int64) int64, newCap)
		fns[0] = fi
		copy(fns[1:total], outBuf.fns[:outN])
		nb := &intFnChainBuf{fns: fns}
		nb.owner.Store(int32(total))
		return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(nb)}
	}
	fo := extractIntFn(outer)
	fns := make([]func(int64) int64, 8)
	fns[0] = fi
	fns[1] = fo
	nb := &intFnChainBuf{fns: fns}
	nb.owner.Store(2)
	return Value{Type: TypeIntFnChain, IntVal: 2, UnsafePtr: unsafe.Pointer(nb)}
}

// MakeIntFnChain wraps a prebuilt slice of Int -> Int stages as an immutable
// TypeIntFnChain Value. When seed is non-nil (non-identity), seed runs first.
func MakeIntFnChain(seed *Value, fns []func(int64) int64) Value {
	if seed == nil {
		nb := &intFnChainBuf{fns: fns}
		nb.owner.Store(int32(len(fns)))
		return Value{Type: TypeIntFnChain, IntVal: int64(len(fns)), UnsafePtr: unsafe.Pointer(nb)}
	}
	if seed.Type == TypeIntFnChain && seed.UnsafePtr != nil {
		inBuf := (*intFnChainBuf)(seed.UnsafePtr)
		inN := int(seed.IntVal)
		total := inN + len(fns)
		all := make([]func(int64) int64, total)
		copy(all[:inN], inBuf.fns[:inN])
		copy(all[inN:], fns)
		nb := &intFnChainBuf{fns: all}
		nb.owner.Store(int32(total))
		return Value{Type: TypeIntFnChain, IntVal: int64(total), UnsafePtr: unsafe.Pointer(nb)}
	}
	all := make([]func(int64) int64, len(fns)+1)
	all[0] = extractIntFn(*seed)
	copy(all[1:], fns)
	nb := &intFnChainBuf{fns: all}
	nb.owner.Store(int32(len(all)))
	return Value{Type: TypeIntFnChain, IntVal: int64(len(all)), UnsafePtr: unsafe.Pointer(nb)}
}

// IntActionFromInt64 exposes a zero-argument func() int64 action as func() int
// without a per-call trampoline closure on 64-bit targets, where int and int64
// share identical width and register ABI. 32-bit targets adapt cleanly.
func IntActionFromInt64(fn func() int64) func() int {
	if ^uint(0)>>63 == 1 {
		return *(*func() int)(unsafe.Pointer(&fn))
	}
	return func() int { return int(fn()) }
}

// CountedIntIterator attaches nonnegative repetition metadata to a two-argument
// iterator function of the form (f, x) -> f^count(x). Negative counts keep the
// ordinary function unchanged so their divergence/error path stays intact.
type countedIntIter struct {
	count int64
}

type countedIntPartial struct {
	count int64
	inner Value
}

func CountedIntIteratorValue(count int64) Value {
	return Value{Type: TypeCountedIntIter, IntVal: count}
}

func IntAddFunc(delta int64) Value {
	return Value{Type: TypeIntAddFunc, IntVal: delta}
}

func CountedIntIterator(count int64, fn Value) Value {
	if count < 0 {
		return fn
	}
	return Value{Type: TypeCountedIntIter, IntVal: count}
}

// TryComposeCountedIntIterators composes two nonnegative counted iterators
// (\f x -> m (n f) x) by (f^b)^a = f^(a*b) with zero heap allocation whenever
// a*b fits in int64. Returns Value{} (Type == 0) otherwise.
func TryComposeCountedIntIterators(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter {
		mc, nc := m.IntVal, n.IntVal
		if mc == 0 || nc == 0 {
			return Value{Type: TypeCountedIntIter, IntVal: 0}
		}
		if nc <= math.MaxInt64/mc {
			return Value{Type: TypeCountedIntIter, IntVal: mc * nc}
		}
	}
	return Value{}
}

// TryAddCountedIntIterators combines two nonnegative counted iterators
// (\f x -> m f (n f x)) by f^a(f^b(x)) = f^(a+b)(x) with zero heap allocation
// whenever a+b fits in int64. Returns Value{} (Type == 0) otherwise.
func TryAddCountedIntIterators(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter {
		mc, nc := m.IntVal, n.IntVal
		if nc <= math.MaxInt64-mc {
			return Value{Type: TypeCountedIntIter, IntVal: mc + nc}
		}
	}
	return Value{}
}

//go:noinline
func ComposeCountedIntIteratorsSlow(m, n Value) Value {
	if c := TryComposeCountedIntIterators(m, n); c.Type != 0 {
		return c
	}
	return Func2(func(f, x Value) Value {
		return Apply2(m, Apply(n, f), x)
	})
}

// ComposeCountedIntIteratorsFast composes two iterators (\f x -> m (n f) x)
// with a zero-allocation fast path when both operands are nonnegative 31-bit
// counted iterators (so m*n < 2^62 cannot overflow int64).
func ComposeCountedIntIteratorsFast(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter && uint64(m.IntVal|n.IntVal) < (1<<31) {
		return Value{Type: TypeCountedIntIter, IntVal: m.IntVal * n.IntVal}
	}
	return ComposeCountedIntIteratorsSlow(m, n)
}

//go:noinline
func AddCountedIntIteratorsSlow(m, n Value) Value {
	if c := TryAddCountedIntIterators(m, n); c.Type != 0 {
		return c
	}
	return Func2(func(f, x Value) Value {
		return Apply2(m, f, Apply2(n, f, x))
	})
}

// AddCountedIntIteratorsFast adds two iterators (\f x -> m f (n f x)) with a
// zero-allocation fast path when both operands are nonnegative 62-bit counted
// iterators (so m+n cannot overflow int64).
func AddCountedIntIteratorsFast(m, n Value) Value {
	if m.Type == TypeCountedIntIter && n.Type == TypeCountedIntIter && uint64(m.IntVal|n.IntVal) < (1<<62) {
		return Value{Type: TypeCountedIntIter, IntVal: m.IntVal + n.IntVal}
	}
	return AddCountedIntIteratorsSlow(m, n)
}

//go:noinline
func SuccCountedIterOuterSlow(n Value) Value {
	if n.Type == TypeCountedIntIter && n.IntVal < math.MaxInt64 {
		return Value{Type: TypeCountedIntIter, IntVal: n.IntVal + 1}
	}
	return Func2(func(f, x Value) Value {
		return Apply(f, Apply2(n, f, x))
	})
}

//go:noinline
func SuccCountedIterInnerSlow(n Value) Value {
	if n.Type == TypeCountedIntIter && n.IntVal < math.MaxInt64 {
		return Value{Type: TypeCountedIntIter, IntVal: n.IntVal + 1}
	}
	return Func2(func(f, x Value) Value {
		return Apply2(n, f, Apply(f, x))
	})
}

// ComposeCountedIntIterators preserves exact counted-iteration metadata across
// higher-order iterator composition (\f x -> m (n f) x) by (f^b)^a = f^(a*b)
// whenever both operands are proven nonnegative counted iterators and a*b fits
// in int64. Any non-counted operand or overflow retains fallback untouched.
func ComposeCountedIntIterators(m, n, fallback Value) Value {
	if c := TryComposeCountedIntIterators(m, n); c.Type != 0 {
		return c
	}
	return fallback
}

func makeCountedIntPartial(count int64, fn Value) Value {
	if count > 0 {
		if inner, ok := FunctionData[countedIntPartial](fn); ok && inner.count >= 0 {
			if inner.count == 0 {
				count = 0
				fn = inner.inner
			} else if inner.count <= math.MaxInt64/count {
				count *= inner.count
				fn = inner.inner
			}
		}
	}
	if count > 0 && fn.Type == TypeIntAddFunc {
		return Value{Type: TypeIntAddFunc, IntVal: int64(int32(uint32(count) * uint32(fn.IntVal)))}
	}
	return WithFunctionData(
		Func(func(x Value) Value { return CountedIterApply(count, fn, x) }),
		countedIntPartial{count: count, inner: fn},
	)
}

// CountedIterApply evaluates callback^remaining(result) for remaining >= 0 on
// any Value type. Nested counted-iterator partial applications flatten by
// (g^m)^n(x) = g^(n*m)(x) when n*m fits in int64, preserving invocation order,
// side effects and panic points identically. Pure additive Int32 endomorphisms
// (TypeIntAddFunc) collapse in O(1) modulo-2^32 two's-complement arithmetic.
func CountedIterApply(remaining int64, callback Value, result Value) Value {
	if remaining == 0 {
		return result
	}
	for remaining > 0 {
		partial, ok := FunctionData[countedIntPartial](callback)
		if !ok || partial.count < 0 {
			break
		}
		if partial.count == 0 {
			return result
		}
		if partial.count > math.MaxInt64/remaining {
			break
		}
		remaining *= partial.count
		callback = partial.inner
	}
	if callback.Type == TypeIntAddFunc {
		return Int(int64(int32(uint32(result.IntVal) + uint32(remaining)*uint32(callback.IntVal))))
	}
	if native, ok := FunctionData[func(int64) int64](callback); ok {
		v := result.IntVal
		for ; remaining > 0; remaining-- {
			v = native(v)
		}
		return Int(v)
	}
	if callback.Type == TypeFunctionData && callback.UnsafePtr != nil {
		callback = (*functionData)(callback.UnsafePtr).function
	}
	if callback.Type == TypeFunc && callback.UnsafePtr != nil {
		fn := *(*func(Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		for ; remaining > 0; remaining-- {
			result = fn(result)
		}
		return result
	}
	if callback.Type == TypeFuncCapInt && callback.UnsafePtr != nil {
		fn := *(*func(int64, Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		capVal := callback.IntVal
		for ; remaining > 0; remaining-- {
			result = fn(capVal, result)
		}
		return result
	}
	for ; remaining > 0; remaining-- {
		result = Apply(callback, result)
	}
	return result
}

// CountedIntApply evaluates callback^remaining(result) for remaining >= 0.
// Nested counted-iterator partial applications flatten by (g^m)^n(x) = g^(n*m)(x)
// when n >= 0, m >= 0 and n*m fits in int64, preserving invocation order,
// side effects and panic points identically. Pure additive Int32 endomorphisms
// (TypeIntAddFunc) collapse exactly in modulo-2^32 two's-complement arithmetic.
func CountedIntApply(remaining int64, callback Value, result int64) int64 {
	if remaining == 0 {
		return result
	}
	for remaining > 0 {
		partial, ok := FunctionData[countedIntPartial](callback)
		if !ok || partial.count < 0 {
			break
		}
		if partial.count == 0 {
			return result
		}
		if partial.count > math.MaxInt64/remaining {
			break
		}
		remaining *= partial.count
		callback = partial.inner
	}
	if callback.Type == TypeIntAddFunc {
		return int64(int32(uint32(result) + uint32(remaining)*uint32(callback.IntVal)))
	}
	if native, ok := FunctionData[func(int64) int64](callback); ok {
		for ; remaining > 0; remaining-- {
			result = native(result)
		}
		return result
	}
	if callback.Type == TypeFunctionData && callback.UnsafePtr != nil {
		callback = (*functionData)(callback.UnsafePtr).function
	}
	if callback.Type == TypeFunc && callback.UnsafePtr != nil {
		fn := *(*func(Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		for ; remaining > 0; remaining-- {
			result = fn(Int(result)).IntVal
		}
		return result
	}
	if callback.Type == TypeFuncCapInt && callback.UnsafePtr != nil {
		fn := *(*func(int64, Value) Value)(unsafe.Pointer(&callback.UnsafePtr))
		capVal := callback.IntVal
		for ; remaining > 0; remaining-- {
			result = fn(capVal, Int(result)).IntVal
		}
		return result
	}
	for ; remaining > 0; remaining-- {
		result = Apply(callback, Int(result)).IntVal
	}
	return result
}
