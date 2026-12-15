package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_doIt() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_set() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Testing..."
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		b_0_0 := gopurs_runtime.Apply(Get_Main_set(), gopurs_runtime.Value{})
		_ = b_0_0
		var __t3 gopurs_runtime.Value
		{
			if (b_0_0.IntVal) != (0) {
				__ffi_effect_arg_2 := "Done"
				__t3 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
				goto end_branch_3
			}
		}
		{
			__t3 = gopurs_runtime.Apply(gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.StrWithCodeUnits("Failed", 6)), gopurs_runtime.Value{})
		}
	end_branch_3:
		return __t3
	})
}
