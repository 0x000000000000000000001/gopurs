package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_B_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer(Call_Main_B_dollar_Dict(func() struct {
			P_b gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_b gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "b" {
					clone.P_b = recordProjection_data.V0
					return clone
				}
			}
			clone.P_b = gopurs_runtime.RecordGet(orig, "b")
			return clone
		}()))}
	})
}

func Get_Main_B_dollar_Dict__313467447() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer(Rebox_Main_2084057936_3159052616(Call_Main_B_dollar_Dict__313467447(func() struct {
			P_b gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_b gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "b" {
					clone.P_b = recordProjection_data.V0
					return clone
				}
			}
			clone.P_b = gopurs_runtime.RecordGet(orig, "b")
			return clone
		}())))}
	})
}

func Get_Main_A_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4219254943, UnsafePtr: unsafe.Pointer(Call_Main_A_dollar_Dict(func() struct {
			P_a gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_a gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "a" {
					clone.P_a = recordProjection_data.V0
					return clone
				}
			}
			clone.P_a = gopurs_runtime.RecordGet(orig, "a")
			return clone
		}()))}
	})
}

func Get_Main_A_dollar_Dict__3954613399() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4219254943, UnsafePtr: unsafe.Pointer(Rebox_Main_2868984691_3943979371(Call_Main_A_dollar_Dict__3954613399(func() struct {
			P_a gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_a gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "a" {
					clone.P_a = recordProjection_data.V0
					return clone
				}
			}
			clone.P_a = gopurs_runtime.RecordGet(orig, "a")
			return clone
		}())))}
	})
}

func Get_Main_b() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_b(gopurs_runtime.CoerceToStruct[Constructor_Main_B[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_b__386776680() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Rebox_Main_3159052616_2084057936(gopurs_runtime.CoerceToStruct[Constructor_Main_B[gopurs_runtime.Value]](Get_Main_bNumber())).V0, __eta_norm_0_0)
	})
}

func Get_Main_a__3468437384() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Rebox_Main_3943979371_2868984691(gopurs_runtime.CoerceToStruct[Constructor_Main_A[gopurs_runtime.Value]](Get_Main_aNumber())).V0, __eta_norm_0_0)
	})
}

var cache_Main_bNumber gopurs_runtime.Value
var once_Main_bNumber sync.Once

func Get_Main_bNumber() gopurs_runtime.Value {
	once_Main_bNumber.Do(func() {
		cache_Main_bNumber = gopurs_runtime.Value{Type: 9, IntVal: 4250879068, UnsafePtr: unsafe.Pointer(Rebox_Main_2084057936_3159052616((&Constructor_Main_B[float64]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (v_0.FloatVal()) == (0.0) {
					__t0 = gopurs_runtime.Bool(false)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Apply(Get_Main_a__3468437384(), gopurs_runtime.Float((v_0.FloatVal())-(1.0)))
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_bNumber
}

var cache_Main_aNumber gopurs_runtime.Value
var once_Main_aNumber sync.Once

func Get_Main_aNumber() gopurs_runtime.Value {
	once_Main_aNumber.Do(func() {
		cache_Main_aNumber = gopurs_runtime.Value{Type: 9, IntVal: 4219254943, UnsafePtr: unsafe.Pointer(Rebox_Main_2868984691_3943979371((&Constructor_Main_A[float64]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (v_0.FloatVal()) == (0.0) {
					__t0 = gopurs_runtime.Bool(true)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Apply(Get_Main_b__386776680(), gopurs_runtime.Float((v_0.FloatVal())-(1.0)))
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_aNumber
}

func Get_Main_a() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_a(gopurs_runtime.CoerceToStruct[Constructor_Main_A[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((gopurs_runtime.Apply(Get_Main_a__3468437384(), gopurs_runtime.Float(8.0)).IntVal) != (0))), gopurs_runtime.Value{})
		_ = __local_var_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_B[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0042
func init() {
	gopurs_runtime.RegisterValueDict(4250879068, "Constructor_Main_B", "b")
}

type Constructor_Main_A[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0041
func init() {
	gopurs_runtime.RegisterValueDict(4219254943, "Constructor_Main_A", "a")
}

func Call_Main_B_dollar_Dict(x_0 struct {
	P_b gopurs_runtime.Value
}) *Constructor_Main_B[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_B[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_b)
	}())
}

func Call_Main_B_dollar_Dict__313467447(x_0 struct {
	P_b gopurs_runtime.Value
}) *Constructor_Main_B[float64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_B[float64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_b)
	}())
}

func Call_Main_A_dollar_Dict(x_0 struct {
	P_a gopurs_runtime.Value
}) *Constructor_Main_A[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_A[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
	}())
}

func Call_Main_A_dollar_Dict__3954613399(x_0 struct {
	P_a gopurs_runtime.Value
}) *Constructor_Main_A[float64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_A[float64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
	}())
}

func Call_Main_b(dict_0 *Constructor_Main_B[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_a(dict_0 *Constructor_Main_A[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_2084057936_3159052616(in *Constructor_Main_B[float64]) *Constructor_Main_B[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_B[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2868984691_3943979371(in *Constructor_Main_A[float64]) *Constructor_Main_A[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_A[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3159052616_2084057936(in *Constructor_Main_B[gopurs_runtime.Value]) *Constructor_Main_B[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_B[float64])(unsafe.Pointer(in))
}

func Rebox_Main_3943979371_2868984691(in *Constructor_Main_A[gopurs_runtime.Value]) *Constructor_Main_A[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_A[float64])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("b")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("a")
