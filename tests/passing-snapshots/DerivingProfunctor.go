package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2452553212 = struct {
	P_nested []GRec_Main_4130603904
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

var cache_Main__dollar_cse_1 gopurs_runtime.Value
var once_Main__dollar_cse_1 sync.Once

func Get_Main__dollar_cse_1() gopurs_runtime.Value {
	once_Main__dollar_cse_1.Do(func() {
		cache_Main__dollar_cse_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_cse_1
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main__dollar_cse_2
}

func Call_Main__dollar_cse_8___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (gopurs_runtime.RecordGet(ra_0, "b").StrVal()) == (gopurs_runtime.RecordGet(rb_1, "b").StrVal())
}

var cache_Main__dollar_cse_8 gopurs_runtime.Value
var once_Main__dollar_cse_8 sync.Once

func Get_Main__dollar_cse_8() gopurs_runtime.Value {
	once_Main__dollar_cse_8.Do(func() {
		cache_Main__dollar_cse_8 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_8___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_8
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
				_ua_src := gopurs_runtime.RecordGet(orig, "nested")
				_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
				_ = _ua_arr
				_ua_out := make([]struct {
					P_x gopurs_runtime.Value
				}, len(_ua_arr))
				if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord1 && _ua_arr[0].UnsafePtr != nil {
					_keys0 := (*gopurs_runtime.RecordData1)(_ua_arr[0].UnsafePtr).RecordKeys1
					if _keys0 != nil && _keys0.K0 == "x" {
						for _ua_i, _ua_v := range _ua_arr {
							if _ua_v.Type == gopurs_runtime.TypeRecord1 && _ua_v.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData1)(_ua_v.UnsafePtr)
								if _d.RecordKeys1 == _keys0 {
									_ua_out[_ua_i] = struct {
										P_x gopurs_runtime.Value
									}{_d.V0}
									continue
								}
							}
							_ua_out[_ua_i] = func() struct {
								P_x gopurs_runtime.Value
							} {
								orig := _ua_v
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
						return _ua_out
					}
				}

				for _ua_i, _ua_v := range _ua_arr {
					_ua_out[_ua_i] = func() struct {
						P_x gopurs_runtime.Value
					} {
						orig := _ua_v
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
				return _ua_out
			}()
			return clone
		}()}))}
	})
}

func Get_Main_derived_Profunctor_24() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Profunctor_24)
}

