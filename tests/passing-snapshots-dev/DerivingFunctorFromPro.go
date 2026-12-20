package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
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

var cache_Main_derived_Functor_19 gopurs_runtime.Value
var once_Main_derived_Functor_19 sync.Once

func Get_Main_derived_Functor_19() gopurs_runtime.Value {
	once_Main_derived_Functor_19.Do(func() {
		cache_Main_derived_Functor_19 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if _dollar_m_1.Type == 9 && _dollar_m_1.IntVal == 3720114489 {
					__t3 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_arg0_2 gopurs_runtime.Value) gopurs_runtime.Value {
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
					goto end_branch_3
				}
			}
			{
				if _dollar_m_1.Type == 9 && _dollar_m_1.IntVal == 2375191994 {
					__local_var_2_2 := (*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0
					__t3 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("f", gopurs_runtime.Func(func(_dollar_arg1_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_2_2, "f"), gopurs_runtime.Func(func(_dollar_arg2_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(_dollar_arg1_3, gopurs_runtime.RecordDict1("a", gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.RecordGet(_dollar_arg2_4, "a"))))
						}))
					}))}))}
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return __t3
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
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		__local_var_2_4 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(consume_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_2, gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))}))
		})}))})
		_unused21_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested function arguments", 31), gopurs_runtime.Bool((__local_var_2_4.Type == 9 && __local_var_2_4.IntVal == 3720114489) && ((gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_2_4.UnsafePtr).V0, gopurs_runtime.Func(func(xs_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_4 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.StrWithCodeUnits("value", 5)
				})}))}, gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))), "eq"), xs_3, gopurs_runtime.Array2(gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(8))), gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(int64(9))))).IntVal) != (0) {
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
		_ = _unused21_2_3
		__local_var_3_7 := Call_Main_adapt(gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("f", gopurs_runtime.Func(func(consume_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(consume_3, gopurs_runtime.RecordDict1("a", n_1_1))
		}))}))})
		_unused40_3_6 := gopurs_runtime.Apply3(Get_Test_Assert_assert_prime_(), gopurs_runtime.StrWithCodeUnits("map - nested record function arguments", 38), gopurs_runtime.Bool((__local_var_3_7.Type == 9 && __local_var_3_7.IntVal == 2375191994) && ((gopurs_runtime.Apply(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "f")
		}((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_3_7.UnsafePtr).V0), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedLeft) + ((int64(1)) << (52)))) <= ((uint64(2)) << (52)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_4, "a"), "value").IntVal, int64(2)))
		})).IntVal) == (int64(16)))), gopurs_runtime.Value{})
		_ = _unused40_3_6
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
					arrayIntrinsic_arg_0 := func(n_3 int64) gopurs_runtime.Value {
						return gopurs_runtime.RecordDict1("value", gopurs_runtime.Int(gopurs_runtime.IntAdd(n_3, int64(1))))
					}
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := _dollar_arg1_2
					_ = arrayIntrinsic_arg_1
					return gopurs_runtime.Apply(_dollar_arg0_1, gopurs_runtime.Array(func() []gopurs_runtime.Value {
						arr_val_arrayMap6 := arrayIntrinsic_arg_1
						_ = arr_val_arrayMap6
						var res_go_arrayMap6 []gopurs_runtime.Value
						if arr_go_arrayMap6_i32, arr_go_arrayMap6_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok32 {
							res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_i32))
							for i_arrayMap6, v_arrayMap6_i32 := range arr_go_arrayMap6_i32 {
								v_arrayMap6 := int64(v_arrayMap6_i32)
								res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
							}
						} else {
							if arr_go_arrayMap6_i64, arr_go_arrayMap6_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok64 {
								res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_i64))
								for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6_i64 {
									res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
								}
							} else {
								arr_go_arrayMap6_box := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
								_ = arr_go_arrayMap6_box
								res_go_arrayMap6 = make([]gopurs_runtime.Value, len(arr_go_arrayMap6_box))
								for i_arrayMap6, v_arrayMap6_box := range arr_go_arrayMap6_box {
									v_arrayMap6 := v_arrayMap6_box.IntVal
									res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_0(v_arrayMap6)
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
			__local_var_1_2 := (*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_0.UnsafePtr).V0
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, gopurs_runtime.RecordDict1("f", gopurs_runtime.Func(func(_dollar_arg1_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_1_2, "f"), gopurs_runtime.Func(func(_dollar_arg2_3 gopurs_runtime.Value) gopurs_runtime.Value {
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
