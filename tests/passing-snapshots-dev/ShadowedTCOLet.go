package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_2 := Data_Show_ShowNumberImpl(gopurs_runtime.Apply4(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func4(func(_dollar_rdict_0_0_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value, z_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if ((x_1.FloatVal()) == (1.0)) && (((z_3.FloatVal()) == (2.0)) && ((y_2.FloatVal()) == (3.0))) {
					__t1 = gopurs_runtime.Float(1.0)
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		}), gopurs_runtime.Float(1.0), gopurs_runtime.Float(3.0), gopurs_runtime.Float(2.0)).FloatVal())
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}
