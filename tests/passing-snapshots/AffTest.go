package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_2779051240 = struct {
	P_isSuspended gopurs_runtime.Value
	P_join        gopurs_runtime.Value
	P_kill        gopurs_runtime.Value
	P_onComplete  gopurs_runtime.Value
	P_run         gopurs_runtime.Value
}

func Get_Main_pure() gopurs_runtime.Value {
	return Get_Effect_Aff__pure()
}

func Get_Main_discard() gopurs_runtime.Value {
	return Get_Effect_Aff__bind()
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_liftEffect() gopurs_runtime.Value {
	return Get_Effect_Aff__liftEffect()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_bind() gopurs_runtime.Value {
	return Get_Effect_Aff__bind()
}

func Get_Main_liftEffect1() gopurs_runtime.Value {
	return Get_Effect_Aff__liftEffect()
}

func Get_Main_bind1() gopurs_runtime.Value {
	return Get_Effect_Aff__bind()
}

func Get_Main_bind2() gopurs_runtime.Value {
	return Get_Effect_Aff__bind()
}

func Get_Main_liftEffect2() gopurs_runtime.Value {
	return Get_Effect_Aff__liftEffect()
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

func Get_Main_logShow() gopurs_runtime.Value {
	return Get_Effect_Console_logShow__2985308633()
}

func Get_Main_loop() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_loop(v_0_box.IntVal, v1_1_box)
	})
}

func Get_Main_incrementTask() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_incrementTask)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Effect_Aff_launchAff(gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Starting Aff test...", 20))), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(0)))), gopurs_runtime.Func(func(ref_1 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_loop(int64(100), Call_Main_incrementTask(ref_1))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(f1_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_loop(int64(100), Call_Main_incrementTask(ref_1))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(f2_3 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f1_2)), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f2_3)), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref_read(), ref_1)), gopurs_runtime.Func(func(finalVal_6 gopurs_runtime.Value) gopurs_runtime.Value {
										var __t1 gopurs_runtime.Value
										{
											if (finalVal_6.IntVal) == (int64(200)) {
												__t1 = gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Success: 200", 12)))
												goto end_branch_1
											}
										}
										{
											__t1 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail: Wrong value", 17))), gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(finalVal_6.IntVal))))
											}))
										}
									end_branch_1:
										return __t1
									}))
								}))
							}))
						}), func(f2_3 GRec_Main_2779051240) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f1_2)), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f2_3), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref_read(), ref_1)), gopurs_runtime.Func(func(finalVal_6 gopurs_runtime.Value) gopurs_runtime.Value {
										var __t2 gopurs_runtime.Value
										{
											if (finalVal_6.IntVal) == (int64(200)) {
												__t2 = gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Success: 200", 12)))
												goto end_branch_2
											}
										}
										{
											__t2 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail: Wrong value", 17))), gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(finalVal_6.IntVal))))
											}))
										}
									end_branch_2:
										return __t2
									}))
								}))
							}))
						}))
					}), func(f1_2 GRec_Main_2779051240) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_loop(int64(100), Call_Main_incrementTask(ref_1))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(f2_3 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f1_2), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f2_3)), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref_read(), ref_1)), gopurs_runtime.Func(func(finalVal_6 gopurs_runtime.Value) gopurs_runtime.Value {
										var __t3 gopurs_runtime.Value
										{
											if (finalVal_6.IntVal) == (int64(200)) {
												__t3 = gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Success: 200", 12)))
												goto end_branch_3
											}
										}
										{
											__t3 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail: Wrong value", 17))), gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(finalVal_6.IntVal))))
											}))
										}
									end_branch_3:
										return __t3
									}))
								}))
							}))
						}), func(f2_3 GRec_Main_2779051240) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f1_2), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f2_3), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref_read(), ref_1)), gopurs_runtime.Func(func(finalVal_6 gopurs_runtime.Value) gopurs_runtime.Value {
										var __t4 gopurs_runtime.Value
										{
											if (finalVal_6.IntVal) == (int64(200)) {
												__t4 = gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Success: 200", 12)))
												goto end_branch_4
											}
										}
										{
											__t4 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail: Wrong value", 17))), gopurs_runtime.Func(func(_dollar___unused_7 gopurs_runtime.Value) gopurs_runtime.Value {
												return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(finalVal_6.IntVal))))
											}))
										}
									end_branch_4:
										return __t4
									}))
								}))
							}))
						}))
					}))
				}))
			})))
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				a_prime__1_5 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = a_prime__1_5
				return Get_Data_Unit_unit()
			})
		}()
	})
	return cache_Main_main
}

func Call_Main_loop(v_0 int64, v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (v_0) == (int64(0)) {
			return gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit())
		}
	}
	{
		return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), v1_1, gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Main_loop(gopurs_runtime.IntSub(v_0, int64(1)), v1_1)
		}))
	}
}

func Call_Main_incrementTask(ref_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.UncurriedApp2(Get_Effect_Aff__delay(), Get_Data_Either_Right(), gopurs_runtime.Float(1.0)), gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_0 := ref_0
		return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_st_0 := gopurs_runtime.AsEffectRef(refMod_ref_0)
			refMod_st_0.Mu.Lock()
			refMod_cur_0 := refMod_st_0.Val
			refMod_st_0.Val = gopurs_runtime.Int(gopurs_runtime.IntAdd(refMod_cur_0.IntVal, int64(1)))
			refMod_val_0 := gopurs_runtime.Value{}
			refMod_st_0.Mu.Unlock()
			return refMod_val_0
		}))
	}))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys5 = gopurs_runtime.InternRecordKeys5("isSuspended", "join", "kill", "onComplete", "run")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys5 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_2779051240(orig gopurs_runtime.Value) GRec_Main_2779051240 {
	_ = orig
	clone := struct {
		P_isSuspended gopurs_runtime.Value
		P_join        gopurs_runtime.Value
		P_kill        gopurs_runtime.Value
		P_onComplete  gopurs_runtime.Value
		P_run         gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord5 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData5)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys5 == Get___gopurs_record_keys_Main_0() || (recordProjection_data.RecordKeys5 != nil && recordProjection_data.RecordKeys5.K0 == "isSuspended" && recordProjection_data.RecordKeys5.K1 == "join" && recordProjection_data.RecordKeys5.K2 == "kill" && recordProjection_data.RecordKeys5.K3 == "onComplete" && recordProjection_data.RecordKeys5.K4 == "run") {
			clone.P_isSuspended = recordProjection_data.V0
			clone.P_join = recordProjection_data.V1
			clone.P_kill = recordProjection_data.V2
			clone.P_onComplete = recordProjection_data.V3
			clone.P_run = recordProjection_data.V4
			return clone
		}
	}
	clone.P_isSuspended = gopurs_runtime.RecordGet(orig, "isSuspended")
	clone.P_join = gopurs_runtime.RecordGet(orig, "join")
	clone.P_kill = gopurs_runtime.RecordGet(orig, "kill")
	clone.P_onComplete = gopurs_runtime.RecordGet(orig, "onComplete")
	clone.P_run = gopurs_runtime.RecordGet(orig, "run")
	return clone
}
