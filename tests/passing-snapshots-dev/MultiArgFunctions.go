package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_g)
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_f)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Function_Uncurried_runFn0(), gopurs_runtime.Apply(Get_Data_Function_Uncurried_mkFn0(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.0)))
		})))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))}), "show"), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(0.0), gopurs_runtime.Float(0.0)).FloatVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___scc_g(__scc_state int64, __scc_p0_loop gopurs_runtime.Value, __scc_p1_loop gopurs_runtime.Value) gopurs_runtime.Value {
__scc_loop_g:
	for {
		if false {
			continue __scc_loop_g
		}
		switch __scc_state {
		case 0:
			var __local_var_0 gopurs_runtime.Value = __scc_p0_loop
			_ = __local_var_0
			var __local_var_1 gopurs_runtime.Value = __scc_p1_loop
			_ = __local_var_1
			var __t5 gopurs_runtime.Value
			{
				var __t_tag_1 uint32 = func(ordCmp_x_0 float64, ordCmp_y_0 float64) uint32 {
					if (ordCmp_x_0) < (ordCmp_y_0) {
						return uint32(1527465420)
					}
					if (ordCmp_x_0) == (ordCmp_y_0) {
						return uint32(902936544)
					}
					return uint32(380165415)
				}(__local_var_0.FloatVal(), 0.0)
				_ = __t_tag_1
				var __t_or_4 bool = true
				if !((uint32(__t_tag_1) == 380165415) != (true)) {
					var __t_tag_3 uint32 = func(ordCmp_x_2 float64, ordCmp_y_2 float64) uint32 {
						if (ordCmp_x_2) < (ordCmp_y_2) {
							return uint32(1527465420)
						}
						if (ordCmp_x_2) == (ordCmp_y_2) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}(__local_var_1.FloatVal(), 0.0)
					_ = __t_tag_3
					__t_or_4 = (uint32(__t_tag_3) == 380165415) != (true)
				}
				if __t_or_4 {
					__t5 = __local_var_1
					goto end_branch_5
				}
			}
			{
				__scc_state = int64(1)
				__scc_p0_loop = gopurs_runtime.Float((__local_var_0.FloatVal()) - (0.0))
				__scc_p1_loop = gopurs_runtime.Float((__local_var_1.FloatVal()) - (0.0))
				continue __scc_loop_g
				__t5 = gopurs_runtime.Float(func() float64 { panic("unreachable") }())
			}
		end_branch_5:
			return __t5
		case 1:
			var __local_var_0 gopurs_runtime.Value = __scc_p0_loop
			_ = __local_var_0
			var __local_var_1 gopurs_runtime.Value = __scc_p1_loop
			_ = __local_var_1
			return gopurs_runtime.Float((gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(__local_var_0.FloatVal()), gopurs_runtime.Float(__local_var_1.FloatVal())).FloatVal()) + (gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(__local_var_1.FloatVal()), gopurs_runtime.Float(__local_var_0.FloatVal())).FloatVal()))
		default:
			panic("unreachable mutual-rec state")
		}
	}
}

func Call_Main_g(__local_var_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main___scc_g(int64(0), __local_var_0, __local_var_1)
}

func Call_Main_f(__local_var_0 gopurs_runtime.Value, __local_var_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main___scc_g(int64(1), __local_var_0, __local_var_1)
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}
