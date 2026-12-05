package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Data_Foldable_1327435454 = struct {
	P_acc  string
	P_init bool
}

type GRec_Data_Foldable_2277135963 = struct {
	P_foldMap gopurs_runtime.Value
	P_foldl   gopurs_runtime.Value
	P_foldr   gopurs_runtime.Value
}

type GRec_Data_Foldable_921998657 = struct {
	P_acc  gopurs_runtime.Value
	P_init bool
}

func Get_Data_Foldable_Foldable_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Call_Data_Foldable_Foldable_dollar_Dict(UnboxRec_Data_Foldable_2277135963(x_0_box)))}
	})
}

func Get_Data_Foldable_foldr() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Foldable_foldl() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Foldable_foldl__2561956364() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Data_Foldable_1327435454(Call_Data_Foldable_foldl__2561956364(__eta_norm_2_0_box, UnboxRec_Data_Foldable_1327435454(__eta_norm_1_1_box), Rebox_Data_Foldable_849153993_128126966(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_2_box))))
	})
}

func Get_Data_Foldable_intercalate() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictFoldable_0_box gopurs_runtime.Value, dictMonoid_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Foldable_intercalate(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1_box))
	})
}

func Get_Data_Foldable_intercalate__211762506() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Foldable_intercalate__211762506(__eta_norm_1_0_box.StrVal(), Rebox_Data_Foldable_849153993_128126966(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](__eta_norm_0_1_box))))
	})
}

func Get_Data_Foldable_foldMapDefaultR() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictFoldable_0_box gopurs_runtime.Value, dictMonoid_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](dictFoldable_0_box), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_1_box))
	})
}

var cache_Data_Foldable_foldableArray gopurs_runtime.Value
var once_Data_Foldable_foldableArray sync.Once

func Get_Data_Foldable_foldableArray() gopurs_runtime.Value {
	once_Data_Foldable_foldableArray.Do(func() {
		cache_Data_Foldable_foldableArray = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Data_Foldable_foldMapDefaultR(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()), gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_0))
		}), Get_Data_Foldable_foldlArray(), Get_Data_Foldable_foldrArray()}))}
	})
	return cache_Data_Foldable_foldableArray
}

type Constructor_Data_Foldable_Empty[T_a any] struct {
	Rc uint32
}

type Constructor_Data_Foldable_Node[T_a any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Data_Foldable_Append[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

type Constructor_Data_Foldable_Foldable[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f0046006f006c006400610062006c0065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f0046006f006c006400610062006c0065005f0046006f006c006400610062006c0065
func init() {
	gopurs_runtime.RegisterValueDict(4280266298, "Constructor_Data_Foldable_Foldable", "foldMap", "foldl", "foldr")
}

func Call_Data_Foldable_Foldable_dollar_Dict(x_0 GRec_Data_Foldable_2277135963) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](BoxRec_Data_Foldable_2277135963(x_0))
}

func Call_Data_Foldable_foldr(dict_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V2
}

func Call_Data_Foldable_foldl(dict_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Data_Foldable_foldl__2561956364(__eta_norm_2_0 gopurs_runtime.Value, __eta_norm_1_1 GRec_Data_Foldable_1327435454, __eta_norm_0_2 *Constructor_Data_List_Types_Cons[string]) GRec_Data_Foldable_1327435454 {
	return UnboxRec_Data_Foldable_1327435454(gopurs_runtime.Apply3(Rebox_Data_Foldable_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V1, __eta_norm_2_0, BoxRec_Data_Foldable_1327435454(__eta_norm_1_1), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Data_Foldable_128126966_849153993(__eta_norm_0_2))}))
}

//go:noinline
func Call_Data_Foldable___gopurs_cold_branch_0(cold_arg_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value, cold_arg_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, gopurs_runtime.Apply2(cold_arg_0.V0, gopurs_runtime.RecordGet(cold_arg_3, "acc"), gopurs_runtime.Apply2(cold_arg_0.V0, cold_arg_1, cold_arg_2)), gopurs_runtime.Bool(false))
}

