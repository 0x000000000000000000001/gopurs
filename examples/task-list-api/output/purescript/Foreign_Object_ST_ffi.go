package purescript

import "gopurs/output/gopurs_runtime"

func Foreign_Object_ST_NewImpl(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.ObjectMap(make(map[string]gopurs_runtime.Value))
}

func Foreign_Object_ST_PeekImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, k string, m gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	if val, ok := gopurs_runtime.ObjectLookup(m, k); ok {
		return just(val)
	}
	return nothing
}

func Foreign_Object_ST_Poke(k string, v gopurs_runtime.Value, m gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	mp := gopurs_runtime.AsObjectMap(m)
	mp[k] = v
	return m
}

func Foreign_Object_ST_DeleteImpl(k string, m gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	mp := gopurs_runtime.AsObjectMap(m)
	delete(mp, k)
	return m
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Foreign_Object_ST_DeleteImpl = // TAST: (ForAll [a, r] (Func [String, (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Foreign_Object_ST_DeleteImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Foreign_Object_ST_NewImpl = // TAST: (ForAll [a, r] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])]))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Foreign_Object_ST_NewImpl(go_arg0)
	return go_res
})
var _Gopurs_Foreign_Object_ST_PeekImpl = // TAST: (ForAll [a, b, r] (Func [(Func [(TypeVar a)] (TypeVar b)), (TypeVar b), String, (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (TypeVar b)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg0, p0_0)
	}
	go_arg1 := arg1
	go_arg2 := gopurs_runtime.Unbox[string](arg2)
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Foreign_Object_ST_PeekImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return go_res
})
var _Gopurs_Foreign_Object_ST_Poke = // TAST: (ForAll [a, r] (Func [String, (TypeVar a), (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Foreign_Object_ST_Poke(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
