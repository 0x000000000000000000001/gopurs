package purescript

import "gopurs/output/gopurs_runtime"

type CompareFn func(a, b interface{}) int

type Item struct {
	Key   interface{}
	Value interface{}
}

type BTree struct {
	raw     *gopurs_runtime.OrdMap
	compare CompareFn
}

type anyValuer interface {
	AnyVal() any
}

func toMapVal(x interface{}) gopurs_runtime.Value {
	if v, ok := x.(gopurs_runtime.Value); ok {
		return v
	}
	return gopurs_runtime.Any(x)
}

func fromMapVal(v gopurs_runtime.Value) interface{} {
	if v.Type == gopurs_runtime.TypeAny {
		return v.PtrVal()
	}
	return v
}

func wrapCompare(cmp CompareFn) func(gopurs_runtime.Value, gopurs_runtime.Value) int {
	return func(a, b gopurs_runtime.Value) int {
		return cmp(fromMapVal(a), fromMapVal(b))
	}
}

func asOrdMap(m interface{}) *gopurs_runtime.OrdMap {
	switch v := m.(type) {
	case gopurs_runtime.Value:
		if v.Type == gopurs_runtime.TypeOrdMap {
			return gopurs_runtime.AsOrdMap(v)
		}
		if v.Type == gopurs_runtime.TypeAny {
			return asOrdMap(v.PtrVal())
		}
		return gopurs_runtime.AsOrdMap(v)
	case *BTree:
		if v == nil || v.raw == nil {
			return gopurs_runtime.AsOrdMap(gopurs_runtime.OrdMapEmptyVal)
		}
		return v.raw
	case *gopurs_runtime.OrdMap:
		if v == nil {
			return gopurs_runtime.AsOrdMap(gopurs_runtime.OrdMapEmptyVal)
		}
		return v
	case anyValuer:
		return asOrdMap(v.AnyVal())
	default:
		return gopurs_runtime.AsOrdMap(gopurs_runtime.OrdMapEmptyVal)
	}
}

func asTree(m interface{}) *BTree {
	if b, ok := m.(*BTree); ok && b != nil {
		return b
	}
	return &BTree{raw: asOrdMap(m)}
}

func (t *BTree) withCompare(cmp CompareFn) *BTree {
	return &BTree{raw: t.raw, compare: cmp}
}

func newBTree(cmp CompareFn) *BTree {
	return &BTree{
		raw:     gopurs_runtime.AsOrdMap(gopurs_runtime.OrdMapEmptyVal),
		compare: cmp,
	}
}

func (t *BTree) Size() int {
	if t == nil || t.raw == nil {
		return 0
	}
	return t.raw.Size()
}

func (t *BTree) Lookup(key interface{}) (interface{}, bool) {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return nil, false
	}
	val, ok := t.raw.LookupCmp(toMapVal(key), wrapCompare(t.compare))
	if !ok {
		return nil, false
	}
	return fromMapVal(val), true
}

func (t *BTree) Insert(key, value interface{}) *BTree {
	nr := t.raw.InsertCmp(toMapVal(key), toMapVal(value), wrapCompare(t.compare))
	return &BTree{raw: nr, compare: t.compare}
}

func (t *BTree) Delete(key interface{}) *BTree {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return t
	}
	nr := t.raw.DeleteCmp(toMapVal(key), wrapCompare(t.compare))
	if nr == t.raw {
		return t
	}
	return &BTree{raw: nr, compare: t.compare}
}

type FoldFn func(acc, key, value interface{}) interface{}

func (t *BTree) Foldl(f FoldFn, acc interface{}) interface{} {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return acc
	}
	cur := acc
	t.raw.FoldlWithKey(gopurs_runtime.Value{}, func(_, k, v gopurs_runtime.Value) gopurs_runtime.Value {
		cur = f(cur, fromMapVal(k), fromMapVal(v))
		return gopurs_runtime.Value{}
	})
	return cur
}

func (t *BTree) Foldr(f FoldFn, acc interface{}) interface{} {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return acc
	}
	cur := acc
	t.raw.FoldrWithKey(gopurs_runtime.Value{}, func(_, k, v gopurs_runtime.Value) gopurs_runtime.Value {
		cur = f(cur, fromMapVal(k), fromMapVal(v))
		return gopurs_runtime.Value{}
	})
	return cur
}

func (t *BTree) Keys() []interface{} {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return []interface{}{}
	}
	keys := make([]interface{}, 0, t.raw.Size())
	t.raw.FoldlWithKey(gopurs_runtime.Value{}, func(_, k, _ gopurs_runtime.Value) gopurs_runtime.Value {
		keys = append(keys, fromMapVal(k))
		return gopurs_runtime.Value{}
	})
	return keys
}

