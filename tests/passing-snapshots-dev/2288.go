package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_length() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length(gopurs_runtime.ArrayValues(__eta_0_4_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.Int(Call_Main_length(gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(Call_Data_Array_go__range(int64(1), int64(10000)))))))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_length(__eta_0_4 []gopurs_runtime.Value) int64 {
	{
		var acc_1_loop int64 = int64(0)
		_ = acc_1_loop
		var arr_2_loop []gopurs_runtime.Value = __eta_0_4
		_ = arr_2_loop
	go__go_0_0_0:
		for {
			if false {
				continue go__go_0_0_0
			}
			var acc_1 int64 = acc_1_loop
			_ = acc_1
			var arr_2 []gopurs_runtime.Value = arr_2_loop
			_ = arr_2
			{
				if Call_Data_Array_null(arr_2) {
					return acc_1
				}
			}
			{
				acc_1_loop = gopurs_runtime.IntAdd(acc_1, int64(1))
				arr_2_loop = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(Get_Data_Array_Partial_tail(), gopurs_runtime.Value{})
				}), gopurs_runtime.Array(arr_2)))
				continue go__go_0_0_0
			}
		}
	}
}
