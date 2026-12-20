package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_incrementTask() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_incrementTask)
}

func Get_Main_loop() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_loop(_dollar_clause0_0_box.IntVal, _dollar_clause1_1_box)
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Aff_launchAff_(), gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Starting Aff test...", 20))), gopurs_runtime.Func(func(_unused7_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(0)))), gopurs_runtime.Func(func(ref_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_loop(int64(100), Call_Main_incrementTask(ref_1))), gopurs_runtime.Func(func(f1_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_loop(int64(100), Call_Main_incrementTask(ref_1))), gopurs_runtime.Func(func(f2_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f1_2), gopurs_runtime.Func(func(_unused28_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f2_3), gopurs_runtime.Func(func(_unused33_5 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Ref_read(), ref_1)), gopurs_runtime.Func(func(finalVal_6 gopurs_runtime.Value) gopurs_runtime.Value {
									var __t0 gopurs_runtime.Value
									{
										if (finalVal_6.IntVal) == (int64(200)) {
											__t0 = gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Success: 200", 12)))
											goto end_branch_0
										}
									}
									{
										__t0 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail: Wrong value", 17))), gopurs_runtime.Func(func(_unused54_7 gopurs_runtime.Value) gopurs_runtime.Value {
											return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(finalVal_6.IntVal)))
										}))
									}
								end_branch_0:
									return __t0
								}))
							}))
						}))
					}))
				}))
			}))
		})))
	})
	return cache_Main_main
}

func Call_Main_incrementTask(ref_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_delay(1.0), gopurs_runtime.Func(func(_unused3_1 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Call_Main_loop(_dollar_clause0_0 int64, _dollar_clause1_1 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if (_dollar_clause0_0) == (int64(0)) {
			return gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit())
		}
	}
	{
		return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), _dollar_clause1_1, gopurs_runtime.Func(func(_unused6_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Main_loop(gopurs_runtime.IntSub(_dollar_clause0_0, int64(1)), _dollar_clause1_1)
		}))
	}
}
