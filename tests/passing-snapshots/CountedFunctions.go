package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

var cache_Main_identityStep gopurs_runtime.Value
var once_Main_identityStep sync.Once

func Get_Main_identityStep() gopurs_runtime.Value {
	once_Main_identityStep.Do(func() {
		cache_Main_identityStep = gopurs_runtime.CountedIntIteratorValue(int64(0))
	})
	return cache_Main_identityStep
}

func Get_Main_repeatStep__gopurs_counted_function_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(remaining_0_box gopurs_runtime.Value, callback_1_box gopurs_runtime.Value, result_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_repeatStep__gopurs_counted_function_0(remaining_0_box.IntVal, callback_1_box, result_2_box.IntVal))
	})
}

func Get_Main_repeatStep() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatStep(v_0_box.IntVal)
	})
}

func Get_Main_repeatWithCounter() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_repeatWithCounter(v_0_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(4)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		__local_var_2_2 := refRd_val_3
		saved__4066693242_3_4 := Call_Main_repeatStep(__local_var_2_2.IntVal)
		applied__3466805691_4_5 := gopurs_runtime.Apply(saved__4066693242_3_4, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(value_4.IntVal, int64(3)), int64(7)))
		}), func(value_4 int64) int64 {
			return gopurs_runtime.IntSub(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(value_4, int64(3)), int64(7))
		}))
		__local_var_5_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(applied__3466805691_4_5, gopurs_runtime.Int(int64(11))).IntVal, int64(611)}), gopurs_runtime.Value{})
		_ = __local_var_5_6
		__local_var_6_7 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(applied__3466805691_4_5, gopurs_runtime.Int(int64(11))).IntVal, int64(611)}), gopurs_runtime.Value{})
		_ = __local_var_6_7
		__local_var_7_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply(applied__3466805691_4_5, gopurs_runtime.Int(int64(15))).IntVal, int64(935)}), gopurs_runtime.Value{})
		_ = __local_var_7_8
		__local_var_8_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{func() gopurs_runtime.Value {
			__fn := saved__4066693242_3_4
			__delta := int64(2)
			__seed := gopurs_runtime.Int(int64(11))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal, int64(19)}), gopurs_runtime.Value{})
		_ = __local_var_8_9
		__local_var_9_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_repeatStep(gopurs_runtime.IntSub(__local_var_2_2.IntVal, int64(4))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(int64(999))
		}), func(v_9 int64) int64 {
			return int64(999)
		}), gopurs_runtime.Int(int64(11))).IntVal, int64(11)}), gopurs_runtime.Value{})
		_ = __local_var_9_10
		__local_var_10_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.Apply2(Call_Main_repeatStep(__local_var_2_2.IntVal), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(value_10 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntNegate(value_10.IntVal))
		}), func(value_10 int64) int64 {
			return gopurs_runtime.IntNegate(value_10)
		}), gopurs_runtime.Int(int64(0))).IntVal, int64(0)}), gopurs_runtime.Value{})
		_ = __local_var_10_11
		__local_var_11_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{func() gopurs_runtime.Value {
			__fn := Call_Main_repeatWithCounter(__local_var_2_2.IntVal)
			__delta := int64(2)
			__seed := gopurs_runtime.Int(int64(11))
			if (__fn.Type) == (gopurs_runtime.TypeCountedIntIter) {
				if (__fn.IntVal) == (int64(0)) {
					return __seed
				}
				return gopurs_runtime.Int(int64(int32((uint32(__seed.IntVal)) + ((uint32(__fn.IntVal)) * (uint32(__delta))))))
			}
			return gopurs_runtime.Apply2(__fn, gopurs_runtime.IntAddFunc(__delta), __seed)
		}().IntVal, int64(29)}), gopurs_runtime.Value{})
		_ = __local_var_11_12
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_identityStep(v_0 func(int64) int64, value_1 int64) int64 {
	return value_1
}

