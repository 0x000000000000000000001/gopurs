package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_4 := func(x_1 int64) int64 {
			return x_1
		}
		__ffi_effect_arg_5 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_1(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_4(x_1.IntVal))
		}), __native_fn_4), int64(0), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__native_fn_10 := func(x_4 int64) int64 {
			return x_4
		}
		__ffi_effect_arg_11 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_3(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_10(x_4.IntVal))
		}), __native_fn_10), int64(1), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_11)
		__native_fn_16 := func(x_6 int64) int64 {
			return x_6
		}
		__ffi_effect_arg_17 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_5(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_16(x_6.IntVal))
		}), __native_fn_16), int64(2), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_17)
		__native_fn_22 := func(x_8 int64) int64 {
			return x_8
		}
		__ffi_effect_arg_23 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_7(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_22(x_8.IntVal))
		}), __native_fn_22), int64(3), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_23)
		__native_fn_28 := func(x_10 int64) int64 {
			return x_10
		}
		__ffi_effect_arg_29 := Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_9(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_10 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_28(x_10.IntVal))
		}), __native_fn_28), int64(4), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_29)
		__local_var_11_30 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		breakIndex_12_31 := gopurs_runtime.UncurriedApp4(Get_Data_Array_findIndexImpl(), Get_Data_Maybe_Just(), gopurs_runtime.Value{Type: 9, IntVal: 930809136}, gopurs_runtime.Func(func(x_12 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(false)
		}), __local_var_11_30)
		_ = breakIndex_12_31
		var __t34 int64
		{
			if breakIndex_12_31.Type == 9 && breakIndex_12_31.IntVal == 930809136 && breakIndex_12_31.UnsafePtr != nil {
				var __t33 int64
				{
					if ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_12_31.UnsafePtr).V0.IntVal) == (int64(0)) {
						__t33 = int64(0)
						goto end_branch_33
					}
				}
				{
					__t33 = int64(gopurs_runtime.ArrayLength(gopurs_runtime.ArraySliceValue(int64(0), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(breakIndex_12_31.UnsafePtr).V0.IntVal, __local_var_11_30)))
				}
			end_branch_33:
				__t34 = __t33
				goto end_branch_34
			}
		}
		{
			if breakIndex_12_31.Type == 9 && breakIndex_12_31.IntVal == 930809136 && breakIndex_12_31.UnsafePtr == nil {
				__t34 = int64(gopurs_runtime.ArrayLength(__local_var_11_30))
				goto end_branch_34
			}
		}
		{
			__t34 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_34:
		__ffi_effect_arg_35 := Data_Show_ShowIntImpl(__t34)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_35)
		var __loop_res_38 int64
		{
			var __step_a_17_loop int64 = int64(1)
			_ = __step_a_17_loop
			if (__step_a_17_loop) == (int64(int32(__step_a_17_loop))) {
				__step_a_17_loop := int32(__step_a_17_loop)
			go_step_16_36_10__i32:
				for {
					if false {
						continue go_step_16_36_10__i32
					}
					__step_a_17 := __step_a_17_loop
					_ = __step_a_17
					var __t37 int64
					{
						if (__step_a_17) < (int32(10000)) {
							__step_a_17_loop = (__step_a_17) + (int32(1))
							continue go_step_16_36_10__i32
						}
					}
					{
						__t37 = int64(42)
					}
					__loop_res_38 = __t37
					goto __loop_done_38
				}
			} else {
			go_step_16_36_10:
				for {
					if false {
						continue go_step_16_36_10
					}
					var __step_a_17 int64 = __step_a_17_loop
					_ = __step_a_17
					var __t37 int64
					{
						if (__step_a_17) < (int64(10000)) {
							__step_a_17_loop = gopurs_runtime.IntAdd(__step_a_17, int64(1))
							continue go_step_16_36_10
						}
					}
					{
						__t37 = int64(42)
					}
					__loop_res_38 = __t37
					goto __loop_done_38
				}
			}
		}
	__loop_done_38:
		;
		__ffi_effect_arg_40 := Data_Show_ShowIntImpl(__loop_res_38)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_40)
		__ffi_effect_arg_42 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_42)
	})
}

func Call_Main___gopurs_localrec_1(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64, _dollar_clause2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_0_0_0:
	for {
		if false {
			continue go__go_0_0_0
		}
		var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
		_ = _dollar_clause0_1
		var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
		_ = _dollar_clause1_2
		var _dollar_clause2_3 gopurs_runtime.Value = _dollar_clause2_3_loop
		_ = _dollar_clause2_3
		{
			if (_dollar_clause1_2) <= (int64(0)) {
				return _dollar_clause0_1
			}
		}
		{
			__native_fn_1 := func(x_4 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_3, gopurs_runtime.Apply(_dollar_clause0_1, gopurs_runtime.Int(x_4))).IntVal
			}
			_dollar_clause0_1_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_1(x_4.IntVal))
			}), __native_fn_1)
			_dollar_clause1_2_loop = gopurs_runtime.IntSub(_dollar_clause1_2, int64(1))
			_dollar_clause2_3_loop = _dollar_clause2_3
			continue go__go_0_0_0
		}
	}
}

