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

func Get_Main_lcmap() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a2b_0_box gopurs_runtime.Value, b2c_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_lcmap(a2b_0_box, b2c_1_box, x_2_box))
	})
}

func Get_Main_lcmap1() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a2b_0_box gopurs_runtime.Value, b2c_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_lcmap1(a2b_0_box, b2c_1_box, gopurs_runtime.ArrayValues(x_2_box)))
	})
}

func Get_Main_go__map() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_lcmap2() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a2b_0_box gopurs_runtime.Value, b2c_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_lcmap2(a2b_0_box, b2c_1_box, x_2_box))
	})
}

func Get_Main_lcmap3() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a2b_0_box gopurs_runtime.Value, b2c_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_lcmap3(a2b_0_box, b2c_1_box, func() struct {
			P_a gopurs_runtime.Value
		} {
			orig := x_2_box
			_ = orig
			clone := struct {
				P_a gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "a" {
					clone.P_a = recordProjection_data.V0
					return clone
				}
			}
			clone.P_a = gopurs_runtime.RecordGet(orig, "a")
			return clone
		}()))
	})
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_eq1 gopurs_runtime.Value
var once_Main_eq1 sync.Once

func Get_Main_eq1() gopurs_runtime.Value {
	once_Main_eq1.Do(func() {
		cache_Main_eq1 = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0
	})
	return cache_Main_eq1
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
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
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_1_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), f_0)
			_ = __local_var_1_0
			return gopurs_runtime.Func(func(m_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if m_2.Type == 9 && m_2.IntVal == 3720114489 {
						__t1 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply(x_3, gopurs_runtime.Apply(__local_var_1_0, x_4))
							}))
						})}))}
						goto end_branch_1
					}
				}
				{
					if m_2.Type == 9 && m_2.IntVal == 2375191994 {
						__t1 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, func() GRec_Main_3044906718 {
							clone := (*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0
							clone.P_f = gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
								return gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_f, gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.Apply(x_3, gopurs_runtime.RecordUpdate1(x_4, "a", gopurs_runtime.Apply(f_0, gopurs_runtime.RecordGet(x_4, "a"))))
								}))
							})
							return clone
						}()}))}
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})
		})}))}
	})
	return cache_Main_functorTest
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()).V0, gopurs_runtime.Func(func(n_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(gopurs_runtime.IntAdd(n_0.IntVal, int64(1))))
		}))
	})
	return cache_Main_adapt
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		v_2_4 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_2, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}))
		})}))})
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - nested function arguments", 31), gopurs_runtime.Bool((v_2_4.Type == 9 && v_2_4.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(v_2_4.UnsafePtr).V0, gopurs_runtime.Func(func(xs_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()).V0, xs_3, func() gopurs_runtime.Value {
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
		_ = _dollar___unused_2_3
		v_3_7 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, GRec_Main_3044906718{gopurs_runtime.Func(func(consume_3 gopurs_runtime.Value) gopurs_runtime.Value {
			__callback_fn_8 := consume_3
			__callback_arg_9 := GRec_Main_1804489954{n_1_1.IntVal}
			return func(__native_callback func(GRec_Main_1804489954) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_9)
				}
				return gopurs_runtime.Apply(__callback_fn_8, func() gopurs_runtime.Value {
					orig := __callback_arg_9
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_a))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_1804489954) gopurs_runtime.Value](__callback_fn_8))
		})}}))})
		_dollar___unused_3_6 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("map - nested record function arguments", 38), gopurs_runtime.Bool((v_3_7.Type == 9 && v_3_7.IntVal == 2375191994) && ((gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value])(v_3_7.UnsafePtr).V0.P_f, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_4, "a"), "value").IntVal, int64(2)))
		}), func(x_4 struct {
			P_a struct {
				P_value int64
			}
		}) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(x_4.P_a.P_value, int64(2)))
		})).IntVal) == (int64(16)))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Func2(func(ra_4 gopurs_runtime.Value, rb_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_4, "value").IntVal) == (gopurs_runtime.RecordGet(rb_5, "value").IntVal))
		})))
	})
	return cache_Main___cached_dict_1
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 GRec_Main_3044906718
}

func Call_Main_lcmap(a2b_0 gopurs_runtime.Value, b2c_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(b2c_1, gopurs_runtime.Apply(a2b_0, x_2)).IntVal
}

func Call_Main_lcmap1(a2b_0 gopurs_runtime.Value, b2c_1 gopurs_runtime.Value, x_2 []gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(b2c_1, gopurs_runtime.Apply(a2b_0, gopurs_runtime.Array(x_2))).IntVal
}

func Call_Main_lcmap2(a2b_0 gopurs_runtime.Value, b2c_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(b2c_1, gopurs_runtime.Apply(a2b_0, x_2)).IntVal
}

func Call_Main_lcmap3(a2b_0 gopurs_runtime.Value, b2c_1 gopurs_runtime.Value, x_2 struct {
	P_a gopurs_runtime.Value
}) int64 {
	return gopurs_runtime.Apply(b2c_1, gopurs_runtime.Apply(a2b_0, func() gopurs_runtime.Value {
		orig := x_2
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
	}())).IntVal
}

func Call_Main_Test1__525027919(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_Test2__3611333742(__eta_norm_0_0 GRec_Main_3044906718) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("a")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("eq")
