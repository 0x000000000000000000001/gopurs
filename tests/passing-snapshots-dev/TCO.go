package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_applyN gopurs_runtime.Value
var once_Main_applyN sync.Once

func Get_Main_applyN() gopurs_runtime.Value {
	once_Main_applyN.Do(func() {
		cache_Main_applyN = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_0 func(gopurs_runtime.Value, int64, gopurs_runtime.Value) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64, v2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var v2_3 gopurs_runtime.Value = v2_3_loop
					_ = v2_3
					var __t2 gopurs_runtime.Value
					{
						if (v1_2) <= (int64(0)) {
							__t2 = v_1
							goto end_branch_2
						}
					}
					{
						compose_outer_1 := v2_3
						compose_inner_1 := v_1
						v_1_loop = gopurs_runtime.Func(func(compose_x_1 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(compose_outer_1, gopurs_runtime.Apply(compose_inner_1, compose_x_1))
						})
						v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
						v2_3_loop = v2_3
						continue go__go_0_0_0
						__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func3(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value, v2_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_0(v_1_loop_val, v1_2_loop_val.IntVal, v2_3_loop_val)
			})
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}))
		}()
	})
	return cache_Main_applyN
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(0)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(1)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(2)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(3)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(4)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(int64(len(Call_Data_Array_span(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(Call_Data_Array_go__range(int64(1), int64(10000))))).P_init)))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(func() gopurs_runtime.Value {
			tailRecPure_state_8 := int64(0)
		tailRecPure_loop_8:
			for {
				if false {
					continue tailRecPure_loop_8
				}
				tailRecPure_param_8 := tailRecPure_state_8
				if (tailRecPure_param_8) < (int64(10000)) {
					tailRecPure_state_8 = gopurs_runtime.IntAdd(tailRecPure_param_8, int64(1))
					continue tailRecPure_loop_8
				}
				return gopurs_runtime.Int(int64(42))
			}
		}().IntVal)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}
