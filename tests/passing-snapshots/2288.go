package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

var cache_Main_tail gopurs_runtime.Value
var once_Main_tail sync.Once

func Get_Main_tail() gopurs_runtime.Value {
	once_Main_tail.Do(func() {
		cache_Main_tail = gopurs_runtime.Apply(Get_Data_Array_Partial_tail(), gopurs_runtime.Value{})
	})
	return cache_Main_tail
}

func Get_Main_length() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length(gopurs_runtime.ArrayValues(__eta_0_3_box)))
	})
}

func Get_Main_length__1126613660() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length__1126613660(gopurs_runtime.UnboxIntArray(__eta_norm_0_0_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		nativeArray_arg_1 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		_dollar___unused_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(Call_Main_length__1126613660(gopurs_runtime.BorrowIntArray(nativeArray_arg_1)))), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
				arr_2_loop = gopurs_runtime.ArrayValues(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(arr_2))), gopurs_runtime.Array(arr_2)))
				continue go__1086705844_0_0_0
			}
		}
	}
}

func Call_Main_length__1126613660(__eta_norm_0_0 []int64) int64 {
	{
		var acc_2_loop int64 = int64(0)
		_ = acc_2_loop
		var arr_3_loop []int64 = __eta_norm_0_0
		_ = arr_3_loop
	go__go_1_0_2:
		for {
			if false {
				continue go__go_1_0_2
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
				arr_3_loop = gopurs_runtime.UnboxIntArray(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(arr_3))), gopurs_runtime.IntArray(arr_3)))
				continue go__go_1_0_2
			}
		}
	}
}
