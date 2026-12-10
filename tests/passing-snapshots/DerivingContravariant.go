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

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_identity(gopurs_runtime.ArrayValues(x_0_box)))
	})
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
}

var cache_Main_eqArray1 gopurs_runtime.Value
var once_Main_eqArray1 sync.Once

func Get_Main_eqArray1() gopurs_runtime.Value {
	once_Main_eqArray1.Do(func() {
		cache_Main_eqArray1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray1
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

func Get_Main_contravariantTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_contravariantTest)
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
		var __t_tag_4 gopurs_runtime.Value = Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_4
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - empty constructor", 24), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		v_3_5 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_3.IntVal) == (n_1_1.IntVal))
		})}))})
		_ = v_3_5
		var __t_and_12 bool = false
		if v_3_5.Type == 9 && v_3_5.IntVal == 3720114489 {
			__callback_fn_7 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(v_3_5.UnsafePtr).V0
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_7)).IntVal) != (0) {
				__callback_fn_9 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(v_3_5.UnsafePtr).V0
				__callback_arg_10 := GRec_Main_3065610408{int64(0)}
				__t_and_11 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_10)
					}
					return gopurs_runtime.Apply(__callback_fn_9, func() gopurs_runtime.Value {
						orig := __callback_arg_10
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_9)).IntVal) != (0)) != (true)
			}
			__t_and_12 = __t_and_11
		}
		_dollar___unused_4_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - predicate", 16), gopurs_runtime.Bool(__t_and_12), gopurs_runtime.Value{})
		_ = _dollar___unused_4_6
		v_5_13 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(v1_5, gopurs_runtime.Func(func(v2_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((v2_6.IntVal) == (n_1_1.IntVal))
			}))
		})}))})
		_dollar___unused_6_14 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - triple contravariance", 28), gopurs_runtime.Bool((v_5_13.Type == 9 && v_5_13.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(v_5_13.UnsafePtr).V0, gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_15 := v1_6
			__callback_arg_16 := GRec_Main_3065610408{n_1_1.IntVal}
			return func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_16)
				}
				return gopurs_runtime.Apply(__callback_fn_15, func() gopurs_runtime.Value {
					orig := __callback_arg_16
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_15))
		})).IntVal) != (0))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_14
		v_7_17 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_7
		})}))})
		_ = v_7_17
		var __t_and_25 bool = false
		if v_7_17.Type == 9 && v_7_17.IntVal == 227416251 {
			var __t_and_24 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_17.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_19 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_17.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_19
				arrayEq_arg_20 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_20
				var __t_and_23 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_19
					arrayEq_rightValue := arrayEq_arg_20
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_21 := gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value])(v_7_17.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_21
					arrayEq_arg_22 := []string{"x"}
					_ = arrayEq_arg_22
					__t_and_23 = func() bool {
						arrayEq_leftValue := arrayEq_arg_21
						arrayEq_rightValue := arrayEq_arg_22
						arrayEq_left_23 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
						_ = arrayEq_left_23
						arrayEq_right_23 := arrayEq_rightValue
						_ = arrayEq_right_23
						if (len(arrayEq_left_23)) != (len(arrayEq_right_23)) {
							return false
						}
						for arrayEq_index_23 := range arrayEq_left_23 {
							if ((arrayEq_left_23)[arrayEq_index_23].StrVal()) != ((arrayEq_right_23)[arrayEq_index_23]) {
								return false
							}
						}
						return true
					}()
				}
				__t_and_24 = __t_and_23
			}
			__t_and_25 = __t_and_24
		}
		_dollar___unused_8_18 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - quantified argument stays unchanged", 42), gopurs_runtime.Bool(__t_and_25), gopurs_runtime.Value{})
		_ = _dollar___unused_8_18
		v_9_26 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(v1_9 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_9.IntVal) == (n_1_1.IntVal))
		})}))})
		_ = v_9_26
		var __t_and_34 bool = false
		if v_9_26.Type == 9 && v_9_26.IntVal == 3712677948 {
			var __t_and_33 bool = false
			if ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(v_9_26.UnsafePtr).V0) == (int64(42)) {
				__callback_fn_28 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(v_9_26.UnsafePtr).V1
				_ = __callback_fn_28
				__callback_arg_29 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_29
				var __t_and_32 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_29)
					}
					return gopurs_runtime.Apply(__callback_fn_28, func() gopurs_runtime.Value {
						orig := __callback_arg_29
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_28)).IntVal) != (0) {
					__callback_fn_30 := (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(v_9_26.UnsafePtr).V1
					__callback_arg_31 := GRec_Main_3065610408{int64(0)}
					__t_and_32 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_31)
						}
						return gopurs_runtime.Apply(__callback_fn_30, func() gopurs_runtime.Value {
							orig := __callback_arg_31
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_30)).IntVal) != (0)) != (true)
				}
				__t_and_33 = __t_and_32
			}
			__t_and_34 = __t_and_33
		}
		_dollar___unused_10_27 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - constrained constructor", 30), gopurs_runtime.Bool(__t_and_34), gopurs_runtime.Value{})
		_ = _dollar___unused_10_27
		v_11_35 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(2)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.Func(func(v1_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_11.IntVal) == (n_1_1.IntVal))
		}), int64(42)})}))})
		_ = v_11_35
		var __t_and_46 bool = false
		if v_11_35.Type == 9 && v_11_35.IntVal == 1063363133 {
			var __t_and_45 bool = false
			if (int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_11_35.UnsafePtr).V0))) == (int64(1)) {
				__callback_fn_37 := gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_11_35.UnsafePtr).V0), 0)
				_ = __callback_fn_37
				__callback_arg_38 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_38
				var __t_and_44 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_38)
					}
					return gopurs_runtime.Apply(__callback_fn_37, func() gopurs_runtime.Value {
						orig := __callback_arg_38
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_37)).IntVal) == (int64(9)) {
					__callback_fn_39 := ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_11_35.UnsafePtr).V1).V0
					_ = __callback_fn_39
					__callback_arg_40 := GRec_Main_3065610408{n_1_1.IntVal}
					_ = __callback_arg_40
					var __t_and_43 bool = false
					if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_40)
						}
						return gopurs_runtime.Apply(__callback_fn_39, func() gopurs_runtime.Value {
							orig := __callback_arg_40
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_39)).IntVal) != (0) {
						__callback_fn_41 := ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_11_35.UnsafePtr).V1).V0
						__callback_arg_42 := GRec_Main_3065610408{int64(0)}
						__t_and_43 = (((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
							if __native_callback_ok {
								return __native_callback(__callback_arg_42)
							}
							return gopurs_runtime.Apply(__callback_fn_41, func() gopurs_runtime.Value {
								orig := __callback_arg_42
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
							}())
						}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_41)).IntVal) != (0)) != (true)) && ((((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(v_11_35.UnsafePtr).V1).V1) == (int64(42)))
					}
					__t_and_44 = __t_and_43
				}
				__t_and_45 = __t_and_44
			}
			__t_and_46 = __t_and_45
		}
		_dollar___unused_12_36 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - function and first tuple argument", 40), gopurs_runtime.Bool(__t_and_46), gopurs_runtime.Value{})
		_ = _dollar___unused_12_36
		v_13_47 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{[]struct {
			P_x gopurs_runtime.Value
		}{struct {
			P_x gopurs_runtime.Value
		}{gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(r_13 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(r_13, "a").IntVal) == (n_1_1.IntVal))
		}), func(r_13 struct {
			P_a int64
		}) gopurs_runtime.Value {
			return gopurs_runtime.Bool((r_13.P_a) == (n_1_1.IntVal))
		})}}}}))})
		_ = v_13_47
		var __t_and_55 bool = false
		if v_13_47.Type == 9 && v_13_47.IntVal == 4013407934 {
			var __t_and_54 bool = false
			if (int64(len((*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(v_13_47.UnsafePtr).V0.P_nested))) == (int64(1)) {
				__callback_fn_49 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
					arr := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(v_13_47.UnsafePtr).V0.P_nested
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
				_ = __callback_fn_49
				__callback_arg_50 := GRec_Main_4059914238{GRec_Main_3065610408{n_1_1.IntVal}}
				_ = __callback_arg_50
				var __t_and_53 bool = false
				if (func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_50)
					}
					return gopurs_runtime.Apply(__callback_fn_49, func() gopurs_runtime.Value {
						orig := __callback_arg_50
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, func() gopurs_runtime.Value {
							orig := orig.P_a
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}())
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_49)).IntVal) != (0) {
					__callback_fn_51 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
						arr := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(v_13_47.UnsafePtr).V0.P_nested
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
					__callback_arg_52 := GRec_Main_4059914238{GRec_Main_3065610408{int64(0)}}
					__t_and_53 = ((func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_52)
						}
						return gopurs_runtime.Apply(__callback_fn_51, func() gopurs_runtime.Value {
							orig := __callback_arg_52
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, func() gopurs_runtime.Value {
								orig := orig.P_a
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
							}())
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_51)).IntVal) != (0)) != (true)
				}
				__t_and_54 = __t_and_53
			}
			__t_and_55 = __t_and_54
		}
		_dollar___unused_14_48 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("cmap - nested records", 21), gopurs_runtime.Bool(__t_and_55), gopurs_runtime.Value{})
		_ = _dollar___unused_14_48
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_identity(x_0 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return x_0
}