func (t *BTree) Values() []interface{} {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return []interface{}{}
	}
	values := make([]interface{}, 0, t.raw.Size())
	t.raw.FoldlWithKey(gopurs_runtime.Value{}, func(_, _, v gopurs_runtime.Value) gopurs_runtime.Value {
		values = append(values, fromMapVal(v))
		return gopurs_runtime.Value{}
	})
	return values
}

type CombineFn func(v1, v2 interface{}) interface{}

func (t *BTree) UnionWith(other *BTree, f CombineFn) *BTree {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return other
	}
	if other == nil || other.raw == nil || other.raw.Size() == 0 {
		return t
	}
	nr := t.raw.UnionWithCmp(other.raw, wrapCompare(t.compare), func(a, b gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(a), fromMapVal(b)))
	}, false)
	return &BTree{raw: nr, compare: t.compare}
}

func unionWithSameOrdering(left, right *BTree, f CombineFn) *BTree {
	if left == nil || left.raw == nil || left.raw.Size() == 0 {
		return right
	}
	if right == nil || right.raw == nil || right.raw.Size() == 0 {
		return left
	}
	nr := left.raw.UnionWithCmp(right.raw, wrapCompare(left.compare), func(a, b gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(a), fromMapVal(b)))
	}, true)
	return &BTree{raw: nr, compare: left.compare}
}

func (t *BTree) IntersectionWith(other *BTree, f CombineFn) *BTree {
	if t == nil || t.raw == nil || t.raw.Size() == 0 || other == nil || other.raw == nil || other.raw.Size() == 0 {
		return newBTree(t.compare)
	}
	nr := t.raw.IntersectionWithCmp(other.raw, wrapCompare(t.compare), func(a, b gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(a), fromMapVal(b)))
	})
	return &BTree{raw: nr, compare: t.compare}
}

func (t *BTree) Difference(other *BTree) *BTree {
	if t == nil || t.raw == nil || t.raw.Size() == 0 || other == nil || other.raw == nil || other.raw.Size() == 0 {
		return t
	}
	nr := t.raw.DifferenceCmp(other.raw, wrapCompare(t.compare))
	return &BTree{raw: nr, compare: t.compare}
}

func (t *BTree) MapValues(f func(interface{}) interface{}) *BTree {
	if t == nil || t.raw == nil || t.raw.Size() == 0 {
		return newBTree(t.compare)
	}
	nr := t.raw.MapValues(func(v gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(v)))
	})
	return &BTree{raw: nr, compare: t.compare}
}

// FFI Wrappers

var Data_Map_Internal_Empty gopurs_runtime.Value = gopurs_runtime.OrdMapEmptyVal

func Data_Map_Internal_IsEmpty(m gopurs_runtime.Value) bool {
	return asOrdMap(m).Size() == 0
}

func Data_Map_Internal_Singleton(k interface{}) func(interface{}) interface{} {
	kv := toMapVal(k)
	return func(v interface{}) interface{} {
		return gopurs_runtime.OrdMapSingletonVal(kv, toMapVal(v))
	}
}

func returnMap(m interface{}, nr *gopurs_runtime.OrdMap, cmp CompareFn) interface{} {
	if _, ok := m.(*BTree); ok {
		return &BTree{raw: nr, compare: cmp}
	}
	return gopurs_runtime.OrdMapVal(nr)
}

func Data_Map_Internal_InsertImpl(compareInt func(interface{}, interface{}) int, k interface{}, v interface{}, m interface{}) interface{} {
	nr := asOrdMap(m).InsertCmp(toMapVal(k), toMapVal(v), wrapCompare(compareInt))
	return returnMap(m, nr, compareInt)
}

func Data_Map_Internal_InsertWithImpl(compareInt func(interface{}, interface{}) int, f func(interface{}) func(interface{}) interface{}, k interface{}, v interface{}, m interface{}) interface{} {
	om := asOrdMap(m)
	cmp := wrapCompare(compareInt)
	kv := toMapVal(k)
	vv := toMapVal(v)
	if existing, ok := om.LookupCmp(kv, cmp); ok {
		nv := toMapVal(f(fromMapVal(existing))(fromMapVal(vv)))
		return returnMap(m, om.InsertCmp(kv, nv, cmp), compareInt)
	}
	return returnMap(m, om.InsertCmp(kv, vv, cmp), compareInt)
}

