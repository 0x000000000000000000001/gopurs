package gopurs_runtime

import "unsafe"

type ConstructorData []Value

func Constructor(tag string, args []Value) Value {
	ptr := unsafe.Pointer(nil)
	if len(args) > 0 {
		ptr = unsafe.Pointer(&args[0])
	}
	return Value{Type: TypeConstructor, UnsafePtr: ptr}
}

type ConstructorData0 struct{}

func Constructor0(tag string) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData0{})}
}

type ConstructorData1 struct{ V0 Value }

func Constructor1(tag string, v0 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData1{v0})}
}

type ConstructorData2 struct{ V0, V1 Value }

func Constructor2(tag string, v0, v1 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData2{v0, v1})}
}

type ConstructorData3 struct{ V0, V1, V2 Value }

func Constructor3(tag string, v0, v1, v2 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData3{v0, v1, v2})}
}

type ConstructorData4 struct{ V0, V1, V2, V3 Value }

func Constructor4(tag string, v0, v1, v2, v3 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData4{v0, v1, v2, v3})}
}

type ConstructorData5 struct{ V0, V1, V2, V3, V4 Value }

func Constructor5(tag string, v0, v1, v2, v3, v4 Value) Value {
	return Value{Type: TypeConstructor, UnsafePtr: unsafe.Pointer(&ConstructorData5{v0, v1, v2, v3, v4})}
}

var EscapeSink any

var escapeAlwaysFalse bool

func forceEscape(f any) {
	// As in Go's internal/abi.Escape, a variable (not a constant) keeps the
	// global store visible to escape analysis without executing it. Never set
	// escapeAlwaysFalse: closures must escape without a shared write or lock.
	if escapeAlwaysFalse {
		EscapeSink = f
	}
}

// Function with 1 arg (curried)
func Func(f func(Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

// FuncCapInt constructs a 1-arg Value function carrying one int64 capture in
// Value.IntVal. When passed a non-capturing top-level Go function, this
// allocates zero heap memory.
func FuncCapInt(f func(int64, Value) Value, cap int64) Value {
	forceEscape(f)
	return Value{Type: TypeFuncCapInt, IntVal: cap, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

// FuncCapIntPtr returns the stable Go funcval pointer for a top-level
// scalar-capture function so interpreter loops can directly dispatch known
// targets via `k.Type == TypeFuncCapInt && k.UnsafePtr == ptr` with an exact
// `Apply` fallback for any external or dynamic closure.
func FuncCapIntPtr(f func(int64, Value) Value) unsafe.Pointer {
	forceEscape(f)
	return *(*unsafe.Pointer)(unsafe.Pointer(&f))
}

// FuncPtr returns the stable Go funcval pointer for a unary Value function.
func FuncPtr(f func(Value) Value) unsafe.Pointer {
	forceEscape(f)
	return *(*unsafe.Pointer)(unsafe.Pointer(&f))
}

// FuncCapInt2 constructs a 1-arg Value function carrying two int64 captures.
// When both values fit in signed int32 (all canonical PureScript Ints), they
// are packed into Value.IntVal with zero heap allocations; wider 64-bit values
// fall back to an ordinary Go closure invoking wide(c1, c2, arg).
func FuncCapInt2(packed func(int64, Value) Value, wide func(int64, int64, Value) Value, c1, c2 int64) Value {
	if (uint64(c1+(1<<31))|uint64(c2+(1<<31)))>>32 == 0 {
		forceEscape(packed)
		return Value{
			Type:      TypeFuncCapInt,
			IntVal:    int64(uint64(uint32(c1)) | (uint64(uint32(c2)) << 32)),
			UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&packed)),
		}
	}
	return funcCapInt2Slow(wide, c1, c2)
}

//go:noinline
func funcCapInt2Slow(wide func(int64, int64, Value) Value, c1, c2 int64) Value {
	return Func(func(arg Value) Value { return wide(c1, c2, arg) })
}

// Function constructors
func Func2(f func(Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc2, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func3(f func(Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc3, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func4(f func(Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc4, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func5(f func(Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc5, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func6(f func(Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc6, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func7(f func(Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc7, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func8(f func(Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc8, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func9(f func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc9, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func10(f func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc10, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func Func11(f func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value) Value {
	forceEscape(f)
	return Value{Type: TypeFunc11, UnsafePtr: *(*unsafe.Pointer)(unsafe.Pointer(&f))}
}

func FuncAny(f any) Value {
	ptr := new(any)
	*ptr = f
	return Value{Type: TypeFunc, UnsafePtr: unsafe.Pointer(ptr)}
}
