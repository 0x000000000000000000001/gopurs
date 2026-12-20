package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_accumulate() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_accumulate(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_choose(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal, _dollar_clause2_2_box.IntVal))
	})
}

func Get_Main_shiftState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_shiftState(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_divideState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_divideState(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_literalState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalState(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_literalStep() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalStep(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_literalCompare() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalCompare(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box.IntVal))
	})
}

func Get_Main_localLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, initial_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_localLoop(count_0_box.IntVal, initial_1_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.RecordDict4("count", "high", "low", "negative", gopurs_runtime.Int(int64(3)), gopurs_runtime.Int(Get_Data_Bounded_topInt().IntVal), gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal), gopurs_runtime.Int(int64(-1))))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		_arg10_2_1 := refRd_val_2
		unsigned_3_3 := gopurs_runtime.IntZshr(gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal, int64(0))
		quotient_4_4 := gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal)
		_unused24_5_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal, int64(1))), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, int64(2)))), gopurs_runtime.Value{})
		_ = _unused24_5_5
		_unused30_6_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal)), gopurs_runtime.Int(gopurs_runtime.IntSub(gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal, int64(2)))), gopurs_runtime.Value{})
		_ = _unused30_6_6
		_unused35_7_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(int64(0), unsigned_3_3, int64(1))), gopurs_runtime.Int(unsigned_3_3)), gopurs_runtime.Value{})
		_ = _unused35_7_7
		_unused40_8_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(int64(0), quotient_4_4, int64(1))), gopurs_runtime.Int(quotient_4_4)), gopurs_runtime.Value{})
		_ = _unused40_8_8
		_unused45_9_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, unsigned_3_3, int64(1))), gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{})
		_ = _unused45_9_9
		_unused51_10_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, quotient_4_4, int64(1))), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal))), gopurs_runtime.Value{})
		_ = _unused51_10_10
		_unused56_11_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(int64(1), int64(1), unsigned_3_3)), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _unused56_11_11
		_unused61_12_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_choose(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal, int64(1))), gopurs_runtime.RecordGet(_arg10_2_1, "low")), gopurs_runtime.Value{})
		_ = _unused61_12_12
		_unused66_13_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_shiftState(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "negative").IntVal)), gopurs_runtime.Int(unsigned_3_3)), gopurs_runtime.Value{})
		_ = _unused66_13_13
		_unused71_14_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal)), gopurs_runtime.Int(quotient_4_4)), gopurs_runtime.Value{})
		_ = _unused71_14_14
		_unused76_15_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal)), gopurs_runtime.RecordGet(_arg10_2_1, "low")), gopurs_runtime.Value{})
		_ = _unused76_15_15
		_unused81_16_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_literalState(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, int64(0))), gopurs_runtime.Int(quotient_4_4)), gopurs_runtime.Value{})
		_ = _unused81_16_16
		_unused86_17_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_literalStep(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal)), gopurs_runtime.Int(int64(-1))), gopurs_runtime.Value{})
		_ = _unused86_17_17
		_unused92_18_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_literalCompare(gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal, gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal)), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, int64(2)))), gopurs_runtime.Value{})
		_ = _unused92_18_18
		var __loop_res_22 int64
		{
			var _dollar_clause0_20_loop int64 = gopurs_runtime.RecordGet(_arg10_2_1, "count").IntVal
			_ = _dollar_clause0_20_loop
			var _dollar_clause1_21_loop int64 = gopurs_runtime.RecordGet(_arg10_2_1, "high").IntVal
			_ = _dollar_clause1_21_loop
			if (((_dollar_clause0_20_loop) > (int64(0))) && ((_dollar_clause0_20_loop) <= (int64(2147483647)))) && ((_dollar_clause1_21_loop) == (int64(int32(_dollar_clause1_21_loop)))) {
				if (int64(1)) > (_dollar_clause0_20_loop) {
					__loop_res_22 = _dollar_clause1_21_loop
					goto __loop_done_22
				}
				scev_cnt := (uint64((_dollar_clause0_20_loop) - (int64(1)))) + (uint64(1))
				__loop_res_22 = int64(int32((uint64(_dollar_clause1_21_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_22
			}
			if ((_dollar_clause0_20_loop) == (int64(int32(_dollar_clause0_20_loop)))) && ((_dollar_clause1_21_loop) == (int64(int32(_dollar_clause1_21_loop)))) {
				_dollar_clause0_20_loop := int32(_dollar_clause0_20_loop)
				_dollar_clause1_21_loop := int32(_dollar_clause1_21_loop)
			go__go_19_20_1__i32:
				for {
					if false {
						continue go__go_19_20_1__i32
					}
					_dollar_clause0_20 := _dollar_clause0_20_loop
					_ = _dollar_clause0_20
					_dollar_clause1_21 := _dollar_clause1_21_loop
					_ = _dollar_clause1_21
					var __t21 int64
					{
						if (_dollar_clause0_20) == (int32(0)) {
							__t21 = int64(_dollar_clause1_21)
							goto end_branch_21__i32
						}
					}
					{
						_dollar_clause0_20_loop = (_dollar_clause0_20) - (int32(1))
						_dollar_clause1_21_loop = (_dollar_clause1_21) + (_dollar_clause0_20)
						continue go__go_19_20_1__i32
					}
				end_branch_21__i32:
					__loop_res_22 = __t21
					goto __loop_done_22
				}
			} else {
			go__go_19_20_1:
				for {
					if false {
						continue go__go_19_20_1
					}
					var _dollar_clause0_20 int64 = _dollar_clause0_20_loop
					_ = _dollar_clause0_20
					var _dollar_clause1_21 int64 = _dollar_clause1_21_loop
					_ = _dollar_clause1_21
					var __t21 int64
					{
						if (_dollar_clause0_20) == (int64(0)) {
							__t21 = _dollar_clause1_21
							goto end_branch_21
						}
					}
					{
						_dollar_clause0_20_loop = gopurs_runtime.IntSub(_dollar_clause0_20, int64(1))
						_dollar_clause1_21_loop = gopurs_runtime.IntAdd(_dollar_clause1_21, _dollar_clause0_20)
						continue go__go_19_20_1
					}
				end_branch_21:
					__loop_res_22 = __t21
					goto __loop_done_22
				}
			}
		}
	__loop_done_22:
		;
		_unused98_19_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_22), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_arg10_2_1, "low").IntVal, int64(5)))), gopurs_runtime.Value{})
		_ = _unused98_19_19
		var __loop_res_26 int64
		{
			var _dollar_clause0_21_loop int64 = int64(0)
			_ = _dollar_clause0_21_loop
			var _dollar_clause1_22_loop int64 = unsigned_3_3
			_ = _dollar_clause1_22_loop
			if (((_dollar_clause0_21_loop) > (int64(0))) && ((_dollar_clause0_21_loop) <= (int64(2147483647)))) && ((_dollar_clause1_22_loop) == (int64(int32(_dollar_clause1_22_loop)))) {
				if (int64(1)) > (_dollar_clause0_21_loop) {
					__loop_res_26 = _dollar_clause1_22_loop
					goto __loop_done_26
				}
				scev_cnt := (uint64((_dollar_clause0_21_loop) - (int64(1)))) + (uint64(1))
				__loop_res_26 = int64(int32((uint64(_dollar_clause1_22_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_26
			}
			if ((_dollar_clause0_21_loop) == (int64(int32(_dollar_clause0_21_loop)))) && ((_dollar_clause1_22_loop) == (int64(int32(_dollar_clause1_22_loop)))) {
				_dollar_clause0_21_loop := int32(_dollar_clause0_21_loop)
				_dollar_clause1_22_loop := int32(_dollar_clause1_22_loop)
			go__go_20_24_2__i32:
				for {
					if false {
						continue go__go_20_24_2__i32
					}
					_dollar_clause0_21 := _dollar_clause0_21_loop
					_ = _dollar_clause0_21
					_dollar_clause1_22 := _dollar_clause1_22_loop
					_ = _dollar_clause1_22
					var __t25 int64
					{
						if (_dollar_clause0_21) == (int32(0)) {
							__t25 = int64(_dollar_clause1_22)
							goto end_branch_25__i32
						}
					}
					{
						_dollar_clause0_21_loop = (_dollar_clause0_21) - (int32(1))
						_dollar_clause1_22_loop = (_dollar_clause1_22) + (_dollar_clause0_21)
						continue go__go_20_24_2__i32
					}
				end_branch_25__i32:
					__loop_res_26 = __t25
					goto __loop_done_26
				}
			} else {
			go__go_20_24_2:
				for {
					if false {
						continue go__go_20_24_2
					}
					var _dollar_clause0_21 int64 = _dollar_clause0_21_loop
					_ = _dollar_clause0_21
					var _dollar_clause1_22 int64 = _dollar_clause1_22_loop
					_ = _dollar_clause1_22
					var __t25 int64
					{
						if (_dollar_clause0_21) == (int64(0)) {
							__t25 = _dollar_clause1_22
							goto end_branch_25
						}
					}
					{
						_dollar_clause0_21_loop = gopurs_runtime.IntSub(_dollar_clause0_21, int64(1))
						_dollar_clause1_22_loop = gopurs_runtime.IntAdd(_dollar_clause1_22, _dollar_clause0_21)
						continue go__go_20_24_2
					}
				end_branch_25:
					__loop_res_26 = __t25
					goto __loop_done_26
				}
			}
		}
	__loop_done_26:
		;
		_unused103_20_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_26), gopurs_runtime.Int(unsigned_3_3)), gopurs_runtime.Value{})
		_ = _unused103_20_23
		__ffi_effect_arg_28 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_28)
	})
}