func Data_Map_Internal_LookupImpl(just func(interface{}) interface{}, nothing interface{}, compareInt func(interface{}, interface{}) int, k interface{}, m interface{}) interface{} {
	om := asOrdMap(m)
	if om.Size() == 0 {
		return nothing
	}
	val, ok := om.LookupCmp(toMapVal(k), wrapCompare(compareInt))
	if ok {
		return just(fromMapVal(val))
	}
	return nothing
}

func Data_Map_Internal_LookupNative(compare CompareFn, k interface{}, m interface{}) (interface{}, bool) {
	om := asOrdMap(m)
	if om.Size() == 0 {
		return nil, false
	}
	val, ok := om.LookupCmp(toMapVal(k), wrapCompare(compare))
	if !ok {
		return nil, false
	}
	return fromMapVal(val), true
}

func Data_Map_Internal_InsertNative(compare CompareFn, k interface{}, v interface{}, m interface{}) interface{} {
	nr := asOrdMap(m).InsertCmp(toMapVal(k), toMapVal(v), wrapCompare(compare))
	return returnMap(m, nr, compare)
}

func Data_Map_Internal_LookupNativeImpl(compare CompareFn, just func(interface{}) interface{}, nothing interface{}, k interface{}, m interface{}) interface{} {
	if val, ok := Data_Map_Internal_LookupNative(compare, k, m); ok {
		return just(val)
	}
	return nothing
}

func Data_Map_Internal_InsertNativeImpl(compare CompareFn, k interface{}, v interface{}, m interface{}) interface{} {
	return Data_Map_Internal_InsertNative(compare, k, v, m)
}

func Data_Map_Internal_DeleteImpl(compareInt func(interface{}, interface{}) int, k interface{}, m interface{}) interface{} {
	om := asOrdMap(m)
	if om.Size() == 0 {
		return gopurs_runtime.OrdMapVal(om)
	}
	return gopurs_runtime.OrdMapVal(om.DeleteCmp(toMapVal(k), wrapCompare(compareInt)))
}

func Data_Map_Internal_KeysImpl(m interface{}) []interface{} {
	return asTree(m).Keys()
}

func Data_Map_Internal_ValuesImpl(m gopurs_runtime.Value) gopurs_runtime.Value {
	om := asOrdMap(m)
	n := om.Size()
	if n == 0 {
		return gopurs_runtime.Array([]gopurs_runtime.Value{})
	}
	values := make([]gopurs_runtime.Value, 0, n)
	om.FoldlWithKey(gopurs_runtime.Value{}, func(_, _, v gopurs_runtime.Value) gopurs_runtime.Value {
		values = append(values, v)
		return gopurs_runtime.Value{}
	})
	return gopurs_runtime.Array(values)
}

func Data_Map_Internal_ToArrayImpl(tuple func(interface{}) func(interface{}) interface{}, m interface{}) []interface{} {
	om := asOrdMap(m)
	items := make([]interface{}, 0, om.Size())
	om.FoldlWithKey(gopurs_runtime.Value{}, func(_, k, v gopurs_runtime.Value) gopurs_runtime.Value {
		items = append(items, tuple(fromMapVal(k))(fromMapVal(v)))
		return gopurs_runtime.Value{}
	})
	return items
}

func Data_Map_Internal_UnionWithImpl(compareInt func(interface{}, interface{}) int, f func(interface{}) func(interface{}) interface{}, m1 interface{}, m2 interface{}) interface{} {
	nr := asOrdMap(m1).UnionWithCmp(asOrdMap(m2), wrapCompare(compareInt), func(a, b gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(a))(fromMapVal(b)))
	}, true)
	return returnMap(m1, nr, compareInt)
}

func Data_Map_Internal_UnionWithNative(compare CompareFn, f CombineFn, m1 interface{}, m2 interface{}) interface{} {
	nr := asOrdMap(m1).UnionWithCmp(asOrdMap(m2), wrapCompare(compare), func(a, b gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(a), fromMapVal(b)))
	}, true)
	return returnMap(m1, nr, compare)
}

func Data_Map_Internal_IntersectionWithImpl(compareInt func(interface{}, interface{}) int, f func(interface{}) func(interface{}) interface{}, m1 interface{}, m2 interface{}) interface{} {
	nr := asOrdMap(m1).IntersectionWithCmp(asOrdMap(m2), wrapCompare(compareInt), func(a, b gopurs_runtime.Value) gopurs_runtime.Value {
		return toMapVal(f(fromMapVal(a))(fromMapVal(b)))
	})
	return returnMap(m1, nr, compareInt)
}

