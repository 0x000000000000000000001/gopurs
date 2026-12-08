package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_539514162 = struct {
	P_label string
	P_line  int64
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2813600053()
}

func Get_Main_go__map() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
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
		input_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Value{Type: 9, IntVal: 3480592549, UnsafePtr: unsafe.Pointer((&Constructor_Main_NonRec[gopurs_runtime.Value]{1, (&Constructor_Main_Binding[gopurs_runtime.Value]{1, gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.StrWithCodeUnits("typed", 5), gopurs_runtime.Int(int64(42))), "x"})}))})
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		value_2_1 := refRd_val_2
		arrayIntrinsic_arg_4 := Get_Main_describe()
		_ = arrayIntrinsic_arg_4
		arrayIntrinsic_arg_5 := Call_Main_flatten(value_2_1)
		_ = arrayIntrinsic_arg_5
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1268761764((&Constructor_Data_Show_Show[[]string]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showStringImpl())}), "", struct {
			P_actual   []string
			P_expected []string
		}{func() []string {
			arr_val_arrayMap5 := arrayIntrinsic_arg_5
			_ = arr_val_arrayMap5
			arr_go_arrayMap5 := arr_val_arrayMap5
			_ = arr_go_arrayMap5
			res_go_arrayMap5 := make([]string, len(arr_go_arrayMap5))
			for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
				res_go_arrayMap5[i_arrayMap5] = Call_Main_describe(v_arrayMap5)
			}
			return res_go_arrayMap5
		}(), []string{"x:typed:42"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", struct {
			P_actual   int64
			P_expected int64
		}{int64(len(Call_Main_flatten(gopurs_runtime.Value{Type: 9, IntVal: 4196596074, UnsafePtr: unsafe.Pointer((&Constructor_Main_Rec[gopurs_runtime.Value]{1, gopurs_runtime.UnboxStructPtrSlice[Constructor_Main_Binding[gopurs_runtime.Value]](gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Main_Binding[struct {
			P_label string
			P_line  int64
		}]{}, 3177043775, Rebox_Main_1274856246_4122662347))}))}))), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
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
	var __t0 []*Constructor_Main_Binding[struct {
		P_label string
		P_line  int64
	}]
	{
		if v_0.Type == 9 && v_0.IntVal == 3480592549 {
			__t0 = []*Constructor_Main_Binding[struct {
				P_label string
				P_line  int64
			}]{Rebox_Main_4122662347_1274856246((*Constructor_Main_NonRec[gopurs_runtime.Value])(v_0.UnsafePtr).V0)}
			goto end_branch_0
		}
	}
	{
		if v_0.Type == 9 && v_0.IntVal == 4196596074 {
			__t0 = gopurs_runtime.UnboxReboxedStructPtrSlice(gopurs_runtime.BoxStructPtrSlice((*Constructor_Main_Rec[gopurs_runtime.Value])(v_0.UnsafePtr).V0, 3177043775), Rebox_Main_4122662347_1274856246)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[[]*Constructor_Main_Binding[struct {
			P_label string
			P_line  int64
		}]]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_describe(v_0 *Constructor_Main_Binding[GRec_Main_539514162]) string {
	return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4((v_0).V1, ":", (v_0).V0.P_label, ":"), Data_Show_ShowIntImpl((v_0).V0.P_line))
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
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
