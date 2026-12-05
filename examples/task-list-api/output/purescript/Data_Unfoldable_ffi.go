package purescript

import "gopurs/output/gopurs_runtime"

func Data_Unfoldable_UnfoldrArrayImpl(isNothing gopurs_runtime.Value, fromJust gopurs_runtime.Value, fst gopurs_runtime.Value, snd gopurs_runtime.Value, f gopurs_runtime.Value, b gopurs_runtime.Value) gopurs_runtime.Value {
	var result []gopurs_runtime.Value
	value := b
	for {
		maybe := gopurs_runtime.Apply(f, value)
		if gopurs_runtime.Apply(isNothing, maybe).IntVal != 0 {
			break
		}
		tuple := gopurs_runtime.Apply(fromJust, maybe)
		result = append(result, gopurs_runtime.Apply(fst, tuple))
		value = gopurs_runtime.Apply(snd, tuple)
	}
	return gopurs_runtime.Array(result)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Unfoldable_UnfoldrArrayImpl = // TAST: (ForAll [a, b] (Func [(ForAll [x] (Func [(ADT ["Data","Maybe","Maybe"] [(TypeVar x)])] Boolean)), (ForAll [x] (Func [(ADT ["Data","Maybe","Maybe"] [(TypeVar x)])] (TypeVar x))), (ForAll [x, y] (Func [(ADT ["Data","Tuple","Tuple"] [(TypeVar x), (TypeVar y)])] (TypeVar x))), (ForAll [x, y] (Func [(ADT ["Data","Tuple","Tuple"] [(TypeVar x), (TypeVar y)])] (TypeVar y))), (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(ADT ["Data","Tuple","Tuple"] [(TypeVar a), (TypeVar b)])])), (TypeVar b)] (Array (TypeVar a))))
gopurs_runtime.Func6(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value, arg5 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_arg5 := arg5
	go_res := Data_Unfoldable_UnfoldrArrayImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4, go_arg5)
	return go_res
})
