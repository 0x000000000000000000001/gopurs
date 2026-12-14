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

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1953100407_1386611502((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())})))}
	})
	return cache_Main_showArray
}

//go:noinline
func Get_Main_Binding() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3177043775, UnsafePtr: unsafe.Pointer((&Constructor_Main_Binding[gopurs_runtime.Value]{1, value0, value1.StrVal()}))}
		})
	})
}

func Get_Main_Binding__267875142() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3177043775, UnsafePtr: unsafe.Pointer(Rebox_Main_1274856246_4122662347(Call_Main_Binding__267875142(UnboxRec_Main_539514162(__eta_norm_1_0_box), __eta_norm_0_1_box.StrVal())))}
	})
}

func Get_Main_NonRec() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_NonRec__4285879642() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_NonRec__4285879642(Rebox_Main_4122662347_1274856246(gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](__eta_norm_0_0_box)))
	})
}

func Get_Main_Rec() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](value0)}))}
	})
}

func Get_Main_Rec__1133290652() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Rec__1133290652(gopurs_runtime.UnboxReboxedStructPtrSlice(__eta_norm_0_0_box, Rebox_Main_4122662347_1274856246))
	})
}

func Get_Main_flatten() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.BoxReboxedStructPtrSlice(Call_Main_flatten(v_0_box), 3177043775, Rebox_Main_1274856246_4122662347)
	})
}

func Get_Main_describe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_describe(Rebox_Main_4122662347_1274856246(gopurs_runtime.CoerceToStruct[Constructor_Main_Binding[gopurs_runtime.Value]](v_0_box))))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_0_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, (&Constructor_Main_Binding[gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.StrWithCodeUnits("typed", 5), gopurs_runtime.Int(int64(42))), "x"})}))})
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		value_1_1 := refRd_val_2
		__local_var_2_3 := []string{"x:typed:42"}
		arrayIntrinsic_arg_5 := Get_Main_describe()
		_ = arrayIntrinsic_arg_5
		arrayIntrinsic_arg_6 := Call_Main_flatten(value_1_1)
		_ = arrayIntrinsic_arg_6
		__local_var_3_4 := func() []string {
			arr_val_arrayMap4 := arrayIntrinsic_arg_6
			_ = arr_val_arrayMap4
			arr_go_arrayMap4 := arr_val_arrayMap4
			_ = arr_go_arrayMap4
			res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
			for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
				res_go_arrayMap4[i_arrayMap4] = Call_Main_describe(v_arrayMap4)
			}
			return res_go_arrayMap4
		}()
		arrayEq_arg_8 := __local_var_3_4
		_ = arrayEq_arg_8
		arrayEq_arg_9 := __local_var_2_3
		_ = arrayEq_arg_9
		result_4_7 := func() bool {
			arrayEq_leftValue := arrayEq_arg_8
			arrayEq_rightValue := arrayEq_arg_9
			arrayEq_left_10 := arrayEq_leftValue
			_ = arrayEq_left_10
			arrayEq_right_10 := arrayEq_rightValue
			_ = arrayEq_right_10
			return slices.Equal(arrayEq_left_10, arrayEq_right_10)
			return true
		}()
		_ = result_4_7
		message_5_10 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_2_3)).StrVal(), "\x0aActual:   ", gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl(), gopurs_runtime.StringArray(__local_var_3_4)).StrVal())
		__local_var_6_11 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_10))
		_ = __local_var_6_11
		var __t14 gopurs_runtime.Value
		if (result_4_7) != (true) {
			__t14 = gopurs_runtime.Apply(__local_var_6_11, gopurs_runtime.Value{})
		} else {
			__t14 = Get_Data_Unit_unit()
		}
		_dollar___unused_7_13 := __t14
		_ = _dollar___unused_7_13
		_dollar___unused_7_12 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_5_10), gopurs_runtime.Bool(result_4_7), gopurs_runtime.Value{})
		_ = _dollar___unused_7_12
		__local_var_8_15 := int64(len(Call_Main_flatten(gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Main_Binding[struct {
			P_label string
			P_line  int64
		}]{}, 3177043775, Rebox_Main_1274856246_4122662347))}))})))
		result_9_16 := (__local_var_8_15) == (int64(0))
		_ = result_9_16
		message_10_17 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_15))
		__local_var_11_18 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_10_17))
		_ = __local_var_11_18
		var __t21 gopurs_runtime.Value
		if (result_9_16) != (true) {
			__t21 = gopurs_runtime.Apply(__local_var_11_18, gopurs_runtime.Value{})
		} else {
			__t21 = Get_Data_Unit_unit()
		}
		_dollar___unused_12_20 := __t21
		_ = _dollar___unused_12_20
		_dollar___unused_12_19 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_10_17), gopurs_runtime.Bool(result_9_16), gopurs_runtime.Value{})
		_ = _dollar___unused_12_19
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_Binding__267875142(__eta_norm_1_0 GRec_Main_539514162, __eta_norm_0_1 string) *Constructor_Main_Binding[GRec_Main_539514162] {
	return (&Constructor_Main_Binding[GRec_Main_539514162]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_NonRec__4285879642(__eta_norm_0_0 *Constructor_Main_Binding[GRec_Main_539514162]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, Rebox_Main_1274856246_4122662347(__eta_norm_0_0)}))}
}

func Call_Main_Rec__1133290652(__eta_norm_0_0 []*Constructor_Main_Binding[GRec_Main_539514162]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](gopurs_runtime.BoxReboxedStructPtrSlice(__eta_norm_0_0, 3177043775, Rebox_Main_1274856246_4122662347))}))}
}

func Call_Main_flatten(v_0 gopurs_runtime.Value) []*Constructor_Main_Binding[GRec_Main_539514162] {
	{
		if v_0.Type == 9 && v_0.IntVal == 3480592549 {
			return []*Constructor_Main_Binding[struct {
				P_label string
				P_line  int64
			}]{Rebox_Main_4122662347_1274856246((*Constructor_Main_NonRec[gopurs_runtime.Value])(v_0.UnsafePtr).V0)}
		}
	}
	{
		if v_0.Type == 9 && v_0.IntVal == 4196596074 {
			return gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxStructPtrSlice((*Constructor_Main_Rec[gopurs_runtime.Value])(v_0.UnsafePtr).V0, 3177043775), Rebox_Main_4122662347_1274856246)
		}
	}
	{
		return gopurs_runtime.Fail[[]*Constructor_Main_Binding[struct {
			P_label string
			P_line  int64
		}]]("Failed pattern match")
	}
}

func Write_Main_describe(__wsb *gopurs_runtime.StringBuilder, v_0 *Constructor_Main_Binding[GRec_Main_539514162]) {
	__wsb.WriteString((v_0).V1)
	__wsb.WriteByte(byte(58))
	__wsb.WriteString((v_0).V0.P_label)
	__wsb.WriteByte(byte(58))
	__wsb.WriteInt((v_0).V0.P_line)
	return
}

func Call_Main_describe(v_0 *Constructor_Main_Binding[GRec_Main_539514162]) string {
	var __wsb gopurs_runtime.StringBuilder
	Write_Main_describe(&__wsb, v_0)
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
