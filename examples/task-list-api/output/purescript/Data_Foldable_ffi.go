package purescript

import "gopurs/output/gopurs_runtime"

func Data_Foldable_FoldrArray(f gopurs_runtime.Value, init gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	acc := init
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := n - 1; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, xs[i], acc)
		}
	} else {
		for i := n - 1; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), acc)
		}
	}
	return acc
}

func Data_Foldable_FoldlArray(f gopurs_runtime.Value, init gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	acc := init
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		for i := 0; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, xs[i])
		}
	} else {
		for i := 0; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, gopurs_runtime.ArrayAccess(xsVal, i))
		}
	}
	return acc
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Foldable_FoldlArray = // TAST: (ForAll [a, b] (Func [(Func [(TypeVar b), (TypeVar a)] (TypeVar b)), (TypeVar b), (Array (TypeVar a))] (TypeVar b)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Foldable_FoldlArray(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Foldable_FoldrArray = // TAST: (ForAll [a, b] (Func [(Func [(TypeVar a), (TypeVar b)] (TypeVar b)), (TypeVar b), (Array (TypeVar a))] (TypeVar b)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Foldable_FoldrArray(go_arg0, go_arg1, go_arg2)
	return go_res
})
