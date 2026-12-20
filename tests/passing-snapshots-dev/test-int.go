package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Int_fromNumber(), gopurs_runtime.Float(-2147483648.0))
			_ = __local_var_0_0
			var __t1 gopurs_runtime.Value
			{
				if __local_var_0_0.Type == 9 && __local_var_0_0.IntVal == 930809136 && __local_var_0_0.UnsafePtr != nil {
					__t1 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_0_0.UnsafePtr).V0.IntVal))))
					goto end_branch_1
				}
			}
			{
				if __local_var_0_0.Type == 9 && __local_var_0_0.IntVal == 930809136 && __local_var_0_0.UnsafePtr == nil {
					__t1 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Nothing", 7))
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		}()
	})
	return cache_Main_main
}
