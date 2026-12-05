package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_point gopurs_runtime.Value
var once_Main_point sync.Once

func Get_Main_point() gopurs_runtime.Value {
	once_Main_point.Do(func() {
		cache_Main_point = gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Float(1.0), gopurs_runtime.Float(0.0))
	})
	return cache_Main_point
}

func Get_Main_getX() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_getX)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(1.0))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("OK", 2), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		v_3_5 := gopurs_runtime.RecordDict1("x", gopurs_runtime.RecordDict1("y", gopurs_runtime.StrWithCodeUnits("Nested", 6)))
		v_3_4 := gopurs_runtime.RecordGet(v_3_5, "x")
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.RecordGet(v_3_4, "y")), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_getX(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(v_0, "x")
}
