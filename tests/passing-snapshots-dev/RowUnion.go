package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_merge() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_merge)
}

func Get_Main_mergeWithExtras() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_mergeWithExtras)
}

var cache_Main_test1 gopurs_runtime.Value
var once_Main_test1 sync.Once

func Get_Main_test1() gopurs_runtime.Value {
	once_Main_test1.Do(func() {
		cache_Main_test1 = gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(int64(1))), gopurs_runtime.RecordDict1("y", gopurs_runtime.Bool(true)))
	})
	return cache_Main_test1
}

func Get_Main_withDefaults() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_withDefaults)
}

func Get_Main_withDefaultsClosed() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_withDefaultsClosed)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.Bool((gopurs_runtime.RecordGet(Get_Main_test1(), "y").IntVal) != (0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), gopurs_runtime.Bool((gopurs_runtime.RecordGet(Get_Main_test1(), "x").IntVal) == (int64(1))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Call_Main_merge(gopurs_runtime.Value{}), gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(int64(1))), gopurs_runtime.RecordDict3("x", "y", "z", gopurs_runtime.Int(int64(0)), gopurs_runtime.Bool(true), gopurs_runtime.Float(42.0))), "x").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(int64(1))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "x").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(int64(1))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "y").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict1("x", gopurs_runtime.Int(int64(1))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "z").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "x").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "y").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "z").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "x").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "y").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply2(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.Apply2(Get_Main_mergeImpl(), gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2))), gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1)))), "z").IntVal), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Proxy[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Subrow[T_r any, T_s any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0053007500620072006f0077
func init() {
	gopurs_runtime.RegisterValueDict(3309093968, "Constructor_Main_Subrow")
}

func Call_Main_merge(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Get_Main_mergeImpl()
}

func Call_Main_mergeWithExtras(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main_merge(gopurs_runtime.Value{})
}

func Call_Main_withDefaults(_dollar___unused_0 gopurs_runtime.Value, p_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_mergeImpl(), p_1, gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1))))
}

func Call_Main_withDefaultsClosed(_dollar___unused_0 gopurs_runtime.Value, _dollar___unused_1 gopurs_runtime.Value, p_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_mergeImpl(), p_2, gopurs_runtime.RecordDict2("y", "z", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(1))))
}

func Get_Main_mergeImpl() gopurs_runtime.Value {
	return _Gopurs_Main_MergeImpl
}
