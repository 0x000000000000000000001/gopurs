package purescript

import (
	"gopurs/output/gopurs_runtime"
)

func Foreign_Object__CopyST(m gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
	return func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.ObjectCopy(m)
	}
}

var Foreign_Object_Empty = gopurs_runtime.ObjectTableVal(nil)

func Foreign_Object_RunST(f func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	return f(gopurs_runtime.Value{})
}

func Foreign_Object__FmapObject(m0 gopurs_runtime.Value, f func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	src := gopurs_runtime.AsObjectMap(m0)
	dst := make(map[string]gopurs_runtime.Value, len(src))
	for k, v := range src {
		dst[k] = f(v)
	}
	return gopurs_runtime.ObjectMap(dst)
}

func Foreign_Object__MapWithKey(m0 gopurs_runtime.Value, f func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	src := gopurs_runtime.AsObjectMap(m0)
	dst := make(map[string]gopurs_runtime.Value, len(src))
	for k, v := range src {
		dst[k] = f(k)(v)
	}
	return gopurs_runtime.ObjectMap(dst)
}

func Foreign_Object__FoldM(bind func(gopurs_runtime.Value) func(func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value) func(func(gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) func(gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
	return func(f func(gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) func(gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
		return func(mz gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
			return func(mVal gopurs_runtime.Value) gopurs_runtime.Value {
				m := gopurs_runtime.AsObjectMap(mVal)
				acc := mz
				keys := gopurs_runtime.ObjectSortedKeys(m)
				for _, k := range keys {
					key := k
					val := m[key]
					acc = bind(acc)(func(z gopurs_runtime.Value) gopurs_runtime.Value {
						return f(z)(key)(val)
					})
				}
				return acc
			}
		}
	}
}

func Foreign_Object__FoldSCObject(mVal gopurs_runtime.Value, z gopurs_runtime.Value, f func(gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value, fromMaybe func(gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	m := gopurs_runtime.AsObjectMap(mVal)
	acc := z
	keys := gopurs_runtime.ObjectSortedKeys(m)
	sentinel := gopurs_runtime.Any(nil)
	for _, k := range keys {
		maybeR := f(acc)(k)(m[k])
		res := fromMaybe(sentinel)(maybeR)
		if res.Type == gopurs_runtime.TypeAny && res.UnsafePtr == nil {
			return acc
		}
		acc = res
	}
	return acc
}

func Foreign_Object_All(f func(string) func(gopurs_runtime.Value) bool) func(gopurs_runtime.Value) bool {
	return func(mVal gopurs_runtime.Value) bool {
		m := gopurs_runtime.AsObjectMap(mVal)
		for k, v := range m {
			if !f(k)(v) {
				return false
			}
		}
		return true
	}
}

func Foreign_Object_Size(m gopurs_runtime.Value) int64 {
	return gopurs_runtime.ObjectSize(m)
}

func Foreign_Object__Lookup(no gopurs_runtime.Value, yes func(gopurs_runtime.Value) gopurs_runtime.Value, k string, m gopurs_runtime.Value) gopurs_runtime.Value {
	if val, ok := gopurs_runtime.ObjectLookup(m, k); ok {
		return yes(val)
	}
	return no
}

func Foreign_Object__LookupST(no gopurs_runtime.Value, yes func(gopurs_runtime.Value) gopurs_runtime.Value, k string, m gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
	return func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		if val, ok := gopurs_runtime.ObjectLookup(m, k); ok {
			return yes(val)
		}
		return no
	}
}

func Foreign_Object_ToArrayWithKey(f func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) func(gopurs_runtime.Value) []gopurs_runtime.Value {
	return func(mVal gopurs_runtime.Value) []gopurs_runtime.Value {
		m := gopurs_runtime.AsObjectMap(mVal)
		keys := gopurs_runtime.ObjectSortedKeys(m)
		out := make([]gopurs_runtime.Value, len(keys))
		for i, k := range keys {
			out[i] = f(k)(m[k])
		}
		return out
	}
}

func Foreign_Object_Keys(mVal gopurs_runtime.Value) []string {
	if mVal.Type == gopurs_runtime.TypeObjectTable && mVal.UnsafePtr != nil {
		return gopurs_runtime.ObjectTableSortedKeys((*gopurs_runtime.ObjectTable)(mVal.UnsafePtr))
	}
	return gopurs_runtime.ObjectSortedKeys(gopurs_runtime.AsObjectMap(mVal))
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Foreign_Object__CopyST = // TAST: (ForAll [a, b, r] (Func [(TypeVar a)] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (TypeVar b)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Foreign_Object__CopyST(go_arg0)
	return gopurs_runtime.Func(go_res)
})
var _Gopurs_Foreign_Object__FmapObject = // TAST: (ForAll [a, b] (ADT ["Data","Function","Uncurried","Fn2"] [(ADT ["Foreign","Object","Object"] [(TypeVar a)]), (Func [(TypeVar a)] (TypeVar b)), (ADT ["Foreign","Object","Object"] [(TypeVar b)])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg1, p0_0)
	}
	go_res := Foreign_Object__FmapObject(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Foreign_Object__FoldM = // TAST: (ForAll [a, m, z] (Func [(Func [(TypeVar m), (Func [(TypeVar z)] (TypeVar m))] (TypeVar m)), (Func [(TypeVar z), String, (TypeVar a)] (TypeVar m)), (TypeVar m), (ADT ["Foreign","Object","Object"] [(TypeVar a)])] (TypeVar m)))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value) func(func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res0 := gopurs_runtime.Apply(arg0, p0_0)
		return func(p1_0 func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Func(p1_0))
		}
	}
	go_res := Foreign_Object__FoldM(go_arg0)
	return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res(func(p99_0 gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value {
			inner_res99 := gopurs_runtime.Apply(arg, p99_0)
			return func(p100_0 string) func(gopurs_runtime.Value) gopurs_runtime.Value {
				inner_res100 := gopurs_runtime.Apply(inner_res99, gopurs_runtime.Str(p100_0))
				return func(p101_0 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(inner_res100, p101_0)
				}
			}
		})
		return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
			inner_res := inner_res(arg)
			return gopurs_runtime.Func(inner_res)
		})
	})
})
var _Gopurs_Foreign_Object__FoldSCObject = // TAST: (ForAll [a, z] (ADT ["Data","Function","Uncurried","Fn4"] [(ADT ["Foreign","Object","Object"] [(TypeVar a)]), (TypeVar z), (Func [(TypeVar z), String, (TypeVar a)] (ADT ["Data","Maybe","Maybe"] [(TypeVar z)])), (ForAll [b] (Func [(TypeVar b), (ADT ["Data","Maybe","Maybe"] [(TypeVar b)])] (TypeVar b))), (TypeVar z)]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := func(p0_0 gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res0 := gopurs_runtime.Apply(arg2, p0_0)
		return func(p1_0 string) func(gopurs_runtime.Value) gopurs_runtime.Value {
			inner_res1 := gopurs_runtime.Apply(inner_res0, gopurs_runtime.Str(p1_0))
			return func(p2_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(inner_res1, p2_0)
			}
		}
	}
	go_arg3 := func(p0_0 gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res0 := gopurs_runtime.Apply(arg3, p0_0)
		return func(p1_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(inner_res0, p1_0)
		}
	}
	go_res := Foreign_Object__FoldSCObject(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Foreign_Object__Lookup = // TAST: (ForAll [a, z] (ADT ["Data","Function","Uncurried","Fn4"] [(TypeVar z), (Func [(TypeVar a)] (TypeVar z)), String, (ADT ["Foreign","Object","Object"] [(TypeVar a)]), (TypeVar z)]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg1, p0_0)
	}
	go_arg2 := gopurs_runtime.Unbox[string](arg2)
	go_arg3 := arg3
	go_res := Foreign_Object__Lookup(go_arg0, go_arg1, go_arg2, go_arg3)
	return go_res
})
var _Gopurs_Foreign_Object__LookupST = // TAST: (ForAll [a, r, z] (ADT ["Data","Function","Uncurried","Fn4"] [(TypeVar z), (Func [(TypeVar a)] (TypeVar z)), String, (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)]), (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (TypeVar z)])]))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg1, p0_0)
	}
	go_arg2 := gopurs_runtime.Unbox[string](arg2)
	go_arg3 := arg3
	go_res := Foreign_Object__LookupST(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Func(go_res)
})
var _Gopurs_Foreign_Object__MapWithKey = // TAST: (ForAll [a, b] (ADT ["Data","Function","Uncurried","Fn2"] [(ADT ["Foreign","Object","Object"] [(TypeVar a)]), (Func [String, (TypeVar a)] (TypeVar b)), (ADT ["Foreign","Object","Object"] [(TypeVar b)])]))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := func(p0_0 string) func(gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Str(p0_0))
		return func(p1_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(inner_res0, p1_0)
		}
	}
	go_res := Foreign_Object__MapWithKey(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Foreign_Object_All = // TAST: (ForAll [a] (Func [(Func [String, (TypeVar a)] Boolean), (ADT ["Foreign","Object","Object"] [(TypeVar a)])] Boolean))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 string) func(gopurs_runtime.Value) bool {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Str(p0_0))
		return func(p1_0 gopurs_runtime.Value) bool {
			inner_res1 := gopurs_runtime.Apply(inner_res0, p1_0)
			return gopurs_runtime.Unbox[bool](inner_res1)
		}
	}
	go_res := Foreign_Object_All(go_arg0)
	return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res(arg)
		return gopurs_runtime.Bool(inner_res)
	})
})
var _Gopurs_Foreign_Object_Empty = // TAST: (ForAll [a] (ADT ["Foreign","Object","Object"] [(TypeVar a)]))
gopurs_runtime.Box(Foreign_Object_Empty)
var _Gopurs_Foreign_Object_Keys = // TAST: (ForAll [a] (Func [(ADT ["Foreign","Object","Object"] [(TypeVar a)])] (Array String)))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Foreign_Object_Keys(go_arg0)
	return func() gopurs_runtime.Value {
		res_arr := make([]gopurs_runtime.Value, len(go_res))
		for i, v := range go_res {
			res_arr[i] = gopurs_runtime.Str(v)
		}
		return gopurs_runtime.Array(res_arr)
	}()
})
var _Gopurs_Foreign_Object_RunST = // TAST: (ForAll [a] (Func [(ForAll [r] (ADT ["Control","Monad","ST","Internal","ST"] [(TypeVar r), (ADT ["Foreign","Object","ST","STObject"] [(TypeVar r), (TypeVar a)])]))] (ADT ["Foreign","Object","Object"] [(TypeVar a)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(arg0, p0_0)
	}
	go_res := Foreign_Object_RunST(go_arg0)
	return go_res
})
var _Gopurs_Foreign_Object_Size = // TAST: (ForAll [a] (Func [(ADT ["Foreign","Object","Object"] [(TypeVar a)])] Int))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Foreign_Object_Size(go_arg0)
	return gopurs_runtime.Int(go_res)
})
var _Gopurs_Foreign_Object_ToArrayWithKey = // TAST: (ForAll [a, b] (Func [(Func [String, (TypeVar a)] (TypeVar b)), (ADT ["Foreign","Object","Object"] [(TypeVar a)])] (Array (TypeVar b))))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 string) func(gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Str(p0_0))
		return func(p1_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(inner_res0, p1_0)
		}
	}
	go_res := Foreign_Object_ToArrayWithKey(go_arg0)
	return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res(arg)
		return gopurs_runtime.Box(inner_res)
	})
})
