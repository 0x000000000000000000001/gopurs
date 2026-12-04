package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2779051240 = struct {
	P_isSuspended gopurs_runtime.Value
	P_join        gopurs_runtime.Value
	P_kill        gopurs_runtime.Value
	P_onComplete  gopurs_runtime.Value
	P_run         gopurs_runtime.Value
}

func Get_Main_producer() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_producer)
}

func Get_Main_consumer() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_consumer)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = Call_Effect_Aff_launchAff_(gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Starting AVar test...", 21))), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), Get_Effect_AVar_empty()), gopurs_runtime.Func(func(avar_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_consumer(avar_1)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(f1_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_producer(avar_1)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(f2_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f1_2)), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f2_3)), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Test completed.", 15)))
							}))
						}))
					}), func(f2_3 GRec_Main_2779051240) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f1_2)), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f2_3), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Test completed.", 15)))
							}))
						}))
					}))
				}), func(f1_2 GRec_Main_2779051240) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_forkAff(Call_Main_producer(avar_1)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(f2_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f1_2), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(UnboxRec_Main_2779051240(f2_3)), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Test completed.", 15)))
							}))
						}))
					}), func(f2_3 GRec_Main_2779051240) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f1_2), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_joinFiber(f2_3), gopurs_runtime.Func(func(_dollar___unused_5 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Test completed.", 15)))
							}))
						}))
					}))
				}))
			}))
		})))
	})
	return cache_Main_main
}

func Call_Main_producer(avar_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_delay(5.0), gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Producer: Putting value...", 26))), gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_AVar_put(gopurs_runtime.StrWithCodeUnits("Go + PureScript AVar", 20), avar_0), gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Producer: Done!", 15)))
			}))
		}))
	}))
}

func Call_Main_consumer(avar_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Consumer: Waiting for value...", 30))), gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_AVar_take(avar_0), gopurs_runtime.Func(func(val_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Consumer: Got value!", 20))), gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t0 gopurs_runtime.Value
				{
					if (val_2.StrVal()) == ("Go + PureScript AVar") {
						__t0 = gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Success: AVar value matches", 27)))
						goto end_branch_0
					}
				}
				{
					__t0 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail: Wrong AVar value", 22))), gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()), val_2))
					}))
				}
			end_branch_0:
				return __t0
			}))
		}))
	}))
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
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
		if recordProjection_data.RecordKeys5 != nil && recordProjection_data.RecordKeys5.K0 == "isSuspended" && recordProjection_data.RecordKeys5.K1 == "join" && recordProjection_data.RecordKeys5.K2 == "kill" && recordProjection_data.RecordKeys5.K3 == "onComplete" && recordProjection_data.RecordKeys5.K4 == "run" {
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
