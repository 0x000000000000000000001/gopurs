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

var cache_Main_Test0 gopurs_runtime.Value
var once_Main_Test0 sync.Once

func Get_Main_Test0() gopurs_runtime.Value {
	once_Main_Test0.Do(func() {
		cache_Main_Test0 = gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Test0
}

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

//go:noinline
func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(value0), Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value1))}))}
		})
	})
}

func Get_Main_Test6() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() struct {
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

func Get_Main_derived_Contravariant_27() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Contravariant_27)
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
		__ffi_effect_arg_4 := "cmap - empty constructor"
		_ = __ffi_effect_arg_4
		var __t_tag_5 gopurs_runtime.Value = Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_5
		__ffi_effect_arg_6 := (__t_tag_5.Type == 9 && __t_tag_5.IntVal == 2074462008)
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_6)
		__ffi_effect_arg_8 := "cmap - predicate"
		_ = __ffi_effect_arg_8
		__local_var_3_9 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_w0_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_3.IntVal) == (n_1_1.IntVal))
		})}))})
		_ = __local_var_3_9
		var __t_and_15 bool = false
		if __local_var_3_9.Type == 9 && __local_var_3_9.IntVal == 3720114489 {
			__callback_fn_10 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_9.UnsafePtr).V0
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
				__callback_fn_12 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_9.UnsafePtr).V0
				__callback_arg_13 := GRec_Main_3065610408{int64(0)}
				__t_and_14 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_13)
					}
					return gopurs_runtime.Apply(__callback_fn_12, func() gopurs_runtime.Value {
						orig := __callback_arg_13
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_12)).IntVal) != (0)) != (true)
			}
			__t_and_15 = __t_and_14
		}
		__ffi_effect_arg_16 := __t_and_15
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_8, __ffi_effect_arg_16)
		__ffi_effect_arg_18 := "cmap - triple contravariance"
		__local_var_4_19 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_arg43_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(_arg43_4, gopurs_runtime.Func(func(_dollar_w0_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((_dollar_w0_5.IntVal) == (n_1_1.IntVal))
			}))
		})}))})
		__ffi_effect_arg_22 := (__local_var_4_19.Type == 9 && __local_var_4_19.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_4_19.UnsafePtr).V0, gopurs_runtime.Func(func(_arg52_5 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_20 := _arg52_5
			__callback_arg_21 := GRec_Main_3065610408{n_1_1.IntVal}
			return func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_21)
				}
				return gopurs_runtime.Apply(__callback_fn_20, func() gopurs_runtime.Value {
					orig := __callback_arg_21
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_20))
		})).IntVal) != (0))
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_22)
		__ffi_effect_arg_24 := "cmap - quantified argument stays unchanged"
		_ = __ffi_effect_arg_24
		__local_var_5_25 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		})}))})
		_ = __local_var_5_25
		var __t_and_32 bool = false
		if __local_var_5_25.Type == 9 && __local_var_5_25.IntVal == 227416251 {
			var __t_and_31 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_25.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_26 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_25.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_26
				arrayEq_arg_27 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_27
				var __t_and_30 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_26
					arrayEq_rightValue := arrayEq_arg_27
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_28 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_5_25.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_28
					arrayEq_arg_29 := []string{"x"}
					_ = arrayEq_arg_29
					__t_and_30 = func() bool {
						arrayEq_leftValue := arrayEq_arg_28
						arrayEq_rightValue := arrayEq_arg_29
						return gopurs_runtime.EqualStrArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
						return true
					}()
				}
				__t_and_31 = __t_and_30
			}
			__t_and_32 = __t_and_31
		}
		__ffi_effect_arg_33 := __t_and_32
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_24, __ffi_effect_arg_33)
		__ffi_effect_arg_35 := "cmap - constrained constructor"
		_ = __ffi_effect_arg_35
		__local_var_6_36 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(_dollar_w0_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_6.IntVal) == (n_1_1.IntVal))
		})}))})
		_ = __local_var_6_36
		var __t_and_43 bool = false
		if __local_var_6_36.Type == 9 && __local_var_6_36.IntVal == 3712677948 {
			var __t_and_42 bool = false
			if ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_36.UnsafePtr).V0) == (int64(42)) {
				__callback_fn_37 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_36.UnsafePtr).V1
				_ = __callback_fn_37
				__callback_arg_38 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_38
				var __t_and_41 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_38)
					}
					return gopurs_runtime.Apply(__callback_fn_37, func() gopurs_runtime.Value {
						orig := __callback_arg_38
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_37)).IntVal) != (0) {
					__callback_fn_39 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_6_36.UnsafePtr).V1
					__callback_arg_40 := GRec_Main_3065610408{int64(0)}
					__t_and_41 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_40)
						}
						return gopurs_runtime.Apply(__callback_fn_39, func() gopurs_runtime.Value {
							orig := __callback_arg_40
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_39)).IntVal) != (0)) != (true)
				}
				__t_and_42 = __t_and_41
			}
			__t_and_43 = __t_and_42
		}
		__ffi_effect_arg_44 := __t_and_43
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_35, __ffi_effect_arg_44)
		__ffi_effect_arg_46 := "cmap - function and first tuple argument"
		_ = __ffi_effect_arg_46
		__local_var_7_47 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(2)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.Func(func(_dollar_w0_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((_dollar_w0_7.IntVal) == (n_1_1.IntVal))
		}), int64(42)})}))})
		_ = __local_var_7_47
		var __t_and_57 bool = false
		if __local_var_7_47.Type == 9 && __local_var_7_47.IntVal == 1063363133 {
			var __t_and_56 bool = false
			if (int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_47.UnsafePtr).V0))) == (int64(1)) {
				__callback_fn_48 := gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_47.UnsafePtr).V0), 0)
				_ = __callback_fn_48
				__callback_arg_49 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_49
				var __t_and_55 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_49)
					}
					return gopurs_runtime.Apply(__callback_fn_48, func() gopurs_runtime.Value {
						orig := __callback_arg_49
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_48)).IntVal) == (int64(9)) {
					__callback_fn_50 := ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_47.UnsafePtr).V1).V0
					_ = __callback_fn_50
					__callback_arg_51 := GRec_Main_3065610408{n_1_1.IntVal}
					_ = __callback_arg_51
					var __t_and_54 bool = false
					if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_51)
						}
						return gopurs_runtime.Apply(__callback_fn_50, func() gopurs_runtime.Value {
							orig := __callback_arg_51
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_50)).IntVal) != (0) {
						__callback_fn_52 := ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_47.UnsafePtr).V1).V0
						__callback_arg_53 := GRec_Main_3065610408{int64(0)}
						__t_and_54 = (((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
							if __native_callback_ok {
								return __native_callback(__callback_arg_53)
							}
							return gopurs_runtime.Apply(__callback_fn_52, func() gopurs_runtime.Value {
								orig := __callback_arg_53
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
							}())
						}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_52)).IntVal) != (0)) != (true)) && ((((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_7_47.UnsafePtr).V1).V1) == (int64(42)))
					}
					__t_and_55 = __t_and_54
				}
				__t_and_56 = __t_and_55
			}
			__t_and_57 = __t_and_56
		}
		__ffi_effect_arg_58 := __t_and_57
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_46, __ffi_effect_arg_58)
		__ffi_effect_arg_60 := "cmap - nested records"
		_ = __ffi_effect_arg_60
		__local_var_8_61 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{[]struct {
			P_x gopurs_runtime.Value
		}{struct {
			P_x gopurs_runtime.Value
		}{gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(r_8 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(r_8, "a").IntVal) == (n_1_1.IntVal))
		}), func(r_8 struct {
			P_a int64
		}) gopurs_runtime.Value {
			return gopurs_runtime.Bool((r_8.P_a) == (n_1_1.IntVal))
		})}}}}))})
		_ = __local_var_8_61
		var __t_and_68 bool = false
		if __local_var_8_61.Type == 9 && __local_var_8_61.IntVal == 4013407934 {
			var __t_and_67 bool = false
			if (int64(len((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_61.UnsafePtr).V0.P_nested))) == (int64(1)) {
				__callback_fn_62 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
					arr := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_61.UnsafePtr).V0.P_nested
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_x)
						}()
					}
					return gopurs_runtime.Array(boxed)
				}(), 0), "x")
				_ = __callback_fn_62
				__callback_arg_63 := GRec_Main_4059914238{GRec_Main_3065610408{n_1_1.IntVal}}
				_ = __callback_arg_63
				var __t_and_66 bool = false
				if (func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_63)
					}
					return gopurs_runtime.Apply(__callback_fn_62, func() gopurs_runtime.Value {
						orig := __callback_arg_63
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, func() gopurs_runtime.Value {
							orig := orig.P_a
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_62)).IntVal) != (0) {
					__callback_fn_64 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
						arr := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_8_61.UnsafePtr).V0.P_nested
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = func() gopurs_runtime.Value {
								orig := v
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_x)
							}()
						}
						return gopurs_runtime.Array(boxed)
					}(), 0), "x")
					__callback_arg_65 := GRec_Main_4059914238{GRec_Main_3065610408{int64(0)}}
					__t_and_66 = ((func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_65)
						}
						return gopurs_runtime.Apply(__callback_fn_64, func() gopurs_runtime.Value {
							orig := __callback_arg_65
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, func() gopurs_runtime.Value {
								orig := orig.P_a
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
							}())
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_64)).IntVal) != (0)) != (true)
				}
				__t_and_67 = __t_and_66
			}
			__t_and_68 = __t_and_67
		}
		__ffi_effect_arg_69 := __t_and_68
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_60, __ffi_effect_arg_69)
		__ffi_effect_arg_71 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_71)
	})
}

