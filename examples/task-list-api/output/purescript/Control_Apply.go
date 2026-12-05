package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Apply_1453456333 = struct {
	P_Functor0 gopurs_runtime.Value
	P_apply    gopurs_runtime.Value
}

func Get_Control_Apply_Apply_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(Call_Control_Apply_Apply_dollar_Dict(UnboxRec_Control_Apply_1453456333(x_0_box)))}
	})
}

func Get_Control_Apply_apply() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Apply_apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Apply_apply__1091377295() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Apply_apply__1091377295)
}

func Get_Control_Apply_applySecond() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictApply_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Apply_applySecond(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](dictApply_0_box))
	})
}

func Get_Control_Apply_applySecond__459791479() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Apply_applySecond__459791479)
}

type Constructor_Control_Apply_Apply[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004100700070006c0079:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004100700070006c0079005f004100700070006c0079
func init() {
	gopurs_runtime.RegisterValueDict(3032403085, "Constructor_Control_Apply_Apply", "Functor0", "apply")
}

func Call_Control_Apply_Apply_dollar_Dict(x_0 GRec_Control_Apply_1453456333) *Constructor_Control_Apply_Apply[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](BoxRec_Control_Apply_1453456333(x_0))
}

func Call_Control_Apply_apply(dict_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Apply_apply__1091377295(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Apply_applySecond(dictApply_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Functor0_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(dictApply_0.V0, gopurs_runtime.Value{}))
	_ = Functor0_1_0
	return gopurs_runtime.Func2(func(a_2 gopurs_runtime.Value, b_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(dictApply_0.V1, gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func2(func(v_4 gopurs_runtime.Value, x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		}), a_2), b_3)
	})
}

func Call_Control_Apply_applySecond__459791479(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_applyEffect()).V0, gopurs_runtime.Value{}), "map"), gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, x_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_3
	}), __eta_norm_1_0), __eta_norm_0_1)
}

func UnboxRec_Control_Apply_1453456333(orig gopurs_runtime.Value) GRec_Control_Apply_1453456333 {
	_ = orig
	clone := struct {
		P_Functor0 gopurs_runtime.Value
		P_apply    gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Functor0" && recordProjection_keys.K1 == "apply" {
			clone.P_Functor0 = recordProjection_value0
			clone.P_apply = recordProjection_value1
			return clone
		}
	}
	clone.P_Functor0 = gopurs_runtime.RecordGet(orig, "Functor0")
	clone.P_apply = gopurs_runtime.RecordGet(orig, "apply")
	return clone
}

func BoxRec_Control_Apply_1453456333(orig GRec_Control_Apply_1453456333) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c79_0, orig.P_Functor0, orig.P_apply)
}

func Get_Control_Apply_arrayApply() gopurs_runtime.Value {
	return _Gopurs_Control_Apply_ArrayApply
}

var GopursRecordKeys_436f6e74726f6c5f4170706c79_0 = gopurs_runtime.InternRecordKeys2("Functor0", "apply")
