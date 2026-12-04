package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
}

func Get_Main_Lazy() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy)
}

func Get_Main_Lazy__609131035() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy__609131035)
}

func Get_Main_Lazy__3873826587() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Lazy__3873826587)
}

func Get_Main_force() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force)
}

func Get_Main_force__421792098() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_force__421792098)
}

func Get_Main_force__3600449186() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_force__3600449186(v_0_box))
	})
}

func Get_Main_go__defer() gopurs_runtime.Value {
	return Get_Main_Lazy()
}

func Get_Main_defer__609131035() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defer__609131035)
}

func Get_Main_defer__3873826587() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defer__3873826587)
}

func Get_Main_wrapAdds__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapAdds__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box.IntVal))
	})
}

func Get_Main_wrapAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapAdds(v_0_box.IntVal, v1_1_box.IntVal, v2_2_box)
	})
}

func Get_Main_runAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal))
	})
}

func Get_Main_wrapEffects() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapEffects(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_wrapIncrements__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapIncrements__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_wrapIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapIncrements(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_keepWrapped() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_keepWrapped(depth_0_box.IntVal, seed_1_box.IntVal)
	})
}

func Get_Main_runIncrements() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runIncrements(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_wrapOrder__gopurs_strict_thunk_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_wrapOrder__gopurs_strict_thunk_0(v_0_box.IntVal, v1_1_box.IntVal))
	})
}

func Get_Main_wrapOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_wrapOrder(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_runOrder() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_runOrder(depth_0_box.IntVal, seed_1_box.IntVal))
	})
}