func Call_Main_contravariantTest(dictContravariant_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 85171506, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
		if m_2.Type == 9 {
			switch m_2.IntVal {
			case 2074462008:
				return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
			case 3720114489:
				return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply(f_1, x_3))
				})}))}
			case 2375191994:
				return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(x_3, gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(x_4, gopurs_runtime.Apply(f_1, x_5))
						}))
					}))
				})}))}
			case 227416251:
				return m_2
			case 3712677948:
				return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictContravariant_0, "cmap"), f_1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))}
			case 1063363133:
				arrayIntrinsic_arg_0 := gopurs_runtime.Func2(func(b2c_3 gopurs_runtime.Value, x_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(b2c_3, gopurs_runtime.Apply(f_1, x_4))
				})
				_ = arrayIntrinsic_arg_0
				arrayIntrinsic_arg_1 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
				_ = arrayIntrinsic_arg_1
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
				__adt_pack_0.F1.V0 = gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1).V0, gopurs_runtime.Apply(f_1, x_3))
				})
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V1).V1
				__adt_pack_0.F0.V1 = &__adt_pack_0.F1
				return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
			case 4013407934:
				arrayIntrinsic_arg_2 := func(v1_3 GRec_Main_4130603904) GRec_Main_4130603904 {
					return func() GRec_Main_4130603904 {
						clone := v1_3
						clone.P_x = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictContravariant_0, "cmap"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v2_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordUpdate1(v2_4, "a", gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(v2_4, "a")))
						}), func(v2_4 struct {
							P_a gopurs_runtime.Value
						}) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_a gopurs_runtime.Value
								} {
									clone := v2_4
									clone.P_a = gopurs_runtime.Apply(f_1, v2_4.P_a)
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_a)
							}()
						}), v1_3.P_x)
						return clone
					}()
				}
				_ = arrayIntrinsic_arg_2
				arrayIntrinsic_arg_3 := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_nested
				_ = arrayIntrinsic_arg_3
				return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2452553212 {
					clone := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0
					clone.P_nested = func() []GRec_Main_4130603904 {
						_ua_src := gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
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
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_x)
								}()
							}
							return gopurs_runtime.Array(boxed)
						}()))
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
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_adapt(m_0 gopurs_runtime.Value) gopurs_runtime.Value {
	if m_0.Type == 9 {
		switch m_0.IntVal {
		case 2074462008:
			return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
		case 3720114489:
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			})}))}
		case 2375191994:
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(x_1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(x_2, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_3, "value").IntVal))
					}))
				}))
			})}))}
		case 227416251:
			return m_0
		case 3712677948:
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V1, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			})}))}
		case 1063363133:
			arrayIntrinsic_arg_0 := gopurs_runtime.Func2(func(b2c_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(b2c_1, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_2, "value").IntVal))
			})
			_ = arrayIntrinsic_arg_0
			arrayIntrinsic_arg_1 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V0
			_ = arrayIntrinsic_arg_1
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
			__adt_pack_0.F1.V0 = gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V1).V0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			})
			__adt_pack_0.F1.V1 = ((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V1).V1
			__adt_pack_0.F0.V1 = &__adt_pack_0.F1
			return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
		case 4013407934:
			arrayIntrinsic_arg_3 := func(v1_1 GRec_Main_4130603904) GRec_Main_4130603904 {
				__fcap_2 := v1_1.P_x
				return func() GRec_Main_4130603904 {
					clone := v1_1
					clone.P_x = gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(__fcap_2, gopurs_runtime.RecordUpdate1(x_2, "a", gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_2, "a"), "value").IntVal)))
					})
					return clone
				}()
			}
			_ = arrayIntrinsic_arg_3
			arrayIntrinsic_arg_4 := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V0.P_nested
			_ = arrayIntrinsic_arg_4
			return gopurs_runtime.Value{Type: 9, IntVal: 4013407934, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2452553212 {
				clone := (*Constructor_Main_Test6[gopurs_runtime.Value, gopurs_runtime.Value])(m_0.UnsafePtr).V0
				clone.P_nested = func() []GRec_Main_4130603904 {
					_ua_src := gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
						arr := func() []struct {
							P_x gopurs_runtime.Value
						} {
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
						}()
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = func() gopurs_runtime.Value {
								orig := v
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_x)
							}()
						}
						return gopurs_runtime.Array(boxed)
					}()))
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
