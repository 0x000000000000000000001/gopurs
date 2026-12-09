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
	function Value
	data     any
}

func WithFunctionData(function Value, data any) Value {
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
	return Value{Type: TypeFunctionData, UnsafePtr: unsafe.Pointer(&functionData{function, data})}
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
		data, ok := (*functionData)(function.UnsafePtr).data.(T)
		return data, ok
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

func Apply(f Value, arg Value) Value {
	if f.Type == TypeFunc && f.UnsafePtr != nil {
		return (*(*func(Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg)
	}
	if f.Type == TypeFuncCapInt && f.UnsafePtr != nil {
		return (*(*func(int64, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(f.IntVal, arg)
	}
	return applySlow(f, arg)
}

//go:noinline
func applySlow(f Value, arg Value) Value {
	switch f.Type {
	case TypeIntAddFunc:
		return Int(IntAdd(arg.IntVal, f.IntVal))
	case TypeIntFnChain:
		buf := (*intFnChainBuf)(f.UnsafePtr)
		x := arg.IntVal
		for _, fn := range buf.fns[:f.IntVal] {
			x = fn(x)
		}
		return Int(x)
	case TypeCountedIntIter:
		return makeCountedIntPartial(f.IntVal, arg)
	}
	if f.UnsafePtr == nil {
		panic("PANIC in Apply: f.Type = " + rtItoa(int64(f.Type)) + ", f.UnsafePtr is nil")
	}
	switch f.Type {
	case TypeFunctionData:
		fd := (*functionData)(f.UnsafePtr)
		if iter, ok := fd.data.(countedIntIter); ok && iter.count >= 0 {
			return makeCountedIntPartial(iter.count, arg)
		}
		f = fd.function
		if f.Type == TypeFuncCapInt && f.UnsafePtr != nil {
			return (*(*func(int64, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(f.IntVal, arg)
		}
		if f.Type != TypeFunc || f.UnsafePtr == nil {
			return Apply(f, arg)
		}
		fallthrough
	case TypeFunc:
		return (*(*func(Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg)
	case TypeFuncCapInt:
		return (*(*func(int64, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(f.IntVal, arg)
	case TypeFunc2:
		fn := *(*func(Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg, a) })
	case TypeFunc3:
		fn := *(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg, a, b) })
	case TypeFunc4:
		fn := *(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg, a, b, c) })
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg, a, b, c, d) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg, a, b, c, d, e) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg, a, b, c, d, e, f) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg, a, b, c, d, e, f, g) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func8(func(a, b, c, d, e, f, g, h Value) Value { return fn(arg, a, b, c, d, e, f, g, h) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func9(func(a, b, c, d, e, f, g, h, i Value) Value { return fn(arg, a, b, c, d, e, f, g, h, i) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func10(func(a, b, c, d, e, f, g, h, i, j Value) Value { return fn(arg, a, b, c, d, e, f, g, h, i, j) })
	case TypeLazy, TypeLazyStep, TypeLazyInt, TypeLazyFloat, TypeLazyBool, TypeLazyString:
		return LazyForce(f)
	default:
		panic("Attempted to apply a non-function")
	}
}

// ApplyN invokes saturated functions directly and captures partial arguments once.
// A smaller arity falls back to sequential application so curried functions and
// overapplication keep their evaluation order.
func Apply2(f Value, arg1, arg2 Value) Value {
	if f.Type == TypeFunc2 && f.UnsafePtr != nil {
		return (*(*func(Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2)
	}
	return apply2Slow(f, arg1, arg2)
}

//go:noinline
func apply2Slow(f Value, arg1, arg2 Value) Value {
	switch f.Type {
	case TypeCountedIntIter:
		if f.IntVal == 0 {
			return arg2
		}
		if arg1.Type == TypeIntAddFunc {
			return Int(int64(int32(uint32(arg2.IntVal) + uint32(f.IntVal)*uint32(arg1.IntVal))))
		}
		return CountedIterApply(f.IntVal, arg1, arg2)
	case TypeFunctionData:
		fd := (*functionData)(f.UnsafePtr)
		if iter, ok := fd.data.(countedIntIter); ok && iter.count >= 0 {
			return CountedIterApply(iter.count, arg1, arg2)
		}
		return Apply2(fd.function, arg1, arg2)
	case TypeFunc2:
		return (*(*func(Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2)
	case TypeFunc3:
		fn := *(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, a) })
	case TypeFunc4:
		fn := *(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, a, b) })
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, a, b, c) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, a, b, c, d) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, a, b, c, d, e) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, a, b, c, d, e, f) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg1, arg2, a, b, c, d, e, f, g) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func8(func(a, b, c, d, e, f, g, h Value) Value { return fn(arg1, arg2, a, b, c, d, e, f, g, h) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func9(func(a, b, c, d, e, f, g, h, i Value) Value { return fn(arg1, arg2, a, b, c, d, e, f, g, h, i) })
	}
	return Apply(Apply(f, arg1), arg2)
}

func Apply3(f Value, arg1, arg2, arg3 Value) Value {
	if f.Type == TypeFunc3 && f.UnsafePtr != nil {
		return (*(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3)
	}
	return apply3Slow(f, arg1, arg2, arg3)
}

//go:noinline
func apply3Slow(f Value, arg1, arg2, arg3 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply3((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3)
	case TypeFunc3:
		return (*(*func(Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3)
	case TypeFunc4:
		fn := *(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, a) })
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, a, b) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, a, b, c) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, a, b, c, d) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e, f) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e, f, g) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func8(func(a, b, c, d, e, f, g, h Value) Value { return fn(arg1, arg2, arg3, a, b, c, d, e, f, g, h) })
	}
	return Apply(Apply2(f, arg1, arg2), arg3)
}

func Apply4(f Value, arg1, arg2, arg3, arg4 Value) Value {
	if f.Type == TypeFunc4 && f.UnsafePtr != nil {
		return (*(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4)
	}
	return apply4Slow(f, arg1, arg2, arg3, arg4)
}

//go:noinline
func apply4Slow(f Value, arg1, arg2, arg3, arg4 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply4((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4)
	case TypeFunc4:
		return (*(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4)
	case TypeFunc5:
		fn := *(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, a) })
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, a, b) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d, e) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d, e, f) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func7(func(a, b, c, d, e, f, g Value) Value { return fn(arg1, arg2, arg3, arg4, a, b, c, d, e, f, g) })
	}
	return Apply(Apply3(f, arg1, arg2, arg3), arg4)
}