type Constructor_Main_Test0[T_f any, T_a any] struct {
	Rc uint32
}

type Constructor_Main_Test1[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_f any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test3[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test4[T_f any, T_a any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test5[T_f any, T_a any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
	V1 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
}

type Constructor_Main_Test6[T_f any, T_a any] struct {
	Rc uint32
	V0 GRec_Main_2452553212
}

func Call_Main_derived_Contravariant_27(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if _dollar_m_2.Type == 9 {
			switch _dollar_m_2.IntVal {
			case 2074462008:
				return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
			case 3720114489:
				return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply(_dollar_f_1, x_3))
				})}))}
			case 2375191994:
				return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(x_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(x_4, gopurs_runtime.Apply(_dollar_f_1, x_5))
						}))
					}))
				})}))}
			case 227416251:
				return _dollar_m_2
			case 3712677948:
				return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "cmap"), _dollar_f_1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1)}))}
			case 1063363133:
				arrayIntrinsic_arg_0 := gopurs_runtime.Func2(func(_dollar_v1_3 gopurs_runtime.Value, _dollar_arg2_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_v1_3, gopurs_runtime.Apply(_dollar_f_1, _dollar_arg2_4))
				})
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_1
				__local_var_3_2 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1
				_ = __local_var_3_2
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F0.V0 = func() []gopurs_runtime.Value {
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
				}()
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((__local_var_3_2).V0, gopurs_runtime.Apply(_dollar_f_1, x_4))
				})
				__adt_pack_0.F1.V1 = (__local_var_3_2).V1
				__adt_pack_0.F0.V1 = &__adt_pack_0.F1
				return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
			case 4013407934:
				arrayIntrinsic_arg_3 := func(_dollar_v2_3 GRec_Main_4130603904) GRec_Main_4130603904 {
					return GRec_Main_4130603904{gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "cmap"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_v5_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(_dollar_f_1, gopurs_runtime.RecordGet(_dollar_v5_4, "a")))
					}), func(_dollar_v5_4 struct {
						P_a gopurs_runtime.Value
					}) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Apply(_dollar_f_1, _dollar_v5_4.P_a))
					}), _dollar_v2_3.P_x)}
				}
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_nested
				_ = arrayIntrinsic_arg_4
				return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{func() []GRec_Main_4130603904 {
					arr_val_arrayMap5 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap5
					arr_go_arrayMap5 := arr_val_arrayMap5
					_ = arr_go_arrayMap5
					res_go_arrayMap5 := make([]struct {
						P_x gopurs_runtime.Value
					}, len(arr_go_arrayMap5))
					for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
						res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_3(v_arrayMap5)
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
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			})}))}
		case 2375191994:
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(x_1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(x_2, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_3, "value").IntVal))
					}))
				}))
			})}))}
		case 227416251:
			return _dollar_m_0
		case 3712677948:
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V1, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			})}))}
		case 1063363133:
			arrayIntrinsic_arg_0 := gopurs_runtime.Func2(func(_dollar_v1_1 gopurs_runtime.Value, _dollar_arg2_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(_dollar_v1_1, gopurs_runtime.Int(gopurs_runtime.RecordGet(_dollar_arg2_2, "value").IntVal))
			})
			_ = arrayIntrinsic_arg_0
			arrayIntrinsic_arg_1 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0
			_ = arrayIntrinsic_arg_1
			__local_var_1_2 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V1
			_ = __local_var_1_2
			__adt_pack_0 := new(struct {
				F0 Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]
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
			__adt_pack_0.F1.V0 = gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((__local_var_1_2).V0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_2, "value").IntVal))
			})
			__adt_pack_0.F1.V1 = (__local_var_1_2).V1
			__adt_pack_0.F0.V1 = &__adt_pack_0.F1
			return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
		case 4013407934:
			arrayIntrinsic_arg_4 := func(_dollar_v2_1 GRec_Main_4130603904) GRec_Main_4130603904 {
				__fcap_3 := _dollar_v2_1.P_x
				return GRec_Main_4130603904{gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(__fcap_3, gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_2, "a"), "value")))
				})}
			}
			_ = arrayIntrinsic_arg_4
			arrayIntrinsic_arg_5 := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0.P_nested
			_ = arrayIntrinsic_arg_5
			return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{func() []GRec_Main_4130603904 {
				arr_val_arrayMap3 := arrayIntrinsic_arg_5
				_ = arr_val_arrayMap3
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]struct {
					P_x gopurs_runtime.Value
				}, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = arrayIntrinsic_arg_4(v_arrayMap3)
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

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("x")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("a")
