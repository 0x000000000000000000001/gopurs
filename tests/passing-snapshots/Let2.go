package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_numSub()
}

var cache_Main_test gopurs_runtime.Value
var once_Main_test sync.Once

func Get_Main_test() gopurs_runtime.Value {
	once_Main_test.Do(func() {
		cache_Main_test = func() gopurs_runtime.Value {
			var Call_local_Main_g_0_0_0 func(float64) bool
			_ = Call_local_Main_g_0_0_0
			var Call_local_Main_f_0_1_1 func(float64) bool
			_ = Call_local_Main_f_0_1_1
			Call_local_Main_g_0_0_0 = func(v_1 float64) bool {
				var __t2 bool
				{
					if (v_1) == (0.0) {
						__t2 = true
						goto end_branch_2
					}
				}
				{
					__t2 = Call_local_Main_f_0_1_1((v_1) - (1.0))
				}
			end_branch_2:
				return __t2
			}
			Call_local_Main_f_0_1_1 = func(v_1 float64) bool {
				var __t3 bool
				{
					if (v_1) == (0.0) {
						__t3 = false
						goto end_branch_3
					}
				}
				{
					__t3 = Call_local_Main_g_0_0_0((v_1) - (1.0))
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
		var __t1 string
		{
			if (Get_Main_test().IntVal) != (0) {
				__t1 = "true"
				goto end_branch_1
			}
		}
		{
			__t1 = "false"
		}
	end_branch_1:
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t1))
		_dollar___unused_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_2
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}