func Get_Main_checkAdds() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(depth_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value, step_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkAdds(depth_0_box.IntVal, seed_1_box.IntVal, step_2_box.IntVal)
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(1000)))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__local_var_2_2 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		__local_var_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(-3)))
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_4_4 := refRd_val_5
		refRd_st_7 := gopurs_runtime.AsEffectRef(__local_var_2_2)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		__local_var_5_6 := refRd_val_7
		refRd_st_9 := gopurs_runtime.AsEffectRef(__local_var_3_3)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		__local_var_6_8 := refRd_val_9
		__local_var_7_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapIncrements__gopurs_strict_thunk_0(int64(0), __local_var_5_6.IntVal), __local_var_5_6.IntVal}), gopurs_runtime.Value{})
		_ = __local_var_7_10
		__local_var_8_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapIncrements__gopurs_strict_thunk_0(int64(1), __local_var_5_6.IntVal), gopurs_runtime.IntAdd(__local_var_5_6.IntVal, int64(1))}), gopurs_runtime.Value{})
		_ = __local_var_8_11
		__local_var_9_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapIncrements__gopurs_strict_thunk_0(__local_var_4_4.IntVal, __local_var_5_6.IntVal), gopurs_runtime.IntAdd(__local_var_5_6.IntVal, __local_var_4_4.IntVal)}), gopurs_runtime.Value{})
		_ = __local_var_9_12
		__local_var_10_13 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(0), __local_var_5_6.IntVal, __local_var_6_8.IntVal), gopurs_runtime.Value{})
		_ = __local_var_10_13
		__local_var_11_14 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(1), __local_var_5_6.IntVal, __local_var_6_8.IntVal), gopurs_runtime.Value{})
		_ = __local_var_11_14
		__local_var_12_15 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), __local_var_5_6.IntVal, __local_var_6_8.IntVal), gopurs_runtime.Value{})
		_ = __local_var_12_15
		__local_var_13_16 := gopurs_runtime.Apply(Call_Main_checkAdds(__local_var_4_4.IntVal, __local_var_5_6.IntVal, __local_var_6_8.IntVal), gopurs_runtime.Value{})
		_ = __local_var_13_16
		__local_var_14_17 := gopurs_runtime.Apply(Call_Main_checkAdds(int64(7), __local_var_6_8.IntVal, __local_var_5_6.IntVal), gopurs_runtime.Value{})
		_ = __local_var_14_17
		__local_var_15_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(0), __local_var_5_6.IntVal), __local_var_5_6.IntVal}), gopurs_runtime.Value{})
		_ = __local_var_15_18
		__local_var_16_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(1), __local_var_5_6.IntVal), int64(15)}), gopurs_runtime.Value{})
		_ = __local_var_16_19
		__local_var_17_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapOrder__gopurs_strict_thunk_0(int64(3), __local_var_5_6.IntVal), int64(73)}), gopurs_runtime.Value{})
		_ = __local_var_17_20
		__local_var_18_21 := gopurs_runtime.NewEffectRef(Call_Main_wrapIncrements(__local_var_4_4.IntVal, gopurs_runtime.Func(func(v_18 gopurs_runtime.Value) gopurs_runtime.Value {
			return __local_var_5_6
		})))
		refRd_st_23 := gopurs_runtime.AsEffectRef(__local_var_18_21)
		refRd_st_23.Mu.Lock()
		refRd_val_23 := refRd_st_23.Val
		refRd_st_23.Mu.Unlock()
		__local_var_19_22 := refRd_val_23
		__local_var_20_24 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{gopurs_runtime.IntAdd(gopurs_runtime.Apply(__local_var_19_22, Get_Data_Unit_unit()).IntVal, gopurs_runtime.Apply(__local_var_19_22, Get_Data_Unit_unit()).IntVal), int64(int32((int64(2)) * (gopurs_runtime.IntAdd(__local_var_5_6.IntVal, __local_var_4_4.IntVal))))}), gopurs_runtime.Value{})
		_ = __local_var_20_24
		__local_var_21_25 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(0)))
		pending_22_26 := Call_Main_wrapEffects(int64(3), gopurs_runtime.Func(func(v_22 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_ref_28 := __local_var_21_25
				refMod_st_28 := gopurs_runtime.AsEffectRef(refMod_ref_28)
				refMod_st_28.Mu.Lock()
				refMod_cur_28 := refMod_st_28.Val
				refMod_st_28.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_28.IntVal, int64(1)))
				refMod_val_28 := gopurs_runtime.Value{}
				_ = refMod_val_28
				refMod_st_28.Mu.Unlock()
				return __local_var_5_6
			})
		}))
		refRd_st_30 := gopurs_runtime.AsEffectRef(__local_var_21_25)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		__local_var_23_29 := refRd_val_30
		__local_var_24_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__local_var_23_29.IntVal, int64(0)}), gopurs_runtime.Value{})
		_ = __local_var_24_31
		__local_var_25_32 := gopurs_runtime.Apply2(pending_22_26, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		__local_var_26_33 := gopurs_runtime.Apply2(pending_22_26, Get_Data_Unit_unit(), gopurs_runtime.Value{})
		refRd_st_35 := gopurs_runtime.AsEffectRef(__local_var_21_25)
		refRd_st_35.Mu.Lock()
		refRd_val_35 := refRd_st_35.Val
		refRd_st_35.Mu.Unlock()
		__local_var_27_34 := refRd_val_35
		__local_var_28_36 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__local_var_25_32.IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = __local_var_28_36
		__local_var_29_37 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__local_var_26_33.IntVal, int64(10)}), gopurs_runtime.Value{})
		_ = __local_var_29_37
		__local_var_30_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{__local_var_27_34.IntVal, int64(2)}), gopurs_runtime.Value{})
		_ = __local_var_30_38
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_Lazy(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Lazy__609131035(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Lazy__3873826587(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_force(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}

func Call_Main_force__421792098(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit())
}

func Call_Main_force__3600449186(v_0 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(v_0, Get_Data_Unit_unit()).IntVal
}

func Call_Main_defer__609131035(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

func Call_Main_defer__3873826587(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return __eta_norm_0_0
}

//go:noinline
func Call_Main___gopurs_cold_affine_wrapAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v2_2_loop) == (int64(int32(v2_2_loop))))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v2_2_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v2_2_loop)) + ((scev_cnt) * (uint64(v1_1_loop)))))
	}
	if (((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop))))) && ((v2_2_loop) == (int64(int32(v2_2_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
			v2_2_loop := int32(v2_2_loop)
		wrapAdds__gopurs_strict_thunk_0:
			for {
				if false {
					continue wrapAdds__gopurs_strict_thunk_0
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
						__t0 = int64(v2_2)
						goto end_branch_0
					}
				}
				{
					v_0_loop = (v_0) - (int32(1))
					v1_1_loop = v1_1
					v2_2_loop = (v2_2) + (v1_1)
					continue wrapAdds__gopurs_strict_thunk_0
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
			}
		}()
	}
wrapAdds__gopurs_strict_thunk_0:
	for {
		if false {
			continue wrapAdds__gopurs_strict_thunk_0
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
				__t0 = v2_2
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.IntAdd(v2_2, v1_1)
			continue wrapAdds__gopurs_strict_thunk_0
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_wrapAdds__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64, v2_2_loop int64) int64 {
	if ((uint64((v_0_loop) - (1))) < (2147483647)) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return int64(int32((uint64(v2_2_loop)) + ((uint64(v_0_loop)) * (uint64(v1_1_loop)))))
	}
	return Call_Main___gopurs_cold_affine_wrapAdds__gopurs_strict_thunk_0(v_0_loop, v1_1_loop, v2_2_loop)
}

func Call_Main_wrapAdds(v_0_loop int64, v1_1_loop int64, v2_2_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapAdds:
	for {
		if false {
			continue wrapAdds
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 int64 = v1_1_loop
		_ = v1_1
		var v2_2 gopurs_runtime.Value = v2_2_loop
		_ = v2_2
		var __t0 gopurs_runtime.Value
		{
			if (v_0) == (int64(0)) {
				__t0 = v2_2
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = v1_1
			v2_2_loop = gopurs_runtime.Func(func(v3_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v2_2, Get_Data_Unit_unit()).IntVal, v1_1))
			})
			continue wrapAdds
			__t0 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_runAdds(depth_0 int64, seed_1 int64, step_2 int64) int64 {
	return Call_Main_wrapAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1)
}

func Call_Main_wrapEffects(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapEffects:
	for {
		if false {
			continue wrapEffects
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		var __t2 gopurs_runtime.Value
		{
			if (v_0) == (int64(0)) {
				__t2 = v1_1
				goto end_branch_2
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_3_0 := gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit())
					__local_var_4_1 := gopurs_runtime.Apply(__local_var_3_0, gopurs_runtime.Value{})
					return gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_4_1.IntVal, int64(1)))
				})
			})
			continue wrapEffects
			__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_2:
		return __t2
	}
}

