package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_shiftState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_shiftState(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_localLoop() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, initial_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_localLoop(count_0_box.IntVal, initial_1_box.IntVal))
	})
}

func Get_Main_literalStep() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalStep(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_literalState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalState(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_literalCompare() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_literalCompare(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_divideState() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_divideState(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_choose(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_accumulate() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_accumulate(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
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
		v_2_1 := refRd_val_2
		unsigned_3_3 := gopurs_runtime.IntZshr(gopurs_runtime.RecordGet(v_2_1, "negative").IntVal, int64(0))
		quotient_4_4 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "low" && recordReadGroup_keys.K1 == "negative" {
					return gopurs_runtime.IntDiv(recordReadGroup_value0, recordReadGroup_value1)
				}
			}
			return gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, gopurs_runtime.RecordGet(v_2_1, "negative").IntVal)
		}(v_2_1)
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal, int64(1))), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, int64(2)))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "low").IntVal, gopurs_runtime.RecordGet(v_2_1, "negative").IntVal)), gopurs_runtime.Int(gopurs_runtime.IntSub(gopurs_runtime.RecordGet(v_2_1, "high").IntVal, int64(2)))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(int64(0), unsigned_3_3, int64(1))), gopurs_runtime.Int(unsigned_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(int64(0), quotient_4_4, int64(1))), gopurs_runtime.Int(quotient_4_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, unsigned_3_3, int64(1))), gopurs_runtime.Int(int64(2))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, quotient_4_4, int64(1))), gopurs_runtime.Int(func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "low" {
					return int64(int32((recordReadGroup_value1) + (recordReadGroup_value0)))
				}
			}
			return gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, gopurs_runtime.RecordGet(v_2_1, "count").IntVal)
		}(v_2_1))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_accumulate(int64(1), int64(1), unsigned_3_3)), gopurs_runtime.Int(int64(0))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_choose(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal, int64(1))), gopurs_runtime.RecordGet(v_2_1, "low")), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_shiftState(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "negative").IntVal)), gopurs_runtime.Int(unsigned_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(v_2_1, "low").IntVal)), gopurs_runtime.Int(quotient_4_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(v_2_1, "low").IntVal)), gopurs_runtime.RecordGet(v_2_1, "low")), gopurs_runtime.Value{})
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_literalState(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, int64(0))), gopurs_runtime.Int(quotient_4_4)), gopurs_runtime.Value{})
		_ = _dollar___unused_16_16
		_dollar___unused_17_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_literalStep(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal)), gopurs_runtime.Int(int64(-1))), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		_dollar___unused_18_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(Call_Main_literalCompare(gopurs_runtime.RecordGet(v_2_1, "count").IntVal, gopurs_runtime.RecordGet(v_2_1, "high").IntVal)), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, int64(2)))), gopurs_runtime.Value{})
		_ = _dollar___unused_18_18
		var __loop_res_22 int64
		{
			var v_20_loop int64 = gopurs_runtime.RecordGet(v_2_1, "count").IntVal
			_ = v_20_loop
			var v1_21_loop int64 = gopurs_runtime.RecordGet(v_2_1, "high").IntVal
			_ = v1_21_loop
			if (((v_20_loop) > (int64(0))) && ((v_20_loop) <= (int64(2147483647)))) && ((v1_21_loop) == (int64(int32(v1_21_loop)))) {
				if (int64(1)) > (v_20_loop) {
					__loop_res_22 = v1_21_loop
					goto __loop_done_22
				}
				scev_cnt := (uint64((v_20_loop) - (int64(1)))) + (uint64(1))
				__loop_res_22 = int64(int32((uint64(v1_21_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_22
			}
			if ((v_20_loop) == (int64(int32(v_20_loop)))) && ((v1_21_loop) == (int64(int32(v1_21_loop)))) {
				__loop_res_22 = func() int64 {
					v_20_loop := int32(v_20_loop)
					v1_21_loop := int32(v1_21_loop)
				go__go_19_20_1:
					for {
						if false {
							continue go__go_19_20_1
						}
						v_20 := v_20_loop
						_ = v_20
						v1_21 := v1_21_loop
						_ = v1_21
						var __t21 int64
						{
							if (v_20) == (int32(0)) {
								__t21 = int64(v1_21)
								goto end_branch_21
							}
						}
						{
							v_20_loop = (v_20) - (int32(1))
							v1_21_loop = (v1_21) + (v_20)
							continue go__go_19_20_1
						}
					end_branch_21:
						return __t21
					}
				}()
				goto __loop_done_22
			}
		go__go_19_20_1:
			for {
				if false {
					continue go__go_19_20_1
				}
				var v_20 int64 = v_20_loop
				_ = v_20
				var v1_21 int64 = v1_21_loop
				_ = v1_21
				var __t21 int64
				{
					if (v_20) == (int64(0)) {
						__t21 = v1_21
						goto end_branch_21
					}
				}
				{
					v_20_loop = gopurs_runtime.IntSub(v_20, int64(1))
					v1_21_loop = gopurs_runtime.IntAdd(v1_21, v_20)
					continue go__go_19_20_1
				}
			end_branch_21:
				__loop_res_22 = __t21
				goto __loop_done_22
			}
		}
	__loop_done_22:
		;
		_dollar___unused_19_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_22), gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_1, "low").IntVal, int64(5)))), gopurs_runtime.Value{})
		_ = _dollar___unused_19_19
		var __loop_res_26 int64
		{
			var v_21_loop int64 = int64(0)
			_ = v_21_loop
			var v1_22_loop int64 = unsigned_3_3
			_ = v1_22_loop
			if (((v_21_loop) > (int64(0))) && ((v_21_loop) <= (int64(2147483647)))) && ((v1_22_loop) == (int64(int32(v1_22_loop)))) {
				if (int64(1)) > (v_21_loop) {
					__loop_res_26 = v1_22_loop
					goto __loop_done_26
				}
				scev_cnt := (uint64((v_21_loop) - (int64(1)))) + (uint64(1))
				__loop_res_26 = int64(int32((uint64(v1_22_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_26
			}
			if ((v_21_loop) == (int64(int32(v_21_loop)))) && ((v1_22_loop) == (int64(int32(v1_22_loop)))) {
				__loop_res_26 = func() int64 {
					v_21_loop := int32(v_21_loop)
					v1_22_loop := int32(v1_22_loop)
				go__go_20_24_2:
					for {
						if false {
							continue go__go_20_24_2
						}
						v_21 := v_21_loop
						_ = v_21
						v1_22 := v1_22_loop
						_ = v1_22
						var __t25 int64
						{
							if (v_21) == (int32(0)) {
								__t25 = int64(v1_22)
								goto end_branch_25
							}
						}
						{
							v_21_loop = (v_21) - (int32(1))
							v1_22_loop = (v1_22) + (v_21)
							continue go__go_20_24_2
						}
					end_branch_25:
						return __t25
					}
				}()
				goto __loop_done_26
			}
		go__go_20_24_2:
			for {
				if false {
					continue go__go_20_24_2
				}
				var v_21 int64 = v_21_loop
				_ = v_21
				var v1_22 int64 = v1_22_loop
				_ = v1_22
				var __t25 int64
				{
					if (v_21) == (int64(0)) {
						__t25 = v1_22
						goto end_branch_25
					}
				}
				{
					v_21_loop = gopurs_runtime.IntSub(v_21, int64(1))
					v1_22_loop = gopurs_runtime.IntAdd(v1_22, v_21)
					continue go__go_20_24_2
				}
			end_branch_25:
				__loop_res_26 = __t25
				goto __loop_done_26
			}
		}
	__loop_done_26:
		;
		_dollar___unused_20_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(__loop_res_26), gopurs_runtime.Int(unsigned_3_3)), gopurs_runtime.Value{})
		_ = _dollar___unused_20_23
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_shiftState(v_0_loop int64, v1_1_loop int64) int64 {
	if (v_0_loop) == (int64(int32(v_0_loop))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
		shiftState:
			for {
				if false {
					continue shiftState
				}
				v_0 := v_0_loop
				_ = v_0
				var v1_1 int64 = v1_1_loop
				_ = v1_1
				{
					if (v_0) == (int32(0)) {
						return v1_1
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = gopurs_runtime.IntZshr(v1_1, int64(0))
					continue shiftState
				}
			}
		}()
	}
shiftState:
	for {
		if false {
			continue shiftState
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntZshr(v1_1, int64(0))
			continue shiftState
		}
	}
}

func Call_Main_localLoop(count_0 int64, initial_1 int64) int64 {
	{
		var v_3_loop int64 = count_0
		_ = v_3_loop
		var v1_4_loop int64 = initial_1
		_ = v1_4_loop
		if (((v_3_loop) > (int64(0))) && ((v_3_loop) <= (int64(2147483647)))) && ((v1_4_loop) == (int64(int32(v1_4_loop)))) {
			if (int64(1)) > (v_3_loop) {
				return v1_4_loop
			}
			scev_cnt := (uint64((v_3_loop) - (int64(1)))) + (uint64(1))
			return int64(int32((uint64(v1_4_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
		}
		if ((v_3_loop) == (int64(int32(v_3_loop)))) && ((v1_4_loop) == (int64(int32(v1_4_loop)))) {
			return func() int64 {
				v_3_loop := int32(v_3_loop)
				v1_4_loop := int32(v1_4_loop)
			go__go_2_0_0:
				for {
					if false {
						continue go__go_2_0_0
					}
					v_3 := v_3_loop
					_ = v_3
					v1_4 := v1_4_loop
					_ = v1_4
					{
						if (v_3) == (int32(0)) {
							return int64(v1_4)
						}
					}
					{
						v_3_loop = (v_3) - (int32(1))
						v1_4_loop = (v1_4) + (v_3)
						continue go__go_2_0_0
					}
				}
			}()
		}
	go__go_2_0_0:
		for {
			if false {
				continue go__go_2_0_0
			}
			var v_3 int64 = v_3_loop
			_ = v_3
			var v1_4 int64 = v1_4_loop
			_ = v1_4
			{
				if (v_3) == (int64(0)) {
					return v1_4
				}
			}
			{
				v_3_loop = gopurs_runtime.IntSub(v_3, int64(1))
				v1_4_loop = gopurs_runtime.IntAdd(v1_4, v_3)
				continue go__go_2_0_0
			}
		}
	}
}

func Call_Main_literalStep(v_0_loop int64, v1_1_loop int64) int64 {
literalStep:
	for {
		if false {
			continue literalStep
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1)))
			continue literalStep
		}
	}
}

func Call_Main_literalState(v_0_loop int64, v1_1_loop int64) int64 {
literalState:
	for {
		if false {
			continue literalState
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))
			continue literalState
		}
	}
}

func Call_Main_literalCompare(v_0_loop int64, v1_1_loop int64) int64 {
literalCompare:
	for {
		if false {
			continue literalCompare
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			{
				if (v1_1) < (gopurs_runtime.IntDiv(Get_Data_Bounded_bottomInt().IntVal, int64(-1))) {
					v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
					v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(1))
					continue literalCompare
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntSub(v1_1, int64(1))
				continue literalCompare
			}
		}
	}
}

func Call_Main_divideState(v_0_loop int64, v1_1_loop int64) int64 {
	if (v_0_loop) == (int64(int32(v_0_loop))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
		divideState:
			for {
				if false {
					continue divideState
				}
				v_0 := v_0_loop
				_ = v_0
				var v1_1 int64 = v1_1_loop
				_ = v1_1
				{
					if (v_0) == (int32(0)) {
						return v1_1
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = gopurs_runtime.IntDiv(v1_1, int64(-1))
					continue divideState
				}
			}
		}()
	}
divideState:
	for {
		if false {
			continue divideState
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntDiv(v1_1, int64(-1))
			continue divideState
		}
	}
}

func Call_Main_choose(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
			v2_2_loop := int32(v2_2_loop)
		choose:
			for {
				if false {
					continue choose
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				v2_2 := v2_2_loop
				_ = v2_2
				{
					if (v_0) == (int32(0)) {
						return int64(v1_1)
					}
				}
				{
					{
						if (v1_1) < (int32(0)) {
							v_0_loop = (v_0) - (int32(1))
							v1_1_loop = (v1_1) - (v2_2)
							v2_2_loop = v2_2
							continue choose
						}
					}
					{
						v_0_loop = (v_0) - (int32(1))
						v1_1_loop = (v1_1) + (v2_2)
						v2_2_loop = v2_2
						continue choose
					}
				}
			}
		}()
	}
choose:
	for {
		if false {
			continue choose
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 int64 = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			{
				if (v1_1) < (int64(0)) {
					v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
					v1_1_loop = gopurs_runtime.IntSub(v1_1, v2_2)
					v2_2_loop = v2_2
					continue choose
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntAdd(v1_1, v2_2)
				v2_2_loop = v2_2
				continue choose
			}
		}
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_accumulate(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v1_1_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_1_loop)) + ((scev_cnt) * (uint64(v2_2_loop)))))
	}
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
			v2_2_loop := int32(v2_2_loop)
		accumulate:
			for {
				if false {
					continue accumulate
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				v2_2 := v2_2_loop
				_ = v2_2
				{
					if (v_0) == (int32(0)) {
						return int64(v1_1)
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = (v1_1) + (v2_2)
					v2_2_loop = v2_2
					continue accumulate
				}
			}
		}()
	}
accumulate:
	for {
		if false {
			continue accumulate
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 int64 = v2_2_loop
		_ = v2_2
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, v2_2)
			v2_2_loop = v2_2
			continue accumulate
		}
	}
}

func Call_Main_accumulate(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return int64(int32((uint64(v1_1_loop)) + ((uint64(v_0_loop)) * (uint64(v2_2_loop)))))
	}
	return Call_Main___gopurs_cold_affine_accumulate(v_0_loop, v1_1_loop, v2_2_loop)
}