//go:noinline
func Call_Main___gopurs_cold_affine_accumulate(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((((_dollar_clause0_0_loop) > (int64(0))) && ((_dollar_clause0_0_loop) <= (int64(2147483647)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		if (int64(1)) > (_dollar_clause0_0_loop) {
			return _dollar_clause1_1_loop
		}
		scev_cnt := (uint64((_dollar_clause0_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(_dollar_clause1_1_loop)) + ((scev_cnt) * (uint64(_dollar_clause2_2_loop)))))
	}
	if (((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
		_dollar_clause2_2_loop := int32(_dollar_clause2_2_loop)
	accumulate__i32:
		for {
			if false {
				continue accumulate__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			_dollar_clause2_2 := _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause1_1)
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = (_dollar_clause1_1) + (_dollar_clause2_2)
				_dollar_clause2_2_loop = _dollar_clause2_2
				continue accumulate__i32
			}
		}
	} else {
	accumulate:
		for {
			if false {
				continue accumulate
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			var _dollar_clause2_2 int64 = _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause2_2)
				_dollar_clause2_2_loop = _dollar_clause2_2
				continue accumulate
			}
		}
	}
}

func Call_Main_accumulate(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if ((uint64((_dollar_clause0_0_loop) - (1))) < (2147483647)) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		return int64(int32((uint64(_dollar_clause1_1_loop)) + ((uint64(_dollar_clause0_0_loop)) * (uint64(_dollar_clause2_2_loop)))))
	}
	return Call_Main___gopurs_cold_affine_accumulate(_dollar_clause0_0_loop, _dollar_clause1_1_loop, _dollar_clause2_2_loop)
}

func Call_Main_choose(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64, _dollar_clause2_2_loop int64) int64 {
	if (((_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop)))) && ((_dollar_clause1_1_loop) == (int64(int32(_dollar_clause1_1_loop))))) && ((_dollar_clause2_2_loop) == (int64(int32(_dollar_clause2_2_loop)))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
		_dollar_clause1_1_loop := int32(_dollar_clause1_1_loop)
		_dollar_clause2_2_loop := int32(_dollar_clause2_2_loop)
	choose__i32:
		for {
			if false {
				continue choose__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			_dollar_clause1_1 := _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			_dollar_clause2_2 := _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return int64(_dollar_clause1_1)
				}
			}
			{
				{
					if (_dollar_clause1_1) < (int32(0)) {
						_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
						_dollar_clause1_1_loop = (_dollar_clause1_1) - (_dollar_clause2_2)
						_dollar_clause2_2_loop = _dollar_clause2_2
						continue choose__i32
					}
				}
				{
					_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
					_dollar_clause1_1_loop = (_dollar_clause1_1) + (_dollar_clause2_2)
					_dollar_clause2_2_loop = _dollar_clause2_2
					continue choose__i32
				}
			}
		}
	} else {
	choose:
		for {
			if false {
				continue choose
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			var _dollar_clause2_2 int64 = _dollar_clause2_2_loop
			_ = _dollar_clause2_2
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				{
					if (_dollar_clause1_1) < (int64(0)) {
						_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
						_dollar_clause1_1_loop = gopurs_runtime.IntSub(_dollar_clause1_1, _dollar_clause2_2)
						_dollar_clause2_2_loop = _dollar_clause2_2
						continue choose
					}
				}
				{
					_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
					_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, _dollar_clause2_2)
					_dollar_clause2_2_loop = _dollar_clause2_2
					continue choose
				}
			}
		}
	}
}

