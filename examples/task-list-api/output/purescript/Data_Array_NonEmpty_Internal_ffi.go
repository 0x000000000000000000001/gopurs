package purescript

import "gopurs/output/gopurs_runtime"

func Data_Array_NonEmpty_Internal_Foldr1Impl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		acc := xs[n-1]
		for i := n - 2; i >= 0; i-- {
			acc = gopurs_runtime.Apply2(f, xs[i], acc)
		}
		return acc
	}
	acc := gopurs_runtime.ArrayAccess(xsVal, n-1)
	for i := n - 2; i >= 0; i-- {
		acc = gopurs_runtime.Apply2(f, gopurs_runtime.ArrayAccess(xsVal, i), acc)
	}
	return acc
}

func Data_Array_NonEmpty_Internal_Foldl1Impl(f gopurs_runtime.Value, xsVal gopurs_runtime.Value) gopurs_runtime.Value {
	n := gopurs_runtime.ArrayLength(xsVal)
	if xsVal.Type == gopurs_runtime.TypeArray {
		xs := gopurs_runtime.ValueSlice(xsVal)
		acc := xs[0]
		for i := 1; i < n; i++ {
			acc = gopurs_runtime.Apply2(f, acc, xs[i])
		}
		return acc
	}
	acc := gopurs_runtime.ArrayAccess(xsVal, 0)
	for i := 1; i < n; i++ {
		acc = gopurs_runtime.Apply2(f, acc, gopurs_runtime.ArrayAccess(xsVal, i))
	}
	return acc
}

type listNode struct {
	head gopurs_runtime.Value
	tail *listNode
}

func Data_Array_NonEmpty_Internal_Traverse1Impl(apply gopurs_runtime.Value, mapFn gopurs_runtime.Value, f gopurs_runtime.Value, arrVal gopurs_runtime.Value) gopurs_runtime.Value {
	xs := gopurs_runtime.ArrayValues(arrVal)
	emptyList := &listNode{}

	consList := gopurs_runtime.Func2(func(x gopurs_runtime.Value, tail gopurs_runtime.Value) gopurs_runtime.Value {
		xsNode := gopurs_runtime.Unbox[*listNode](tail)
		return gopurs_runtime.Any(&listNode{head: x, tail: xsNode})
	})

	finalCell := gopurs_runtime.Func(func(head gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Any(&listNode{head: head, tail: emptyList})
	})

	listToArray := gopurs_runtime.Func(func(list gopurs_runtime.Value) gopurs_runtime.Value {
		var arr []gopurs_runtime.Value
		node := gopurs_runtime.Unbox[*listNode](list)
		for node != nil && node != emptyList {
			arr = append(arr, node.head)
			node = node.tail
		}
		return gopurs_runtime.Array(arr)
	})

	acc := gopurs_runtime.Apply2(mapFn, finalCell, gopurs_runtime.Apply(f, xs[len(xs)-1]))
	for i := len(xs) - 2; i >= 0; i-- {
		acc = gopurs_runtime.Apply2(apply, gopurs_runtime.Apply2(mapFn, consList, gopurs_runtime.Apply(f, xs[i])), acc)
	}
	return gopurs_runtime.Apply2(mapFn, listToArray, acc)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Array_NonEmpty_Internal_Foldl1Impl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Func [(TypeVar a), (TypeVar a)] (TypeVar a)), (Array (TypeVar a)), (TypeVar a)]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_NonEmpty_Internal_Foldl1Impl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_NonEmpty_Internal_Foldr1Impl = // TAST: (ForAll [a] (ADT ["Data","Function","Uncurried","Fn2"] [(Func [(TypeVar a), (TypeVar a)] (TypeVar a)), (Array (TypeVar a)), (TypeVar a)]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_NonEmpty_Internal_Foldr1Impl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Array_NonEmpty_Internal_Traverse1Impl = // TAST: (ForAll [m, a, b] (ADT ["Data","Function","Uncurried","Fn3"] [(ForAll [a', b'] (Func [(TypeApp (TypeVar m) [(Func [(TypeVar a')] (TypeVar b'))]), (TypeApp (TypeVar m) [(TypeVar a')])] (TypeApp (TypeVar m) [(TypeVar b')]))), (ForAll [a', b'] (Func [(Func [(TypeVar a')] (TypeVar b')), (TypeApp (TypeVar m) [(TypeVar a')])] (TypeApp (TypeVar m) [(TypeVar b')]))), (Func [(TypeVar a)] (TypeApp (TypeVar m) [(TypeVar b)])), (Func [(Array (TypeVar a))] (TypeApp (TypeVar m) [(Array (TypeVar b))]))]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Array_NonEmpty_Internal_Traverse1Impl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
