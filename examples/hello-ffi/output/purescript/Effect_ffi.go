package purescript

import "gopurs/output/gopurs_runtime"

var effectUnit = gopurs_runtime.Value{}

func Effect_PureE(a gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	return a
}

func Effect_BindE(a gopurs_runtime.Value, f gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	resA := gopurs_runtime.Apply(a, effectUnit)
	return gopurs_runtime.Apply2(f, resA, effectUnit)
}

func Effect_UntilE(f gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	for !gopurs_runtime.Apply(f, effectUnit).BoolVal() {
	}
	return effectUnit
}

func Effect_WhileE(f gopurs_runtime.Value, a gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	for gopurs_runtime.Apply(f, effectUnit).BoolVal() {
		gopurs_runtime.Apply(a, effectUnit)
	}
	return effectUnit
}

func Effect_ForE(lo int64, hi int64, f gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	for i := lo; i < hi; i++ {
		gopurs_runtime.Apply2(f, gopurs_runtime.Int(i), effectUnit)
	}
	return effectUnit
}

func Effect_ForeachE(as gopurs_runtime.Value, f gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	if as.Type == gopurs_runtime.TypeInt32Array {
		for _, item := range gopurs_runtime.Int32Slice(as) {
			gopurs_runtime.Apply2(f, gopurs_runtime.Int(int64(item)), effectUnit)
		}
		return effectUnit
	}
	if as.Type == gopurs_runtime.TypeIntArray {
		for _, item := range gopurs_runtime.Int64Slice(as) {
			gopurs_runtime.Apply2(f, gopurs_runtime.Int(item), effectUnit)
		}
		return effectUnit
	}
	n := gopurs_runtime.ArrayLength(as)
	for i := 0; i < n; i++ {
		gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(as, i), effectUnit)
	}
	return effectUnit
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Effect_BindE = // TAST: (ForAll [a, b] (Func [(ADT ["Effect","Effect"] [(TypeVar a)]), (Func [(TypeVar a)] (ADT ["Effect","Effect"] [(TypeVar b)]))] (ADT ["Effect","Effect"] [(TypeVar b)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Effect_BindE(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Effect_ForE = // TAST: (Func [Int, Int, (Func [Int] (ADT ["Effect","Effect"] [Unit]))] (ADT ["Effect","Effect"] [Unit]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Effect_ForE(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Effect_ForeachE = // TAST: (ForAll [a] (Func [(Array (TypeVar a)), (Func [(TypeVar a)] (ADT ["Effect","Effect"] [Unit]))] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Effect_ForeachE(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Effect_PureE = // TAST: (ForAll [a] (Func [(TypeVar a)] (ADT ["Effect","Effect"] [(TypeVar a)])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Effect_PureE(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Effect_UntilE = // TAST: (Func [(ADT ["Effect","Effect"] [Boolean])] (ADT ["Effect","Effect"] [Unit]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Effect_UntilE(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Effect_WhileE = // TAST: (ForAll [a] (Func [(ADT ["Effect","Effect"] [Boolean]), (ADT ["Effect","Effect"] [(TypeVar a)])] (ADT ["Effect","Effect"] [Unit])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Effect_WhileE(go_arg0, go_arg1, go_arg2)
	return go_res
})
