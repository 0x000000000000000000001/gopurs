package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_3964942894 = struct {
	P_bar string
	P_baz string
	P_foo float64
}

type GRec_Main_4284954697 = struct {
	P_bar gopurs_runtime.Value
	P_baz string
	P_foo gopurs_runtime.Value
}

func Get_Main_mkRecord() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_w0_0_box gopurs_runtime.Value, _dollar_w1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_4284954697(Call_Main_mkRecord(_dollar_w0_0_box, _dollar_w1_1_box))
	})
}

func Get_Main_mkRecord__1520444190() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_w0_0_box gopurs_runtime.Value, _dollar_w1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3964942894(Call_Main_mkRecord__1520444190(_dollar_w0_0_box.FloatVal(), _dollar_w1_1_box.StrVal()))
	})
}

func Get_Main_getValue() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(true)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "true"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		_unused31_1_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused31_1_2
		_unused40_2_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused40_2_3
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

func Call_Main_mkRecord(_dollar_w0_0 gopurs_runtime.Value, _dollar_w1_1 gopurs_runtime.Value) GRec_Main_4284954697 {
	return GRec_Main_4284954697{_dollar_w1_1, "baz", _dollar_w0_0}
}

func Call_Main_mkRecord__1520444190(_dollar_w0_0 float64, _dollar_w1_1 string) GRec_Main_3964942894 {
	return GRec_Main_3964942894{_dollar_w1_1, "baz", _dollar_w0_0}
}

func BoxRec_Main_3964942894(orig GRec_Main_3964942894) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_bar), gopurs_runtime.Str(orig.P_baz), gopurs_runtime.Float(orig.P_foo))
}

func BoxRec_Main_4284954697(orig GRec_Main_4284954697) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_0, orig.P_bar, gopurs_runtime.Str(orig.P_baz), orig.P_foo)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys3("bar", "baz", "foo")
