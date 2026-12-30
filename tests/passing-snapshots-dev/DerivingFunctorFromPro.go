package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, value0}))}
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
		__local_var_3_4 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_3, gopurs_runtime.IntArray([]int64{n_2_1.IntVal, gopurs_runtime.IntAdd(n_2_1.IntVal, int64(1))}))
		})}))})
		_unused21_3_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested function arguments", 31), gopurs_runtime.Bool((__local_var_3_4.Type == 9 && __local_var_3_4.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_3_4.UnsafePtr).V0, gopurs_runtime.Func(func(xs_4 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_5 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.StrWithCodeUnits("value", 5)
				})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), "eq"), xs_4, gopurs_runtime.Array2(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(8))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(9))))).IntVal) != (0) {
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
		_ = _unused21_3_3
		__local_var_4_7 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("f", gopurs_runtime.Func(func(consume_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_4, gopurs_runtime.RecordDict1("a", n_2_1))
		}))}))})
		_unused40_4_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested record function arguments", 38), gopurs_runtime.Bool((__local_var_4_7.Type == 9 && __local_var_4_7.IntVal == 2375191994) && ((gopurs_runtime.Apply(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "f")
		}((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_4_7.UnsafePtr).V0), gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(gopurs_runtime.IntMulGuardedLeft(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_5, "a"), "value").IntVal, int64(2), (int64(1))<<(52)))
		})).IntVal) == (int64(16)))), gopurs_runtime.Value{})
		_ = _unused40_4_6
		__ffi_effect_arg_9 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
	})
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

func Call_Main_adapt(_dollar_m_0 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if _dollar_m_0.Type == 9 && _dollar_m_0.IntVal == 3720114489 {
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0, gopurs_runtime.Func(func(_dollar_arg1_2 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_arg0_1, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap6 := _dollar_arg1_2
						_ = arr_val_arrayMap6
						var res_go_arrayMap6 []gopurs_runtime.Value
						if arr_go_arrayMap6_u8, arr_go_arrayMap6_ok8 := gopurs_runtime.BorrowByteSlice(arr_val_arrayMap6); arr_go_arrayMap6_ok8 {
							res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_u8))
							for i_arrayMap6, v_arrayMap6_u8 := range arr_go_arrayMap6_u8 {
								v_arrayMap6 := int64(v_arrayMap6_u8)
								_ = v_arrayMap6
								res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(v_arrayMap6, int64(1))))
							}
						} else {
							if arr_go_arrayMap6_i32, arr_go_arrayMap6_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok32 {
								res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_i32))
								for i_arrayMap6, v_arrayMap6_i32 := range arr_go_arrayMap6_i32 {
									v_arrayMap6 := int64(v_arrayMap6_i32)
									_ = v_arrayMap6
									res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(v_arrayMap6, int64(1))))
								}
							} else {
								if arr_go_arrayMap6_i64, arr_go_arrayMap6_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok64 {
									res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_i64))
									for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6_i64 {
										_ = v_arrayMap6
										res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(v_arrayMap6, int64(1))))
									}
								} else {
									arr_go_arrayMap6_box := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
									_ = arr_go_arrayMap6_box
									res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_box))
									for i_arrayMap6, v_arrayMap6_box := range arr_go_arrayMap6_box {
										v_arrayMap6 := v_arrayMap6_box.IntVal
										_ = v_arrayMap6
										res_go_arrayMap6[i_arrayMap6] = gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(v_arrayMap6, int64(1))))
									}
								}
							}
						}
						return res_go_arrayMap6
					}()))
				}))
			})}))}
		}
	}
	{
		if _dollar_m_0.Type == 9 && _dollar_m_0.IntVal == 2375191994 {
			__local_var_1_1 := (*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("f", gopurs_runtime.Func(func(_dollar_arg1_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_1, "f"), gopurs_runtime.Func(func(_dollar_arg2_3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply(_dollar_arg1_2, gopurs_runtime.RecordDict1("a", gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(_dollar_arg2_3, "a").IntVal, int64(1))))))
				}))
			}))}))}
		}
	}
	{
		return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys1 = gopurs_runtime.InternRecordKeys1("f")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys1 {
	return cache___gopurs_record_keys_Main_0
}