func Call_Main_repeatStep__gopurs_counted_function_0(remaining_0_loop int64, callback_1_loop gopurs_runtime.Value, result_2_loop int64) int64 {
	if (remaining_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntApply(remaining_0_loop, callback_1_loop, result_2_loop)
	}
	if (remaining_0_loop) == (int64(int32(remaining_0_loop))) {
		return func() int64 {
			remaining_0_loop := int32(remaining_0_loop)
		repeatStep__gopurs_counted_function_0:
			for {
				if false {
					continue repeatStep__gopurs_counted_function_0
				}
				remaining_0 := remaining_0_loop
				_ = remaining_0
				var callback_1 gopurs_runtime.Value = callback_1_loop
				_ = callback_1
				var result_2 int64 = result_2_loop
				_ = result_2
				var __t0 int64
				{
					if (remaining_0) == (int32(0)) {
						__t0 = result_2
						goto end_branch_0
					}
				}
				{
					remaining_0_loop = (remaining_0) - (int32(1))
					callback_1_loop = callback_1
					result_2_loop = gopurs_runtime.Apply(callback_1, gopurs_runtime.Int(result_2)).IntVal
					continue repeatStep__gopurs_counted_function_0
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
			}
		}()
	}
repeatStep__gopurs_counted_function_0:
	for {
		if false {
			continue repeatStep__gopurs_counted_function_0
		}
		var remaining_0 int64 = remaining_0_loop
		_ = remaining_0
		var callback_1 gopurs_runtime.Value = callback_1_loop
		_ = callback_1
		var result_2 int64 = result_2_loop
		_ = result_2
		var __t0 int64
		{
			if (remaining_0) == (int64(0)) {
				__t0 = result_2
				goto end_branch_0
			}
		}
		{
			remaining_0_loop = gopurs_runtime.IntSub(remaining_0, int64(1))
			callback_1_loop = callback_1
			result_2_loop = gopurs_runtime.Apply(callback_1, gopurs_runtime.Int(result_2)).IntVal
			continue repeatStep__gopurs_counted_function_0
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

//go:noinline
func Call_Main___gopurs_cold_counted_repeatStep(v_0_loop int64) gopurs_runtime.Value {
	var v_0 int64 = v_0_loop
	_ = v_0
	var __t2 gopurs_runtime.Value
	{
		if (v_0) >= (int64(0)) {
			__t2 = func() gopurs_runtime.Value {
				if (v_0) >= (int64(0)) {
					return gopurs_runtime.CountedIntIteratorValue(v_0)
				}
				return gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(Call_Main_repeatStep__gopurs_counted_function_0(v_0, step_2, value_3.IntVal))
				})
			}()
			goto end_branch_2
		}
	}
	{
		var __t1 gopurs_runtime.Value
		{
			if (v_0) == (int64(0)) {
				__t1 = Get_Main_identityStep()
				goto end_branch_1
			}
		}
		{
			previous__4066693242_1_0 := Call_Main_repeatStep(gopurs_runtime.IntSub(v_0, int64(1)))
			__t1 = func() gopurs_runtime.Value {
				if ((previous__4066693242_1_0.Type) == (gopurs_runtime.TypeCountedIntIter)) && ((uint64(previous__4066693242_1_0.IntVal)) < ((1) << (62))) {
					return gopurs_runtime.CountedIntIteratorValue((previous__4066693242_1_0.IntVal) + (int64(1)))
				}
				return gopurs_runtime.SuccCountedIterOuterSlow(previous__4066693242_1_0)
			}()
		}
	end_branch_1:
		__t2 = __t1
	}
end_branch_2:
	return __t2
}

func Call_Main_repeatStep(v_0_loop int64) gopurs_runtime.Value {
	if (v_0_loop) >= (int64(0)) {
		return gopurs_runtime.CountedIntIteratorValue(v_0_loop)
	}
	return Call_Main___gopurs_cold_counted_repeatStep(v_0_loop)
}

func Call_Main_repeatWithCounter(v_0 int64) gopurs_runtime.Value {
	var __t1 gopurs_runtime.Value
	{
		if (v_0) == (int64(0)) {
			__t1 = Get_Main_identityStep()
			goto end_branch_1
		}
	}
	{
		previous__4066693242_1_0 := Call_Main_repeatWithCounter(gopurs_runtime.IntSub(v_0, int64(1)))
		__t1 = gopurs_runtime.Func2(func(step_2 gopurs_runtime.Value, value_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(step_2, gopurs_runtime.Int(gopurs_runtime.Apply2(previous__4066693242_1_0, step_2, gopurs_runtime.Int(value_3.IntVal)).IntVal)).IntVal, v_0))
		})
	}
end_branch_1:
	return __t1
}
