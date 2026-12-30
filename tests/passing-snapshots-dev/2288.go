package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_length() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_4_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length(gopurs_runtime.ArrayValues(__eta_0_4_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(Call_Main_length(func(_ca_src []int64) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
			}
			return _ca_out
		}(Call_Data_Array_go__range(int64(1), int64(10000))))))
		_unused6_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused6_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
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
				arr_2_loop = gopurs_runtime.ArrayValues(gopurs_runtime.Apply2(Get_Partial_Unsafe_unsafePartial(), gopurs_runtime.Func(func(_dollar_rdict_0_0_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(Get_Data_Array_Partial_tail(), _dollar_rdict_0_0_3)
				}), gopurs_runtime.Array(arr_2)))
				continue go__go_0_0_0
			}
		}
	}
}