func Get_Main_adapt() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_adapt)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		_ = n_1_1
		__ffi_effect_arg_4 := "dimap - empty constructor"
		_ = __ffi_effect_arg_4
		var __t_tag_5 gopurs_runtime.Value = Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_5
		__ffi_effect_arg_6 := (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 2074462008)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_6)
		__ffi_effect_arg_8 := "dimap - predicate and result"
		_ = __ffi_effect_arg_8
		__local_var_3_9 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_w0_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_3.IntVal) == (n_1_1.IntVal))
		}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)))}))})
		_ = __local_var_3_9
		var __t_and_15 bool = false
		if __local_var_3_9.Type == 9 && __local_var_3_9.IntVal == 3720114489 {
			__callback_fn_10 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_9.UnsafePtr).V0
			_ = __callback_fn_10
			__callback_arg_11 := GRec_Main_3065610408{n_1_1.IntVal}
			_ = __callback_arg_11
			var __t_and_14 bool = false
			if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_11)
				}
				return gopurs_runtime.Apply(__callback_fn_10, func() gopurs_runtime.Value {
					orig := __callback_arg_11
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_10)).IntVal) != (0) {
				__callback_fn_12 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_9.UnsafePtr).V0
				__callback_arg_13 := GRec_Main_3065610408{int64(0)}
				__t_and_14 = (((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_13)
					}
					return gopurs_runtime.Apply(__callback_fn_12, func() gopurs_runtime.Value {
						orig := __callback_arg_13
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_12)).IntVal) != (0)) != (true)) && (((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_9.UnsafePtr).V1.StrVal()) == ("8"))
			}
			__t_and_15 = __t_and_14
		}
		__ffi_effect_arg_16 := __t_and_15
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_16)
		__ffi_effect_arg_18 := "dimap - quantified argument stays unchanged"
		_ = __ffi_effect_arg_18
		__local_var_4_19 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		})}))})
		_ = __local_var_4_19
		var __t_and_26 bool = false
		if __local_var_4_19.Type == 9 && __local_var_4_19.IntVal == 2375191994 {
			var __t_and_25 bool = false
			if ((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_19.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_20 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_19.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_20
				arrayEq_arg_21 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_21
				var __t_and_24 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_20
					arrayEq_rightValue := arrayEq_arg_21
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_22 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_19.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_22
					arrayEq_arg_23 := []string{"x"}
					_ = arrayEq_arg_23
					__t_and_24 = func() bool {
						arrayEq_leftValue := arrayEq_arg_22
						arrayEq_rightValue := arrayEq_arg_23
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
				}
				__t_and_25 = __t_and_24
			}
			__t_and_26 = __t_and_25
		}
		__ffi_effect_arg_27 := __t_and_26
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_27)
		__ffi_effect_arg_29 := "dimap - both, left-only and right-only arguments"
		_ = __ffi_effect_arg_29
		__local_var_5_30 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAddFunc(int64(2)), gopurs_runtime.IntAddFunc(int64(3))}))})
		_ = __local_var_5_30
		var __t_and_37 bool = false
		if __local_var_5_30.Type == 9 && __local_var_5_30.IntVal == 227416251 {
			var __t_and_36 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_30.UnsafePtr).V0) == (int64(42)) {
				__callback_fn_31 := (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_30.UnsafePtr).V1
				_ = __callback_fn_31
				__callback_arg_32 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_32
				var __t_and_35 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_32)
					}
					return gopurs_runtime.Apply(__callback_fn_31, func() gopurs_runtime.Value {
						orig := __callback_arg_32
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_31)).StrVal()) == ("8") {
					__callback_fn_33 := (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_30.UnsafePtr).V2
					__callback_arg_34 := GRec_Main_3065610408{n_1_1.IntVal}
					__t_and_35 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_34)
						}
						return gopurs_runtime.Apply(__callback_fn_33, func() gopurs_runtime.Value {
							orig := __callback_arg_34
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_33)).IntVal) == (int64(9))) && ((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_30.UnsafePtr).V3, gopurs_runtime.Int(int64(4))).StrVal()) == ("7"))
				}
				__t_and_36 = __t_and_35
			}
			__t_and_37 = __t_and_36
		}
		__ffi_effect_arg_38 := __t_and_37
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_38)
		__ffi_effect_arg_40 := "dimap - function and first tuple argument"
		_ = __ffi_effect_arg_40
		__local_var_6_41 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(1)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, n_1_1, int64(42)})}))})
		_ = __local_var_6_41
		var __t_and_45 bool = false
		if __local_var_6_41.Type == 9 && __local_var_6_41.IntVal == 3712677948 {
			var __t_and_44 bool = false
			if (int64(len((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_41.UnsafePtr).V0))) == (int64(1)) {
				__callback_fn_42 := gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_41.UnsafePtr).V0), 0)
				__callback_arg_43 := GRec_Main_3065610408{n_1_1.IntVal}
				__t_and_44 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_43)
					}
					return gopurs_runtime.Apply(__callback_fn_42, func() gopurs_runtime.Value {
						orig := __callback_arg_43
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_42)).IntVal) == (int64(8))) && (((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_41.UnsafePtr).V1).V0.StrVal()) == ("7")) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_41.UnsafePtr).V1).V1) == (int64(42))))
			}
			__t_and_45 = __t_and_44
		}
		__ffi_effect_arg_46 := __t_and_45
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_40, __ffi_effect_arg_46)
		__ffi_effect_arg_48 := "dimap - nested records"
		_ = __ffi_effect_arg_48
		__local_var_7_49 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{[]struct {
			P_x gopurs_runtime.Value
		}{struct {
			P_x gopurs_runtime.Value
		}{gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(r_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(r_7, "a").IntVal, int64(1))))
		}), func(r_7 struct {
			P_a int64
		}) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(gopurs_runtime.IntAdd(r_7.P_a, int64(1))))
		})}}}}))})
		_ = __local_var_7_49
		var __t_and_53 bool = false
		if __local_var_7_49.Type == 9 && __local_var_7_49.IntVal == 1063363133 {
			var __t_and_52 bool = false
			if (int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_49.UnsafePtr).V0.P_nested))) == (int64(1)) {
				__callback_fn_50 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
					arr := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_49.UnsafePtr).V0.P_nested
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_x)
						}()
					}
					return gopurs_runtime.Array(boxed)
				}(), 0), "x")
				__callback_arg_51 := GRec_Main_4059914238{GRec_Main_3065610408{n_1_1.IntVal}}
				__t_and_52 = (gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_51)
					}
					return gopurs_runtime.Apply(__callback_fn_50, func() gopurs_runtime.Value {
						orig := __callback_arg_51
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, func() gopurs_runtime.Value {
							orig := orig.P_a
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_50)), "b").StrVal()) == ("8")
			}
			__t_and_53 = __t_and_52
		}
		__ffi_effect_arg_54 := __t_and_53
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_48, __ffi_effect_arg_54)
		__ffi_effect_arg_56 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_56)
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

