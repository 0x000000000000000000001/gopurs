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
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Main_check("quotes\" slash\\"), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Main_check("\x00\x08\x09\x0a\x0d\x1f\x7f"), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply(Call_Main_check("é漢€💻𝄞  "), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply(Call_Main_check("𝌆"), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply(Call_Main_check("\xed\xa0\x80"), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply(Call_Main_check("\xed\xbf\xbf"), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply(Call_Main_check("a\xed\xa0\x80z"), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply(Call_Main_check("\xed\xa0\x80𐀀\xed\xbf\xbf"), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply(Call_Main_check("math.Abs(1); unsafe.Pointer(nil); sync.Once{}; gopurs_runtime.Value{}"), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply(Call_Main_check("/* sync.Once */ // unsafe.Pointer\x0a\"math.Abs\""), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
		result_4_3 := (actual_3_1.StrVal()) == (expected_0)
		_ = result_4_3
		message_5_4 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowStringImpl(expected_0), "\x0aActual:   ", Data_Show_ShowStringImpl(actual_3_1.StrVal()))
		__local_var_6_5 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_5_4))
		_ = __local_var_6_5
		var __t7 gopurs_runtime.Value
		if (result_4_3) != (true) {
			__t7 = gopurs_runtime.Apply(__local_var_6_5, gopurs_runtime.Value{})
		} else {
			__t7 = Get_Data_Unit_unit()
		}
		_dollar___unused_7_6 := __t7
		_ = _dollar___unused_7_6
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_5_4), gopurs_runtime.Bool(result_4_3), gopurs_runtime.Value{})
	})
}
