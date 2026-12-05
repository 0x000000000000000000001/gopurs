package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Effect_Aff_2476523829 = struct {
	P_completed gopurs_runtime.Value
	P_failed    gopurs_runtime.Value
	P_killed    gopurs_runtime.Value
}

type GRec_Effect_Aff_2779051240 = struct {
	P_isSuspended gopurs_runtime.Value
	P_join        gopurs_runtime.Value
	P_kill        gopurs_runtime.Value
	P_onComplete  gopurs_runtime.Value
	P_run         gopurs_runtime.Value
}

var cache_Effect_Aff_pure gopurs_runtime.Value
var once_Effect_Aff_pure sync.Once

func Get_Effect_Aff_pure() gopurs_runtime.Value {
	once_Effect_Aff_pure.Do(func() {
		cache_Effect_Aff_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Effect_Aff_pure
}

var cache_Effect_Aff_void gopurs_runtime.Value
var once_Effect_Aff_void sync.Once

func Get_Effect_Aff_void() gopurs_runtime.Value {
	once_Effect_Aff_void.Do(func() {
		cache_Effect_Aff_void = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()).V0, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		}))
	})
	return cache_Effect_Aff_void
}

func Get_Effect_Aff_Fiber() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Effect_Aff_2779051240(Call_Effect_Aff_Fiber(UnboxRec_Effect_Aff_2779051240(x_0_box)))
	})
}

func Get_Effect_Aff_Fiber__288829658() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Effect_Aff_2779051240(Call_Effect_Aff_Fiber__288829658(UnboxRec_Effect_Aff_2779051240(x_0_box)))
	})
}

func Get_Effect_Aff_Canceler() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_Canceler)
}

func Get_Effect_Aff_makeFiber() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeFiber)
}

func Get_Effect_Aff_makeFiber__4085038308() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeFiber__4085038308)
}

func Get_Effect_Aff_makeAff() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeAff)
}

func Get_Effect_Aff_makeAff__1714332378() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeAff__1714332378)
}

func Get_Effect_Aff_makeAff__2246750170() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeAff__2246750170)
}

func Get_Effect_Aff_makeAff__158558778() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeAff__158558778)
}

func Get_Effect_Aff_makeAff__925755130() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_makeAff__925755130)
}

func Get_Effect_Aff_launchAff() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_launchAff)
}

func Get_Effect_Aff_launchAff__4085038308() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Effect_Aff_launchAff__4085038308)
}

var cache_Effect_Aff_functorAff gopurs_runtime.Value
var once_Effect_Aff_functorAff sync.Once

func Get_Effect_Aff_functorAff() gopurs_runtime.Value {
	once_Effect_Aff_functorAff.Do(func() {
		cache_Effect_Aff_functorAff = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, Get_Effect_Aff__map()}))}
	})
	return cache_Effect_Aff_functorAff
}

func Get_Effect_Aff_bracket() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_bracket)
}

func Get_Effect_Aff_bracket__939099628() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Effect_Aff_bracket__939099628)
}

func Get_Effect_Aff_bracket__819479301() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Effect_Aff_bracket__819479301)
}

var cache_Effect_Aff_monadAff gopurs_runtime.Value
var once_Effect_Aff_monadAff sync.Once

func Get_Effect_Aff_monadAff() gopurs_runtime.Value {
	once_Effect_Aff_monadAff.Do(func() {
		cache_Effect_Aff_monadAff = gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()))}
		}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_Aff_bindAff()))}
		})}))}
	})
	return cache_Effect_Aff_monadAff
}

var cache_Effect_Aff_bindAff gopurs_runtime.Value
var once_Effect_Aff_bindAff sync.Once

func Get_Effect_Aff_bindAff() gopurs_runtime.Value {
	once_Effect_Aff_bindAff.Do(func() {
		cache_Effect_Aff_bindAff = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_Aff_applyAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_Aff_applyAff()))}
		}), Get_Effect_Aff__bind()}))}
	})
	return cache_Effect_Aff_bindAff
}

var cache_Effect_Aff_applyAff gopurs_runtime.Value
var once_Effect_Aff_applyAff sync.Once

