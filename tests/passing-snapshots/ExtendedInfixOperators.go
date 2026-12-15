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
	return gopurs_runtime.Func4(func(dictOrd_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value, y_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Main_comparing(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box), f_1_box, x_2_box, y_3_box)), UnsafePtr: nil}
	})
}

func Get_Main_comparing__3462002636() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Main_comparing__3462002636(__eta0_0_box, gopurs_runtime.BorrowFloatArray(__eta1_1_box), gopurs_runtime.BorrowFloatArray(__eta2_2_box))), UnsafePtr: nil}
	})
}

var cache_Main_test gopurs_runtime.Value
var once_Main_test sync.Once

func Get_Main_test() gopurs_runtime.Value {
	once_Main_test.Do(func() {
		cache_Main_test = gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Data_Function_on__4055272161(gopurs_runtime.Apply3(Get_Data_Ord_ordBooleanImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), Get_Main_null(), []float64{1.0, 2.0, 3.0}, []float64{4.0, 5.0, 6.0})), UnsafePtr: nil}
	})
	return cache_Main_test
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t4 string
		{
			var __t_tag_1 uint32 = uint32(Get_Main_test().IntVal)
			_ = __t_tag_1
			if uint32(__t_tag_1) == 1527465420 {
				__t4 = "LT"
				goto end_branch_4
			}
		}
		{
			var __t_tag_2 uint32 = uint32(Get_Main_test().IntVal)
			_ = __t_tag_2
			if uint32(__t_tag_2) == 380165415 {
				__t4 = "GT"
				goto end_branch_4
			}
		}
		{
			var __t_tag_3 uint32 = uint32(Get_Main_test().IntVal)
			_ = __t_tag_3
			if uint32(__t_tag_3) == 902936544 {
				__t4 = "EQ"
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_4:
		__ffi_effect_arg_5 := __t4
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

func Call_Main_null(v_0 []gopurs_runtime.Value) bool {
	return (int64(len(v_0))) == (int64(0))
}

func Call_Main_comparing(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value], f_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) uint32 {
	return uint32(gopurs_runtime.Apply2(dictOrd_0.V1, gopurs_runtime.Apply(f_1, x_2), gopurs_runtime.Apply(f_1, y_3)).IntVal)
}

func Call_Main_comparing__3462002636(__eta0_0 gopurs_runtime.Value, __eta1_1 []float64, __eta2_2 []float64) uint32 {
	return Call_Data_Function_on__4055272161(gopurs_runtime.Apply3(Get_Data_Ord_ordBooleanImpl(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}), Get_Main_null(), __eta1_1, __eta2_2)
}