func Call_Main___gopurs_localrec_3(_dollar_clause0_4_loop gopurs_runtime.Value, _dollar_clause1_5_loop int64, _dollar_clause2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_3_6_2:
	for {
		if false {
			continue go__go_3_6_2
		}
		var _dollar_clause0_4 gopurs_runtime.Value = _dollar_clause0_4_loop
		_ = _dollar_clause0_4
		var _dollar_clause1_5 int64 = _dollar_clause1_5_loop
		_ = _dollar_clause1_5
		var _dollar_clause2_6 gopurs_runtime.Value = _dollar_clause2_6_loop
		_ = _dollar_clause2_6
		{
			if (_dollar_clause1_5) <= (int64(0)) {
				return _dollar_clause0_4
			}
		}
		{
			__native_fn_7 := func(x_7 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_6, gopurs_runtime.Apply(_dollar_clause0_4, gopurs_runtime.Int(x_7))).IntVal
			}
			_dollar_clause0_4_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_7(x_7.IntVal))
			}), __native_fn_7)
			_dollar_clause1_5_loop = gopurs_runtime.IntSub(_dollar_clause1_5, int64(1))
			_dollar_clause2_6_loop = _dollar_clause2_6
			continue go__go_3_6_2
		}
	}
}

func Call_Main___gopurs_localrec_5(_dollar_clause0_6_loop gopurs_runtime.Value, _dollar_clause1_7_loop int64, _dollar_clause2_8_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_5_12_4:
	for {
		if false {
			continue go__go_5_12_4
		}
		var _dollar_clause0_6 gopurs_runtime.Value = _dollar_clause0_6_loop
		_ = _dollar_clause0_6
		var _dollar_clause1_7 int64 = _dollar_clause1_7_loop
		_ = _dollar_clause1_7
		var _dollar_clause2_8 gopurs_runtime.Value = _dollar_clause2_8_loop
		_ = _dollar_clause2_8
		{
			if (_dollar_clause1_7) <= (int64(0)) {
				return _dollar_clause0_6
			}
		}
		{
			__native_fn_13 := func(x_9 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_8, gopurs_runtime.Apply(_dollar_clause0_6, gopurs_runtime.Int(x_9))).IntVal
			}
			_dollar_clause0_6_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_13(x_9.IntVal))
			}), __native_fn_13)
			_dollar_clause1_7_loop = gopurs_runtime.IntSub(_dollar_clause1_7, int64(1))
			_dollar_clause2_8_loop = _dollar_clause2_8
			continue go__go_5_12_4
		}
	}
}

func Call_Main___gopurs_localrec_7(_dollar_clause0_8_loop gopurs_runtime.Value, _dollar_clause1_9_loop int64, _dollar_clause2_10_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_7_18_6:
	for {
		if false {
			continue go__go_7_18_6
		}
		var _dollar_clause0_8 gopurs_runtime.Value = _dollar_clause0_8_loop
		_ = _dollar_clause0_8
		var _dollar_clause1_9 int64 = _dollar_clause1_9_loop
		_ = _dollar_clause1_9
		var _dollar_clause2_10 gopurs_runtime.Value = _dollar_clause2_10_loop
		_ = _dollar_clause2_10
		{
			if (_dollar_clause1_9) <= (int64(0)) {
				return _dollar_clause0_8
			}
		}
		{
			__native_fn_19 := func(x_11 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_10, gopurs_runtime.Apply(_dollar_clause0_8, gopurs_runtime.Int(x_11))).IntVal
			}
			_dollar_clause0_8_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_11 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_19(x_11.IntVal))
			}), __native_fn_19)
			_dollar_clause1_9_loop = gopurs_runtime.IntSub(_dollar_clause1_9, int64(1))
			_dollar_clause2_10_loop = _dollar_clause2_10
			continue go__go_7_18_6
		}
	}
}

func Call_Main___gopurs_localrec_9(_dollar_clause0_10_loop gopurs_runtime.Value, _dollar_clause1_11_loop int64, _dollar_clause2_12_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__go_9_24_8:
	for {
		if false {
			continue go__go_9_24_8
		}
		var _dollar_clause0_10 gopurs_runtime.Value = _dollar_clause0_10_loop
		_ = _dollar_clause0_10
		var _dollar_clause1_11 int64 = _dollar_clause1_11_loop
		_ = _dollar_clause1_11
		var _dollar_clause2_12 gopurs_runtime.Value = _dollar_clause2_12_loop
		_ = _dollar_clause2_12
		{
			if (_dollar_clause1_11) <= (int64(0)) {
				return _dollar_clause0_10
			}
		}
		{
			__native_fn_25 := func(x_13 int64) int64 {
				return gopurs_runtime.Apply(_dollar_clause2_12, gopurs_runtime.Apply(_dollar_clause0_10, gopurs_runtime.Int(x_13))).IntVal
			}
			_dollar_clause0_10_loop = gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_13 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_25(x_13.IntVal))
			}), __native_fn_25)
			_dollar_clause1_11_loop = gopurs_runtime.IntSub(_dollar_clause1_11, int64(1))
			_dollar_clause2_12_loop = _dollar_clause2_12
			continue go__go_9_24_8
		}
	}
}