func Get_Effect_Aff_applyAff() gopurs_runtime.Value {
	once_Effect_Aff_applyAff.Do(func() {
		cache_Effect_Aff_applyAff = func() gopurs_runtime.Value {
			var Bind1_0_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_Aff_monadAff()).V1, gopurs_runtime.Value{}))
			_ = Bind1_0_0
			var Applicative0_1_1 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_Aff_monadAff()).V0, gopurs_runtime.Value{}))
			_ = Applicative0_1_1
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_Aff_functorAff()))}
			}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_Aff_functorAff()))}
			}), gopurs_runtime.Func2(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Bind1_0_0.V1, f_2, gopurs_runtime.Func(func(f_prime__4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Bind1_0_0.V1, a_3, gopurs_runtime.Func(func(a_prime__5 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Applicative0_1_1.V1, gopurs_runtime.Apply(f_prime__4, a_prime__5))
					}))
				}))
			})}))}
		}()
	})
	return cache_Effect_Aff_applyAff
}

var cache_Effect_Aff_applicativeAff gopurs_runtime.Value
var once_Effect_Aff_applicativeAff sync.Once

func Get_Effect_Aff_applicativeAff() gopurs_runtime.Value {
	once_Effect_Aff_applicativeAff.Do(func() {
		cache_Effect_Aff_applicativeAff = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_Aff_applyAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Get_Effect_Aff_applyAff()))}
		}), Get_Effect_Aff__pure()}))}
	})
	return cache_Effect_Aff_applicativeAff
}

var cache_Effect_Aff_monadEffectAff gopurs_runtime.Value
var once_Effect_Aff_monadEffectAff sync.Once

func Get_Effect_Aff_monadEffectAff() gopurs_runtime.Value {
	once_Effect_Aff_monadEffectAff.Do(func() {
		cache_Effect_Aff_monadEffectAff = gopurs_runtime.Value{Type: 9, IntVal: 2217729261, UnsafePtr: unsafe.Pointer((&Constructor_Effect_Class_MonadEffect[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_Aff_monadAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_Aff_monadAff()))}
		}), Get_Effect_Aff__liftEffect()}))}
	})
	return cache_Effect_Aff_monadEffectAff
}

func Get_Effect_Aff_liftEffect() gopurs_runtime.Value {
	return Get_Effect_Aff__liftEffect()
}

var cache_Effect_Aff_monadThrowAff gopurs_runtime.Value
var once_Effect_Aff_monadThrowAff sync.Once

func Get_Effect_Aff_monadThrowAff() gopurs_runtime.Value {
	once_Effect_Aff_monadThrowAff.Do(func() {
		cache_Effect_Aff_monadThrowAff = gopurs_runtime.Value{Type: 9, IntVal: 23967309, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_Aff_monadAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_Aff_monadAff()))}
		}), Get_Effect_Aff__throwError()}))}
	})
	return cache_Effect_Aff_monadThrowAff
}

var cache_Effect_Aff_monadErrorAff gopurs_runtime.Value
var once_Effect_Aff_monadErrorAff sync.Once

func Get_Effect_Aff_monadErrorAff() gopurs_runtime.Value {
	once_Effect_Aff_monadErrorAff.Do(func() {
		cache_Effect_Aff_monadErrorAff = gopurs_runtime.Value{Type: 9, IntVal: 1402181699, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 23967309, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadThrowAff()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 23967309, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadThrowAff()))}
		}), Get_Effect_Aff__catchError()}))}
	})
	return cache_Effect_Aff_monadErrorAff
}

func Get_Effect_Aff_runAff() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_runAff)
}

func Get_Effect_Aff_runAff__2603932529() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_runAff__2603932529)
}

func Get_Effect_Aff_runAff__2939864241() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_runAff__2939864241)
}

func Get_Effect_Aff_runAff_() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_runAff_)
}

func Get_Effect_Aff_runAff___3349181959() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_runAff___3349181959)
}

func Get_Effect_Aff_runAff___358700103() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Effect_Aff_runAff___358700103)
}

var cache_Effect_Aff_nonCanceler gopurs_runtime.Value
var once_Effect_Aff_nonCanceler sync.Once

