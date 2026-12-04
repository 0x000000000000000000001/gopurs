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

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
		})))
	})
	return cache_Main_eqArray
}

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Test1__525027919() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Test1__525027919)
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

func Get_Main_Test2__3611333742() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test2__3611333742(func() struct {
			P_f gopurs_runtime.Value
		} {
			orig := __eta_norm_0_0_box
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
		}())
	})
}

var cache_Main_functorTest gopurs_runtime.Value
var once_Main_functorTest sync.Once

func Get_Main_functorTest() gopurs_runtime.Value {
	once_Main_functorTest.Do(func() {
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t2 gopurs_runtime.Value
			{
				if m_1.Type == 9 && m_1.IntVal == 3720114489 {
					__t2 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(m_1.UnsafePtr).V0, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
							arrayIntrinsic_arg_0 := f_0
							_ = arrayIntrinsic_arg_0
							arrayIntrinsic_arg_1 := x_3
							_ = arrayIntrinsic_arg_1
							return gopurs_runtime.Apply(x_2, gopurs_runtime.Array(func() []gopurs_runtime.Value {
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
					goto end_branch_2
				}
			}
			{
				if m_1.Type == 9 && m_1.IntVal == 2375191994 {
					__t2 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, func() GRec_Main_3044906718 {
						clone := (*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0
						clone.P_f = gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_f, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(x_2, gopurs_runtime.RecordUpdate1(x_3, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(x_3, "a"))))
							}))
						})
						return clone
					}()}))}
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_2:
			return __t2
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__local_var_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		v_2_3 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_2, gopurs_runtime.IntArray([]int64{__local_var_1_1.IntVal, gopurs_runtime.IntAdd(__local_var_1_1.IntVal, int64(1))}))
		})}))})
		__local_var_3_4 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - nested function arguments", 31), gopurs_runtime.Bool((v_2_3.Type == 9 && v_2_3.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(v_2_3.UnsafePtr).V0, gopurs_runtime.Func(func(xs_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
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
		_ = __local_var_3_4
		v_4_6 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(consume_4 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_7 := consume_4
			__callback_arg_8 := GRec_Main_1804489954{__local_var_1_1.IntVal}
			return func(__native_callback func(GRec_Main_1804489954) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_8)
				}
				return gopurs_runtime.Apply(__callback_fn_7, func() gopurs_runtime.Value {
					orig := __callback_arg_8
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_a))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1804489954) gopurs_runtime.Value](__callback_fn_7))
		})}}))})
		__local_var_5_9 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - nested record function arguments", 38), gopurs_runtime.Bool((v_4_6.Type == 9 && v_4_6.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(v_4_6.UnsafePtr).V0.P_f, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_5, "a"), "value").IntVal, int64(2)))
		}), func(x_5 struct {
			P_a GRec_Main_3065610408
		}) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(x_5.P_a.P_value, int64(2)))
		})).IntVal) == (int64(16)))), gopurs_runtime.Value{})
		_ = __local_var_5_9
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_4, "value").IntVal) == (gopurs_runtime.RecordGet(rb_5, "value").IntVal))
		})))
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

func Call_Main_Test1__525027919(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_Test2__3611333742(__eta_norm_0_0 GRec_Main_3044906718) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_adapt(m_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t2 gopurs_runtime.Value
	{
		if m_0.Type == 9 && m_0.IntVal == 3720114489 {
			__t2 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(m_0.UnsafePtr).V0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
					arrayIntrinsic_arg_0 := func(n_3 gopurs_runtime.Value) GRec_Main_3065610408 {
						return GRec_Main_3065610408{gopurs_runtime.IntAdd(n_3.IntVal, int64(1))}
					}
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := x_2
					_ = arrayIntrinsic_arg_1
					return gopurs_runtime.Apply(x_1, gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
						arr := func() []struct {
							P_value int64
						} {
							arr_val_arrayMap6 := arrayIntrinsic_arg_1
							_ = arr_val_arrayMap6
							arr_go_arrayMap6 := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
							_ = arr_go_arrayMap6
							res_go_arrayMap6 := make([]struct {
								P_value int64
							}, len(arr_go_arrayMap6))
							for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
								res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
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
					}())))
				}))
			})}))}
			goto end_branch_2
		}
	}
	{
		if m_0.Type == 9 && m_0.IntVal == 2375191994 {
			__t2 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, func() GRec_Main_3044906718 {
				clone := (*Constructor_Main_Test2[gopurs_runtime.Value])(m_0.UnsafePtr).V0
				clone.P_f = gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(m_0.UnsafePtr).V0.P_f, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(x_1, gopurs_runtime.RecordUpdate1(x_2, "a", func() gopurs_runtime.Value {
							orig := struct {
								P_value int64
							}{gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(x_2, "a").IntVal, int64(1))}
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
						}()))
					}))
				})
				return clone
			}()}))}
			goto end_branch_2
		}
	}
	{
		__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_2:
	return __t2
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("eq")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("a")
