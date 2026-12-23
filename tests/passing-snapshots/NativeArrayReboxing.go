package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_539514162 = struct {
	P_label string
	P_line  int64
}

var cache_Main__dollar_cse_0 gopurs_runtime.Value
var once_Main__dollar_cse_0 sync.Once

func Get_Main__dollar_cse_0() gopurs_runtime.Value {
	once_Main__dollar_cse_0.Do(func() {
		cache_Main__dollar_cse_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_cse_0
}

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main__dollar_cse_1
}

//go:noinline
func Get_Main_Binding() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3177043775, UnsafePtr: unsafe.Pointer((&Constructor_Main_Binding[gopurs_runtime.Value]{1, value0, value1.StrVal()}))}
		})
	})
}

func Get_Main_NonRec() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_Rec() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_flatten() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_case_arg_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.BoxReboxedStructPtrSlice(Call_Main_flatten(_dollar_case_arg_0_0_box), 3177043775, Rebox_Main_1274856246_4122662347)
	})
}

func Get_Main_describe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describe(Rebox_Main_4122662347_1274856246(gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](_arg0_0_box))))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, (&Constructor_Main_Binding[gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.StrWithCodeUnits("typed", 5), gopurs_runtime.Int(int64(42))), "x"})}))})
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		value_2_1 := refRd_val_2
		__local_var_3_3 := []string{"x:typed:42"}
		arrayIntrinsic_arg_5 := Get_Main_describe()
		_ = arrayIntrinsic_arg_5
		arrayIntrinsic_arg_6 := Call_Main_flatten(value_2_1)
		_ = arrayIntrinsic_arg_6
		__local_var_4_4 := func() []string {
			arr_val_arrayMap4 := arrayIntrinsic_arg_6
			_ = arr_val_arrayMap4
			arr_go_arrayMap4 := arr_val_arrayMap4
			res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
			if (len(arr_go_arrayMap4)) >= (6896) {
				gopurs_runtime.ParForRanges(len(arr_go_arrayMap4), 6896, "map", func(__par_lo_7 int64, __par_hi_7 int64) int64 {
					for i_arrayMap4 := __par_lo_7; i_arrayMap4 < __par_hi_7; i_arrayMap4++ {
						v_arrayMap4 := (arr_go_arrayMap4)[i_arrayMap4]
						_ = v_arrayMap4
						res_go_arrayMap4[i_arrayMap4] = Call_Main_describe(v_arrayMap4)
					}
					return 0
				})
			} else {
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = Call_Main_describe(v_arrayMap4)
				}
			}
			return res_go_arrayMap4
		}()
		message_5_7 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_3_3)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_4_4)).StrVal())
		arrayEq_arg_9 := __local_var_4_4
		_ = arrayEq_arg_9
		arrayEq_arg_10 := __local_var_3_3
		_ = arrayEq_arg_10
		result_6_8 := func() bool {
			arrayEq_leftValue := arrayEq_arg_9
			arrayEq_rightValue := arrayEq_arg_10
			arrayEq_left_11 := arrayEq_leftValue
			_ = arrayEq_left_11
			arrayEq_right_11 := arrayEq_rightValue
			_ = arrayEq_right_11
			return slices.Equal(arrayEq_left_11, arrayEq_right_11)
			return true
		}()
		_ = result_6_8
		__local_var_7_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_7))
		_ = __local_var_7_11
		var __t14 gopurs_runtime.Value
		if (result_6_8) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_7_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_unused21_8_13 := __t14
		_ = _unused21_8_13
		__ffi_effect_arg_16 := message_5_7
		__ffi_effect_arg_17 := result_6_8
		_unused18_8_12 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_16, __ffi_effect_arg_17)
		_ = _unused18_8_12
		__local_var_9_18 := int64(len(Call_Main_flatten(gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Main_Binding[struct {
			P_label string
			P_line  int64
		}]{}, 3177043775, Rebox_Main_1274856246_4122662347))}))})))
		message_10_19 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_9_18))
		result_11_20 := (__local_var_9_18) == (int64(0))
		_ = result_11_20
		__local_var_12_21 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_19))
		_ = __local_var_12_21
		var __t24 gopurs_runtime.Value
		if (result_11_20) != (true) {
			__t24 = gopurs_runtime.Apply(__local_var_12_21, gopurs_runtime.Value{})
		} else {
			__t24 = Get_Data_Unit_unit()
		}
		_unused21_13_23 := __t24
		_ = _unused21_13_23
		__ffi_effect_arg_26 := message_10_19
		__ffi_effect_arg_27 := result_11_20
		_unused26_13_22 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_26, __ffi_effect_arg_27)
		_ = _unused26_13_22
		__ffi_effect_arg_29 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
	})
}

