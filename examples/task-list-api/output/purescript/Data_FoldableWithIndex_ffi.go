package purescript

import "gopurs/output/gopurs_runtime"

func Data_FoldableWithIndex_FoldlWithIndexImpl(f func(gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, z gopurs_runtime.Value, xs []gopurs_runtime.Value) gopurs_runtime.Value {
	acc := z
	for i, v := range xs {
		acc = f(gopurs_runtime.Int(int64(i)), acc, v)
	}
	return acc
}

func Data_FoldableWithIndex_FoldrWithIndexImpl(f func(gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, z gopurs_runtime.Value, xs []gopurs_runtime.Value) gopurs_runtime.Value {
	acc := z
	for i := len(xs) - 1; i >= 0; i-- {
		acc = f(gopurs_runtime.Int(int64(i)), xs[i], acc)
	}
	return acc
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_FoldableWithIndex_FoldlWithIndexImpl = // TAST: (ForAll [a, b] (Func [(Func [Int, (TypeVar b), (TypeVar a)] (TypeVar b)), (TypeVar b), (Array (TypeVar a))] (TypeVar b)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value, p0_1 gopurs_runtime.Value, p0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(arg0, p0_0, p0_1, p0_2)
	}
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[[]gopurs_runtime.Value](arg2)
	go_res := Data_FoldableWithIndex_FoldlWithIndexImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_FoldableWithIndex_FoldrWithIndexImpl = // TAST: (ForAll [a, b] (Func [(Func [Int, (TypeVar a), (TypeVar b)] (TypeVar b)), (TypeVar b), (Array (TypeVar a))] (TypeVar b)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value, p0_1 gopurs_runtime.Value, p0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(arg0, p0_0, p0_1, p0_2)
	}
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[[]gopurs_runtime.Value](arg2)
	go_res := Data_FoldableWithIndex_FoldrWithIndexImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
