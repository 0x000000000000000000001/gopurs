package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_applyN gopurs_runtime.Value
var once_Main_applyN sync.Once

func Get_Main_applyN() gopurs_runtime.Value {
	once_Main_applyN.Do(func() {
		cache_Main_applyN = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_0 func(gopurs_runtime.Value, int64, gopurs_runtime.Value) gopurs_runtime.Value = func(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64, _dollar_clause2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
					}
					var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
					_ = _dollar_clause0_1
					var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
					_ = _dollar_clause1_2
					var _dollar_clause2_3 gopurs_runtime.Value = _dollar_clause2_3_loop
					_ = _dollar_clause2_3
					var __t2 gopurs_runtime.Value
					{
						if (_dollar_clause1_2) <= (int64(0)) {
							__t2 = _dollar_clause0_1
							goto end_branch_2
						}
					}
					{
						compose_outer_1 := _dollar_clause2_3
						compose_inner_1 := _dollar_clause0_1
						_dollar_clause0_1_loop = gopurs_runtime.Func(func(compose_x_1 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(compose_outer_1, gopurs_runtime.Apply(compose_inner_1, compose_x_1))
						})
						_dollar_clause1_2_loop = gopurs_runtime.IntSub(_dollar_clause1_2, int64(1))
						_dollar_clause2_3_loop = _dollar_clause2_3
						continue go__go_0_0_0
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func3(func(_dollar_clause0_1_loop_val gopurs_runtime.Value, _dollar_clause1_2_loop_val gopurs_runtime.Value, _dollar_clause2_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_0(_dollar_clause0_1_loop_val, _dollar_clause1_2_loop_val.IntVal, _dollar_clause2_3_loop_val)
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
		_unused10_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused10_1_1
		_unused16_2_2 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(1)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _unused16_2_2
		_unused22_3_3 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(2)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _unused22_3_3
		_unused28_4_4 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(3)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _unused28_4_4
		_unused34_5_5 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply3(Get_Main_applyN(), gopurs_runtime.Int(int64(4)), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = _unused34_5_5
		_unused45_6_6 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(int64(gopurs_runtime.ArrayLength(gopurs_runtime.RecordGet(Call_Data_Array_span(gopurs_runtime.Func(func(_unused42_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(true)
		}), func(_ca_src []int64) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
			}
			return _ca_out
		}(Call_Data_Array_go__range(int64(1), int64(10000)))), "init"))))), gopurs_runtime.Value{})
		_ = _unused45_6_6
		_unused58_7_7 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(func() gopurs_runtime.Value {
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
		_ = _unused58_7_7
		__ffi_effect_arg_10 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
	})
}
