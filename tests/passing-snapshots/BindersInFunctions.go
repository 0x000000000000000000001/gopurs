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
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Incorrect result from 'snd'.", 28), gopurs_runtime.Bool(true))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_snd(_dollar___unused_0 gopurs_runtime.Value, v_1 []gopurs_runtime.Value) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if (int64(len(v_1))) == (int64(2)) {
			__t0 = gopurs_runtime.ArrayAccess(gopurs_runtime.Array(v_1), 1)
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Call_Main_snd__689548512(v_0 []float64) float64 {
	var __t0 float64
	{
		if (int64(len(v_0))) == (int64(2)) {
			__t0 = gopurs_runtime.ArrayAccess(gopurs_runtime.FloatArray(v_0), 1).FloatVal()
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[float64]("Failed pattern match")
	}
end_branch_0:
	return __t0
}