func Call_Main_derived_Profunctor_24(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(_dollar_f_1 gopurs_runtime.Value, _dollar_g_2 gopurs_runtime.Value, _dollar_m_3 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_3.Type == 9 {
			switch _dollar_m_3.IntVal {
			case 2074462008:
				return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
			case 3720114489:
				return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, x_4))
				}), gopurs_runtime.Apply(_dollar_g_2, (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1)}))}
			case 2375191994:
				return _dollar_m_3
			case 227416251:
				__native_fn_0 := func(_dollar_id_4 int64) int64 {
					return _dollar_id_4
				}
				__native_fn_1 := func(_dollar_id_4 int64) int64 {
					return _dollar_id_4
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0, gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "dimap"), _dollar_f_1, _dollar_g_2, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "dimap"), _dollar_f_1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_id_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(__native_fn_0(_dollar_id_4.IntVal))
				}), __native_fn_0), (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V2), gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "dimap"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_id_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(__native_fn_1(_dollar_id_4.IntVal))
				}), __native_fn_1), _dollar_g_2, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V3)}))}
			case 3712677948:
				arrayIntrinsic_arg_2 := gopurs_runtime.Func2(func(_dollar_v1_4 gopurs_runtime.Value, _dollar_arg2_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_v1_4, gopurs_runtime.Apply(_dollar_f_1, _dollar_arg2_5))
				})
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0
				_ = arrayIntrinsic_arg_3
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F0.V0 = func() []gopurs_runtime.Value {
					arr_val_arrayMap4 := arrayIntrinsic_arg_3
					_ = arr_val_arrayMap4
					arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
					arr_go_arrayMap4 := arr_val_arrayMap4
					_ = arr_go_arrayMap4
					res_go_arrayMap4 := make([]gopurs_runtime.Value, len(arr_go_arrayMap4))
					for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
						res_go_arrayMap4[i_arrayMap4] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap4)
					}
					return res_go_arrayMap4
				}()
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = gopurs_runtime.Apply(_dollar_g_2, ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1).V0)
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V1).V1
				__adt_pack_0.F0.V1 = &__adt_pack_0.F1
				return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
			case 1063363133:
				arrayIntrinsic_arg_4 := func(_dollar_v2_4 GRec_Main_4130603904) GRec_Main_4130603904 {
					return GRec_Main_4130603904{gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dict_0_0, "dimap"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v5_5 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(_dollar_v5_5, "a")))
					}), func(_dollar_v5_5 struct {
						P_a gopurs_runtime.Value
					}) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.Apply(_dollar_f_1, _dollar_v5_5.P_a))
					}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v5_5 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(_dollar_g_2, gopurs_runtime.RecordGet(_dollar_v5_5, "b")))
					}), func(_dollar_v5_5 struct {
						P_b gopurs_runtime.Value
					}) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Apply(_dollar_g_2, _dollar_v5_5.P_b))
					}), _dollar_v2_4.P_x)}
				}
				_ = arrayIntrinsic_arg_4
				arrayIntrinsic_arg_5 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_nested
				_ = arrayIntrinsic_arg_5
				return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{func() []GRec_Main_4130603904 {
					arr_val_arrayMap5 := arrayIntrinsic_arg_5
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]struct {
						P_x gopurs_runtime.Value
					}, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_4(v_arrayMap5)
					}
					return res_go_arrayMap5
				}()}}))}
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_adapt(_dollar_m_0 gopurs_runtime.Value) gopurs_runtime.Value {
	if _dollar_m_0.Type == 9 {
		switch _dollar_m_0.IntVal {
		case 2074462008:
			return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
		case 3720114489:
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			}), gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V1.IntVal))}))}
		case 2375191994:
			return _dollar_m_0
		case 227416251:
			return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V1, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal)).IntVal))
			}), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V2, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			}), gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V3, gopurs_runtime.Int(x_1.IntVal)).IntVal))
			})}))}
		case 3712677948:
			arrayIntrinsic_arg_0 := gopurs_runtime.Func2(func(_dollar_v1_1 gopurs_runtime.Value, _dollar_arg2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(_dollar_v1_1, gopurs_runtime.Int(gopurs_runtime.RecordGet(_dollar_arg2_2, "value").IntVal))
			})
			_ = arrayIntrinsic_arg_0
			arrayIntrinsic_arg_1 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0
			_ = arrayIntrinsic_arg_1
			__adt_pack_0 := new(struct {
				F0 Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]
				F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
			})
			__adt_pack_0.F0.Rc = 1
			__adt_pack_0.F0.V0 = func() []gopurs_runtime.Value {
				arr_val_arrayMap2 := arrayIntrinsic_arg_1
				_ = arr_val_arrayMap2
				arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
				arr_go_arrayMap2 := arr_val_arrayMap2
				_ = arr_go_arrayMap2
				res_go_arrayMap2 := make([]gopurs_runtime.Value, len(arr_go_arrayMap2))
				for i_arrayMap2, v_arrayMap2 := range arr_go_arrayMap2 {
					res_go_arrayMap2[i_arrayMap2] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap2)
				}
				return res_go_arrayMap2
			}()
			__adt_pack_0.F1.Rc = 1
			__adt_pack_0.F1.V0 = gopurs_runtime.Str(Data_Show_ShowIntImpl(((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V1).V0.IntVal))
			__adt_pack_0.F1.V1 = ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V1).V1
			__adt_pack_0.F0.V1 = &__adt_pack_0.F1
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
		case 1063363133:
			arrayIntrinsic_arg_3 := func(_dollar_v2_1 GRec_Main_4130603904) GRec_Main_4130603904 {
				__fcap_2 := _dollar_v2_1.P_x
				return GRec_Main_4130603904{gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(gopurs_runtime.Apply(__fcap_2, gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_2, "a"), "value"))), "b").IntVal)))
				})}
			}
			_ = arrayIntrinsic_arg_3
			arrayIntrinsic_arg_4 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0.P_nested
			_ = arrayIntrinsic_arg_4
			return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{func() []GRec_Main_4130603904 {
				arr_val_arrayMap3 := arrayIntrinsic_arg_4
				_ = arr_val_arrayMap3
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]struct {
					P_x gopurs_runtime.Value
				}, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = arrayIntrinsic_arg_3(v_arrayMap3)
				}
				return res_go_arrayMap3
			}()}}))}
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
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

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("b")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("x")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("a")