func Get_Effect_Aff_nonCanceler() gopurs_runtime.Value {
	once_Effect_Aff_nonCanceler.Do(func() {
		cache_Effect_Aff_nonCanceler = gopurs_runtime.Apply(Get_Data_Function_const__107693560(), gopurs_runtime.Apply(Get_Effect_Aff__pure(), Get_Data_Unit_unit()))
	})
	return cache_Effect_Aff_nonCanceler
}

func Call_Effect_Aff_Fiber(x_0 GRec_Effect_Aff_2779051240) GRec_Effect_Aff_2779051240 {
	return x_0
}

func Call_Effect_Aff_Fiber__288829658(x_0 GRec_Effect_Aff_2779051240) GRec_Effect_Aff_2779051240 {
	return x_0
}

func Call_Effect_Aff_Canceler(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Effect_Aff_makeFiber(aff_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Aff__makeFiberNative(), aff_0)
		nf_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.RecordShape5(GopursRecordKeys_4566666563745f416666_0, gopurs_runtime.Apply(Get_Effect_Aff__isSuspendedFiber(), nf_2_1), gopurs_runtime.Apply(Get_Effect_Aff__joinFiber(), nf_2_1), gopurs_runtime.Apply(Get_Effect_Aff__killFiber(), nf_2_1), gopurs_runtime.Apply(Get_Effect_Aff__onCompleteFiber(), nf_2_1), gopurs_runtime.Apply(Get_Effect_Aff__runFiber(), nf_2_1))
	})
}

func Call_Effect_Aff_makeFiber__4085038308(aff_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(Get_Effect_Aff__makeFiberNative(), aff_0)
		__local_var_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.RecordShape5(GopursRecordKeys_4566666563745f416666_0, gopurs_runtime.Apply(Get_Effect_Aff__isSuspendedFiber(), __local_var_2_1), gopurs_runtime.Apply(Get_Effect_Aff__joinFiber(), __local_var_2_1), gopurs_runtime.Apply(Get_Effect_Aff__killFiber(), __local_var_2_1), gopurs_runtime.Apply(Get_Effect_Aff__onCompleteFiber(), __local_var_2_1), gopurs_runtime.Apply(Get_Effect_Aff__runFiber(), __local_var_2_1))
	})
}

func Call_Effect_Aff_makeAff(build_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff__makeAffImpl(), gopurs_runtime.Func2(func(onError_1 gopurs_runtime.Value, onSuccess_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(build_0, gopurs_runtime.Func(func(either_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if either_3.Type == 9 && either_3.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Apply(onError_1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				if either_3.Type == 9 && either_3.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Apply(onSuccess_2, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		}))
	}))
}

func Call_Effect_Aff_makeAff__1714332378(build_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff__makeAffImpl(), gopurs_runtime.Func2(func(onError_1 gopurs_runtime.Value, onSuccess_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(build_0, gopurs_runtime.Func(func(either_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if either_3.Type == 9 && either_3.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Apply(onError_1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				if either_3.Type == 9 && either_3.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Apply(onSuccess_2, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		}))
	}))
}

func Call_Effect_Aff_makeAff__2246750170(build_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff__makeAffImpl(), gopurs_runtime.Func2(func(onError_1 gopurs_runtime.Value, onSuccess_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(build_0, gopurs_runtime.Func(func(either_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if either_3.Type == 9 && either_3.IntVal == 3711209382 {
					__t2 = gopurs_runtime.Apply(onError_1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_2
				}
			}
			{
				if either_3.Type == 9 && either_3.IntVal == 2465973597 {
					__callback_fn_0 := onSuccess_2
					__callback_arg_1 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0
					__t2 = gopurs_runtime.Apply(__callback_fn_0, __callback_arg_1)
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_2:
			return __t2
		}))
	}))
}

func Call_Effect_Aff_makeAff__158558778(build_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff__makeAffImpl(), gopurs_runtime.Func2(func(onError_1 gopurs_runtime.Value, onSuccess_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(build_0, gopurs_runtime.Func(func(either_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if either_3.Type == 9 && either_3.IntVal == 3711209382 {
					__t2 = gopurs_runtime.Apply(onError_1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_2
				}
			}
			{
				if either_3.Type == 9 && either_3.IntVal == 2465973597 {
					__callback_fn_0 := onSuccess_2
					__callback_arg_1 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0
					__t2 = gopurs_runtime.Apply(__callback_fn_0, __callback_arg_1)
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_2:
			return __t2
		}))
	}))
}

func Call_Effect_Aff_makeAff__925755130(build_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff__makeAffImpl(), gopurs_runtime.Func2(func(onError_1 gopurs_runtime.Value, onSuccess_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(build_0, gopurs_runtime.Func(func(either_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if either_3.Type == 9 && either_3.IntVal == 3711209382 {
					__t0 = gopurs_runtime.Apply(onError_1, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				if either_3.Type == 9 && either_3.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Apply(onSuccess_2, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(either_3.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		}))
	}))
}

func Call_Effect_Aff_launchAff(aff_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := Call_Effect_Aff_makeFiber(aff_0)
		fiber_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		_dollar___unused_3_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(fiber_2_1, "run"), gopurs_runtime.Value{})
		_ = _dollar___unused_3_2
		return fiber_2_1
	})
}

func Call_Effect_Aff_launchAff__4085038308(aff_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := Call_Effect_Aff_makeFiber__4085038308(aff_0)
		__local_var_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
		__local_var_3_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_2_1, "run"), gopurs_runtime.Value{})
		_ = __local_var_3_2
		return __local_var_2_1
	})
}

