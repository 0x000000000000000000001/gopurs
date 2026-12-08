package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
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

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_div() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_intDiv()
}

var cache_Main_bottom gopurs_runtime.Value
var once_Main_bottom sync.Once

func Get_Main_bottom() gopurs_runtime.Value {
	once_Main_bottom.Do(func() {
		cache_Main_bottom = gopurs_runtime.Int(Get_Data_Bounded_bottomInt().IntVal)
	})
	return cache_Main_bottom
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate(a_0_box.IntVal))
	})
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2867988789()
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
		input_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_3885697700(GRec_Main_3885697700{int64(3), Get_Data_Bounded_topInt().IntVal, Get_Data_Bounded_bottomInt().IntVal, int64(-1)}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		v_1_1 := refRd_val_2
		unsigned_2_3 := gopurs_runtime.IntZshr(gopurs_runtime.RecordGet(v_1_1, "negative").IntVal, int64(0))
		quotient_3_4 := func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "low" && recordReadGroup_keys.K1 == "negative" {
					return gopurs_runtime.IntDiv(recordReadGroup_value0, recordReadGroup_value1)
				}
			}
			return gopurs_runtime.IntDiv(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, gopurs_runtime.RecordGet(v_1_1, "negative").IntVal)
		}(v_1_1)
		_dollar___unused_4_5 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal, int64(1)), gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, int64(2))}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_5
		_dollar___unused_5_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "low").IntVal, gopurs_runtime.RecordGet(v_1_1, "negative").IntVal), gopurs_runtime.IntSub(gopurs_runtime.RecordGet(v_1_1, "high").IntVal, int64(2))}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		_dollar___unused_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(int64(0), unsigned_2_3, int64(1)), unsigned_2_3}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_7
		_dollar___unused_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(int64(0), quotient_3_4, int64(1)), quotient_3_4}), gopurs_runtime.Value{})
		_ = _dollar___unused_7_8
		_dollar___unused_8_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, unsigned_2_3, int64(1)), int64(2)}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_9
		_dollar___unused_9_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, quotient_3_4, int64(1)), func(recordReadGroup_input gopurs_runtime.Value) int64 {
			if (recordReadGroup_input.Type == gopurs_runtime.TypeRecord2 || recordReadGroup_input.Type == gopurs_runtime.TypeRecord2Int32) && recordReadGroup_input.UnsafePtr != nil {
				recordReadGroup_keys, recordReadGroup_value0, recordReadGroup_value1 := gopurs_runtime.RecordIntFields2(recordReadGroup_input)
				if recordReadGroup_keys != nil && recordReadGroup_keys.K0 == "count" && recordReadGroup_keys.K1 == "low" {
					return int64(int32((recordReadGroup_value1) + (recordReadGroup_value0)))
				}
			}
			return gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, gopurs_runtime.RecordGet(v_1_1, "count").IntVal)
		}(v_1_1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_10
		_dollar___unused_10_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_accumulate(int64(1), int64(1), unsigned_2_3), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_11
		_dollar___unused_11_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_choose(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal, int64(1)), gopurs_runtime.RecordGet(v_1_1, "low").IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_12
		_dollar___unused_12_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_shiftState(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "negative").IntVal), unsigned_2_3}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_13
		_dollar___unused_13_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_divideState(int64(1), gopurs_runtime.RecordGet(v_1_1, "low").IntVal), quotient_3_4}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_14
		_dollar___unused_14_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_divideState(int64(2), gopurs_runtime.RecordGet(v_1_1, "low").IntVal), gopurs_runtime.RecordGet(v_1_1, "low").IntVal}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_15
		_dollar___unused_15_16 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_literalState(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, int64(0)), quotient_3_4}), gopurs_runtime.Value{})
		_ = _dollar___unused_15_16
		_dollar___unused_16_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_literalStep(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal), int64(-1)}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_17
		_dollar___unused_17_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{Call_Main_literalCompare(gopurs_runtime.RecordGet(v_1_1, "count").IntVal, gopurs_runtime.RecordGet(v_1_1, "high").IntVal), gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, int64(2))}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_18
		var __loop_res_22 int64
		{
			var v_19_loop int64 = gopurs_runtime.RecordGet(v_1_1, "count").IntVal
			_ = v_19_loop
			var v1_20_loop int64 = gopurs_runtime.RecordGet(v_1_1, "high").IntVal
			_ = v1_20_loop
			if (((v_19_loop) > (int64(0))) && ((v_19_loop) <= (int64(2147483647)))) && ((v1_20_loop) == (int64(int32(v1_20_loop)))) {
				if (int64(1)) > (v_19_loop) {
					__loop_res_22 = v1_20_loop
					goto __loop_done_22
				}
				scev_cnt := (uint64((v_19_loop) - (int64(1)))) + (uint64(1))
				__loop_res_22 = int64(int32((uint64(v1_20_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_22
			}
			if ((v_19_loop) == (int64(int32(v_19_loop)))) && ((v1_20_loop) == (int64(int32(v1_20_loop)))) {
				__loop_res_22 = func() int64 {
					v_19_loop := int32(v_19_loop)
					v1_20_loop := int32(v1_20_loop)
				go__go_18_20_1:
					for {
						if false {
							continue go__go_18_20_1
						}
						v_19 := v_19_loop
						_ = v_19
						v1_20 := v1_20_loop
						_ = v1_20
						var __t21 int64
						{
							if (v_19) == (int32(0)) {
								__t21 = int64(v1_20)
								goto end_branch_21
							}
						}
						{
							v_19_loop = (v_19) - (int32(1))
							v1_20_loop = (v1_20) + (v_19)
							continue go__go_18_20_1
						}
					end_branch_21:
						return __t21
					}
				}()
				goto __loop_done_22
			}
		go__go_18_20_1:
			for {
				if false {
					continue go__go_18_20_1
				}
				var v_19 int64 = v_19_loop
				_ = v_19
				var v1_20 int64 = v1_20_loop
				_ = v1_20
				var __t21 int64
				{
					if (v_19) == (int64(0)) {
						__t21 = v1_20
						goto end_branch_21
					}
				}
				{
					v_19_loop = gopurs_runtime.IntSub(v_19, int64(1))
					v1_20_loop = gopurs_runtime.IntAdd(v1_20, v_19)
					continue go__go_18_20_1
				}
			end_branch_21:
				__loop_res_22 = __t21
				goto __loop_done_22
			}
		}
	__loop_done_22:
		;
		_dollar___unused_18_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_22, gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v_1_1, "low").IntVal, int64(5))}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_19
		var __loop_res_26 int64
		{
			var v_20_loop int64 = int64(0)
			_ = v_20_loop
			var v1_21_loop int64 = unsigned_2_3
			_ = v1_21_loop
			if (((v_20_loop) > (int64(0))) && ((v_20_loop) <= (int64(2147483647)))) && ((v1_21_loop) == (int64(int32(v1_21_loop)))) {
				if (int64(1)) > (v_20_loop) {
					__loop_res_26 = v1_21_loop
					goto __loop_done_26
				}
				scev_cnt := (uint64((v_20_loop) - (int64(1)))) + (uint64(1))
				__loop_res_26 = int64(int32((uint64(v1_21_loop)) + (((scev_cnt) * (uint64(1))) + (((scev_cnt) * ((scev_cnt) - (uint64(1)))) >> (1)))))
				goto __loop_done_26
			}
			if ((v_20_loop) == (int64(int32(v_20_loop)))) && ((v1_21_loop) == (int64(int32(v1_21_loop)))) {
				__loop_res_26 = func() int64 {
					v_20_loop := int32(v_20_loop)
					v1_21_loop := int32(v1_21_loop)
				go__go_19_24_2:
					for {
						if false {
							continue go__go_19_24_2
						}
						v_20 := v_20_loop
						_ = v_20
						v1_21 := v1_21_loop
						_ = v1_21
						var __t25 int64
						{
							if (v_20) == (int32(0)) {
								__t25 = int64(v1_21)
								goto end_branch_25
							}
						}
						{
							v_20_loop = (v_20) - (int32(1))
							v1_21_loop = (v1_21) + (v_20)
							continue go__go_19_24_2
						}
					end_branch_25:
						return __t25
					}
				}()
				goto __loop_done_26
			}
		go__go_19_24_2:
			for {
				if false {
					continue go__go_19_24_2
				}
				var v_20 int64 = v_20_loop
				_ = v_20
				var v1_21 int64 = v1_21_loop
				_ = v1_21
				var __t25 int64
				{
					if (v_20) == (int64(0)) {
						__t25 = v1_21
						goto end_branch_25
					}
				}
				{
					v_20_loop = gopurs_runtime.IntSub(v_20, int64(1))
					v1_21_loop = gopurs_runtime.IntAdd(v1_21, v_20)
					continue go__go_19_24_2
				}
			end_branch_25:
				__loop_res_26 = __t25
				goto __loop_done_26
			}
		}
	__loop_done_26:
		;
		_dollar___unused_19_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2744262273(Rebox_Main_1386611502_1636311157(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), "", GRec_Main_3451133678{__loop_res_26, unsigned_2_3}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_23
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_negate(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func BoxRec_Main_3885697700(orig GRec_Main_3885697700) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_count), gopurs_runtime.Int(orig.P_high), gopurs_runtime.Int(orig.P_low), gopurs_runtime.Int(orig.P_negative))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("count", "high", "low", "negative")
