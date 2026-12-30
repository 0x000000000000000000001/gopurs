package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_usesShowTwice__1840873002() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_usesShowTwice__1840873002((_dollar_clause0_0_box.IntVal) != (0), __eta_norm_0_1_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__inlEff__dollar_clause0_0_1 := true
		_ = __inlEff__dollar_clause0_0_1
		__inlEff___eta_norm_0_1_2 := "Test"
		_ = __inlEff___eta_norm_0_1_2
		var __t7 gopurs_runtime.Value
		{
			if __inlEff__dollar_clause0_0_1 {
				__ffi_effect_arg_4 := gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__inlEff___eta_norm_0_1_2), "!")
				__t7 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
				goto end_branch_7
			}
		}
		{
			__ffi_effect_arg_6 := Data_Show_ShowStringImpl(__inlEff___eta_norm_0_1_2)
			__t7 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
		}
	end_branch_7:
		_unused5_1_0 := __t7
		_ = _unused5_1_0
		__ffi_effect_arg_9 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
	})
}

func Exec_Main_usesShowTwice__1840873002(_dollar_clause0_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	{
		if _dollar_clause0_0 {
			__ffi_effect_arg_1 := gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__eta_norm_0_1), "!")
			return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		}
	}
	{
		__ffi_effect_arg_3 := Data_Show_ShowStringImpl(__eta_norm_0_1)
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	}
}

func Call_Main_usesShowTwice__1840873002(_dollar_clause0_0 bool, __eta_norm_0_1 string) gopurs_runtime.Value {
	{
		if _dollar_clause0_0 {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString(Data_Show_ShowStringImpl(__eta_norm_0_1), "!")))
		}
	}
	{
		return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowStringImpl(__eta_norm_0_1)))
	}
}