func Call_Main_shiftState(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
	shiftState__i32:
		for {
			if false {
				continue shiftState__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntZshr(_dollar_clause1_1, int64(0))
				continue shiftState__i32
			}
		}
	} else {
	shiftState:
		for {
			if false {
				continue shiftState
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntZshr(_dollar_clause1_1, int64(0))
				continue shiftState
			}
		}
	}
}

func Call_Main_divideState(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
	if (_dollar_clause0_0_loop) == (int64(int32(_dollar_clause0_0_loop))) {
		_dollar_clause0_0_loop := int32(_dollar_clause0_0_loop)
	divideState__i32:
		for {
			if false {
				continue divideState__i32
			}
			_dollar_clause0_0 := _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int32(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = (_dollar_clause0_0) - (int32(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntDiv(_dollar_clause1_1, int64(-1))
				continue divideState__i32
			}
		}
	} else {
	divideState:
		for {
			if false {
				continue divideState
			}
			var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
			_ = _dollar_clause0_0
			var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
			_ = _dollar_clause1_1
			{
				if (_dollar_clause0_0) == (int64(0)) {
					return _dollar_clause1_1
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntDiv(_dollar_clause1_1, int64(-1))
				continue divideState
			}
		}
	}
}

func Call_Main_literalState(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
literalState:
	for {
		if false {
			continue literalState
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))
			continue literalState
		}
	}
}

func Call_Main_literalStep(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
literalStep:
	for {
		if false {
			continue literalStep
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1)))
			continue literalStep
		}
	}
}

