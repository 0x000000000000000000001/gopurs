package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1804489954 = struct {
	P_a int64
}

type GRec_Main_3044906718 = struct {
	P_f gopurs_runtime.Value
}

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, func() struct {
			P_f gopurs_runtime.Value
		} {
			orig := value0
			_ = orig
			clone := struct {
				P_f gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "f" {
					clone.P_f = recordProjection_data.V0
					return clone
				}
			}
			clone.P_f = gopurs_runtime.RecordGet(orig, "f")
			return clone
		}()}))}
	})
}

var cache_Main_functorTest gopurs_runtime.Value
var once_Main_functorTest sync.Once

func Get_Main_functorTest() gopurs_runtime.Value {
	once_Main_functorTest.Do(func() {
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if m_1.Type == 9 && m_1.IntVal == 3720114489 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0))), (*Constructor_Main_Test1[gopurs_runtime.Value])(m_1.UnsafePtr).V0)}))}
					goto end_branch_0
				}
			}
			{
				if m_1.Type == 9 && m_1.IntVal == 2375191994 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, func() GRec_Main_3044906718 {
						clone := (*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0
						clone.P_f = gopurs_runtime.Apply(Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_2 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v1_2, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(v1_2, "a")))
						}), func(v1_2 struct {
							P_a gopurs_runtime.Value
						}) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_a gopurs_runtime.Value
								} {
									clone := v1_2
									clone.P_a = gopurs_runtime.Apply(f_0, v1_2.P_a)
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordDict1("a", orig.P_a)
							}()
						}))), (*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_f)
						return clone
					}()}))}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_functorTest
}

func Get_Main_adapt() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_adapt)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		v_2_3 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_2, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}))
		})}))})
		_dollar___unused_3_4 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested function arguments", 31), gopurs_runtime.Bool((v_2_3.Type == 9 && v_2_3.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(v_2_3.UnsafePtr).V0, gopurs_runtime.Func(func(xs_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.StrWithCodeUnits("value", 5)
				})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), "eq"), xs_3, func() gopurs_runtime.Value {
					arr := []struct {
						P_value int64
					}{struct {
						P_value int64
					}{int64(8)}, struct {
						P_value int64
					}{int64(9)}}
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
						}()
					}
					return gopurs_runtime.Array(boxed)
				}()).IntVal) != (0) {
					__t5 = gopurs_runtime.Int(int64(42))
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Int(int64(0))
			}
		end_branch_5:
			return __t5
		})).IntVal) == (int64(42)))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		v_4_6 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(consume_4 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_7 := consume_4
			__callback_arg_8 := GRec_Main_1804489954{n_1_1.IntVal}
			return func(__native_callback func(GRec_Main_1804489954) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_8)
				}
				return gopurs_runtime.Apply(__callback_fn_7, func() gopurs_runtime.Value {
					orig := __callback_arg_8
					_ = orig
					return gopurs_runtime.RecordDict1("a", gopurs_runtime.Int(orig.P_a))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1804489954) gopurs_runtime.Value](__callback_fn_7))
		})}}))})
		_dollar___unused_5_9 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested record function arguments", 38), gopurs_runtime.Bool((v_4_6.Type == 9 && v_4_6.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(v_4_6.UnsafePtr).V0.P_f, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_5, "a"), "value").IntVal, int64(2)))
		}), func(x_5 struct {
			P_a struct {
				P_value int64
			}
		}) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(x_5.P_a.P_value, int64(2)))
		})).IntVal) == (int64(16)))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_9
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 GRec_Main_3044906718
}

func Call_Main_adapt(m_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if m_0.Type == 9 && m_0.IntVal == 3720114489 {
			__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func(func(n_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1.IntVal, int64(1))))
			})))), (*Constructor_Main_Test1[gopurs_runtime.Value])(m_0.UnsafePtr).V0)}))}
			goto end_branch_0
		}
	}
	{
		if m_0.Type == 9 && m_0.IntVal == 2375191994 {
			__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, func() GRec_Main_3044906718 {
				clone := (*Constructor_Main_Test2[gopurs_runtime.Value])(m_0.UnsafePtr).V0
				clone.P_f = gopurs_runtime.Apply(Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v1_1 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordUpdate1(v1_1, "a", func() gopurs_runtime.Value {
						orig := struct {
							P_value int64
						}{gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(v1_1, "a").IntVal, int64(1))}
						_ = orig
						return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
					}())
				}), func(v1_1 struct {
					P_a gopurs_runtime.Value
				}) gopurs_runtime.Value {
					return func() gopurs_runtime.Value {
						orig := func() struct {
							P_a gopurs_runtime.Value
						} {
							clone := v1_1
							clone.P_a = func() gopurs_runtime.Value {
								orig := struct {
									P_value int64
								}{gopurs_runtime.IntAdd(v1_1.P_a.IntVal, int64(1))}
								_ = orig
								return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordDict1("a", orig.P_a)
					}()
				}))), (*Constructor_Main_Test2[gopurs_runtime.Value])(m_0.UnsafePtr).V0.P_f)
				return clone
			}()}))}
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_0:
	return __t0
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}
