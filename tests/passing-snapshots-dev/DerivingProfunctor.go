package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2452553212 = struct {
	P_nested []GRec_Main_4130603904
}

type GRec_Main_3042539813 = struct {
	P_b string
}

type GRec_Main_3065610408 = struct {
	P_value int64
}

type GRec_Main_4059914238 = struct {
	P_a GRec_Main_3065610408
}

type GRec_Main_4130603904 = struct {
	P_x gopurs_runtime.Value
}

var cache_Main_Test0 gopurs_runtime.Value
var once_Main_Test0 sync.Once

func Get_Main_Test0() gopurs_runtime.Value {
	once_Main_Test0.Do(func() {
		cache_Main_Test0 = gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Test0
}

//go:noinline
func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, value2, value3}))}
				})
			})
		})
	})
}

//go:noinline
func Get_Main_Test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(value0), Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value1))}))}
		})
	})
}

func Get_Main_Test5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() struct {
			P_nested []struct {
				P_x gopurs_runtime.Value
			}
		} {
			orig := value0
			_ = orig
			clone := struct {
				P_nested []struct {
					P_x gopurs_runtime.Value
				}
			}{}
			clone.P_nested = func() []struct {
				P_x gopurs_runtime.Value
			} {
				arr := gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "nested"))
				unboxed := make([]struct {
					P_x gopurs_runtime.Value
				}, len(arr))
				if len(arr) > 0 && arr[0].Type == gopurs_runtime.TypeRecord1 && arr[0].UnsafePtr != nil {
					_keys0 := (*gopurs_runtime.RecordData1)(arr[0].UnsafePtr).RecordKeys1
					if _keys0 != nil && _keys0.K0 == "x" {
						for i, v := range arr {
							if v.Type == gopurs_runtime.TypeRecord1 && v.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData1)(v.UnsafePtr)
								if _d.RecordKeys1 == _keys0 {
									unboxed[i] = struct {
										P_x gopurs_runtime.Value
									}{_d.V0}
									continue
								}
							}
							unboxed[i] = func() struct {
								P_x gopurs_runtime.Value
							} {
								orig := v
								_ = orig
								clone := struct {
									P_x gopurs_runtime.Value
								}{}
								if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
									recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
									if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
										clone.P_x = recordProjection_data.V0
										return clone
									}
								}
								clone.P_x = gopurs_runtime.RecordGet(orig, "x")
								return clone
							}()
						}
						return unboxed
					}
				}
				for i, v := range arr {
					unboxed[i] = func() struct {
						P_x gopurs_runtime.Value
					} {
						orig := v
						_ = orig
						clone := struct {
							P_x gopurs_runtime.Value
						}{}
						if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
							recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
							if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
								clone.P_x = recordProjection_data.V0
								return clone
							}
						}
						clone.P_x = gopurs_runtime.RecordGet(orig, "x")
						return clone
					}()
				}
				return unboxed
			}()
			return clone
		}()}))}
	})
}

