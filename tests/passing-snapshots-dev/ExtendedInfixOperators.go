package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_comparing() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dict_0_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value, y_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Main_comparing(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dict_0_0_box), f_1_box, x_2_box, y_3_box)), UnsafePtr: nil}
	})
}

func Get_Main_null() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_null(gopurs_runtime.ArrayValues(_dollar_clause0_0_box)))
	})
}

var cache_Main_test gopurs_runtime.Value
var once_Main_test sync.Once

func Get_Main_test() gopurs_runtime.Value {
	once_Main_test.Do(func() {
		cache_Main_test = gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 bool, ordCmp_y_0 bool) uint32 {
			if (!(ordCmp_x_0)) && (ordCmp_y_0) {
				return uint32(1527465420)
			}
			if (ordCmp_x_0) == (ordCmp_y_0) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(false, false)), UnsafePtr: nil}
	})
	return cache_Main_test
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering()), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(Get_Main_test().IntVal)), UnsafePtr: nil})
		_unused5_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused5_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_comparing(dict_0_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], f_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) uint32 {
	return uint32(gopurs_runtime.Apply2(dict_0_0.V1, gopurs_runtime.Apply(f_1, x_2), gopurs_runtime.Apply(f_1, y_3)).IntVal)
}

func Call_Main_null(_dollar_clause0_0 []gopurs_runtime.Value) bool {
	return (int64(len(_dollar_clause0_0))) == (int64(0))
}