type Constructor_Main_Binding[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 string
}

type Constructor_Main_NonRec[T_a any] struct {
	Rc uint32
	V0 *Constructor_Main_Binding[T_a]
}

type Constructor_Main_Rec[T_a any] struct {
	Rc uint32
	V0 []*Constructor_Main_Binding[gopurs_runtime.Value]
}

func Call_Main_flatten(_dollar_case_arg_0_0 gopurs_runtime.Value) []*Constructor_Main_Binding[GRec_Main_539514162] {
	{
		if _dollar_case_arg_0_0.Type == 9 && _dollar_case_arg_0_0.IntVal == 3480592549 {
			return []*Constructor_Main_Binding[struct {
				P_label string
				P_line  int64
			}]{Rebox_Main_4122662347_1274856246((*Constructor_Main_NonRec[gopurs_runtime.Value])(_dollar_case_arg_0_0.UnsafePtr).V0)}
		}
	}
	{
		if _dollar_case_arg_0_0.Type == 9 && _dollar_case_arg_0_0.IntVal == 4196596074 {
			return gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxStructPtrSlice((*Constructor_Main_Rec[gopurs_runtime.Value])(_dollar_case_arg_0_0.UnsafePtr).V0, 3177043775), Rebox_Main_4122662347_1274856246)
		}
	}
	{
		return gopurs_runtime.Fail[[]*Constructor_Main_Binding[struct {
			P_label string
			P_line  int64
		}]]("Failed pattern match")
	}
}

func Write_Main_describe(__wsb *gopurs_runtime.StringBuilder, _arg0_0 *Constructor_Main_Binding[GRec_Main_539514162]) {
	__wsb.WriteString((_arg0_0).V1)
	__wsb.WriteByte(byte(58))
	__wsb.WriteString((_arg0_0).V0.P_label)
	__wsb.WriteByte(byte(58))
	__wsb.WriteInt((_arg0_0).V0.P_line)
	return
}

func Call_Main_describe(_arg0_0 *Constructor_Main_Binding[GRec_Main_539514162]) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describe(&__wsb, _arg0_0)
	return __wsb.Finish()
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("label", "line")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1274856246_4122662347(in *Constructor_Main_Binding[GRec_Main_539514162]) *Constructor_Main_Binding[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Binding[gopurs_runtime.Value]{}
	out.V0 = BoxRec_Main_539514162(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_1953100407_1386611502(in *Constructor_Data_Show_Show[[]string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_4122662347_1274856246(in *Constructor_Main_Binding[gopurs_runtime.Value]) *Constructor_Main_Binding[GRec_Main_539514162] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Binding[struct {
		P_label string
		P_line  int64
	}]{}
	out.V0 = UnboxRec_Main_539514162(in.V0)
	out.V1 = in.V1
	return out
}

func UnboxRec_Main_539514162(orig gopurs_runtime.Value) GRec_Main_539514162 {
	_ = orig
	clone := struct {
		P_label string
		P_line  int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "label" && recordProjection_keys.K1 == "line") {
			clone.P_label = recordProjection_value0.StrVal()
			clone.P_line = recordProjection_value1.IntVal
			return clone
		}
	}
	clone.P_label = gopurs_runtime.RecordGet(orig, "label").StrVal()
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func BoxRec_Main_539514162(orig GRec_Main_539514162) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_label), gopurs_runtime.Int(orig.P_line))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("label", "line")