func Apply5(f Value, arg1, arg2, arg3, arg4, arg5 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply5((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5)
	case TypeFunc5:
		return (*(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5)
	case TypeFunc6:
		fn := *(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a) })
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c, d) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c, d, e) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func6(func(a, b, c, d, e, f Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, a, b, c, d, e, f) })
	}
	return Apply(Apply4(f, arg1, arg2, arg3, arg4), arg5)
}

func ArrayAccess(arr Value, index int) Value {
	if arr.Type == TypeArray {
		return ValueSlice(arr)[index]
	}
	if arr.Type == TypeInt32Array {
		return Int(int64(Int32Slice(arr)[index]))
	}
	if arr.Type == TypeIntArray {
		return Int(Int64Slice(arr)[index])
	}
	if arr.Type == TypeStringArray {
		return Str(StringSlice(arr)[index])
	}
	if arr.Type == TypeFloatArray {
		return Float(Float64Slice(arr)[index])
	}
	if arr.Type == TypeTypedArray {
		return (*(*typedArrayOps)(arr.UnsafePtr)).get(index)
	}
	return ValueSlice(arr)[index]
}

func ArrayLength(arr Value) int {
	if arr.Type == TypeArray {
		if arr.UnsafePtr == nil {
			return 0
		}
		return len(*(*[]Value)(arr.UnsafePtr))
	}
	return int(arr.IntVal)
}

