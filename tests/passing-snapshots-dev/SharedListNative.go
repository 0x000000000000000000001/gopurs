package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_Leftward gopurs_runtime.Value
var once_Main_Leftward sync.Once

func Get_Main_Leftward() gopurs_runtime.Value {
	once_Main_Leftward.Do(func() {
		cache_Main_Leftward = gopurs_runtime.Value{Type: 9, IntVal: int64(1170353925), UnsafePtr: nil}
	})
	return cache_Main_Leftward
}

var cache_Main_Rightward gopurs_runtime.Value
var once_Main_Rightward sync.Once

func Get_Main_Rightward() gopurs_runtime.Value {
	once_Main_Rightward.Do(func() {
		cache_Main_Rightward = gopurs_runtime.Value{Type: 9, IntVal: int64(1220419870), UnsafePtr: nil}
	})
	return cache_Main_Rightward
}

var cache_Main_Stationary gopurs_runtime.Value
var once_Main_Stationary sync.Once

func Get_Main_Stationary() gopurs_runtime.Value {
	once_Main_Stationary.Do(func() {
		cache_Main_Stationary = gopurs_runtime.Value{Type: 9, IntVal: int64(736340654), UnsafePtr: nil}
	})
	return cache_Main_Stationary
}

func Get_Main_makeStack() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(size_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_Main_makeStack(size_0_box.IntVal, seed_1_box.IntVal))}
	})
}

func Get_Main_sumStack() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(stack_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumStack(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](stack_0_box)))
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, size_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_run(count_0_box.IntVal, size_1_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		_unused12_3_3 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_sumStack(Call_Main_makeStack(int64(3), seed_2_1.IntVal))), gopurs_runtime.Int(int64(21))), gopurs_runtime.Value{})
		_ = _unused12_3_3
		_unused17_4_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_sumStack(Call_Main_makeStack(int64(0), seed_2_1.IntVal))), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused17_4_4
		_unused22_5_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_run(seed_2_1.IntVal, int64(2))), gopurs_runtime.Int(int64(30))), gopurs_runtime.Value{})
		_ = _unused22_5_5
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

type Constructor_Main_Leftward struct {
	Rc uint32
}

type Constructor_Main_Rightward struct {
	Rc uint32
}

type Constructor_Main_Stationary struct {
	Rc uint32
}

func Call_Main_makeStack(size_0 int64, seed_1 int64) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	{
		var n_3_loop int64 = size_0
		_ = n_3_loop
		var rest_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
		_ = rest_4_loop
	go__go_2_0_0:
		for {
			if false {
				continue go__go_2_0_0
			}
			var n_3 int64 = n_3_loop
			_ = n_3
			var rest_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = rest_4_loop
			_ = rest_4
			{
				if (n_3) <= (int64(0)) {
					return rest_4
				}
			}
			{
				var __t2 gopurs_runtime.Value
				{
					if ((n_3) % (int64(3))) == (0) {
						__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(736340654)), UnsafePtr: nil}
						goto end_branch_2
					}
				}
				{
					var __t1 gopurs_runtime.Value
					{
						if (gopurs_runtime.IntModPos64(n_3, int64(3))) == (int64(1)) {
							__t1 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1170353925)), UnsafePtr: nil}
							goto end_branch_1
						}
					}
					{
						__t1 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1220419870)), UnsafePtr: nil}
					}
				end_branch_1:
					__t2 = __t1
				}
			end_branch_2:
				n_3_loop = gopurs_runtime.IntSub(n_3, int64(1))
				rest_4_loop = (&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.RecordDict2("offset", "row", gopurs_runtime.Int(gopurs_runtime.IntAdd(seed_1, n_3)), gopurs_runtime.Int(n_3)), __t2}))}, rest_4})
				continue go__go_2_0_0
			}
		}
	}
}

func Call_Main_sumStack(stack_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) int64 {
	{
		var total_2_loop int64 = int64(0)
		_ = total_2_loop
		var _dollar_case_arg_0_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = stack_0
		_ = _dollar_case_arg_0_3_loop
	go__go_1_0_1:
		for {
			if false {
				continue go__go_1_0_1
			}
			var total_2 int64 = total_2_loop
			_ = total_2
			var _dollar_case_arg_0_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = _dollar_case_arg_0_3_loop
			_ = _dollar_case_arg_0_3
			if _dollar_case_arg_0_3 == nil {
				return total_2
			} else {
				var __t4 int64
				{
					var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_case_arg_0_3).V0.UnsafePtr).V1
					_ = __t_tag_1
					if uint32(__t_tag_1.IntVal) == 1170353925 {
						__t4 = int64(-1)
						goto end_branch_4
					}
				}
				{
					var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_case_arg_0_3).V0.UnsafePtr).V1
					_ = __t_tag_2
					if uint32(__t_tag_2.IntVal) == 1220419870 {
						__t4 = int64(1)
						goto end_branch_4
					}
				}
				{
					var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_case_arg_0_3).V0.UnsafePtr).V1
					_ = __t_tag_3
					if uint32(__t_tag_3.IntVal) == 736340654 {
						__t4 = int64(0)
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").IntVal
				}
			end_branch_4:
				total_2_loop = gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(total_2, gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_case_arg_0_3).V0.UnsafePtr).V0, "offset").IntVal), gopurs_runtime.RecordGet((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])((_dollar_case_arg_0_3).V0.UnsafePtr).V0, "row").IntVal), __t4)
				_dollar_case_arg_0_3_loop = (_dollar_case_arg_0_3).V1
				continue go__go_1_0_1
			}
		}
	}
}

func Call_Main_run(count_0 int64, size_1 int64) int64 {
	{
		var n_3_loop int64 = count_0
		_ = n_3_loop
		var total_4_loop int64 = int64(0)
		_ = total_4_loop
	go__go_2_0_2:
		for {
			if false {
				continue go__go_2_0_2
			}
			var n_3 int64 = n_3_loop
			_ = n_3
			var total_4 int64 = total_4_loop
			_ = total_4
			{
				if (n_3) <= (int64(0)) {
					return total_4
				}
			}
			{
				n_3_loop = gopurs_runtime.IntSub(n_3, int64(1))
				total_4_loop = gopurs_runtime.IntAdd(total_4, Call_Main_sumStack(Call_Main_makeStack(size_1, gopurs_runtime.IntModPos64(n_3, int64(11)))))
				continue go__go_2_0_2
			}
		}
	}
}
