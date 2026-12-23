package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_length() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length(gopurs_runtime.ArrayValues(__eta_0_3_box)))
	})
}

func Get_Main_length__1126613660() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length__1126613660(gopurs_runtime.UnboxIntArray(__eta0_0_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		nativeArray_arg_1 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		__ffi_effect_arg_2 := Data_Show_ShowIntImpl(Call_Main_length__1126613660(gopurs_runtime.BorrowIntArray(nativeArray_arg_1)))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

func Call_Main_length(__eta_0_3 []gopurs_runtime.Value) int64 {
	{
		var acc_1_loop int64 = int64(0)
		_ = acc_1_loop
		var arr_2_loop []gopurs_runtime.Value = __eta_0_3
		_ = arr_2_loop
	go__1086705844_0_0_0:
		for {
			if false {
				continue go__1086705844_0_0_0
			}
			var acc_1 int64 = acc_1_loop
			_ = acc_1
			var arr_2 []gopurs_runtime.Value = arr_2_loop
			_ = arr_2
			{
				if (int64(len(arr_2))) == (int64(0)) {
					return acc_1
				}
			}
			{
				acc_1_loop = gopurs_runtime.IntAdd(acc_1, int64(1))
				arr_2_loop = func() []gopurs_runtime.Value {
					sliceNat_src_1 := arr_2
					sliceNat_n_1 := len(sliceNat_src_1)
					sliceNat_s_1 := int(int64(1))
					_ = sliceNat_s_1
					sliceNat_e_1 := int(int64(len(arr_2)))
					_ = sliceNat_e_1
					if sliceNat_s_1 < 0 {
						sliceNat_s_1 = sliceNat_n_1 + sliceNat_s_1
					}
					if sliceNat_e_1 < 0 {
						sliceNat_e_1 = sliceNat_n_1 + sliceNat_e_1
					}
					if sliceNat_s_1 < 0 {
						sliceNat_s_1 = 0
					}
					if sliceNat_e_1 < 0 {
						sliceNat_e_1 = 0
					}
					if sliceNat_s_1 > sliceNat_n_1 {
						sliceNat_s_1 = sliceNat_n_1
					}
					if sliceNat_e_1 > sliceNat_n_1 {
						sliceNat_e_1 = sliceNat_n_1
					}
					if sliceNat_s_1 >= sliceNat_e_1 {
						return []gopurs_runtime.Value{}
					}
					sliceNat_out_1 := make([]gopurs_runtime.Value, sliceNat_e_1-sliceNat_s_1)
					copy(sliceNat_out_1, sliceNat_src_1[sliceNat_s_1:sliceNat_e_1])
					return sliceNat_out_1
				}()
				continue go__1086705844_0_0_0
			}
		}
	}
}

func Call_Main_length__1126613660(__eta0_0 []int64) int64 {
	{
		var acc_2_loop int64 = int64(0)
		_ = acc_2_loop
		var arr_3_loop []int64 = __eta0_0
		_ = arr_3_loop
	go__4172905617_1_0_1:
		for {
			if false {
				continue go__4172905617_1_0_1
			}
			var acc_2 int64 = acc_2_loop
			_ = acc_2
			var arr_3 []int64 = arr_3_loop
			_ = arr_3
			{
				if (int64(len(arr_3))) == (int64(0)) {
					return acc_2
				}
			}
			{
				acc_2_loop = gopurs_runtime.IntAdd(acc_2, int64(1))
				arr_3_loop = func() []int64 {
					sliceNat_src_1 := arr_3
					sliceNat_n_1 := len(sliceNat_src_1)
					sliceNat_s_1 := int(int64(1))
					_ = sliceNat_s_1
					sliceNat_e_1 := int(int64(len(arr_3)))
					_ = sliceNat_e_1
					if sliceNat_s_1 < 0 {
						sliceNat_s_1 = sliceNat_n_1 + sliceNat_s_1
					}
					if sliceNat_e_1 < 0 {
						sliceNat_e_1 = sliceNat_n_1 + sliceNat_e_1
					}
					if sliceNat_s_1 < 0 {
						sliceNat_s_1 = 0
					}
					if sliceNat_e_1 < 0 {
						sliceNat_e_1 = 0
					}
					if sliceNat_s_1 > sliceNat_n_1 {
						sliceNat_s_1 = sliceNat_n_1
					}
					if sliceNat_e_1 > sliceNat_n_1 {
						sliceNat_e_1 = sliceNat_n_1
					}
					if sliceNat_s_1 >= sliceNat_e_1 {
						return []int64{}
					}
					sliceNat_out_1 := make([]int64, sliceNat_e_1-sliceNat_s_1)
					copy(sliceNat_out_1, sliceNat_src_1[sliceNat_s_1:sliceNat_e_1])
					return sliceNat_out_1
				}()
				continue go__4172905617_1_0_1
			}
		}
	}
}