func Get_Main_profunctorTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_profunctorTest)
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply2(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Call_Main_profunctorTest(gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()))}))), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(v_0, "value")
		}), func(v_0 GRec_Main_3065610408) gopurs_runtime.Value {
			return gopurs_runtime.Int(v_0.P_value)
		}), Get_Data_Show_showIntImpl())
	})
	return cache_Main_adapt
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		_ = n_1_1
		var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_4
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - empty constructor", 25), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		v_3_5 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_3.IntVal) == (n_1_1.IntVal))
		}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)))}))})
		_ = v_3_5
		var __t_and_12 bool = false
		if v_3_5.Type == 9 && v_3_5.IntVal == 3720114489 {
			__callback_fn_7 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_5.UnsafePtr).V0
			_ = __callback_fn_7
			__callback_arg_8 := GRec_Main_3065610408{n_1_1.IntVal}
			_ = __callback_arg_8
			var __t_and_11 bool = false
			if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_8)
				}
				return gopurs_runtime.Apply(__callback_fn_7, func() gopurs_runtime.Value {
					orig := __callback_arg_8
					_ = orig
					return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_7)).IntVal) != (0) {
				__callback_fn_9 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_5.UnsafePtr).V0
				__callback_arg_10 := GRec_Main_3065610408{int64(0)}
				__t_and_11 = (((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_10)
					}
					return gopurs_runtime.Apply(__callback_fn_9, func() gopurs_runtime.Value {
						orig := __callback_arg_10
						_ = orig
						return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_9)).IntVal) != (0)) != (true)) && (((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_5.UnsafePtr).V1.StrVal()) == ("8"))
			}
			__t_and_12 = __t_and_11
		}
		_dollar___unused_4_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - predicate and result", 28), gopurs_runtime.Bool(__t_and_12), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		v_5_13 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		})}))})
		_ = v_5_13
		var __t_and_21 bool = false
		if v_5_13.Type == 9 && v_5_13.IntVal == 2375191994 {
			var __t_and_20 bool = false
			if ((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_13.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_15 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_13.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_15
				arrayEq_arg_16 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_16
				var __t_and_19 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_15
					arrayEq_rightValue := arrayEq_arg_16
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_17 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_13.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_17
					arrayEq_arg_18 := []string{"x"}
					_ = arrayEq_arg_18
					__t_and_19 = func() bool {
						arrayEq_leftValue := arrayEq_arg_17
						arrayEq_rightValue := arrayEq_arg_18
						arrayEq_left_19 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
						_ = arrayEq_left_19
						arrayEq_right_19 := arrayEq_rightValue
						_ = arrayEq_right_19
						if (len(arrayEq_left_19)) != (len(arrayEq_right_19)) {
							return false
						}
						for arrayEq_index_19 := range arrayEq_left_19 {
							if ((arrayEq_left_19)[arrayEq_index_19].StrVal()) != ((arrayEq_right_19)[arrayEq_index_19]) {
								return false
							}
						}
						return true
					}()
				}
				__t_and_20 = __t_and_19
			}
			__t_and_21 = __t_and_20
		}
		_dollar___unused_6_14 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - quantified argument stays unchanged", 43), gopurs_runtime.Bool(__t_and_21), gopurs_runtime.Value{})
		_ = _dollar___unused_6_14
		v_7_22 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(v1_7.IntVal, int64(1)))
		}), gopurs_runtime.Func(func(v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(v1_7.IntVal, int64(2)))
		}), gopurs_runtime.Func(func(v1_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntAdd(v1_7.IntVal, int64(3)))
		})}))})
		_ = v_7_22
		var __t_and_30 bool = false
		if v_7_22.Type == 9 && v_7_22.IntVal == 227416251 {
			var __t_and_29 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_22.UnsafePtr).V0) == (int64(42)) {
				__callback_fn_24 := (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_22.UnsafePtr).V1
				_ = __callback_fn_24
				__callback_arg_25 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_25
				var __t_and_28 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_25)
					}
					return gopurs_runtime.Apply(__callback_fn_24, func() gopurs_runtime.Value {
						orig := __callback_arg_25
						_ = orig
						return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_24)).StrVal()) == ("8") {
					__callback_fn_26 := (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_22.UnsafePtr).V2
					__callback_arg_27 := GRec_Main_3065610408{n_1_1.IntVal}
					__t_and_28 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_27)
						}
						return gopurs_runtime.Apply(__callback_fn_26, func() gopurs_runtime.Value {
							orig := __callback_arg_27
							_ = orig
							return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_26)).IntVal) == (int64(9))) && ((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_22.UnsafePtr).V3, gopurs_runtime.Int(int64(4))).StrVal()) == ("7"))
				}
				__t_and_29 = __t_and_28
			}
			__t_and_30 = __t_and_29
		}
		_dollar___unused_8_23 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - both, left-only and right-only arguments", 48), gopurs_runtime.Bool(__t_and_30), gopurs_runtime.Value{})
		_ = _dollar___unused_8_23
		v_9_31 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(1)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, n_1_1, int64(42)})}))})
		_ = v_9_31
		var __t_and_36 bool = false
		if v_9_31.Type == 9 && v_9_31.IntVal == 3712677948 {
			var __t_and_35 bool = false
			if (int64(len((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_9_31.UnsafePtr).V0))) == (int64(1)) {
				__callback_fn_33 := gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_9_31.UnsafePtr).V0), 0)
				__callback_arg_34 := GRec_Main_3065610408{n_1_1.IntVal}
				__t_and_35 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_34)
					}
					return gopurs_runtime.Apply(__callback_fn_33, func() gopurs_runtime.Value {
						orig := __callback_arg_34
						_ = orig
						return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_33)).IntVal) == (int64(8))) && (((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_9_31.UnsafePtr).V1).V0.StrVal()) == ("7")) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_9_31.UnsafePtr).V1).V1) == (int64(42))))
			}
			__t_and_36 = __t_and_35
		}
		_dollar___unused_10_32 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - function and first tuple argument", 41), gopurs_runtime.Bool(__t_and_36), gopurs_runtime.Value{})
		_ = _dollar___unused_10_32
		v_11_37 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{[]struct {
			P_x gopurs_runtime.Value
		}{struct {
			P_x gopurs_runtime.Value
		}{gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(r_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("b", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(r_11, "a").IntVal, int64(1))))
		}), func(r_11 struct {
			P_a int64
		}) gopurs_runtime.Value {
			return gopurs_runtime.RecordDict1("b", gopurs_runtime.Int(gopurs_runtime.IntAdd(r_11.P_a, int64(1))))
		})}}}}))})
		_ = v_11_37
		var __t_and_45 bool = false
		if v_11_37.Type == 9 && v_11_37.IntVal == 1063363133 {
			var __t_and_44 bool = false
			if (int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_11_37.UnsafePtr).V0.P_nested))) == (int64(1)) {
				__callback_fn_39 := gopurs_runtime.RecordGet(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_12 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.StrWithCodeUnits("b", 1)
				})), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})), "eq")
				__callback_fn_40 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
					arr := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_11_37.UnsafePtr).V0.P_nested
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordDict1("x", orig.P_x)
						}()
					}
					return gopurs_runtime.Array(boxed)
				}(), 0), "x")
				__callback_arg_41 := GRec_Main_4059914238{GRec_Main_3065610408{n_1_1.IntVal}}
				__callback_arg_42 := func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_41)
					}
					return gopurs_runtime.Apply(__callback_fn_40, func() gopurs_runtime.Value {
						orig := __callback_arg_41
						_ = orig
						return gopurs_runtime.RecordDict1("a", func() gopurs_runtime.Value {
							orig := orig.P_a
							_ = orig
							return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(orig.P_value))
						}())
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_40))
				__callback_arg_43 := GRec_Main_3042539813{"8"}
				__t_and_44 = (func(__native_callback func(gopurs_runtime.Value, GRec_Main_3042539813) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_42, __callback_arg_43)
					}
					return gopurs_runtime.Apply2(__callback_fn_39, __callback_arg_42, func() gopurs_runtime.Value {
						orig := __callback_arg_43
						_ = orig
						return gopurs_runtime.RecordDict1("b", gopurs_runtime.Str(orig.P_b))
					}())
				}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_3042539813) gopurs_runtime.Value](__callback_fn_39)).IntVal) != (0)
			}
			__t_and_45 = __t_and_44
		}
		_dollar___unused_12_38 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("dimap - nested records", 22), gopurs_runtime.Bool(__t_and_45), gopurs_runtime.Value{})
		_ = _dollar___unused_12_38
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test0[T_f any, T_a any, T_b any] struct {
	Rc uint32
}