func Data_Map_Internal_DifferenceImpl(compareInt func(interface{}, interface{}) int, m1 interface{}, m2 interface{}) interface{} {
	nr := asOrdMap(m1).DifferenceCmp(asOrdMap(m2), wrapCompare(compareInt))
	return returnMap(m1, nr, compareInt)
}

func Data_Map_Internal_SizeImpl(m interface{}) int {
	return asOrdMap(m).Size()
}

func Data_Map_Internal_MapImpl(f gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	nr := asOrdMap(m).MapValues(func(v gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(f, v)
	})
	return gopurs_runtime.OrdMapVal(nr)
}

func Data_Map_Internal_FoldlImpl(f gopurs_runtime.Value, z gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	om := asOrdMap(m)
	if om.Size() == 0 {
		return z
	}
	return om.FoldlWithKey(z, func(acc, k, v gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(f, acc, k, v)
	})
}

func Data_Map_Internal_FoldrImpl(f gopurs_runtime.Value, z gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	om := asOrdMap(m)
	if om.Size() == 0 {
		return z
	}
	return om.FoldrWithKey(z, func(acc, k, v gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(f, acc, k, v)
	})
}

func Data_Map_Internal_FilterKeysImpl(p gopurs_runtime.Value, m gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.OrdMapFilterKeys(gopurs_runtime.OrdMapVal(asOrdMap(m)), func(k gopurs_runtime.Value) bool {
		return gopurs_runtime.Apply(p, k).BoolVal()
	})
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Data_Map_Internal_DeleteImpl = // TAST: (ForAll [k, v] (Func [(Func [(TypeVar k), (TypeVar k)] Int), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg0, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Map_Internal_DeleteImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_DifferenceImpl = // TAST: (ForAll [k, v, w] (Func [(Func [(TypeVar k), (TypeVar k)] Int), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar w)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg0, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Map_Internal_DifferenceImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_Empty = // TAST: (ForAll [k, v] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]))
gopurs_runtime.Box(Data_Map_Internal_Empty)
var _Gopurs_Data_Map_Internal_FilterKeysImpl = // TAST: (ForAll [k, v] (Func [(Func [(TypeVar k)] Boolean), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Map_Internal_FilterKeysImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Map_Internal_FoldlImpl = // TAST: (ForAll [k, v, z] (Func [(Func [(TypeVar z), (TypeVar k), (TypeVar v)] (TypeVar z)), (TypeVar z), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (TypeVar z)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Map_Internal_FoldlImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Map_Internal_FoldrImpl = // TAST: (ForAll [k, v, z] (Func [(Func [(TypeVar z), (TypeVar k), (TypeVar v)] (TypeVar z)), (TypeVar z), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (TypeVar z)))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Data_Map_Internal_FoldrImpl(go_arg0, go_arg1, go_arg2)
	return go_res
})
var _Gopurs_Data_Map_Internal_InsertImpl = // TAST: (ForAll [k, v] (Func [(Func [(TypeVar k), (TypeVar k)] Int), (TypeVar k), (TypeVar v), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg0, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Map_Internal_InsertImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_InsertNativeImpl = // TAST: (ForAll [k, v] (Func [(ADT ["Data","Map","Internal","Comparator"] [(TypeVar k)]), (TypeVar k), (TypeVar v), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[CompareFn](arg0)
	go_arg1 := arg1
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Map_Internal_InsertNativeImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_InsertWithImpl = // TAST: (ForAll [k, v] (Func [(Func [(TypeVar k), (TypeVar k)] Int), (Func [(TypeVar v), (TypeVar v)] (TypeVar v)), (TypeVar k), (TypeVar v), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg0, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg1 := func(p0_0 any) func(any) any {
		inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
		return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
	}
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Data_Map_Internal_InsertWithImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_IntersectionWithImpl = // TAST: (ForAll [k, a, b, c] (Func [(Func [(TypeVar k), (TypeVar k)] Int), (Func [(TypeVar a), (TypeVar b)] (TypeVar c)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar b)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar c)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg0, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg1 := func(p0_0 any) func(any) any {
		inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
		return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
	}
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Map_Internal_IntersectionWithImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_IsEmpty = // TAST: (ForAll [k, v] (Func [(ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] Boolean))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Map_Internal_IsEmpty(go_arg0)
	return gopurs_runtime.Bool(go_res)
})
var _Gopurs_Data_Map_Internal_KeysImpl = // TAST: (ForAll [k, v] (Func [(ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (Array (TypeVar k))))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Map_Internal_KeysImpl(go_arg0)
	return func() gopurs_runtime.Value {
		res_arr := make([]gopurs_runtime.Value, len(go_res))
		for i, v := range go_res {
			res_arr[i] = gopurs_runtime.Box(v)
		}
		return gopurs_runtime.Array(res_arr)
	}()
})
var _Gopurs_Data_Map_Internal_LookupImpl = // TAST: (ForAll [k, v] (Func [(Func [(TypeVar v)] (ADT ["Data","Maybe","Maybe"] [(TypeVar v)])), (ADT ["Data","Maybe","Maybe"] [(TypeVar v)]), (Func [(TypeVar k), (TypeVar k)] Int), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Maybe","Maybe"] [(TypeVar v)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any) any {
		return gopurs_runtime.Apply(arg0, gopurs_runtime.Box(p0_0))
	}
	go_arg1 := arg1
	go_arg2 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg2, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Data_Map_Internal_LookupImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_LookupNativeImpl = // TAST: (ForAll [k, v] (Func [(ADT ["Data","Map","Internal","Comparator"] [(TypeVar k)]), (Func [(TypeVar v)] (ADT ["Data","Maybe","Maybe"] [(TypeVar v)])), (ADT ["Data","Maybe","Maybe"] [(TypeVar v)]), (TypeVar k), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Maybe","Maybe"] [(TypeVar v)])))
