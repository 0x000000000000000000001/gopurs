package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Control_Monad_Except_Trans_ExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_ExceptT)
}

func Get_Control_Monad_Except_Trans_runExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_runExceptT)
}

func Get_Control_Monad_Except_Trans_mapExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Monad_Except_Trans_mapExceptT)
}

func Get_Control_Monad_Except_Trans_functorExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_functorExceptT)
}

func Get_Control_Monad_Except_Trans_monadExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_monadExceptT)
}

func Get_Control_Monad_Except_Trans_bindExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_bindExceptT)
}

func Get_Control_Monad_Except_Trans_applyExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_applyExceptT)
}

func Get_Control_Monad_Except_Trans_applicativeExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_applicativeExceptT)
}

func Get_Control_Monad_Except_Trans_monadThrowExceptT() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Monad_Except_Trans_monadThrowExceptT)
}

func Call_Control_Monad_Except_Trans_ExceptT(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Control_Monad_Except_Trans_runExceptT(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return v_0
}

func Call_Control_Monad_Except_Trans_mapExceptT(f_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, v_1)
}

func Call_Control_Monad_Except_Trans_functorExceptT(dictFunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictFunctor_0, "map"), gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if m_2.Type == 9 && m_2.IntVal == 3711209382 {
					__t0 = m_2
					goto end_branch_0
				}
			}
			{
				if m_2.Type == 9 && m_2.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(f_1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)})}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		}))
	})}))}
}

func Call_Control_Monad_Except_Trans_monadExceptT(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_applicativeExceptT(dictMonad_0)
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_applicativeExceptT(dictMonad_0)
	})), gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_bindExceptT(dictMonad_0)
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_bindExceptT(dictMonad_0)
	}))}))}
}

func Call_Control_Monad_Except_Trans_bindExceptT(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var Bind1_1_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}))
	_ = Bind1_1_0
	return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
	}), func(_dollar___unused_2 struct{}) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
	})), gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, k_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Bind1_1_0.V1, v_2, gopurs_runtime.Func(func(v2_4 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if v2_4.Type == 9 && v2_4.IntVal == 3711209382 {
					__t1 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_4.UnsafePtr).V0})})
					goto end_branch_1
				}
			}
			{
				if v2_4.Type == 9 && v2_4.IntVal == 2465973597 {
					__t1 = gopurs_runtime.Apply(k_3, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_4.UnsafePtr).V0)
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		}))
	})}))}
}

func Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})
	functorExceptT1_2_1 := (&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_0, "map"), gopurs_runtime.Func(func(m_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if m_3.Type == 9 && m_3.IntVal == 3711209382 {
					__t2 = m_3
					goto end_branch_2
				}
			}
			{
				if m_3.Type == 9 && m_3.IntVal == 2465973597 {
					__t2 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(f_2, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)})}
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_2:
			return __t2
		}))
	})})
	_ = functorExceptT1_2_1
	__local_var_3_3 := Call_Control_Monad_Except_Trans_monadExceptT(dictMonad_0)
	_ = __local_var_3_3
	var Bind1_4_4 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_3, "Bind1"), gopurs_runtime.Value{}))
	_ = Bind1_4_4
	var Applicative0_5_5 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_3_3, "Applicative0"), gopurs_runtime.Value{}))
	_ = Applicative0_5_5
	return gopurs_runtime.Value{Type: 9, IntVal: 3032403085, UnsafePtr: unsafe.Pointer((&Constructor_Control_Apply_Apply[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(functorExceptT1_2_1)}
	}), func(_dollar___unused_3 struct{}) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(functorExceptT1_2_1)}
	}), gopurs_runtime.Func2(func(f_6 gopurs_runtime.Value, a_7 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Bind1_4_4.V1, f_6, gopurs_runtime.Func(func(f_prime__8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Bind1_4_4.V1, a_7, gopurs_runtime.Func(func(a_prime__9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(Applicative0_5_5.V1, gopurs_runtime.Apply(f_prime__8, a_prime__9))
			}))
		}))
	})}))}
}

func Call_Control_Monad_Except_Trans_applicativeExceptT(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
	})), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_1})})
	})}))}
}

func Call_Control_Monad_Except_Trans_monadThrowExceptT(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
	monadExceptT1_1_0 := (&Constructor_Control_Monad_Monad[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		}), func(_dollar___unused_2 struct{}) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		})), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})})
		})}))}
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		}), func(_dollar___unused_2 struct{}) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		})), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})})
		})}))}
	})), gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
		var Bind1_2_1 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}))
		_ = Bind1_2_1
		return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		}), func(_dollar___unused_3 struct{}) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		})), gopurs_runtime.Func2(func(v_3 gopurs_runtime.Value, k_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Bind1_2_1.V1, v_3, gopurs_runtime.Func(func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t2 gopurs_runtime.Value
				{
					if v2_5.Type == 9 && v2_5.IntVal == 3711209382 {
						__t2 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_5.UnsafePtr).V0})})
						goto end_branch_2
					}
				}
				{
					if v2_5.Type == 9 && v2_5.IntVal == 2465973597 {
						__t2 = gopurs_runtime.Apply(k_4, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_5.UnsafePtr).V0)
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_2:
				return __t2
			}))
		})}))}
	}), func(_dollar___unused_1 struct{}) gopurs_runtime.Value {
		var Bind1_2_3 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{}))
		_ = Bind1_2_3
		return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		}), func(_dollar___unused_3 struct{}) gopurs_runtime.Value {
			return Call_Control_Monad_Except_Trans_applyExceptT(dictMonad_0)
		})), gopurs_runtime.Func2(func(v_3 gopurs_runtime.Value, k_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Bind1_2_3.V1, v_3, gopurs_runtime.Func(func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t4 gopurs_runtime.Value
				{
					if v2_5.Type == 9 && v2_5.IntVal == 3711209382 {
						__t4 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v2_5.UnsafePtr).V0})})
						goto end_branch_4
					}
				}
				{
					if v2_5.Type == 9 && v2_5.IntVal == 2465973597 {
						__t4 = gopurs_runtime.Apply(k_4, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_5.UnsafePtr).V0)
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_4:
				return __t4
			}))
		})}))}
	}))})
	return gopurs_runtime.Value{Type: 9, IntVal: 23967309, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Error_Class_MonadThrow[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(monadExceptT1_1_0)}
	}), func(_dollar___unused_2 struct{}) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(monadExceptT1_1_0)}
	}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_2})})
	})}))}
}