type Constructor_Main_Test1[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_b
}

type Constructor_Main_Test2[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test3[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

type Constructor_Main_Test4[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
	V1 *Constructor_Data_Tuple_Tuple[T_b, int64]
}

type Constructor_Main_Test5[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 GRec_Main_2452553212
}

func Call_Main_profunctorTest(dictProfunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(f_1 gopurs_runtime.Value, g_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t4 gopurs_runtime.Value
		if m_3.Type == 9 {
			switch m_3.IntVal {
			case 2074462008:
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
				goto end_branch_4
			case 3720114489:
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0, gopurs_runtime.Apply(f_1, x_4))
				}), gopurs_runtime.Apply(g_2, (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1)}))}
				goto end_branch_4
			case 2375191994:
				__t4 = m_3
				goto end_branch_4
			case 227416251:
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0, gopurs_runtime.Apply3(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0)), f_1, g_2, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1), gopurs_runtime.Apply(Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0), f_1), (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V2), gopurs_runtime.Apply(Call_Data_Profunctor_rmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0), g_2), (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V3)}))}
				goto end_branch_4
			case 3712677948:
				arrayIntrinsic_arg_0 := Call_Data_Profunctor_lcmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](Get_Data_Profunctor_profunctorFn()), f_1)
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0
				_ = arrayIntrinsic_arg_1
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_1
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap4)
					}
					return res_go_arrayMap4
				}(), Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Bifunctor_lmap(gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Data_Bifunctor_bifunctorTuple()), g_2), gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_3415943795_138441832((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V1))})))}))}
				goto end_branch_4
			case 1063363133:
				arrayIntrinsic_arg_2 := func(v1_4 GRec_Main_4130603904) GRec_Main_4130603904 {
					return func() GRec_Main_4130603904 {
						clone := v1_4
						clone.P_x = gopurs_runtime.Apply3(Call_Data_Profunctor_dimap(gopurs_runtime.CoerceToStruct[Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]](dictProfunctor_0)), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v2_5, "a", gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(v2_5, "a")))
						}), func(v2_5 struct {
							P_a gopurs_runtime.Value
						}) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_a gopurs_runtime.Value
								} {
									clone := v2_5
									clone.P_a = gopurs_runtime.Apply(f_1, v2_5.P_a)
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordDict1("a", orig.P_a)
							}()
						}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v2_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v2_5, "b", gopurs_runtime.Apply(g_2, gopurs_runtime.RecordGet(v2_5, "b")))
						}), func(v2_5 struct {
							P_b gopurs_runtime.Value
						}) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_b gopurs_runtime.Value
								} {
									clone := v2_5
									clone.P_b = gopurs_runtime.Apply(g_2, v2_5.P_b)
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordDict1("b", orig.P_b)
							}()
						}), v1_4.P_x)
						return clone
					}()
				}
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0.P_nested
				_ = arrayIntrinsic_arg_3
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2452553212 {
					clone := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0
					clone.P_nested = func() []struct {
						P_x gopurs_runtime.Value
					} {
						arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
							arr := func() []struct {
								P_x gopurs_runtime.Value
							} {
								arr_val_arrayMap5 := arrayIntrinsic_arg_3
								_ = arr_val_arrayMap5
								arr_go_arrayMap5 := arr_val_arrayMap5
								_ = arr_go_arrayMap5
								res_go_arrayMap5 := make([]struct {
									P_x gopurs_runtime.Value
								}, len(arr_go_arrayMap5))
								for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
									res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_2(v_arrayMap5)
								}
								return res_go_arrayMap5
							}()
							boxed := make([]gopurs_runtime.Value, len(arr))
							for i, v := range arr {
								boxed[i] = func() gopurs_runtime.Value {
									orig := v
									_ = orig
									return gopurs_runtime.RecordDict1("x", orig.P_x)
								}()
							}
							return gopurs_runtime.Array(boxed)
						}())))
						unboxed := make([]struct {
							P_x gopurs_runtime.Value
						}, len(arr))
						if len(arr) > 0 && arr[0].Type == gopurs_runtime.TypeRecord1 && arr[0].UnsafePtr != nil {
							_keys0 := (*gopurs_runtime.RecordData1)(arr[0].UnsafePtr).RecordKeys1
							if _keys0 != nil && _keys0.K0 == "x" {
								for i, v := range arr {
									if v.Type == gopurs_runtime.TypeRecord1 && v.UnsafePtr != nil {
										_d := (*gopurs_runtime.RecordData1)(v.UnsafePtr)
										if _d.RecordKeys1 == _keys0 {
											unboxed[i] = struct {
												P_x gopurs_runtime.Value
											}{_d.V0}
											continue
										}
									}
									unboxed[i] = func() struct {
										P_x gopurs_runtime.Value
									} {
										orig := v
										_ = orig
										clone := struct {
											P_x gopurs_runtime.Value
										}{}
										if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
											recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
											if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
												clone.P_x = recordProjection_data.V0
												return clone
											}
										}
										clone.P_x = gopurs_runtime.RecordGet(orig, "x")
										return clone
									}()
								}
								return unboxed
							}
						}
						for i, v := range arr {
							unboxed[i] = func() struct {
								P_x gopurs_runtime.Value
							} {
								orig := v
								_ = orig
								clone := struct {
									P_x gopurs_runtime.Value
								}{}
								if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
									recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
									if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
										clone.P_x = recordProjection_data.V0
										return clone
									}
								}
								clone.P_x = gopurs_runtime.RecordGet(orig, "x")
								return clone
							}()
						}
						return unboxed
					}()
					return clone
				}()}))}
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_4:
		return __t4
	})}))}
}

func Rebox_Main_138441832_3415943795(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{}
	out.V0 = in.V0
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_1688994542_1495429347(in *Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]) *Constructor_Data_Bifunctor_Bifunctor[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Bifunctor_Bifunctor[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_3415943795_138441832(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}