//go:noinline
func Call_Data_Foldable___gopurs_cold_branch_1(cold_arg_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value], cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value, cold_arg_3 GRec_Data_Foldable_921998657) gopurs_runtime.Value {
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, gopurs_runtime.Apply2(cold_arg_0.V0, cold_arg_3.P_acc, gopurs_runtime.Apply2(cold_arg_0.V0, cold_arg_1, cold_arg_2)), gopurs_runtime.Bool(false))
}

func Call_Data_Foldable_intercalate(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value], dictMonoid_1 *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Semigroup0_2_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonoid_1.V0, gopurs_runtime.Value{}))
	_ = Semigroup0_2_0
	mempty_3_1 := Call_Data_Monoid_mempty(gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(dictMonoid_1)})
	return gopurs_runtime.Func2(func(sep_4 gopurs_runtime.Value, xs_5 gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_2 := dictFoldable_0.V1
		__callback_arg_5 := gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(v_6 gopurs_runtime.Value, v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if (gopurs_runtime.RecordGet(v_6, "init").IntVal) != (0) {
					__t3 = gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, v1_7, gopurs_runtime.Bool(false))
					goto end_branch_3
				}
			}
			__t3 = Call_Data_Foldable___gopurs_cold_branch_0(Semigroup0_2_0, sep_4, v1_7, v_6)
		end_branch_3:
			return __t3
		}), func(v_6 GRec_Data_Foldable_921998657, v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if v_6.P_init {
					__t4 = gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, v1_7, gopurs_runtime.Bool(false))
					goto end_branch_4
				}
			}
			__t4 = Call_Data_Foldable___gopurs_cold_branch_1(Semigroup0_2_0, sep_4, v1_7, v_6)
		end_branch_4:
			return __t4
		})
		__callback_arg_6 := GRec_Data_Foldable_921998657{mempty_3_1, true}
		__callback_arg_7 := xs_5
		return gopurs_runtime.RecordGet(func(__native_callback func(gopurs_runtime.Value, GRec_Data_Foldable_921998657, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_5, __callback_arg_6, __callback_arg_7)
			}
			return gopurs_runtime.Apply3(__callback_fn_2, __callback_arg_5, BoxRec_Data_Foldable_921998657(__callback_arg_6), __callback_arg_7)
		}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Data_Foldable_921998657, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_2)), "acc")
	})
}

func Call_Data_Foldable_intercalate__211762506(__eta_norm_1_0 string, __eta_norm_0_1 *Constructor_Data_List_Types_Cons[string]) string {
	return gopurs_runtime.RecordGet(func() gopurs_runtime.Value {
		listFold_0_cur := __eta_norm_0_1
		_ = listFold_0_cur
		listFold_0_acc := gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, gopurs_runtime.StrWithCodeUnits("", 0), gopurs_runtime.Bool(true))
		for ; listFold_0_cur != nil; listFold_0_cur = listFold_0_cur.V1 {
			listFold_0_snap := listFold_0_acc
			_ = listFold_0_snap
			listFold_0_v := listFold_0_cur.V0
			_ = listFold_0_v
			var __t1 struct {
				P_acc  string
				P_init bool
			}
			{
				if (gopurs_runtime.RecordGet(listFold_0_snap, "init").IntVal) != (0) {
					__t1 = GRec_Data_Foldable_1327435454{listFold_0_v, false}
					goto end_branch_1
				}
			}
			{
				__t1 = GRec_Data_Foldable_1327435454{gopurs_runtime.ConcatString3(gopurs_runtime.RecordGet(listFold_0_snap, "acc").StrVal(), __eta_norm_1_0, listFold_0_v), false}
			}
		end_branch_1:
			listFold_0_acc = BoxRec_Data_Foldable_1327435454(__t1)
		}
		return listFold_0_acc
	}(), "acc").StrVal()
}