//go:noinline
func SumIntArraySlow(input Value, result int64) int64 {
	if input.Type == TypeIntArray {
		items := Int64Slice(input)
		if len(items) < 8 {
			for _, v := range items {
				result = IntAdd(result, v)
			}
			return result
		}
		var a0, a1, a2, a3, a4, a5, a6, a7 int64
		i := 0
		for ; i <= len(items)-8; i += 8 {
			c := items[i : i+8]
			a0 += c[0]
			a1 += c[1]
			a2 += c[2]
			a3 += c[3]
			a4 += c[4]
			a5 += c[5]
			a6 += c[6]
			a7 += c[7]
		}
		for ; i < len(items); i++ {
			a0 += items[i]
		}
		return int64(int32((((result + a0) + (a1 + a2)) + ((a3 + a4) + (a5 + a6))) + a7))
	}
	items := ValueSlice(input)
	if len(items) < 8 {
		for _, v := range items {
			result = IntAdd(result, v.IntVal)
		}
		return result
	}
	var a0, a1, a2, a3, a4, a5, a6, a7 int64
	i := 0
	for ; i <= len(items)-8; i += 8 {
		c := items[i : i+8]
		a0 += c[0].IntVal
		a1 += c[1].IntVal
		a2 += c[2].IntVal
		a3 += c[3].IntVal
		a4 += c[4].IntVal
		a5 += c[5].IntVal
		a6 += c[6].IntVal
		a7 += c[7].IntVal
	}
	for ; i < len(items); i++ {
		a0 += items[i].IntVal
	}
	return int64(int32((((result + a0) + (a1 + a2)) + ((a3 + a4) + (a5 + a6))) + a7))
}

func Any(v any) Value {
	switch val := v.(type) {
	case Value:
		return val
	case foreignUndefined:
		return Value{}
	}
	ptr := new(any)
	*ptr = v
	return Value{Type: TypeAny, UnsafePtr: unsafe.Pointer(ptr)}
}

