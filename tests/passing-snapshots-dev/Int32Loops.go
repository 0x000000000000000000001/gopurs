package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

type GRec_Main_3885697700 = struct {
	P_count    int64
	P_high     int64
	P_low      int64
	P_negative int64
}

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
		__callback_fn_1 := Get_Effect_Ref_go__new()
		__callback_arg_2 := GRec_Main_3885697700{int64(3), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_bottomInt().IntVal, int64(-1)}
		__local_var_0_0 := func(__native_callback func(GRec_Main_3885697700) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_3885697700(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_3885697700) gopurs_runtime.Value](__callback_fn_1))
		input_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(input_1_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		v_2_4 := refRd_val_5
		unsigned_3_6 := gopurs_runtime.Zshr(gopurs_runtime.RecordGet(v_2_4, "negative"), gopurs_runtime.Int(int64(0))).IntVal
		quotient_4_7 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "low" && recordReadGroup_keys.K1 == "negative" {
					return gopurs_runtime.IntDiv(recordReadGroup_value0, recordReadGroup_value1)
				}
			}
			return gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(v_2_4, "low").IntVal, gopurs_runtime.RecordGet(v_2_4, "negative").IntVal)
		}(v_2_4)
		_dollar___unused_5_8 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "high").IntVal, int64(1)), gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_4, "low").IntVal, int64(2))}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		_dollar___unused_6_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "low").IntVal, gopurs_runtime.RecordGet(v_2_4, "negative").IntVal), gopurs_runtime.IntSub(gopurs_runtime.RecordGet(v_2_4, "high").IntVal, int64(2))}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		_dollar___unused_7_10 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(int64(0), unsigned_3_6, int64(1)), unsigned_3_6}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_10
		_dollar___unused_8_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(int64(0), quotient_4_7, int64(1)), quotient_4_7}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_11
		_dollar___unused_9_12 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, unsigned_3_6, int64(1)), int64(2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_12
		_dollar___unused_10_13 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, quotient_4_7, int64(1)), func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "low" {
					return int64(int32((recordReadGroup_value1) + (recordReadGroup_value0)))
				}
			}
			return gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_4, "low").IntVal, gopurs_runtime.RecordGet(v_2_4, "count").IntVal)
		}(v_2_4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_13
		_dollar___unused_11_14 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_accumulate(int64(1), int64(1), unsigned_3_6), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_14
		_dollar___unused_12_15 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_choose(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "high").IntVal, int64(1)), gopurs_runtime.RecordGet(v_2_4, "low").IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_15
		_dollar___unused_13_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_shiftState(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "negative").IntVal), unsigned_3_6}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_16
		_dollar___unused_14_17 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(v_2_4, "low").IntVal), quotient_4_7}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_17
		_dollar___unused_15_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(v_2_4, "low").IntVal), gopurs_runtime.RecordGet(v_2_4, "low").IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_18
		_dollar___unused_16_19 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_literalState(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, int64(0)), unsigned_3_6}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_19
		_dollar___unused_17_20 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_literalStep(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "high").IntVal), func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "high" {
					return gopurs_runtime.IntSub(recordReadGroup_value1, recordReadGroup_value0)
				}
			}
			return gopurs_runtime.IntSub(gopurs_runtime.RecordGet(v_2_4, "high").IntVal, gopurs_runtime.RecordGet(v_2_4, "count").IntVal)
		}(v_2_4)}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_20
		_dollar___unused_18_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_literalCompare(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "high").IntVal), gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_4, "low").IntVal, int64(2))}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_21
		_dollar___unused_19_22 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_3(gopurs_runtime.RecordGet(v_2_4, "count").IntVal, gopurs_runtime.RecordGet(v_2_4, "high").IntVal), gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_2_4, "low").IntVal, int64(5))}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_22
		_dollar___unused_20_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main___gopurs_localrec_5(int64(0), unsigned_3_6), unsigned_3_6}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_25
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
				var __t0 int64
				{
					if (v_0) == (int32(0)) {
						__t0 = v1_1
						goto end_branch_0
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = gopurs_runtime.Zshr(gopurs_runtime.Int(v1_1), gopurs_runtime.Int(int64(0))).IntVal
					continue shiftState
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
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
		var __t0 int64
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Zshr(gopurs_runtime.Int(v1_1), gopurs_runtime.Int(int64(0))).IntVal
			continue shiftState
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main___gopurs_localrec_1(v_3_loop int64, v1_4_loop int64) int64 {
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
				var __t1 int64
				{
					if (v_3) == (int32(0)) {
						__t1 = int64(v1_4)
						goto end_branch_1
					}
				}
				{
					v_3_loop = (v_3) - (int32(1))
					v1_4_loop = (v1_4) + (v_3)
					continue go__go_2_0_0
					__t1 = func() int64 { panic("unreachable") }()
				}
			end_branch_1:
				return __t1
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
		var __t1 int64
		{
			if (v_3) == (int64(0)) {
				__t1 = v1_4
				goto end_branch_1
			}
		}
		{
			v_3_loop = gopurs_runtime.IntSub(v_3, int64(1))
			v1_4_loop = gopurs_runtime.IntAdd(v1_4, v_3)
			continue go__go_2_0_0
			__t1 = func() int64 { panic("unreachable") }()
		}
	end_branch_1:
		return __t1
	}
}

func Call_Main_localLoop(count_0 int64, initial_1 int64) int64 {
	return Call_Main___gopurs_localrec_1(count_0, initial_1)
}

func Call_Main_literalStep(v_0_loop int64, v1_1_loop int64) int64 {
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
		literalStep:
			for {
				if false {
					continue literalStep
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				var __t0 int64
				{
					if (v_0) == (int32(0)) {
						__t0 = int64(v1_1)
						goto end_branch_0
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = (v1_1) + (int32(gopurs_runtime.IntAdd(4294967295, int64(0))))
					continue literalStep
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
			}
		}()
	}
literalStep:
	for {
		if false {
			continue literalStep
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var __t0 int64
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(4294967295))
			continue literalStep
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_literalState(v_0_loop int64, v1_1_loop int64) int64 {
	if (v_0_loop) == (int64(int32(v_0_loop))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
		literalState:
			for {
				if false {
					continue literalState
				}
				v_0 := v_0_loop
				_ = v_0
				var v1_1 int64 = v1_1_loop
				_ = v1_1
				var __t0 int64
				{
					if (v_0) == (int32(0)) {
						__t0 = v1_1
						goto end_branch_0
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = int64(4294967295)
					continue literalState
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
			}
		}()
	}
literalState:
	for {
		if false {
			continue literalState
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var __t0 int64
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = int64(4294967295)
			continue literalState
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_literalCompare(v_0_loop int64, v1_1_loop int64) int64 {
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
		literalCompare:
			for {
				if false {
					continue literalCompare
				}
				v_0 := v_0_loop
				_ = v_0
				v1_1 := v1_1_loop
				_ = v1_1
				var __t1 int64
				{
					if (v_0) == (int32(0)) {
						__t1 = int64(v1_1)
						goto end_branch_1
					}
				}
				{
					var __t0 int64
					{
						if (int64(v1_1)) < (int64(4294967295)) {
							v_0_loop = (v_0) - (int32(1))
							v1_1_loop = (v1_1) + (int32(1))
							continue literalCompare
							__t0 = func() int64 { panic("unreachable") }()
							goto end_branch_0
						}
					}
					{
						v_0_loop = (v_0) - (int32(1))
						v1_1_loop = (v1_1) - (int32(1))
						continue literalCompare
						__t0 = func() int64 { panic("unreachable") }()
					}
				end_branch_0:
					__t1 = __t0
				}
			end_branch_1:
				return __t1
			}
		}()
	}
literalCompare:
	for {
		if false {
			continue literalCompare
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var __t1 int64
		{
			if (v_0) == (int64(0)) {
				__t1 = v1_1
				goto end_branch_1
			}
		}
		{
			var __t0 int64
			{
				if (v1_1) < (int64(4294967295)) {
					v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
					v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(1))
					continue literalCompare
					__t0 = func() int64 { panic("unreachable") }()
					goto end_branch_0
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntSub(v1_1, int64(1))
				continue literalCompare
				__t0 = func() int64 { panic("unreachable") }()
			}
		end_branch_0:
			__t1 = __t0
		}
	end_branch_1:
		return __t1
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
				var __t0 int64
				{
					if (v_0) == (int32(0)) {
						__t0 = v1_1
						goto end_branch_0
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = gopurs_runtime.IntDiv(v1_1, int64(-1))
					continue divideState
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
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
		var __t0 int64
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntDiv(v1_1, int64(-1))
			continue divideState
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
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
				var __t1 int64
				{
					if (v_0) == (int32(0)) {
						__t1 = int64(v1_1)
						goto end_branch_1
					}
				}
				{
					var __t0 int64
					{
						if (v1_1) < (int32(0)) {
							v_0_loop = (v_0) - (int32(1))
							v1_1_loop = (v1_1) - (v2_2)
							v2_2_loop = v2_2
							continue choose
							__t0 = func() int64 { panic("unreachable") }()
							goto end_branch_0
						}
					}
					{
						v_0_loop = (v_0) - (int32(1))
						v1_1_loop = (v1_1) + (v2_2)
						v2_2_loop = v2_2
						continue choose
						__t0 = func() int64 { panic("unreachable") }()
					}
				end_branch_0:
					__t1 = __t0
				}
			end_branch_1:
				return __t1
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
		var __t1 int64
		{
			if (v_0) == (int64(0)) {
				__t1 = v1_1
				goto end_branch_1
			}
		}
		{
			var __t0 int64
			{
				if (v1_1) < (int64(0)) {
					v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
					v1_1_loop = gopurs_runtime.IntSub(v1_1, v2_2)
					v2_2_loop = v2_2
					continue choose
					__t0 = func() int64 { panic("unreachable") }()
					goto end_branch_0
				}
			}
			{
				v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
				v1_1_loop = gopurs_runtime.IntAdd(v1_1, v2_2)
				v2_2_loop = v2_2
				continue choose
				__t0 = func() int64 { panic("unreachable") }()
			}
		end_branch_0:
			__t1 = __t0
		}
	end_branch_1:
		return __t1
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
				var __t0 int64
				{
					if (v_0) == (int32(0)) {
						__t0 = int64(v1_1)
						goto end_branch_0
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = (v1_1) + (v2_2)
					v2_2_loop = v2_2
					continue accumulate
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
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
		var __t0 int64
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, v2_2)
			v2_2_loop = v2_2
			continue accumulate
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_accumulate(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return int64(int32((uint64(v1_1_loop)) + ((uint64(v_0_loop)) * (uint64(v2_2_loop)))))
	}
	return Call_Main___gopurs_cold_affine_accumulate(v_0_loop, v1_1_loop, v2_2_loop)
}

func Call_Main___gopurs_localrec_3(v_20_loop int64, v1_21_loop int64) int64 {
	if (((v_20_loop) > (int64(0))) && ((v_20_loop) <= (int64(2147483647)))) && ((v1_21_loop) == (int64(int32(v1_21_loop)))) {
		if (int64(1)) > (v_20_loop) {
			return v1_21_loop
		}
		scev_cnt := (uint64((v_20_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_21_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
	}
	if ((v_20_loop) == (int64(int32(v_20_loop)))) && ((v1_21_loop) == (int64(int32(v1_21_loop)))) {
		return func() int64 {
			v_20_loop := int32(v_20_loop)
			v1_21_loop := int32(v1_21_loop)
		go__go_19_23_2:
			for {
				if false {
					continue go__go_19_23_2
				}
				v_20 := v_20_loop
				_ = v_20
				v1_21 := v1_21_loop
				_ = v1_21
				var __t24 int64
				{
					if (v_20) == (int32(0)) {
						__t24 = int64(v1_21)
						goto end_branch_24
					}
				}
				{
					v_20_loop = (v_20) - (int32(1))
					v1_21_loop = (v1_21) + (v_20)
					continue go__go_19_23_2
					__t24 = func() int64 { panic("unreachable") }()
				}
			end_branch_24:
				return __t24
			}
		}()
	}
go__go_19_23_2:
	for {
		if false {
			continue go__go_19_23_2
		}
		var v_20 int64 = v_20_loop
		_ = v_20
		var v1_21 int64 = v1_21_loop
		_ = v1_21
		var __t24 int64
		{
			if (v_20) == (int64(0)) {
				__t24 = v1_21
				goto end_branch_24
			}
		}
		{
			v_20_loop = gopurs_runtime.IntSub(v_20, int64(1))
			v1_21_loop = gopurs_runtime.IntAdd(v1_21, v_20)
			continue go__go_19_23_2
			__t24 = func() int64 { panic("unreachable") }()
		}
	end_branch_24:
		return __t24
	}
}

func Call_Main___gopurs_localrec_5(v_21_loop int64, v1_22_loop int64) int64 {
	if (((v_21_loop) > (int64(0))) && ((v_21_loop) <= (int64(2147483647)))) && ((v1_22_loop) == (int64(int32(v1_22_loop)))) {
		if (int64(1)) > (v_21_loop) {
			return v1_22_loop
		}
		scev_cnt := (uint64((v_21_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_22_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
	}
	if ((v_21_loop) == (int64(int32(v_21_loop)))) && ((v1_22_loop) == (int64(int32(v1_22_loop)))) {
		return func() int64 {
			v_21_loop := int32(v_21_loop)
			v1_22_loop := int32(v1_22_loop)
		go__go_20_26_4:
			for {
				if false {
					continue go__go_20_26_4
				}
				v_21 := v_21_loop
				_ = v_21
				v1_22 := v1_22_loop
				_ = v1_22
				var __t27 int64
				{
					if (v_21) == (int32(0)) {
						__t27 = int64(v1_22)
						goto end_branch_27
					}
				}
				{
					v_21_loop = (v_21) - (int32(1))
					v1_22_loop = (v1_22) + (v_21)
					continue go__go_20_26_4
					__t27 = func() int64 { panic("unreachable") }()
				}
			end_branch_27:
				return __t27
			}
		}()
	}
go__go_20_26_4:
	for {
		if false {
			continue go__go_20_26_4
		}
		var v_21 int64 = v_21_loop
		_ = v_21
		var v1_22 int64 = v1_22_loop
		_ = v1_22
		var __t27 int64
		{
			if (v_21) == (int64(0)) {
				__t27 = v1_22
				goto end_branch_27
			}
		}
		{
			v_21_loop = gopurs_runtime.IntSub(v_21, int64(1))
			v1_22_loop = gopurs_runtime.IntAdd(v1_22, v_21)
			continue go__go_20_26_4
			__t27 = func() int64 { panic("unreachable") }()
		}
	end_branch_27:
		return __t27
	}
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}

func BoxRec_Main_3885697700(orig GRec_Main_3885697700) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("count", "high", "low", "negative", gopurs_runtime.Int(orig.P_count), gopurs_runtime.Int(orig.P_high), gopurs_runtime.Int(orig.P_low), gopurs_runtime.Int(orig.P_negative))
}