func Call_Data_Foldable_foldMapDefaultR(dictFoldable_0 *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value], dictMonoid_1 *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Semigroup0_2_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonoid_1.V0, gopurs_runtime.Value{}))
	_ = Semigroup0_2_0
	mempty_3_1 := Call_Data_Monoid_mempty(gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(dictMonoid_1)})
	return gopurs_runtime.Func(func(f_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(dictFoldable_0.V2, gopurs_runtime.Func2(func(x_5 gopurs_runtime.Value, acc_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Semigroup0_2_0.V0, gopurs_runtime.Apply(f_4, x_5), acc_6)
		}), mempty_3_1)
	})
}

func Rebox_Data_Foldable_128126966_849153993(in *Constructor_Data_List_Types_Cons[string]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = Rebox_Data_Foldable_128126966_849153993(in.V1)
	return out
}

func Rebox_Data_Foldable_1680800814_1022383170(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_Foldable_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = Rebox_Data_Foldable_849153993_128126966(in.V1)
	return out
}

func UnboxRec_Data_Foldable_1327435454(orig gopurs_runtime.Value) GRec_Data_Foldable_1327435454 {
	_ = orig
	clone := struct {
		P_acc  string
		P_init bool
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "acc" && recordProjection_keys.K1 == "init" {
			clone.P_acc = recordProjection_value0.StrVal()
			clone.P_init = (recordProjection_value1.IntVal) != (0)
			return clone
		}
	}
	clone.P_acc = gopurs_runtime.RecordGet(orig, "acc").StrVal()
	clone.P_init = (gopurs_runtime.RecordGet(orig, "init").IntVal) != (0)
	return clone
}

func UnboxRec_Data_Foldable_2277135963(orig gopurs_runtime.Value) GRec_Data_Foldable_2277135963 {
	_ = orig
	clone := struct {
		P_foldMap gopurs_runtime.Value
		P_foldl   gopurs_runtime.Value
		P_foldr   gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "foldMap" && recordProjection_data.RecordKeys3.K1 == "foldl" && recordProjection_data.RecordKeys3.K2 == "foldr" {
			clone.P_foldMap = recordProjection_data.V0
			clone.P_foldl = recordProjection_data.V1
			clone.P_foldr = recordProjection_data.V2
			return clone
		}
	}
	clone.P_foldMap = gopurs_runtime.RecordGet(orig, "foldMap")
	clone.P_foldl = gopurs_runtime.RecordGet(orig, "foldl")
	clone.P_foldr = gopurs_runtime.RecordGet(orig, "foldr")
	return clone
}

func BoxRec_Data_Foldable_1327435454(orig GRec_Data_Foldable_1327435454) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, gopurs_runtime.Str(orig.P_acc), gopurs_runtime.Bool(orig.P_init))
}

func BoxRec_Data_Foldable_2277135963(orig GRec_Data_Foldable_2277135963) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_446174615f466f6c6461626c65_1, orig.P_foldMap, orig.P_foldl, orig.P_foldr)
}

func BoxRec_Data_Foldable_921998657(orig GRec_Data_Foldable_921998657) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f466f6c6461626c65_0, orig.P_acc, gopurs_runtime.Bool(orig.P_init))
}

func Get_Data_Foldable_foldlArray() gopurs_runtime.Value {
	return _Gopurs_Data_Foldable_FoldlArray
}

func Get_Data_Foldable_foldrArray() gopurs_runtime.Value {
	return _Gopurs_Data_Foldable_FoldrArray
}

var GopursRecordKeys_446174615f466f6c6461626c65_0 = gopurs_runtime.InternRecordKeys2("acc", "init")

var GopursRecordKeys_446174615f466f6c6461626c65_1 = gopurs_runtime.InternRecordKeys3("foldMap", "foldl", "foldr")