//go:noinline
func Call_Main___gopurs_cold_affine_wrapIncrements__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
	if (((v_0_loop) > (int64(0))) && ((v_0_loop) <= (int64(2147483647)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		if (int64(1)) > (v_0_loop) {
			return v1_1_loop
		}
		scev_cnt := (uint64((v_0_loop) - (int64(1)))) + (uint64(1))
		return int64(int32((uint64(v1_1_loop)) + (scev_cnt)))
	}
	if ((v_0_loop) == (int64(int32(v_0_loop)))) && ((v1_1_loop) == (int64(int32(v1_1_loop)))) {
		return func() int64 {
			v_0_loop := int32(v_0_loop)
			v1_1_loop := int32(v1_1_loop)
		wrapIncrements__gopurs_strict_thunk_0:
			for {
				if false {
					continue wrapIncrements__gopurs_strict_thunk_0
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
					v1_1_loop = (v1_1) + (int32(1))
					continue wrapIncrements__gopurs_strict_thunk_0
					__t0 = func() int64 { panic("unreachable") }()
				}
			end_branch_0:
				return __t0
			}
		}()
	}
wrapIncrements__gopurs_strict_thunk_0:
	for {
		if false {
			continue wrapIncrements__gopurs_strict_thunk_0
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
			v1_1_loop = gopurs_runtime.IntAdd(v1_1, int64(1))
			continue wrapIncrements__gopurs_strict_thunk_0
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_wrapIncrements__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
	if (uint64((v_0_loop) - (1))) < (2147483647) {
		return int64(int32((uint64(v1_1_loop)) + (uint64(v_0_loop))))
	}
	return Call_Main___gopurs_cold_affine_wrapIncrements__gopurs_strict_thunk_0(v_0_loop, v1_1_loop)
}

func Call_Main_wrapIncrements(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapIncrements:
	for {
		if false {
			continue wrapIncrements
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		var __t0 gopurs_runtime.Value
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal, int64(1)))
			})
			continue wrapIncrements
			__t0 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_keepWrapped(depth_0 int64, seed_1 int64) gopurs_runtime.Value {
	return Call_Main_wrapIncrements(depth_0, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(seed_1)
	}))
}

func Call_Main_runIncrements(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_wrapIncrements__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_wrapOrder__gopurs_strict_thunk_0(v_0_loop int64, v1_1_loop int64) int64 {
wrapOrder__gopurs_strict_thunk_0:
	for {
		if false {
			continue wrapOrder__gopurs_strict_thunk_0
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
			v1_1_loop = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(2), v1_1), v_0)
			continue wrapOrder__gopurs_strict_thunk_0
			__t0 = func() int64 { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_wrapOrder(v_0_loop int64, v1_1_loop gopurs_runtime.Value) gopurs_runtime.Value {
wrapOrder:
	for {
		if false {
			continue wrapOrder
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 gopurs_runtime.Value = v1_1_loop
		_ = v1_1
		var __t0 gopurs_runtime.Value
		{
			if (v_0) == (int64(0)) {
				__t0 = v1_1
				goto end_branch_0
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = gopurs_runtime.Func(func(v2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(2), gopurs_runtime.Apply(v1_1, Get_Data_Unit_unit()).IntVal), v_0))
			})
			continue wrapOrder
			__t0 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_0:
		return __t0
	}
}

func Call_Main_runOrder(depth_0 int64, seed_1 int64) int64 {
	return Call_Main_wrapOrder__gopurs_strict_thunk_0(depth_0, seed_1)
}

func Call_Main_checkAdds(depth_0 int64, seed_1 int64, step_2 int64) gopurs_runtime.Value {
	return Call_Test_Assert_assertEqual_prime___2813384465("", GRec_Main_3451133678{Call_Main_wrapAdds__gopurs_strict_thunk_0(depth_0, step_2, seed_1), gopurs_runtime.IntAdd(seed_1, gopurs_runtime.IntMul(depth_0, step_2))})
}
