package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_snd() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, _arg0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_snd(dict_0_0_box, gopurs_runtime.ArrayValues(_arg0_1_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("Incorrect result from 'snd'.", 28), gopurs_runtime.Bool((gopurs_runtime.Apply(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar_rdict_0_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Float(2.0)
		})).FloatVal()) == (2.0)))
		_unused9_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused9_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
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
