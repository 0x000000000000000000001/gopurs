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

type GRec_Main_3065610408 = struct {
	P_value int64
}

type GRec_Main_4059914238 = struct {
	P_a GRec_Main_3065610408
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

func Get_Main_adapt() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_adapt)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(7)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(__local_var_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		n_2_1 := refRd_val_2
		__ffi_effect_arg_4 := "map - nested function arguments"
		__local_var_3_5 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_3, gopurs_runtime.IntArray([]int64{n_2_1.IntVal, gopurs_runtime.IntAdd(n_2_1.IntVal, int64(1))}))
		})}))})
		__ffi_effect_arg_7 := (__local_var_3_5.Type == 9 && __local_var_3_5.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_3_5.UnsafePtr).V0, gopurs_runtime.Func(func(xs_4 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t6 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, xs_4, func() gopurs_runtime.Value {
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
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
						}()
					}
					return gopurs_runtime.Array(boxed)
				}()).IntVal) != (0) {
					__t6 = gopurs_runtime.Int(int64(42))
					goto end_branch_6
				}
			}
			{
				__t6 = gopurs_runtime.Int(int64(0))
			}
		end_branch_6:
			return __t6
		})).IntVal) == (int64(42)))
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_4, __ffi_effect_arg_7)
		__ffi_effect_arg_9 := "map - nested record function arguments"
		__local_var_4_10 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(consume_4 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_11 := consume_4
			__callback_arg_12 := GRec_Main_1804489954{n_2_1.IntVal}
			return func(__native_callback func(GRec_Main_1804489954) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_12)
				}
				return gopurs_runtime.Apply(__callback_fn_11, func() gopurs_runtime.Value {
					orig := __callback_arg_12
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_a))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1804489954) gopurs_runtime.Value](__callback_fn_11))
		})}}))})
		__ffi_effect_arg_13 := (__local_var_4_10.Type == 9 && __local_var_4_10.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_4_10.UnsafePtr).V0.P_f, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntMulGuardedLeft(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_5, "a"), "value").IntVal, int64(2), (int64(1))<<(52)))
		}), func(x_5 GRec_Main_4059914238) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntMulGuardedLeft(x_5.P_a.P_value, int64(2), (int64(1))<<(52)))
		})).IntVal) == (int64(16)))
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_9, __ffi_effect_arg_13)
		__ffi_effect_arg_15 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_15)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_5 gopurs_runtime.Value, rb_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_5, "value").IntVal) == (gopurs_runtime.RecordGet(rb_6, "value").IntVal))
		})})))})
	})
	return cache_Main___cached_dict_0
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 GRec_Main_3044906718
}

func Call_Main_adapt(_dollar_m_0 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if _dollar_m_0.Type == 9 && _dollar_m_0.IntVal == 3720114489 {
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Func(func(_dollar_arg1_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_arg0_1, func() gopurs_runtime.Value {
						arr := func() []struct {
							P_value int64
						} {
							arr_val_arrayMap6 := _dollar_arg1_2
							_ = arr_val_arrayMap6
							var res_go_arrayMap6 []struct {
								P_value int64
							}
							if arr_go_arrayMap6_u8, arr_go_arrayMap6_ok8 := gopurs_runtime.BorrowByteSlice(arr_val_arrayMap6); arr_go_arrayMap6_ok8 {
								res_go_arrayMap6 = make([]struct {
									P_value int64
								}, len(arr_go_arrayMap6_u8))
								for i_arrayMap6, v_arrayMap6_u8 := range arr_go_arrayMap6_u8 {
									v_arrayMap6 := int64(v_arrayMap6_u8)
									_ = v_arrayMap6
									res_go_arrayMap6[i_arrayMap6] = struct {
										P_value int64
									}{gopurs_runtime.IntAdd(v_arrayMap6, int64(1))}
								}
							} else {
								if arr_go_arrayMap6_i32, arr_go_arrayMap6_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok32 {
									res_go_arrayMap6 = make([]struct {
										P_value int64
									}, len(arr_go_arrayMap6_i32))
									for i_arrayMap6, v_arrayMap6_i32 := range arr_go_arrayMap6_i32 {
										v_arrayMap6 := int64(v_arrayMap6_i32)
										_ = v_arrayMap6
										res_go_arrayMap6[i_arrayMap6] = struct {
											P_value int64
										}{gopurs_runtime.IntAdd(v_arrayMap6, int64(1))}
									}
								} else {
									if arr_go_arrayMap6_i64, arr_go_arrayMap6_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok64 {
										res_go_arrayMap6 = make([]struct {
											P_value int64
										}, len(arr_go_arrayMap6_i64))
										for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6_i64 {
											_ = v_arrayMap6
											res_go_arrayMap6[i_arrayMap6] = struct {
												P_value int64
											}{gopurs_runtime.IntAdd(v_arrayMap6, int64(1))}
										}
									} else {
										arr_go_arrayMap6_box := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
										_ = arr_go_arrayMap6_box
										res_go_arrayMap6 = make([]struct {
											P_value int64
										}, len(arr_go_arrayMap6_box))
										for i_arrayMap6, v_arrayMap6_box := range arr_go_arrayMap6_box {
											v_arrayMap6 := v_arrayMap6_box.IntVal
											_ = v_arrayMap6
											res_go_arrayMap6[i_arrayMap6] = struct {
												P_value int64
											}{gopurs_runtime.IntAdd(v_arrayMap6, int64(1))}
										}
									}
								}
							}
							return res_go_arrayMap6
						}()
						boxed := make([]gopurs_runtime.Value, len(arr))
						for i, v := range arr {
							boxed[i] = func() gopurs_runtime.Value {
								orig := v
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
							}()
						}
						return gopurs_runtime.Array(boxed)
					}())
				}))
			})}))}
		}
	}
	{
		if _dollar_m_0.Type == 9 && _dollar_m_0.IntVal == 2375191994 {
			__local_var_1_1 := (*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0
			__fcap_2 := __local_var_1_1.P_f
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(_dollar_arg1_2 gopurs_runtime.Value) gopurs_runtime.Value {
				__native_fn_5 := func(_dollar_arg2_3 GRec_Main_1804489954) gopurs_runtime.Value {
					__callback_fn_3 := _dollar_arg1_2
					__callback_arg_4 := GRec_Main_4059914238{GRec_Main_3065610408{gopurs_runtime.IntAdd(_dollar_arg2_3.P_a, int64(1))}}
					return func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_4)
						}
						return gopurs_runtime.Apply(__callback_fn_3, func() gopurs_runtime.Value {
							orig := __callback_arg_4
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, func() gopurs_runtime.Value {
								orig := orig.P_a
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_value))
							}())
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_3))
				}
				return gopurs_runtime.Apply(__fcap_2, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_arg2_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return __native_fn_5(func() struct {
						P_a int64
					} {
						orig := _dollar_arg2_3
						_ = orig
						clone := struct {
							P_a int64
						}{}
						if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
							recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
							if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "a" {
								clone.P_a = recordProjection_data.V0.IntVal
								return clone
							}
						}
						clone.P_a = gopurs_runtime.RecordGet(orig, "a").IntVal
						return clone
					}())
				}), __native_fn_5))
			})}}))}
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}

func Rebox_Main_2327969801_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_3065610408]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("a")