func Call_Effect_Aff_bracket(acquire_0 gopurs_runtime.Value, completed_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__callback_fn_0 := Get_Effect_Aff_generalBracket()
	__callback_arg_1 := acquire_0
	__callback_arg_2 := GRec_Effect_Aff_2476523829{gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return completed_1
	}), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return completed_1
	}), gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return completed_1
	})}
	return func(__native_callback func(gopurs_runtime.Value, GRec_Effect_Aff_2476523829) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_1, BoxRec_Effect_Aff_2476523829(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Effect_Aff_2476523829) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Effect_Aff_bracket__939099628(acquire_0 gopurs_runtime.Value, completed_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	__callback_fn_0 := Get_Effect_Aff_generalBracket()
	__callback_arg_1 := acquire_0
	__callback_arg_2 := GRec_Effect_Aff_2476523829{gopurs_runtime.Apply(Get_Data_Function_const__855710010(), Get_Database_SQLite3_go__close()), gopurs_runtime.Apply(Get_Data_Function_const__425793770(), Get_Database_SQLite3_go__close()), gopurs_runtime.Apply(Get_Data_Function_const__425793770(), Get_Database_SQLite3_go__close())}
	__callback_arg_3 := __eta_norm_0_2
	return func(__native_callback func(gopurs_runtime.Value, GRec_Effect_Aff_2476523829, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
		}
		return gopurs_runtime.Apply3(__callback_fn_0, __callback_arg_1, BoxRec_Effect_Aff_2476523829(__callback_arg_2), __callback_arg_3)
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Effect_Aff_2476523829, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Effect_Aff_bracket__819479301(acquire_0 gopurs_runtime.Value, completed_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	__callback_fn_0 := Get_Effect_Aff_generalBracket()
	__callback_arg_1 := acquire_0
	__callback_arg_2 := GRec_Effect_Aff_2476523829{gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return completed_1
	}), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return completed_1
	}), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return completed_1
	})}
	__callback_arg_3 := __eta_norm_0_2
	return func(__native_callback func(gopurs_runtime.Value, GRec_Effect_Aff_2476523829, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2, __callback_arg_3)
		}
		return gopurs_runtime.Apply3(__callback_fn_0, __callback_arg_1, BoxRec_Effect_Aff_2476523829(__callback_arg_2), __callback_arg_3)
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Effect_Aff_2476523829, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_0))
}

//go:noinline
func Call_Effect_Aff_runAff(k_0 gopurs_runtime.Value, aff_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := Call_Effect_Aff_makeFiber__4085038308(gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Call_Control_Monad_Error_Class_try(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Error_Class_MonadError[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Effect_Aff_monadErrorAff())), aff_1), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(k_0, x_2))
		})))
		__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		__local_var_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_1, "run"), gopurs_runtime.Value{})
		_ = __local_var_4_2
		return __local_var_3_1
	})
}

