package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_snd() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snd(dict_0_0_box, gopurs_runtime.ArrayValues(_arg0_1_box))
	})
}

func Get_Main_snd__3363095101() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_snd__3363095101(dict_0_0_box, gopurs_runtime.BorrowFloatArray(_arg0_1_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Incorrect result from 'snd'."
		__ffi_effect_arg_2 := true
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

func Call_Main_snd(dict_0_0 gopurs_runtime.Value, _arg0_1 []gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (int64(len(_arg0_1))) == (int64(2)) {
			return gopurs_runtime.ArrayAccess(gopurs_runtime.Array(_arg0_1), 1)
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_snd__3363095101(dict_0_0 gopurs_runtime.Value, _arg0_1 []float64) float64 {
	{
		if (int64(len(_arg0_1))) == (int64(2)) {
			return gopurs_runtime.ArrayAccess(gopurs_runtime.FloatArray(_arg0_1), 1).FloatVal()
		}
	}
	{
		return gopurs_runtime.Fail[float64]("Failed pattern match")
	}
}
