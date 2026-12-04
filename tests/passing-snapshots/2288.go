package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_length gopurs_runtime.Value
var once_Main_length sync.Once

func Get_Main_length() gopurs_runtime.Value {
	once_Main_length.Do(func() {
		cache_Main_length = func() gopurs_runtime.Value {
			var Call_local_Main_go__1086705844_0_0_0 func(int64, []gopurs_runtime.Value) int64 = func(acc_1_loop int64, arr_2_loop []gopurs_runtime.Value) int64 {
			go__1086705844_0_0_0:
				for {
					if false {
						continue go__1086705844_0_0_0
					}
					var acc_1 int64 = acc_1_loop
					_ = acc_1
					var arr_2 []gopurs_runtime.Value = arr_2_loop
					_ = arr_2
					var __t2 int64
					{
						if (int64(len(arr_2))) == (int64(0)) {
							__t2 = acc_1
							goto end_branch_2
						}
					}
					{
						acc_1_loop = gopurs_runtime.IntAdd(acc_1, int64(1))
						arr_2_loop = gopurs_runtime.ArrayValues(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(arr_2))), gopurs_runtime.Array(arr_2)))
						continue go__1086705844_0_0_0
						__t2 = func() int64 { panic("unreachable") }()
					}
				end_branch_2:
					return __t2
				}
			}
			_ = Call_local_Main_go__1086705844_0_0_0
			var go__1086705844_0_0_0 gopurs_runtime.Value
			_ = go__1086705844_0_0_0
			go__1086705844_0_0_0 = gopurs_runtime.Func2(func(acc_1_loop_val gopurs_runtime.Value, arr_2_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(Call_local_Main_go__1086705844_0_0_0(acc_1_loop_val.IntVal, gopurs_runtime.ArrayValues(arr_2_loop_val)))
			})
			return gopurs_runtime.Apply(go__1086705844_0_0_0, gopurs_runtime.Int(int64(0)))
		}()
	})
	return cache_Main_length
}

func Get_Main_length__1126613660() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_length__1126613660(gopurs_runtime.UnboxIntArray(__eta_norm_0_0_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		nativeArray_arg_1 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(Call_Main_length__1126613660(gopurs_runtime.BorrowIntArray(nativeArray_arg_1)))), gopurs_runtime.Value{})
		_ = __local_var_0_0
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_localrec_4(acc_2_loop int64, arr_3_loop []int64) int64 {
go__4172905617_1_0_2:
	for {
		if false {
			continue go__4172905617_1_0_2
		}
		var acc_2 int64 = acc_2_loop
		_ = acc_2
		var arr_3 []int64 = arr_3_loop
		_ = arr_3
		var __t2 int64
		{
			if (int64(len(arr_3))) == (int64(0)) {
				__t2 = acc_2
				goto end_branch_2
			}
		}
		{
			acc_2_loop = gopurs_runtime.IntAdd(acc_2, int64(1))
			arr_3_loop = gopurs_runtime.UnboxIntArray(gopurs_runtime.UncurriedApp3(Get_Data_Array_sliceImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(len(arr_3))), gopurs_runtime.IntArray(arr_3)))
			continue go__4172905617_1_0_2
			__t2 = func() int64 { panic("unreachable") }()
		}
	end_branch_2:
		return __t2
	}
}

func Call_Main_length__1126613660(__eta_norm_0_0 []int64) int64 {
	return Call_Main___gopurs_localrec_4(int64(0), __eta_norm_0_0)
}