//go:noinline
func Call_Effect_Aff_runAff__2603932529(k_0 gopurs_runtime.Value, aff_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := Call_Effect_Aff_makeFiber__4085038308(gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Control_Monad_Error_Class_try__770583209(aff_1), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(k_0, x_2))
		})))
		__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		__local_var_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_1, "run"), gopurs_runtime.Value{})
		_ = __local_var_4_2
		return __local_var_3_1
	})
}

//go:noinline
func Call_Effect_Aff_runAff__2939864241(k_0 gopurs_runtime.Value, aff_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := Call_Effect_Aff_makeFiber__4085038308(gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Control_Monad_Error_Class_try__2899663753(aff_1), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(k_0, x_2))
		})))
		__local_var_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		__local_var_4_2 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_1, "run"), gopurs_runtime.Value{})
		_ = __local_var_4_2
		return __local_var_3_1
	})
}

func Call_Effect_Aff_runAff_(k_0 gopurs_runtime.Value, aff_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := Call_Effect_Aff_runAff(k_0, aff_1)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		a_prime__3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		_ = a_prime__3_1
		return Get_Data_Unit_unit()
	})
}

func Call_Effect_Aff_runAff___3349181959(k_0 gopurs_runtime.Value, aff_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := Call_Effect_Aff_runAff__2603932529(k_0, aff_1)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		a_prime__3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		_ = a_prime__3_1
		return Get_Data_Unit_unit()
	})
}

func Call_Effect_Aff_runAff___358700103(k_0 gopurs_runtime.Value, aff_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := Call_Effect_Aff_runAff__2939864241(k_0, aff_1)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		a_prime__3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		_ = a_prime__3_1
		return Get_Data_Unit_unit()
	})
}

func UnboxRec_Effect_Aff_2779051240(orig gopurs_runtime.Value) GRec_Effect_Aff_2779051240 {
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

func BoxRec_Effect_Aff_2476523829(orig GRec_Effect_Aff_2476523829) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4566666563745f416666_1, orig.P_completed, orig.P_failed, orig.P_killed)
}

func BoxRec_Effect_Aff_2779051240(orig GRec_Effect_Aff_2779051240) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_4566666563745f416666_0, orig.P_isSuspended, orig.P_join, orig.P_kill, orig.P_onComplete, orig.P_run)
}

func Get_Effect_Aff__bind() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__Bind
}

func Get_Effect_Aff__catchError() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__CatchError
}

func Get_Effect_Aff__delay() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__Delay
}

func Get_Effect_Aff__forkAffNative() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__ForkAffNative
}

func Get_Effect_Aff__isSuspendedFiber() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__IsSuspendedFiber
}

func Get_Effect_Aff__joinFiber() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__JoinFiber
}

func Get_Effect_Aff__killAll() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__KillAll
}

func Get_Effect_Aff__killFiber() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__KillFiber
}

func Get_Effect_Aff__liftEffect() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__LiftEffect
}

func Get_Effect_Aff__makeAffImpl() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__MakeAffImpl
}

func Get_Effect_Aff__makeFiberNative() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__MakeFiberNative
}

func Get_Effect_Aff__makeSupervisedFiber() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__MakeSupervisedFiber
}

func Get_Effect_Aff__map() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__Map
}

func Get_Effect_Aff__onCompleteFiber() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__OnCompleteFiber
}

func Get_Effect_Aff__parAffAlt() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__ParAffAlt
}

func Get_Effect_Aff__parAffApply() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__ParAffApply
}

func Get_Effect_Aff__parAffMap() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__ParAffMap
}

func Get_Effect_Aff__pure() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__Pure
}

func Get_Effect_Aff__runFiber() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__RunFiber
}

func Get_Effect_Aff__sequential() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__Sequential
}

func Get_Effect_Aff__throwError() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff__ThrowError
}

func Get_Effect_Aff_generalBracket() gopurs_runtime.Value {
	return _Gopurs_Effect_Aff_GeneralBracket
}

var GopursRecordKeys_4566666563745f416666_0 = gopurs_runtime.InternRecordKeys5("isSuspended", "join", "kill", "onComplete", "run")

var GopursRecordKeys_4566666563745f416666_1 = gopurs_runtime.InternRecordKeys3("completed", "failed", "killed")