func Call_Main_literalCompare(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop int64) int64 {
literalCompare:
	for {
		if false {
			continue literalCompare
		}
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 int64 = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			{
				if (_dollar_clause1_1) < (gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))) {
					_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
					_dollar_clause1_1_loop = gopurs_runtime.IntAdd(_dollar_clause1_1, int64(1))
					continue literalCompare
				}
			}
			{
				_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
				_dollar_clause1_1_loop = gopurs_runtime.IntSub(_dollar_clause1_1, int64(1))
				continue literalCompare
			}
		}
	}
}

func Call_Main_localLoop(count_0 int64, initial_1 int64) int64 {
	{
		var _dollar_clause0_3_loop int64 = count_0
		_ = _dollar_clause0_3_loop
		var _dollar_clause1_4_loop int64 = initial_1
		_ = _dollar_clause1_4_loop
		if (((_dollar_clause0_3_loop) > (int64(0))) && ((_dollar_clause0_3_loop) <= (int64(2147483647)))) && ((_dollar_clause1_4_loop) == (int64(int32(_dollar_clause1_4_loop)))) {
			if (int64(1)) > (_dollar_clause0_3_loop) {
				return _dollar_clause1_4_loop
			}
			scev_cnt := (uint64((_dollar_clause0_3_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(_dollar_clause1_4_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
		}
		if ((_dollar_clause0_3_loop) == (int64(int32(_dollar_clause0_3_loop)))) && ((_dollar_clause1_4_loop) == (int64(int32(_dollar_clause1_4_loop)))) {
			_dollar_clause0_3_loop := int32(_dollar_clause0_3_loop)
			_dollar_clause1_4_loop := int32(_dollar_clause1_4_loop)
		go__go_2_0_0__i32:
			for {
				if false {
					continue go__go_2_0_0__i32
				}
				_dollar_clause0_3 := _dollar_clause0_3_loop
				_ = _dollar_clause0_3
				_dollar_clause1_4 := _dollar_clause1_4_loop
				_ = _dollar_clause1_4
				{
					if (_dollar_clause0_3) == (int32(0)) {
						return int64(_dollar_clause1_4)
					}
				}
				{
					_dollar_clause0_3_loop = (_dollar_clause0_3) - (int32(1))
					_dollar_clause1_4_loop = (_dollar_clause1_4) + (_dollar_clause0_3)
					continue go__go_2_0_0__i32
				}
			}
		} else {
		go__go_2_0_0:
			for {
				if false {
					continue go__go_2_0_0
				}
				var _dollar_clause0_3 int64 = _dollar_clause0_3_loop
				_ = _dollar_clause0_3
				var _dollar_clause1_4 int64 = _dollar_clause1_4_loop
				_ = _dollar_clause1_4
				{
					if (_dollar_clause0_3) == (int64(0)) {
						return _dollar_clause1_4
					}
				}
				{
					_dollar_clause0_3_loop = gopurs_runtime.IntSub(_dollar_clause0_3, int64(1))
					_dollar_clause1_4_loop = gopurs_runtime.IntAdd(_dollar_clause1_4, _dollar_clause0_3)
					continue go__go_2_0_0
				}
			}
		}
	}
}
