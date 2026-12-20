package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(expected_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(expected_0_box.StrVal())
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Main_check("")
		_unused3_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused3_1_1
		_unused7_2_2 := gopurs_runtime.Apply(Call_Main_check("quotes\" slash\\"), gopurs_runtime.Value{})
		_ = _unused7_2_2
		_unused11_3_3 := gopurs_runtime.Apply(Call_Main_check("\x00\x08\x09\x0a\x0d\x1f\x7f"), gopurs_runtime.Value{})
		_ = _unused11_3_3
		_unused15_4_4 := gopurs_runtime.Apply(Call_Main_check("é漢€💻𝄞  "), gopurs_runtime.Value{})
		_ = _unused15_4_4
		_unused19_5_5 := gopurs_runtime.Apply(Call_Main_check("𝌆"), gopurs_runtime.Value{})
		_ = _unused19_5_5
		_unused23_6_6 := gopurs_runtime.Apply(Call_Main_check("\xed\xa0\x80"), gopurs_runtime.Value{})
		_ = _unused23_6_6
		_unused27_7_7 := gopurs_runtime.Apply(Call_Main_check("\xed\xbf\xbf"), gopurs_runtime.Value{})
		_ = _unused27_7_7
		_unused31_8_8 := gopurs_runtime.Apply(Call_Main_check("a\xed\xa0\x80z"), gopurs_runtime.Value{})
		_ = _unused31_8_8
		_unused35_9_9 := gopurs_runtime.Apply(Call_Main_check("\xed\xa0\x80𐀀\xed\xbf\xbf"), gopurs_runtime.Value{})
		_ = _unused35_9_9
		_unused39_10_10 := gopurs_runtime.Apply(Call_Main_check("math.Abs(1); unsafe.Pointer(nil); sync.Once{}; gopurs_runtime.Value{}"), gopurs_runtime.Value{})
		_ = _unused39_10_10
		_unused43_11_11 := gopurs_runtime.Apply(Call_Main_check("/* sync.Once */ // unsafe.Pointer\x0a\"math.Abs\""), gopurs_runtime.Value{})
		_ = _unused43_11_11
		__ffi_effect_arg_13 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_13)
	})
}

func Call_Main_check(expected_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		reference_2_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(expected_0))
		refRd_st_2 := gopurs_runtime.AsEffectRef(reference_2_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		actual_3_1 := refRd_val_2
		message_4_3 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_0), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_1.StrVal()))
		result_5_4 := (actual_3_1.StrVal()) == (expected_0)
		_ = result_5_4
		__local_var_6_5 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_3))
		_ = __local_var_6_5
		var __t7 gopurs_runtime.Value
		if (result_5_4) != (true) {
			__t7 = gopurs_runtime.Apply(__local_var_6_5, gopurs_runtime.Value{})
		} else {
			__t7 = Get_Data_Unit_unit()
		}
		_unused21_7_6 := __t7
		_ = _unused21_7_6
		__ffi_effect_arg_9 := message_4_3
		__ffi_effect_arg_10 := result_5_4
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_10)
	})
}
