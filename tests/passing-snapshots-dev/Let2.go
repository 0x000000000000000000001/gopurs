package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_test gopurs_runtime.Value
var once_Main_test sync.Once

func Get_Main_test() gopurs_runtime.Value {
	once_Main_test.Do(func() {
		cache_Main_test = func() gopurs_runtime.Value {
			var Call_local_Main_g_0_0_0 func(float64) bool
			_ = Call_local_Main_g_0_0_0
			var Call_local_Main_f_0_1_1 func(float64) bool
			_ = Call_local_Main_f_0_1_1
			Call_local_Main_g_0_0_0 = func(_dollar_clause0_1 float64) bool {
				var __t2 bool
				{
					if (_dollar_clause0_1) == (0.0) {
						__t2 = true
						goto end_branch_2
					}
				}
				{
					__t2 = Call_local_Main_f_0_1_1((_dollar_clause0_1) - (1.0))
				}
			end_branch_2:
				return __t2
			}
			Call_local_Main_f_0_1_1 = func(_dollar_clause0_1 float64) bool {
				var __t3 bool
				{
					if (_dollar_clause0_1) == (0.0) {
						__t3 = false
						goto end_branch_3
					}
				}
				{
					__t3 = Call_local_Main_g_0_0_0((_dollar_clause0_1) - (1.0))
				}
			end_branch_3:
				return __t3
			}
			return gopurs_runtime.Bool((Call_local_Main_f_0_1_1(1.0)) != (true))
		}()
	})
	return cache_Main_test
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()), gopurs_runtime.Bool((Get_Main_test().IntVal) != (0)))
		_unused5_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused5_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}
