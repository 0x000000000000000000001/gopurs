package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1720119495 = struct {
	P_Su0 gopurs_runtime.Value
	P_cl  gopurs_runtime.Value
}

func Get_Main_Su_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 999349368, UnsafePtr: unsafe.Pointer(Call_Main_Su_dollar_Dict(func() struct {
			P_su gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_su gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "su" {
					clone.P_su = recordProjection_data.V0
					return clone
				}
			}
			clone.P_su = gopurs_runtime.RecordGet(orig, "su")
			return clone
		}()))}
	})
}

func Get_Main_Su_dollar_Dict__229017040() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 999349368, UnsafePtr: unsafe.Pointer(Rebox_Main_673865076_3110518380(Call_Main_Su_dollar_Dict__229017040(func() struct {
			P_su gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_su gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "su" {
					clone.P_su = recordProjection_data.V0
					return clone
				}
			}
			clone.P_su = gopurs_runtime.RecordGet(orig, "su")
			return clone
		}())))}
	})
}

func Get_Main_Cl_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2792887505, UnsafePtr: unsafe.Pointer(Call_Main_Cl_dollar_Dict(UnboxRec_Main_1720119495(x_0_box)))}
	})
}

func Get_Main_Cl_dollar_Dict__3543401801() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2792887505, UnsafePtr: unsafe.Pointer(Rebox_Main_203979197_636750501(Call_Main_Cl_dollar_Dict__3543401801(UnboxRec_Main_1720119495(x_0_box))))}
	})
}

var cache_Main_suNumber gopurs_runtime.Value
var once_Main_suNumber sync.Once

func Get_Main_suNumber() gopurs_runtime.Value {
	once_Main_suNumber.Do(func() {
		cache_Main_suNumber = gopurs_runtime.Value{Type: 9, IntVal: 999349368, UnsafePtr: unsafe.Pointer(Rebox_Main_673865076_3110518380((&Constructor_Main_Su[float64]{1, gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Float((n_0.FloatVal()) + (1.0))
		})})))}
	})
	return cache_Main_suNumber
}

func Get_Main_su() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_su(gopurs_runtime.CoerceToStruct[Constructor_Main_Su[gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Main_clNumber gopurs_runtime.Value
var once_Main_clNumber sync.Once

func Get_Main_clNumber() gopurs_runtime.Value {
	once_Main_clNumber.Do(func() {
		cache_Main_clNumber = gopurs_runtime.Value{Type: 9, IntVal: 2792887505, UnsafePtr: unsafe.Pointer(Rebox_Main_203979197_636750501((&Constructor_Main_Cl[float64]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 999349368, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Su[gopurs_runtime.Value]](Get_Main_suNumber()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 999349368, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Su[gopurs_runtime.Value]](Get_Main_suNumber()))}
		}), gopurs_runtime.Func2(func(n_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Float((n_0.FloatVal()) + (m_1.FloatVal()))
		})})))}
	})
	return cache_Main_clNumber
}

func Get_Main_su__357548329() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_su__357548329(__eta_norm_0_0_box.FloatVal()))
	})
}

func Get_Main_cl() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_cl(gopurs_runtime.CoerceToStruct[Constructor_Main_Cl[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_cl__2036852545() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_cl__2036852545(__eta_norm_1_0_box.FloatVal(), __eta_norm_0_1_box.FloatVal()))
	})
}

func Get_Main_test() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictCl_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_test(gopurs_runtime.CoerceToStruct[Constructor_Main_Cl[gopurs_runtime.Value]](dictCl_0_box))
	})
}

func Get_Main_test__1154581071() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_test__1154581071(__eta_norm_0_0_box.FloatVal()))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(21.0)), gopurs_runtime.Value{})
		_ = __local_var_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Su[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530075
func init() {
	gopurs_runtime.RegisterValueDict(999349368, "Constructor_Main_Su", "su")
}

type Constructor_Main_Cl[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006c
func init() {
	gopurs_runtime.RegisterValueDict(2792887505, "Constructor_Main_Cl", "Su0", "cl")
}

func Call_Main_Su_dollar_Dict(x_0 struct {
	P_su gopurs_runtime.Value
}) *Constructor_Main_Su[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Su[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_su)
	}())
}

func Call_Main_Su_dollar_Dict__229017040(x_0 struct {
	P_su gopurs_runtime.Value
}) *Constructor_Main_Su[float64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Su[float64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_su)
	}())
}

func Call_Main_Cl_dollar_Dict(x_0 GRec_Main_1720119495) *Constructor_Main_Cl[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Cl[gopurs_runtime.Value]](BoxRec_Main_1720119495(x_0))
}

func Call_Main_Cl_dollar_Dict__3543401801(x_0 GRec_Main_1720119495) *Constructor_Main_Cl[float64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Cl[float64]](BoxRec_Main_1720119495(x_0))
}

func Call_Main_su(dict_0 *Constructor_Main_Su[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_su__357548329(__eta_norm_0_0 float64) float64 {
	return (__eta_norm_0_0) + (1.0)
}

func Call_Main_cl(dict_0 *Constructor_Main_Cl[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Main_cl__2036852545(__eta_norm_1_0 float64, __eta_norm_0_1 float64) float64 {
	return (__eta_norm_1_0) + (__eta_norm_0_1)
}

func Call_Main_test(dictCl_0 *Constructor_Main_Cl[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Su0_1_0 *Constructor_Main_Su[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Main_Su[gopurs_runtime.Value]](gopurs_runtime.Apply(dictCl_0.V0, gopurs_runtime.Value{}))
	_ = Su0_1_0
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Su0_1_0.V0, gopurs_runtime.Apply2(dictCl_0.V1, a_2, a_2))
	})
}

func Call_Main_test__1154581071(__eta_norm_0_0 float64) float64 {
	return ((__eta_norm_0_0) + (__eta_norm_0_0)) + (1.0)
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}

func Rebox_Main_203979197_636750501(in *Constructor_Main_Cl[float64]) *Constructor_Main_Cl[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Cl[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3110518380_673865076(in *Constructor_Main_Su[gopurs_runtime.Value]) *Constructor_Main_Su[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Su[float64])(unsafe.Pointer(in))
}

func Rebox_Main_673865076_3110518380(in *Constructor_Main_Su[float64]) *Constructor_Main_Su[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Su[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_1720119495(orig gopurs_runtime.Value) GRec_Main_1720119495 {
	_ = orig
	clone := struct {
		P_Su0 gopurs_runtime.Value
		P_cl  gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Su0" && recordProjection_keys.K1 == "cl" {
			clone.P_Su0 = recordProjection_value0
			clone.P_cl = recordProjection_value1
			return clone
		}
	}
	clone.P_Su0 = gopurs_runtime.RecordGet(orig, "Su0")
	clone.P_cl = gopurs_runtime.RecordGet(orig, "cl")
	return clone
}

func BoxRec_Main_1720119495(orig GRec_Main_1720119495) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, orig.P_Su0, orig.P_cl)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("su")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("Su0", "cl")