func UncurriedApp2(fn Value, a, b Value) Value {
	if fn.Type == TypeFunc2 {
		return (*(*func(Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b)
	}
	return uncurriedApp2Slow(fn, a, b)
}

//go:noinline
func uncurriedApp2Slow(fn Value, a, b Value) Value {
	if fn.Type == TypeFunctionData || fn.Type == TypeCountedIntIter {
		return Apply2(fn, a, b)
	}
	return Apply(Apply(fn, a), b)
}

func UncurriedApp3(fn Value, a, b, c Value) Value {
	if fn.Type == TypeFunc3 {
		return (*(*func(Value, Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b, c)
	}
	return uncurriedApp3Slow(fn, a, b, c)
}

//go:noinline
func uncurriedApp3Slow(fn Value, a, b, c Value) Value {
	if fn.Type == TypeFunctionData {
		return Apply3(fn, a, b, c)
	}
	return Apply(Apply(Apply(fn, a), b), c)
}

func UncurriedApp4(fn Value, a, b, c, d Value) Value {
	if fn.Type == TypeFunc4 {
		return (*(*func(Value, Value, Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b, c, d)
	}
	return uncurriedApp4Slow(fn, a, b, c, d)
}

//go:noinline
func uncurriedApp4Slow(fn Value, a, b, c, d Value) Value {
	if fn.Type == TypeFunctionData {
		return Apply4(fn, a, b, c, d)
	}
	return Apply(Apply(Apply(Apply(fn, a), b), c), d)
}

func UncurriedApp5(fn Value, a, b, c, d, e Value) Value {
	if fn.Type == TypeFunc5 {
		return (*(*func(Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&fn.UnsafePtr)))(a, b, c, d, e)
	}
	return uncurriedApp5Slow(fn, a, b, c, d, e)
}

//go:noinline
func uncurriedApp5Slow(fn Value, a, b, c, d, e Value) Value {
	if fn.Type == TypeFunctionData {
		return Apply5(fn, a, b, c, d, e)
	}
	return Apply(Apply(Apply(Apply(Apply(fn, a), b), c), d), e)
}

func UncurriedApp6(fn Value, a, b, c, d, e, f Value) Value {
	return Apply6(fn, a, b, c, d, e, f)
}

func UncurriedApp7(fn Value, a, b, c, d, e, f, g Value) Value {
	return Apply7(fn, a, b, c, d, e, f, g)
}

func UncurriedApp8(fn Value, a, b, c, d, e, f, g, h Value) Value {
	return Apply8(fn, a, b, c, d, e, f, g, h)
}

func UncurriedApp9(fn Value, a, b, c, d, e, f, g, h, i Value) Value {
	return Apply9(fn, a, b, c, d, e, f, g, h, i)
}

func UncurriedApp10(fn Value, a, b, c, d, e, f, g, h, i, j Value) Value {
	return Apply10(fn, a, b, c, d, e, f, g, h, i, j)
}

func UncurriedApp(fn Value, args ...Value) Value {
	// Zero-argument closures use the same ignored-Unit wrapper as Box and Wrap0.
	if len(args) == 0 {
		return Apply(fn, Value{})
	}
	res := fn
	for _, arg := range args {
		res = Apply(res, arg)
	}
	return res
}

func Unbox[T any](v any) T {
	if res, ok := v.(T); ok {
		return res
	}

	val, isValue := v.(Value)
	if !isValue {
		var t any = *new(T)
		// If T is any, we can just return v
		switch t.(type) {
		case any:
			return any(v).(T)
		}
		panic("Cannot unbox non-Value into T")
	}

	var t any = *new(T)
	switch t.(type) {
	case int32:
		if val.Type == TypeAny && val.UnsafePtr != nil {
			if value, ok := (*(*any)(val.UnsafePtr)).(int32); ok {
				return any(value).(T)
			}
		}
		return any(int32(Unbox[int64](val))).(T)
	case int64:
		if val.Type == TypeFloat {
			return any(int64(math.Float64frombits(uint64(val.IntVal)))).(T)
		}
		if val.Type == TypeAny {
			if ptr := val.UnsafePtr; ptr != nil {
				v := *(*any)(ptr)
				if f, ok := v.(float64); ok {
					return any(int64(f)).(T)
				}
				if i, ok := v.(int); ok {
					return any(int64(i)).(T)
				}
				if i, ok := v.(int64); ok {
					return any(i).(T)
				}
			}
			return any(int64(0)).(T)
		}
		return any(val.IntVal).(T)
	case int:
		if val.Type == TypeFloat {
			return any(int(math.Float64frombits(uint64(val.IntVal)))).(T)
		}
		if val.Type == TypeAny {
			if ptr := val.UnsafePtr; ptr != nil {
				v := *(*any)(ptr)
				if f, ok := v.(float64); ok {
					return any(int(f)).(T)
				}
				if i, ok := v.(int); ok {
					return any(i).(T)
				}
				if i, ok := v.(int64); ok {
					return any(int(i)).(T)
				}
			}
			return any(0).(T)
		}
		return any(int(val.IntVal)).(T)
	case string:
		return any(StrValue(val)).(T)
	case float64:
		if val.Type == TypeInt {
			return any(float64(val.IntVal)).(T)
		}
		if val.Type == TypeAny {
			if ptr := val.UnsafePtr; ptr != nil {
				v := *(*any)(ptr)
				if f, ok := v.(float64); ok {
					return any(f).(T)
				}
				if i, ok := v.(int); ok {
					return any(float64(i)).(T)
				}
				if i, ok := v.(int64); ok {
					return any(float64(i)).(T)
				}
			}
			return any(float64(0)).(T)
		}
		return any(math.Float64frombits(uint64(val.IntVal))).(T)
	case bool:
		return any(val.IntVal == 1).(T)
	case Value:
		return any(val).(T)
	case map[string]any, []Value, []int64, []float64, []string, []any, func(any) any:
		return unboxCompositeSlow(val, t).(T)
	default:
		if val.Type == TypeAny {
			return (*(*any)(val.UnsafePtr)).(T)
		}
		return *(*T)(val.UnsafePtr)
	}
}
