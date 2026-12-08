package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_logShow() gopurs_runtime.Value {
	return Get_Effect_Console_logShow__2985308633()
}

func Get_Main_sum() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictSemiring_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value, y_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sum(gopurs_runtime.CoerceToStruct[Constructor_Data_Semiring_Semiring[gopurs_runtime.Value]](dictSemiring_0_box), x_1_box, y_2_box)
	})
}

func Get_Main_sum__4086903470() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sum__4086903470(__eta0_0_box.IntVal, __eta1_1_box.IntVal))
	})
}

func Get_Main_sum__1069076592() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_sum__1069076592(__eta_norm_1_0_box.FloatVal(), __eta_norm_0_1_box.FloatVal()))
	})
}

func Get_Main_sum1() gopurs_runtime.Value {
	return Get_Main_sum__4086903470()
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(3.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(int64(3))), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_sum(dictSemiring_0 *Constructor_Data_Semiring_Semiring[gopurs_runtime.Value], x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictSemiring_0.V0, x_1, y_2)
}

func Call_Main_sum__4086903470(__eta0_0 int64, __eta1_1 int64) int64 {
	return gopurs_runtime.IntAdd(__eta0_0, __eta1_1)
}

func Call_Main_sum__1069076592(__eta_norm_1_0 float64, __eta_norm_0_1 float64) float64 {
	return (__eta_norm_1_0) + (__eta_norm_0_1)
}
