package purescript

import "gopurs/output/gopurs_runtime"

func Data_Array_ST_NewImpl(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayNew()
}

func Data_Array_ST_PeekImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, i int64, arr gopurs_runtime.Value) gopurs_runtime.Value {
	if v, ok := gopurs_runtime.STArrayPeek(arr, i); ok {
		return just(v)
	}
	return nothing
}

func Data_Array_ST_PokeImpl(i int64, a gopurs_runtime.Value, arr gopurs_runtime.Value) bool {
	return gopurs_runtime.STArrayPoke(arr, i, a)
}

func Data_Array_ST_LengthImpl(arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayLength(arr)
}

func Data_Array_ST_PopImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, arr gopurs_runtime.Value) gopurs_runtime.Value {
	if v, ok := gopurs_runtime.STArrayPop(arr); ok {
		return just(v)
	}
	return nothing
}

func Data_Array_ST_PushAllImpl(xs gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayPushAll(xs, arr)
}

func Data_Array_ST_PushImpl(x gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayPush(arr, x)
}

func Data_Array_ST_ShiftImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, arr gopurs_runtime.Value) gopurs_runtime.Value {
	if v, ok := gopurs_runtime.STArrayShift(arr); ok {
		return just(v)
	}
	return nothing
}

func Data_Array_ST_UnshiftAllImpl(xs gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayUnshiftAll(xs, arr)
}

func Data_Array_ST_UnshiftImpl(x gopurs_runtime.Value, arr gopurs_runtime.Value) int64 {
	return gopurs_runtime.STArrayUnshift(arr, x)
}

func Data_Array_ST_SpliceImpl(start int64, count int64, xs gopurs_runtime.Value, arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArraySplice(start, count, xs, arr)
}

func Data_Array_ST_UnsafeFreezeImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayUnsafeFreeze(arr)
}

func Data_Array_ST_UnsafeThawImpl(xs gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayUnsafeThaw(xs)
}

func Data_Array_ST_FreezeImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayFreeze(arr)
}

func Data_Array_ST_ThawImpl(xs gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayThaw(xs)
}

func Data_Array_ST_CloneImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayClone(arr)
}

func Data_Array_ST_SortByImpl(f func(gopurs_runtime.Value, gopurs_runtime.Value) gopurs_runtime.Value, toInt func(gopurs_runtime.Value) int64, arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArraySortBy(f, toInt, arr)
}

func Data_Array_ST_ToAssocArrayImpl(arr gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.STArrayToAssocArray(arr)
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Array_ST_CloneImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)])]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_CloneImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_FreezeImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (Array (TypeVar a))]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_FreezeImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_LengthImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), Int]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_LengthImpl(go_arg0)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Data_Array_ST_NewImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar h), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)])]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_NewImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_PeekImpl = // TAST: (ForAll [h, a, r] (ADT ["Control","Monad","ST","Uncurried","STFn4"] [(Func [(TypeVar a)] (TypeVar r)), (TypeVar r), Int, (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (TypeVar r)]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg0, p0_0)
	}
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[int64](arg2)
	go_arg3 := arg3
	go_res := Data_Array_ST_PeekImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array_ST_PokeImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn3"] [Int, (TypeVar a), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), Boolean]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_ST_PokeImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Bool(go_res)
})
var _Gopurs_Data_Array_ST_PopImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn3"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg0, p0_0)
	}
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_ST_PopImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_ST_PushAllImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn2"] [(Array (TypeVar a)), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), Int]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_ST_PushAllImpl(go_arg0, go_arg1)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Data_Array_ST_PushImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn2"] [(TypeVar a), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), Int]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_ST_PushImpl(go_arg0, go_arg1)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Data_Array_ST_ShiftImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn3"] [(ForAll [b] (Func [(TypeVar b)] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)]))), (ForAll [b] (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg0, p0_0)
	}
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Array_ST_ShiftImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_ST_SortByImpl = // TAST: (ForAll [a, h] (ADT ["Control","Monad","ST","Uncurried","STFn3"] [(Func [(TypeVar a), (TypeVar a)] (ADT ["Data","Ordering","Ordering"] [])), (Func [(ADT ["Data","Ordering","Ordering"] [])] Int), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)])]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value, p0_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(arg0, p0_0, p0_1)
	}
	go_arg1 := func(p0_0 gopurs_runtime.Value) int64 {
		inner_res0 := gopurs_runtime.Apply(arg1, p0_0)
		return gopurs_runtime.Unbox[int64](inner_res0)
	}
	go_arg2 := arg2
	go_res := Data_Array_ST_SortByImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Array_ST_SpliceImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn4"] [Int, Int, (Array (TypeVar a)), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (Array (TypeVar a))]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[int64](arg0)
	go_arg1 := gopurs_runtime.Unbox[int64](arg1)
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Array_ST_SpliceImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Data_Array_ST_ThawImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(Array (TypeVar a)), (TypeVar h), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)])]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_ThawImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_ToAssocArrayImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (Array (Record (Row [value: (TypeVar a), index: Int] Empty)))]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_ToAssocArrayImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_UnsafeFreezeImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), (Array (TypeVar a))]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_UnsafeFreezeImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_UnsafeThawImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn1"] [(Array (TypeVar a)), (TypeVar h), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)])]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Array_ST_UnsafeThawImpl(go_arg0)
	return go_res
})
var _Gopurs_Data_Array_ST_UnshiftAllImpl = // TAST: (ForAll [h, a] (ADT ["Control","Monad","ST","Uncurried","STFn2"] [(Array (TypeVar a)), (ADT ["Data","Array","ST","STArray"] [(TypeVar h), (TypeVar a)]), (TypeVar h), Int]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Array_ST_UnshiftAllImpl(go_arg0, go_arg1)
	return gopurs_runtime.Int(go_res)
})
