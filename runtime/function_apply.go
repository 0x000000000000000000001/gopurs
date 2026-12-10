package gopurs_runtime

import "unsafe"

func Apply6(f Value, arg1, arg2, arg3, arg4, arg5, arg6 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply6((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6)
	case TypeFunc6:
		return (*(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6)
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c, d) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c, d, e) })
	}
	return Apply(Apply5(f, arg1, arg2, arg3, arg4, arg5), arg6)
}

func Apply7(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply7((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	case TypeFunc7:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b, c) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b, c, d) })
	}
	return Apply(Apply6(f, arg1, arg2, arg3, arg4, arg5, arg6), arg7)
}

func Apply8(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply8((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	case TypeFunc8:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a, b) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a, b, c) })
	}
	return Apply(Apply7(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7), arg8)
}

func Apply9(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply9((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9)
	case TypeFunc9:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9)
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, a) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, a, b) })
	}
	return Apply(Apply8(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8), arg9)
}

func Apply10(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply10((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10)
	case TypeFunc10:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10)
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, a) })
	}
	return Apply(Apply9(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9), arg10)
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
