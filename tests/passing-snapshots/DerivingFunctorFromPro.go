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

type GRec_Main_323473849 = struct {
	P_a gopurs_runtime.Value
}

type GRec_Main_4059914238 = struct {
	P_a GRec_Main_3065610408
}

var cache_Main__dollar_cse_6 gopurs_runtime.Value
var once_Main__dollar_cse_6 sync.Once

func Get_Main__dollar_cse_6() gopurs_runtime.Value {
	once_Main__dollar_cse_6.Do(func() {
		cache_Main__dollar_cse_6 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
		})})))})
	})
	return cache_Main__dollar_cse_6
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

var cache_Main_derived_Functor_19 gopurs_runtime.Value
var once_Main_derived_Functor_19 sync.Once

func Get_Main_derived_Functor_19() gopurs_runtime.Value {
	once_Main_derived_Functor_19.Do(func() {
		cache_Main_derived_Functor_19 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t8 gopurs_runtime.Value
			{
				if _dollar_m_1.Type == 9 && _dollar_m_1.IntVal == 3720114489 {
					__t8 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_arg0_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0, gopurs_runtime.Func(func(_dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
							arrayIntrinsic_arg_0 := _dollar_f_0
							_ = arrayIntrinsic_arg_0
							arrayIntrinsic_arg_1 := _dollar_arg1_3
							_ = arrayIntrinsic_arg_1
							return gopurs_runtime.Apply(_dollar_arg0_2, gopurs_runtime.Array(func() []gopurs_runtime.Value {
								arr_val_arrayMap8 := arrayIntrinsic_arg_1
								_ = arr_val_arrayMap8
								arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
								arr_go_arrayMap8 := gopurs_runtime.ArrayValues(arr_val_arrayMap8)
								_ = arr_go_arrayMap8
								res_go_arrayMap8 := make([]gopurs_runtime.Value, len(arr_go_arrayMap8))
								for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
									res_go_arrayMap8[i_arrayMap8] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap8)
								}
								return res_go_arrayMap8
							}()))
						}))
					})}))}
					goto end_branch_8
				}
			}
			{
				if _dollar_m_1.Type == 9 && _dollar_m_1.IntVal == 2375191994 {
					__local_var_2_2 := (*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0
					__fcap_3 := __local_var_2_2.P_f
					__t8 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(_dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(__fcap_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_arg2_4 gopurs_runtime.Value) gopurs_runtime.Value {
							__callback_fn_4 := _dollar_arg1_3
							__callback_arg_5 := GRec_Main_323473849{gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.RecordGet(_dollar_arg2_4, "a"))}
							return func(__native_callback func(GRec_Main_323473849) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
								if __native_callback_ok {
									return __native_callback(__callback_arg_5)
								}
								return gopurs_runtime.Apply(__callback_fn_4, func() gopurs_runtime.Value {
									orig := __callback_arg_5
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_a)
								}())
							}(gopurs_runtime.FunctionData[func(GRec_Main_323473849) gopurs_runtime.Value](__callback_fn_4))
						}), func(_dollar_arg2_4 GRec_Main_323473849) gopurs_runtime.Value {
							__callback_fn_6 := _dollar_arg1_3
							__callback_arg_7 := GRec_Main_323473849{gopurs_runtime.Apply(_dollar_f_0, _dollar_arg2_4.P_a)}
							return func(__native_callback func(GRec_Main_323473849) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
								if __native_callback_ok {
									return __native_callback(__callback_arg_7)
								}
								return gopurs_runtime.Apply(__callback_fn_6, func() gopurs_runtime.Value {
									orig := __callback_arg_7
									_ = orig
									return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_a)
								}())
							}(gopurs_runtime.FunctionData[func(GRec_Main_323473849) gopurs_runtime.Value](__callback_fn_6))
						}))
					})}}))}
					goto end_branch_8
				}
			}
			{
				__t8 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_8:
			return __t8
		})}))}
	})
	return cache_Main_derived_Functor_19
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
		__ffi_effect_arg_4 := "map - nested function arguments"
		__local_var_2_5 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_2, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}))
		})}))})
		__ffi_effect_arg_7 := (__local_var_2_5.Type == 9 && __local_var_2_5.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_2_5.UnsafePtr).V0, gopurs_runtime.Func(func(xs_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t6 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, xs_3, func() gopurs_runtime.Value {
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
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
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
		__local_var_3_10 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(consume_3 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_11 := consume_3
			__callback_arg_12 := GRec_Main_1804489954{n_1_1.IntVal}
			return func(__native_callback func(GRec_Main_1804489954) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_12)
				}
				return gopurs_runtime.Apply(__callback_fn_11, func() gopurs_runtime.Value {
					orig := __callback_arg_12
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_a))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1804489954) gopurs_runtime.Value](__callback_fn_11))
		})}}))})
		__ffi_effect_arg_13 := (__local_var_3_10.Type == 9 && __local_var_3_10.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_3_10.UnsafePtr).V0.P_f, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_4, "a"), "value").IntVal, int64(2)))
		}), func(x_4 GRec_Main_4059914238) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(x_4.P_a.P_value, int64(2)))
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
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_2327969801_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3065610408]{1, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_4, "value").IntVal) == (gopurs_runtime.RecordGet(rb_5, "value").IntVal))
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
					arrayIntrinsic_arg_0 := func(n_3 int64) GRec_Main_3065610408 {
						return GRec_Main_3065610408{gopurs_runtime.IntAdd(n_3, int64(1))}
					}
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := _dollar_arg1_2
					_ = arrayIntrinsic_arg_1
					return gopurs_runtime.Apply(_dollar_arg0_1, func() gopurs_runtime.Value {
						arr := func() []struct {
							P_value int64
						} {
							arr_val_arrayMap6 := arrayIntrinsic_arg_1
							_ = arr_val_arrayMap6
							var res_go_arrayMap6 []struct {
								P_value int64
							}
							if arr_go_arrayMap6_i32, arr_go_arrayMap6_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok32 {
								res_go_arrayMap6 = make([]struct {
									P_value int64
								}, len(arr_go_arrayMap6_i32))
								for i_arrayMap6, v_arrayMap6_i32 := range arr_go_arrayMap6_i32 {
									v_arrayMap6 := int64(v_arrayMap6_i32)
									res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
								}
							} else {
								if arr_go_arrayMap6_i64, arr_go_arrayMap6_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok64 {
									res_go_arrayMap6 = make([]struct {
										P_value int64
									}, len(arr_go_arrayMap6_i64))
									for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6_i64 {
										res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
									}
								} else {
									arr_go_arrayMap6_box := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
									_ = arr_go_arrayMap6_box
									res_go_arrayMap6 = make([]struct {
										P_value int64
									}, len(arr_go_arrayMap6_box))
									for i_arrayMap6, v_arrayMap6_box := range arr_go_arrayMap6_box {
										v_arrayMap6 := v_arrayMap6_box.IntVal
										res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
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
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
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
			__local_var_1_2 := (*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0
			__fcap_3 := __local_var_1_2.P_f
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(_dollar_arg1_2 gopurs_runtime.Value) gopurs_runtime.Value {
				__native_fn_6 := func(_dollar_arg2_3 GRec_Main_1804489954) gopurs_runtime.Value {
					__callback_fn_4 := _dollar_arg1_2
					__callback_arg_5 := GRec_Main_4059914238{GRec_Main_3065610408{gopurs_runtime.IntAdd(_dollar_arg2_3.P_a, int64(1))}}
					return func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_5)
						}
						return gopurs_runtime.Apply(__callback_fn_4, func() gopurs_runtime.Value {
							orig := __callback_arg_5
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, func() gopurs_runtime.Value {
								orig := orig.P_a
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
							}())
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_4))
				}
				return gopurs_runtime.Apply(__fcap_3, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_arg2_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return __native_fn_6(func() struct {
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
				}), __native_fn_6))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("a")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("value")
