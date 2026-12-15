package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_null() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_null(gopurs_runtime.ArrayValues(v_0_box)))
	})
}

func Get_Main_comparing() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_comparing(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
	})
}

var cache_Main_test gopurs_runtime.Value
var once_Main_test sync.Once

func Get_Main_test() gopurs_runtime.Value {
	once_Main_test.Do(func() {
		cache_Main_test = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 bool, ordCmp_y_0 bool) uint32 {
			if (!(ordCmp_x_0)) && (ordCmp_y_0) {
				return uint32(1527465420)
			}
			if (ordCmp_x_0) == (ordCmp_y_0) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(false, false)), UnsafePtr: nil}.IntVal)), UnsafePtr: nil}
	})
	return cache_Main_test
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering()), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(Get_Main_test().IntVal)), UnsafePtr: nil})
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_null(v_0 []gopurs_runtime.Value) bool {
	return (int64(len(v_0))) == (int64(0))
}

func Call_Main_comparing(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	compare_1_0 := Call_Data_Ord_compare(dictOrd_0)
	return gopurs_runtime.Func3(func(f_2 gopurs_runtime.Value, x_3 gopurs_runtime.Value, y_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(compare_1_0, gopurs_runtime.Apply(f_2, x_3), gopurs_runtime.Apply(f_2, y_4))
	})
}
