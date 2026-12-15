package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_snd() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar___unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snd(_dollar___unused_0_box, gopurs_runtime.ArrayValues(v_1_box))
	})
}

func Get_Main_snd__689548512() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_snd__689548512(gopurs_runtime.BorrowFloatArray(v_0_box)))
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

func Call_Main_snd(_dollar___unused_0 gopurs_runtime.Value, v_1 []gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (int64(len(v_1))) == (int64(2)) {
			return gopurs_runtime.ArrayAccess(gopurs_runtime.Array(v_1), 1)
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}

func Call_Main_snd__689548512(v_0 []float64) float64 {
	{
		if (int64(len(v_0))) == (int64(2)) {
			return gopurs_runtime.ArrayAccess(gopurs_runtime.FloatArray(v_0), 1).FloatVal()
		}
	}
	{
		return gopurs_runtime.Fail[float64]("Failed pattern match")
	}
}
