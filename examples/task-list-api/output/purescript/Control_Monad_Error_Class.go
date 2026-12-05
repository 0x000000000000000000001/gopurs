package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Monad_Error_Class_308594153 = struct {
	P_Monad0     gopurs_runtime.Value
	P_throwError gopurs_runtime.Value
}

type GRec_Control_Monad_Error_Class_4159046420 = struct {
	P_MonadThrow0 gopurs_runtime.Value
	P_catchError  gopurs_runtime.Value
}

func Get_Control_Monad_Error_Class_MonadThrow_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 23967309, UnsafePtr: unsafe.Pointer(Call_Control_Monad_Error_Class_MonadThrow_dollar_Dict(UnboxRec_Control_Monad_Error_Class_308594153(x_0_box)))}
	})
}

func Get_Control_Monad_Error_Class_MonadError_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1402181699, UnsafePtr: unsafe.Pointer(Call_Control_Monad_Error_Class_MonadError_dollar_Dict(UnboxRec_Control_Monad_Error_Class_4159046420(x_0_box)))}
	})
}

func Get_Control_Monad_Error_Class_throwError() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Error_Class_throwError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Monad_Error_Class_catchError() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Error_Class_catchError(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Monad_Error_Class_catchError__2812822586() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Monad_Error_Class_catchError__2812822586)
}

func Get_Control_Monad_Error_Class_catchError__3400984492() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Monad_Error_Class_catchError__3400984492)
}

func Get_Control_Monad_Error_Class_try() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonadError_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Error_Class_try(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](dictMonadError_0_box))
	})
}

func Get_Control_Monad_Error_Class_try__770583209() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Error_Class_try__770583209)
}

func Get_Control_Monad_Error_Class_try__2899663753() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Error_Class_try__2899663753)
}

type Constructor_Control_Monad_Error_Class_MonadThrow[T_e any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004d006f006e00610064005f004500720072006f0072005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004d006f006e00610064005f004500720072006f0072005f0043006c006100730073005f004d006f006e00610064005400680072006f0077
func init() {
	gopurs_runtime.RegisterValueDict(23967309, "Constructor_Control_Monad_Error_Class_MonadThrow", "Monad0", "throwError")
}

type Constructor_Control_Monad_Error_Class_MonadError[T_e any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004d006f006e00610064005f004500720072006f0072005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004d006f006e00610064005f004500720072006f0072005f0043006c006100730073005f004d006f006e00610064004500720072006f0072
func init() {
	gopurs_runtime.RegisterValueDict(1402181699, "Constructor_Control_Monad_Error_Class_MonadError", "MonadThrow0", "catchError")
}

func Call_Control_Monad_Error_Class_MonadThrow_dollar_Dict(x_0 GRec_Control_Monad_Error_Class_308594153) *Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Control_Monad_Error_Class_308594153(x_0))
}

func Call_Control_Monad_Error_Class_MonadError_dollar_Dict(x_0 GRec_Control_Monad_Error_Class_4159046420) *Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](BoxRec_Control_Monad_Error_Class_4159046420(x_0))
}

func Call_Control_Monad_Error_Class_throwError(dict_0 *Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Monad_Error_Class_catchError(dict_0 *Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Monad_Error_Class_catchError__2812822586(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Monad_Error_Class_catchError__3400984492(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func Call_Control_Monad_Error_Class_try(dictMonadError_0 *Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]) gopurs_runtime.Value {
	Monad0_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonadError_0.V0, gopurs_runtime.Value{}), "Monad0"), gopurs_runtime.Value{})
	_ = Monad0_1_0
	var Functor0_2_1 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_1_0, "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
	_ = Functor0_2_1
	return gopurs_runtime.Func(func(a_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(dictMonadError_0.V1, gopurs_runtime.Apply2(Functor0_2_1.V0, Get_Data_Either_Right(), a_3), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Monad0_1_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_4})})
		}))
	})
}

func Call_Control_Monad_Error_Class_try__770583209(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V0, gopurs_runtime.Value{}), "Monad0"), gopurs_runtime.Value{}), "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Either_Right(), __eta_norm_0_0), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V0, gopurs_runtime.Value{}), "Monad0"), gopurs_runtime.Value{}), "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_1})})
	}))
}

func Call_Control_Monad_Error_Class_try__2899663753(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V0, gopurs_runtime.Value{}), "Monad0"), gopurs_runtime.Value{}), "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Either_Right(), __eta_norm_0_0), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff()).V0, gopurs_runtime.Value{}), "Monad0"), gopurs_runtime.Value{}), "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_1})})
	}))
}

func UnboxRec_Control_Monad_Error_Class_308594153(orig gopurs_runtime.Value) GRec_Control_Monad_Error_Class_308594153 {
	_ = orig
	clone := struct {
		P_Monad0     gopurs_runtime.Value
		P_throwError gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Monad0" && recordProjection_keys.K1 == "throwError" {
			clone.P_Monad0 = recordProjection_value0
			clone.P_throwError = recordProjection_value1
			return clone
		}
	}
	clone.P_Monad0 = gopurs_runtime.RecordGet(orig, "Monad0")
	clone.P_throwError = gopurs_runtime.RecordGet(orig, "throwError")
	return clone
}

func UnboxRec_Control_Monad_Error_Class_4159046420(orig gopurs_runtime.Value) GRec_Control_Monad_Error_Class_4159046420 {
	_ = orig
	clone := struct {
		P_MonadThrow0 gopurs_runtime.Value
		P_catchError  gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "MonadThrow0" && recordProjection_keys.K1 == "catchError" {
			clone.P_MonadThrow0 = recordProjection_value0
			clone.P_catchError = recordProjection_value1
			return clone
		}
	}
	clone.P_MonadThrow0 = gopurs_runtime.RecordGet(orig, "MonadThrow0")
	clone.P_catchError = gopurs_runtime.RecordGet(orig, "catchError")
	return clone
}

func BoxRec_Control_Monad_Error_Class_308594153(orig GRec_Control_Monad_Error_Class_308594153) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4d6f6e61645f4572726f725f436c617373_0, orig.P_Monad0, orig.P_throwError)
}

func BoxRec_Control_Monad_Error_Class_4159046420(orig GRec_Control_Monad_Error_Class_4159046420) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4d6f6e61645f4572726f725f436c617373_1, orig.P_MonadThrow0, orig.P_catchError)
}

var GopursRecordKeys_436f6e74726f6c5f4d6f6e61645f4572726f725f436c617373_0 = gopurs_runtime.InternRecordKeys2("Monad0", "throwError")

var GopursRecordKeys_436f6e74726f6c5f4d6f6e61645f4572726f725f436c617373_1 = gopurs_runtime.InternRecordKeys2("MonadThrow0", "catchError")