gopurs_runtime.Func5(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value, arg4 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[CompareFn](arg0)
	go_arg1 := func(p0_0 any) any {
		return gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
	}
	go_arg2 := arg2
	go_arg3 := arg3
	go_arg4 := arg4
	go_res := Data_Map_Internal_LookupNativeImpl(go_arg0, go_arg1, go_arg2, go_arg3, go_arg4)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_MapImpl = // TAST: (ForAll [k, a, b] (Func [(Func [(TypeVar a)] (TypeVar b)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar a)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar b)])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	go_res := Data_Map_Internal_MapImpl(go_arg0, go_arg1)
	return go_res
})
var _Gopurs_Data_Map_Internal_Singleton = // TAST: (ForAll [k, v] (Func [(TypeVar k), (TypeVar v)] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Map_Internal_Singleton(go_arg0)
	return gopurs_runtime.Func(func(arg gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res(arg)
		return gopurs_runtime.Box(inner_res)
	})
})
var _Gopurs_Data_Map_Internal_SizeImpl = // TAST: (ForAll [k, v] (Func [(ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] Int))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Map_Internal_SizeImpl(go_arg0)
	return gopurs_runtime.Int(int64(go_res))
})
var _Gopurs_Data_Map_Internal_ToArrayImpl = // TAST: (ForAll [k, v, a] (Func [(Func [(TypeVar k), (TypeVar v)] (TypeVar a)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (Array (TypeVar a))))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any) func(any) any {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Box(p0_0))
		return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
	}
	go_arg1 := arg1
	go_res := Data_Map_Internal_ToArrayImpl(go_arg0, go_arg1)
	return func() gopurs_runtime.Value {
		res_arr := make([]gopurs_runtime.Value, len(go_res))
		for i, v := range go_res {
			res_arr[i] = gopurs_runtime.Box(v)
		}
		return gopurs_runtime.Array(res_arr)
	}()
})
var _Gopurs_Data_Map_Internal_UnionWithImpl = // TAST: (ForAll [k, v] (Func [(Func [(TypeVar k), (TypeVar k)] Int), (Func [(TypeVar v), (TypeVar v)] (TypeVar v)), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)]), (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])))
gopurs_runtime.Func4(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value, arg3 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 any, p0_1 any) int {
		inner_res0 := gopurs_runtime.Apply2(arg0, gopurs_runtime.Box(p0_0), gopurs_runtime.Box(p0_1))
		return gopurs_runtime.Unbox[int](inner_res0)
	}
	go_arg1 := func(p0_0 any) func(any) any {
		inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Box(p0_0))
		return func(p1_0 any) any {
			return gopurs_runtime.Apply(inner_res0, gopurs_runtime.Box(p1_0))
		}
	}
	go_arg2 := arg2
	go_arg3 := arg3
	go_res := Data_Map_Internal_UnionWithImpl(go_arg0, go_arg1, go_arg2, go_arg3)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Data_Map_Internal_ValuesImpl = // TAST: (ForAll [k, v] (Func [(ADT ["Data","Map","Internal","Map"] [(TypeVar k), (TypeVar v)])] (Array (TypeVar v))))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Data_Map_Internal_ValuesImpl(go_arg0)
	return go_res
})
