package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2573906630 = struct {
	P_bound    int64
	P_depth    int64
	P_options  GRec_Main_855218678
	P_tcoIdent bool
}

type GRec_Main_679682570 = struct {
	P_key  int64
	P_name string
}

type GRec_Main_855218678 = struct {
	P_isTail bool
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

var cache_Main_eq gopurs_runtime.Value
var once_Main_eq sync.Once

func Get_Main_eq() gopurs_runtime.Value {
	once_Main_eq.Do(func() {
		cache_Main_eq = gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
	})
	return cache_Main_eq
}

func Get_Main_go__map() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

func Get_Main_eq1() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_sortEntries gopurs_runtime.Value
var once_Main_sortEntries sync.Once

func Get_Main_sortEntries() gopurs_runtime.Value {
	once_Main_sortEntries.Do(func() {
		cache_Main_sortEntries = gopurs_runtime.Apply(Get_Data_Array_sortBy__485191994(), gopurs_runtime.Apply(Get_Data_Ord_comparing__2664643817(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(v_0, "key")
		}), func(v_0 GRec_Main_679682570) gopurs_runtime.Value {
			return gopurs_runtime.Int(v_0.P_key)
		})))
	})
	return cache_Main_sortEntries
}

var cache_Main_defaultContext gopurs_runtime.Value
var once_Main_defaultContext sync.Once

func Get_Main_defaultContext() gopurs_runtime.Value {
	once_Main_defaultContext.Do(func() {
		cache_Main_defaultContext = BoxRec_Main_2573906630(GRec_Main_2573906630{int64(0), int64(0), GRec_Main_855218678{false}, false})
	})
	return cache_Main_defaultContext
}

func Get_Main_updateContext() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2573906630(Call_Main_updateContext(value_0_box.IntVal))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, condition_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(name_0_box.StrVal(), (condition_1_box.IntVal) != (0))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t5 string
		{
			arrayIntrinsic_arg_1 := func(v_0 GRec_Main_679682570) string {
				return v_0.P_name
			}
			_ = arrayIntrinsic_arg_1
			arrayIntrinsic_arg_2 := Call_Data_Array_sortBy__485191994(gopurs_runtime.Apply(Get_Data_Ord_comparing__2664643817(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordGet(v_0, "key")
			}), func(v_0 GRec_Main_679682570) gopurs_runtime.Value {
				return gopurs_runtime.Int(v_0.P_key)
			})), []struct {
				P_key  int64
				P_name string
			}{struct {
				P_key  int64
				P_name string
			}{int64(2), "new"}, struct {
				P_key  int64
				P_name string
			}{int64(2), "old"}, struct {
				P_key  int64
				P_name string
			}{int64(1), "first"}})
			_ = arrayIntrinsic_arg_2
			arrayEq_arg_3 := func() []string {
				arr_val_arrayMap4 := arrayIntrinsic_arg_2
				_ = arr_val_arrayMap4
				arr_go_arrayMap4 := arr_val_arrayMap4
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = arrayIntrinsic_arg_1(v_arrayMap4)
				}
				return res_go_arrayMap4
			}()
			_ = arrayEq_arg_3
			arrayEq_arg_4 := []string{"first", "new", "old"}
			_ = arrayEq_arg_4
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_3
				arrayEq_rightValue := arrayEq_arg_4
				arrayEq_left_5 := arrayEq_leftValue
				_ = arrayEq_left_5
				arrayEq_right_5 := arrayEq_rightValue
				_ = arrayEq_right_5
				return slices.Equal(arrayEq_left_5, arrayEq_right_5)
				return true
			}() {
				__t5 = "stable duplicate keys"
				goto end_branch_5
			}
		}
		{
			__t5 = "Fail: stable duplicate keys"
		}
	end_branch_5:
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t5), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		var __t11 string
		{
			arrayIntrinsic_arg_7 := func(v_1 GRec_Main_679682570) string {
				return v_1.P_name
			}
			_ = arrayIntrinsic_arg_7
			arrayIntrinsic_arg_8 := []struct {
				P_key  int64
				P_name string
			}{struct {
				P_key  int64
				P_name string
			}{int64(2), "new"}, struct {
				P_key  int64
				P_name string
			}{int64(2), "old"}, struct {
				P_key  int64
				P_name string
			}{int64(1), "first"}}
			_ = arrayIntrinsic_arg_8
			arrayEq_arg_9 := func() []string {
				arr_val_arrayMap5 := arrayIntrinsic_arg_8
				_ = arr_val_arrayMap5
				arr_go_arrayMap5 := arr_val_arrayMap5
				_ = arr_go_arrayMap5
				res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
				for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
					res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_7(v_arrayMap5)
				}
				return res_go_arrayMap5
			}()
			_ = arrayEq_arg_9
			arrayEq_arg_10 := []string{"new", "old", "first"}
			_ = arrayEq_arg_10
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_9
				arrayEq_rightValue := arrayEq_arg_10
				arrayEq_left_11 := arrayEq_leftValue
				_ = arrayEq_left_11
				arrayEq_right_11 := arrayEq_rightValue
				_ = arrayEq_right_11
				return slices.Equal(arrayEq_left_11, arrayEq_right_11)
				return true
			}() {
				__t11 = "persistent input"
				goto end_branch_11
			}
		}
		{
			__t11 = "Fail: persistent input"
		}
	end_branch_11:
		_dollar___unused_1_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t11), gopurs_runtime.Value{})
		_ = _dollar___unused_1_6
		_dollar___unused_2_12 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("constant record updates", 23), gopurs_runtime.Value{})
		_ = _dollar___unused_2_12
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_updateContext(value_0 int64) GRec_Main_2573906630 {
	return func() GRec_Main_2573906630 {
		clone := UnboxRec_Main_2573906630(Get_Main_defaultContext())
		clone.P_tcoIdent = true
		clone.P_options = GRec_Main_855218678{true}
		clone.P_bound = value_0
		return clone
	}()
}

func Call_Main_check(name_0 string, condition_1 bool) gopurs_runtime.Value {
	var __t0 string
	{
		if condition_1 {
			__t0 = name_0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.ConcatString("Fail: ", name_0)
	}
end_branch_0:
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t0))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("bound", "depth", "options", "tcoIdent")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func UnboxRec_Main_2573906630(orig gopurs_runtime.Value) GRec_Main_2573906630 {
	_ = orig
	clone := struct {
		P_bound   int64
		P_depth   int64
		P_options struct {
			P_isTail bool
		}
		P_tcoIdent bool
	}{}
	clone.P_bound = gopurs_runtime.RecordGet(orig, "bound").IntVal
	clone.P_depth = gopurs_runtime.RecordGet(orig, "depth").IntVal
	clone.P_options = func() struct {
		P_isTail bool
	} {
		orig := gopurs_runtime.RecordGet(orig, "options")
		_ = orig
		clone := struct {
			P_isTail bool
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "isTail" {
				clone.P_isTail = (recordProjection_data.V0.IntVal) != (0)
				return clone
			}
		}
		clone.P_isTail = (gopurs_runtime.RecordGet(orig, "isTail").IntVal) != (0)
		return clone
	}()
	clone.P_tcoIdent = (gopurs_runtime.RecordGet(orig, "tcoIdent").IntVal) != (0)
	return clone
}

func BoxRec_Main_2573906630(orig GRec_Main_2573906630) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_bound), gopurs_runtime.Int(orig.P_depth), func() gopurs_runtime.Value {
		orig := orig.P_options
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_isTail))
	}(), gopurs_runtime.Bool(orig.P_tcoIdent))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("bound", "depth", "options", "tcoIdent")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("isTail")
