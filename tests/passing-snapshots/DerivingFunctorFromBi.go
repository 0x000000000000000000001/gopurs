package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2735668404 = struct {
	P_x *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]
	P_y *Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]
}

type GRec_Main_2885849030 = struct {
	P_a string
}

type GRec_Main_323473849 = struct {
	P_a gopurs_runtime.Value
}

type GRec_Main_3624936159 = struct {
	P_a []gopurs_runtime.Value
}

type GRec_Main_840511117 = struct {
	P_x *Constructor_Data_Tuple_Tuple[GRec_Main_2885849030, int64]
	P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value0))}))}
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value0))}))}
	})
}

func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(value0)}))}
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(name_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value, expected_2_box gopurs_runtime.Value, mapped_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(name_0_box.StrVal(), value_1_box, gopurs_runtime.UnboxIntArray(expected_2_box), mapped_3_box)
	})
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
		_unused18_3_3 := Exec_Main_check("left argument", gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, n_2_1, int64(42)})}))}, []int64{int64(7)}, gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.StrWithCodeUnits("7", 1), int64(42)})}))})
		_ = _unused18_3_3
		_unused33_4_4 := Exec_Main_check("both arguments", gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, func(_ca_src []int64) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
			}
			return _ca_out
		}([]int64{n_2_1.IntVal, gopurs_runtime.IntAdd(n_2_1.IntVal, int64(1))}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_2_1.IntVal, int64(2)))})}))}, []int64{int64(7), int64(8), int64(9)}, gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{"7", "8"}), gopurs_runtime.StrWithCodeUnits("9", 1)})}))})
		_ = _unused33_4_4
		_unused53_5_5 := Exec_Main_check("nested records", gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{n_2_1}, int64(42)}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{func(_ca_src []int64) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Int(_ca_v)
			}
			return _ca_out
		}([]int64{gopurs_runtime.IntAdd(n_2_1.IntVal, int64(1)), gopurs_runtime.IntAdd(n_2_1.IntVal, int64(2))})}, GRec_Main_323473849{gopurs_runtime.Int(gopurs_runtime.IntAdd(n_2_1.IntVal, int64(3)))}})}}))}, []int64{int64(7), int64(8), int64(9), int64(10)}, gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{gopurs_runtime.StrWithCodeUnits("7", 1)}, int64(42)}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{func(_ca_src []string) []gopurs_runtime.Value {
			_ca_out := make([]gopurs_runtime.Value, len(_ca_src))
			for _ca_i, _ca_v := range _ca_src {
				_ca_out[_ca_i] = gopurs_runtime.Str(_ca_v)
			}
			return _ca_out
		}([]string{"8", "9"})}, GRec_Main_323473849{gopurs_runtime.StrWithCodeUnits("10", 2)}})}}))})
		_ = _unused53_5_5
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_2
}

type Constructor_Main_Test1[T_a any] struct {
	Rc uint32
	V0 *Constructor_Data_Tuple_Tuple[T_a, int64]
}

type Constructor_Main_Test2[T_a any] struct {
	Rc uint32
	V0 *Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, T_a]
}

type Constructor_Main_Test3[T_a any] struct {
	Rc uint32
	V0 struct {
		P_x *Constructor_Data_Tuple_Tuple[struct {
			P_a T_a
		}, int64]
		P_y *Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, struct {
			P_a T_a
		}]
	}
}

func Exec_Main_check(name_0 string, value_1 gopurs_runtime.Value, expected_2 []int64, mapped_3 gopurs_runtime.Value) gopurs_runtime.Value {
	__ffi_effect_arg_1 := gopurs_runtime.ConcatString(name_0, " - map")
	_ = __ffi_effect_arg_1
	var _dollar_cse_2_4_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
	_ = _dollar_cse_2_4_2
	var __t10 bool
	if value_1.Type == 9 {
		switch value_1.IntVal {
		case 3720114489:
			__t10 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((Data_Show_ShowIntImpl(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal)) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
			goto end_branch_10
		case 2375191994:
			var __t_and_5 bool = false
			if mapped_3.Type == 9 && mapped_3.IntVal == 2375191994 {
				arrayIntrinsic_arg_3 := Get_Data_Show_showIntImpl()
				_ = arrayIntrinsic_arg_3
				arrayIntrinsic_arg_4 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				_ = arrayIntrinsic_arg_4
				__t_and_5 = ((gopurs_runtime.Apply2(_dollar_cse_2_4_2.V0, gopurs_runtime.StringArray(func() []string {
					arr_val_arrayMap6 := arrayIntrinsic_arg_4
					_ = arr_val_arrayMap6
					arr_go_arrayMap6 := arr_val_arrayMap6
					_ = arr_go_arrayMap6
					res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
					for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
						res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6)
					}
					return res_go_arrayMap6
				}()), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((Data_Show_ShowIntImpl(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal)) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal()))
			}
			__t10 = __t_and_5
			goto end_branch_10
		case 227416251:
			var __t_and_9 bool = false
			if mapped_3.Type == 9 && mapped_3.IntVal == 227416251 {
				var __t_and_8 bool = false
				if ((Data_Show_ShowIntImpl(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal)) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1)) {
					arrayIntrinsic_arg_6 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_6
					arrayIntrinsic_arg_7 := func(_ca_src []gopurs_runtime.Value) []int64 {
						_ca_out := make([]int64, len(_ca_src))
						for _ca_i, _ca_v := range _ca_src {
							_ca_out[_ca_i] = _ca_v.IntVal
						}
						return _ca_out
					}(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
					_ = arrayIntrinsic_arg_7
					__t_and_8 = ((gopurs_runtime.Apply2(_dollar_cse_2_4_2.V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_7
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7)
						}
						return res_go_arrayMap7
					}()), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((Data_Show_ShowIntImpl(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal)) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal()))
				}
				__t_and_9 = __t_and_8
			}
			__t10 = __t_and_9
			goto end_branch_10
		}
	}
	{
		__t10 = gopurs_runtime.Fail[bool]("Failed pattern match")
	}
end_branch_10:
	__ffi_effect_arg_11 := __t10
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_1, __ffi_effect_arg_11)
	__ffi_effect_arg_13 := gopurs_runtime.ConcatString(name_0, " - foldl")
	_ = __ffi_effect_arg_13
	var __t28 []int64
	if value_1.Type == 9 {
		switch value_1.IntVal {
		case 3720114489:
			__t28 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
			goto end_branch_28
		case 2375191994:
			concatArr_arg_18 := func() []int64 {
				arr_val_fl_14 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				_ = arr_val_fl_14
				res_go_fl_14 := []int64{}
				arr_go_fl_14 := arr_val_fl_14
				_ = arr_go_fl_14
				for _, v_fl_14 := range arr_go_fl_14 {
					acc_fl_14 := res_go_fl_14
					_ = acc_fl_14
					_ = v_fl_14
					concatArr_arg_15 := acc_fl_14
					concatArr_arg_16 := []int64{v_fl_14}
					res_go_fl_14 = func() []int64 {
						concatNat_l_17 := concatArr_arg_15
						concatNat_r_17 := concatArr_arg_16
						if len(concatNat_l_17) == 0 {
							return concatNat_r_17
						}
						if len(concatNat_r_17) == 0 {
							return concatNat_l_17
						}
						concatNat_out_17 := make([]int64, len(concatNat_l_17)+len(concatNat_r_17))
						copy(concatNat_out_17, concatNat_l_17)
						copy(concatNat_out_17[len(concatNat_l_17):], concatNat_r_17)
						return concatNat_out_17
					}()
				}
				return res_go_fl_14
			}()
			concatArr_arg_19 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
			__t28 = func() []int64 {
				concatNat_l_20 := concatArr_arg_18
				concatNat_r_20 := concatArr_arg_19
				if len(concatNat_l_20) == 0 {
					return concatNat_r_20
				}
				if len(concatNat_r_20) == 0 {
					return concatNat_l_20
				}
				concatNat_out_20 := make([]int64, len(concatNat_l_20)+len(concatNat_r_20))
				copy(concatNat_out_20, concatNat_l_20)
				copy(concatNat_out_20[len(concatNat_l_20):], concatNat_r_20)
				return concatNat_out_20
			}()
			goto end_branch_28
		case 227416251:
			concatArr_arg_25 := func() []int64 {
				arr_val_fl_21 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
				_ = arr_val_fl_21
				res_go_fl_21 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
				arr_go_fl_21 := arr_val_fl_21
				_ = arr_go_fl_21
				for _, v_fl_21 := range arr_go_fl_21 {
					acc_fl_21 := res_go_fl_21
					_ = acc_fl_21
					_ = v_fl_21
					concatArr_arg_22 := acc_fl_21
					concatArr_arg_23 := []int64{v_fl_21}
					res_go_fl_21 = func() []int64 {
						concatNat_l_24 := concatArr_arg_22
						concatNat_r_24 := concatArr_arg_23
						if len(concatNat_l_24) == 0 {
							return concatNat_r_24
						}
						if len(concatNat_r_24) == 0 {
							return concatNat_l_24
						}
						concatNat_out_24 := make([]int64, len(concatNat_l_24)+len(concatNat_r_24))
						copy(concatNat_out_24, concatNat_l_24)
						copy(concatNat_out_24[len(concatNat_l_24):], concatNat_r_24)
						return concatNat_out_24
					}()
				}
				return res_go_fl_21
			}()
			concatArr_arg_26 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
			__t28 = func() []int64 {
				concatNat_l_27 := concatArr_arg_25
				concatNat_r_27 := concatArr_arg_26
				if len(concatNat_l_27) == 0 {
					return concatNat_r_27
				}
				if len(concatNat_r_27) == 0 {
					return concatNat_l_27
				}
				concatNat_out_27 := make([]int64, len(concatNat_l_27)+len(concatNat_r_27))
				copy(concatNat_out_27, concatNat_l_27)
				copy(concatNat_out_27[len(concatNat_l_27):], concatNat_r_27)
				return concatNat_out_27
			}()
			goto end_branch_28
		}
	}
	{
		__t28 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
	}
end_branch_28:
	arrayEq_arg_29 := __t28
	_ = arrayEq_arg_29
	arrayEq_arg_30 := expected_2
	_ = arrayEq_arg_30
	__ffi_effect_arg_31 := func() bool {
		arrayEq_leftValue := arrayEq_arg_29
		arrayEq_rightValue := arrayEq_arg_30
		arrayEq_left_31 := arrayEq_leftValue
		_ = arrayEq_left_31
		arrayEq_right_31 := arrayEq_rightValue
		_ = arrayEq_right_31
		return gopurs_runtime.EqualIntArray(arrayEq_left_31, arrayEq_right_31)
		return true
	}()
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_13, __ffi_effect_arg_31)
	__ffi_effect_arg_33 := gopurs_runtime.ConcatString(name_0, " - foldr")
	_ = __ffi_effect_arg_33
	var __t45 []int64
	if value_1.Type == 9 {
		switch value_1.IntVal {
		case 3720114489:
			__t45 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
			goto end_branch_45
		case 2375191994:
			__t45 = func() []int64 {
				arr_val_fr_34 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				_ = arr_val_fr_34
				res_go_fr_34 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
				arr_go_fr_34 := arr_val_fr_34
				_ = arr_go_fr_34
				for i_fr_34 := len(arr_go_fr_34) - 1; i_fr_34 >= 0; i_fr_34-- {
					acc_fr_34 := res_go_fr_34
					_ = acc_fr_34
					v_fr_34 := arr_go_fr_34[i_fr_34]
					_ = v_fr_34
					concatArr_arg_35 := []int64{v_fr_34}
					concatArr_arg_36 := acc_fr_34
					res_go_fr_34 = func() []int64 {
						concatNat_l_37 := concatArr_arg_35
						concatNat_r_37 := concatArr_arg_36
						if len(concatNat_l_37) == 0 {
							return concatNat_r_37
						}
						if len(concatNat_r_37) == 0 {
							return concatNat_l_37
						}
						concatNat_out_37 := make([]int64, len(concatNat_l_37)+len(concatNat_r_37))
						copy(concatNat_out_37, concatNat_l_37)
						copy(concatNat_out_37[len(concatNat_l_37):], concatNat_r_37)
						return concatNat_out_37
					}()
				}
				return res_go_fr_34
			}()
			goto end_branch_45
		case 227416251:
			concatArr_arg_38 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
			concatArr_arg_43 := func() []int64 {
				arr_val_fr_39 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
				_ = arr_val_fr_39
				res_go_fr_39 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
				arr_go_fr_39 := arr_val_fr_39
				_ = arr_go_fr_39
				for i_fr_39 := len(arr_go_fr_39) - 1; i_fr_39 >= 0; i_fr_39-- {
					acc_fr_39 := res_go_fr_39
					_ = acc_fr_39
					v_fr_39 := arr_go_fr_39[i_fr_39]
					_ = v_fr_39
					concatArr_arg_40 := []int64{v_fr_39}
					concatArr_arg_41 := acc_fr_39
					res_go_fr_39 = func() []int64 {
						concatNat_l_42 := concatArr_arg_40
						concatNat_r_42 := concatArr_arg_41
						if len(concatNat_l_42) == 0 {
							return concatNat_r_42
						}
						if len(concatNat_r_42) == 0 {
							return concatNat_l_42
						}
						concatNat_out_42 := make([]int64, len(concatNat_l_42)+len(concatNat_r_42))
						copy(concatNat_out_42, concatNat_l_42)
						copy(concatNat_out_42[len(concatNat_l_42):], concatNat_r_42)
						return concatNat_out_42
					}()
				}
				return res_go_fr_39
			}()
			__t45 = func() []int64 {
				concatNat_l_44 := concatArr_arg_38
				concatNat_r_44 := concatArr_arg_43
				if len(concatNat_l_44) == 0 {
					return concatNat_r_44
				}
				if len(concatNat_r_44) == 0 {
					return concatNat_l_44
				}
				concatNat_out_44 := make([]int64, len(concatNat_l_44)+len(concatNat_r_44))
				copy(concatNat_out_44, concatNat_l_44)
				copy(concatNat_out_44[len(concatNat_l_44):], concatNat_r_44)
				return concatNat_out_44
			}()
			goto end_branch_45
		}
	}
	{
		__t45 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
	}
end_branch_45:
	arrayEq_arg_46 := __t45
	_ = arrayEq_arg_46
	arrayEq_arg_47 := expected_2
	_ = arrayEq_arg_47
	__ffi_effect_arg_48 := func() bool {
		arrayEq_leftValue := arrayEq_arg_46
		arrayEq_rightValue := arrayEq_arg_47
		arrayEq_left_48 := arrayEq_leftValue
		_ = arrayEq_left_48
		arrayEq_right_48 := arrayEq_rightValue
		_ = arrayEq_right_48
		return gopurs_runtime.EqualIntArray(arrayEq_left_48, arrayEq_right_48)
		return true
	}()
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_33, __ffi_effect_arg_48)
	__ffi_effect_arg_50 := gopurs_runtime.ConcatString(name_0, " - foldMap")
	_ = __ffi_effect_arg_50
	var __t66 []int64
	if value_1.Type == 9 {
		switch value_1.IntVal {
		case 3720114489:
			__t66 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
			goto end_branch_66
		case 2375191994:
			concatArr_arg_55 := func() gopurs_runtime.Value {
				arr_val_fr_51 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				_ = arr_val_fr_51
				res_go_fr_51 := gopurs_runtime.Array(nil)
				arr_go_fr_51 := arr_val_fr_51
				_ = arr_go_fr_51
				for i_fr_51 := len(arr_go_fr_51) - 1; i_fr_51 >= 0; i_fr_51-- {
					acc_fr_51 := res_go_fr_51
					_ = acc_fr_51
					v_fr_51 := arr_go_fr_51[i_fr_51]
					_ = v_fr_51
					concatArr_arg_52 := []int64{v_fr_51}
					concatArr_arg_53 := acc_fr_51
					res_go_fr_51 = gopurs_runtime.IntArray(func() []int64 {
						concatNat_l_54 := concatArr_arg_52
						concatNat_r_54 := gopurs_runtime.BorrowIntArray(concatArr_arg_53)
						if len(concatNat_l_54) == 0 {
							return concatNat_r_54
						}
						if len(concatNat_r_54) == 0 {
							return concatNat_l_54
						}
						concatNat_out_54 := make([]int64, len(concatNat_l_54)+len(concatNat_r_54))
						copy(concatNat_out_54, concatNat_l_54)
						copy(concatNat_out_54[len(concatNat_l_54):], concatNat_r_54)
						return concatNat_out_54
					}())
				}
				return res_go_fr_51
			}()
			concatArr_arg_56 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
			__t66 = func() []int64 {
				concatNat_l_57 := gopurs_runtime.BorrowIntArray(concatArr_arg_55)
				concatNat_r_57 := concatArr_arg_56
				if len(concatNat_l_57) == 0 {
					return concatNat_r_57
				}
				if len(concatNat_r_57) == 0 {
					return concatNat_l_57
				}
				concatNat_out_57 := make([]int64, len(concatNat_l_57)+len(concatNat_r_57))
				copy(concatNat_out_57, concatNat_l_57)
				copy(concatNat_out_57[len(concatNat_l_57):], concatNat_r_57)
				return concatNat_out_57
			}()
			goto end_branch_66
		case 227416251:
			concatArr_arg_58 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
			concatArr_arg_63 := func() gopurs_runtime.Value {
				arr_val_fr_59 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
				_ = arr_val_fr_59
				res_go_fr_59 := gopurs_runtime.Array(nil)
				arr_go_fr_59 := arr_val_fr_59
				_ = arr_go_fr_59
				for i_fr_59 := len(arr_go_fr_59) - 1; i_fr_59 >= 0; i_fr_59-- {
					acc_fr_59 := res_go_fr_59
					_ = acc_fr_59
					v_fr_59 := arr_go_fr_59[i_fr_59]
					_ = v_fr_59
					concatArr_arg_60 := []int64{v_fr_59}
					concatArr_arg_61 := acc_fr_59
					res_go_fr_59 = gopurs_runtime.IntArray(func() []int64 {
						concatNat_l_62 := concatArr_arg_60
						concatNat_r_62 := gopurs_runtime.BorrowIntArray(concatArr_arg_61)
						if len(concatNat_l_62) == 0 {
							return concatNat_r_62
						}
						if len(concatNat_r_62) == 0 {
							return concatNat_l_62
						}
						concatNat_out_62 := make([]int64, len(concatNat_l_62)+len(concatNat_r_62))
						copy(concatNat_out_62, concatNat_l_62)
						copy(concatNat_out_62[len(concatNat_l_62):], concatNat_r_62)
						return concatNat_out_62
					}())
				}
				return res_go_fr_59
			}()
			concatArr_arg_64 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
			__t66 = func() []int64 {
				concatNat_p0_65 := concatArr_arg_58
				concatNat_p1_65 := gopurs_runtime.BorrowIntArray(concatArr_arg_63)
				concatNat_p2_65 := concatArr_arg_64
				concatNat_n_65 := ((len(concatNat_p0_65)) + (len(concatNat_p1_65))) + (len(concatNat_p2_65))
				_ = concatNat_n_65
				if concatNat_n_65 == 0 {
					return []int64{}
				}
				concatNat_out_65 := make([]int64, concatNat_n_65)
				concatNat_pos_65 := 0
				concatNat_pos_65 += copy(concatNat_out_65[concatNat_pos_65:], concatNat_p0_65)
				concatNat_pos_65 += copy(concatNat_out_65[concatNat_pos_65:], concatNat_p1_65)
				concatNat_pos_65 += copy(concatNat_out_65[concatNat_pos_65:], concatNat_p2_65)
				_ = concatNat_pos_65
				return concatNat_out_65
			}()
			goto end_branch_66
		}
	}
	{
		__t66 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
	}
end_branch_66:
	arrayEq_arg_67 := __t66
	_ = arrayEq_arg_67
	arrayEq_arg_68 := expected_2
	_ = arrayEq_arg_68
	__ffi_effect_arg_69 := func() bool {
		arrayEq_leftValue := arrayEq_arg_67
		arrayEq_rightValue := arrayEq_arg_68
		arrayEq_left_69 := arrayEq_leftValue
		_ = arrayEq_left_69
		arrayEq_right_69 := arrayEq_rightValue
		_ = arrayEq_right_69
		return gopurs_runtime.EqualIntArray(arrayEq_left_69, arrayEq_right_69)
		return true
	}()
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_69)
	seen_9_70 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
	var Call_local_Main_visit_10_71 func(int64) gopurs_runtime.Value = func(x_10 int64) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_12_72 := Data_Show_ShowIntImpl(x_10)
			refMod_ref_75 := seen_9_70
			refMod_st_75 := gopurs_runtime.AsEffectRef(refMod_ref_75)
			refMod_st_75.Mu.Lock()
			refMod_cur_75 := refMod_st_75.Val
			concatArr_arg_76 := refMod_cur_75
			concatArr_arg_77 := []int64{x_10}
			refMod_st_75.Val = gopurs_runtime.IntArray(func() []int64 {
				concatNat_l_78 := gopurs_runtime.BorrowIntArray(concatArr_arg_76)
				concatNat_r_78 := concatArr_arg_77
				if len(concatNat_l_78) == 0 {
					return concatNat_r_78
				}
				if len(concatNat_r_78) == 0 {
					return concatNat_l_78
				}
				concatNat_out_78 := make([]int64, len(concatNat_l_78)+len(concatNat_r_78))
				copy(concatNat_out_78, concatNat_l_78)
				copy(concatNat_out_78[len(concatNat_l_78):], concatNat_r_78)
				return concatNat_out_78
			}())
			refMod_val_75 := gopurs_runtime.Value{}
			_ = refMod_val_75
			refMod_st_75.Mu.Unlock()
			f_prime__13_73 := func(x_14 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_14
			}
			return gopurs_runtime.NormalizeStringValue(f_prime__13_73(gopurs_runtime.Str(__local_var_12_72)))
		})
	}
	_ = Call_local_Main_visit_10_71
	var visit_10_71 gopurs_runtime.Value
	_ = visit_10_71
	visit_10_71 = gopurs_runtime.Func(func(x_10_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_local_Main_visit_10_71(x_10_loop_val.IntVal)
	})
	var __t106 gopurs_runtime.Value
	if value_1.Type == 9 {
		switch value_1.IntVal {
		case 3720114489:
			a_prime__11_82 := gopurs_runtime.Apply(Call_local_Main_visit_10_71(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal), gopurs_runtime.Value{})
			__pctor_app_83_0 := a_prime__11_82
			f_prime__11_81 := gopurs_runtime.Func(func(__pa_83_900083 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_83_0, __pa_83_900083}))}
			})
			a_prime__11_80 := gopurs_runtime.Apply(f_prime__11_81, gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1))
			__t106 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_80))}))}
			goto end_branch_106
		case 2375191994:
			traverseEff_cb_87 := visit_10_71
			a_prime__11_86 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				traverseEff_src_87 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				traverseEff_out_87 := make([]gopurs_runtime.Value, len(traverseEff_src_87))
				for traverseEff_i_87, traverseEff_v_87 := range traverseEff_src_87 {
					_ = traverseEff_i_87
					traverseEff_out_87[traverseEff_i_87] = gopurs_runtime.Apply2(traverseEff_cb_87, gopurs_runtime.Int(traverseEff_v_87), gopurs_runtime.Value{})
				}
				return gopurs_runtime.Array(traverseEff_out_87)
			}(gopurs_runtime.Value{})
			__pctor_app_88_0 := a_prime__11_86
			f_prime__11_85 := gopurs_runtime.Func(func(__pa_88_900088 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_88_0, __pa_88_900088}))}
			})
			a_prime__12_89 := gopurs_runtime.Apply(Call_local_Main_visit_10_71(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal), gopurs_runtime.Value{})
			a_prime__11_84 := gopurs_runtime.Apply(f_prime__11_85, a_prime__12_89)
			__t106 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_84))}))}
			goto end_branch_106
		case 227416251:
			a_prime__11_95 := gopurs_runtime.Apply(Call_local_Main_visit_10_71(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal), gopurs_runtime.Value{})
			_ = a_prime__11_95
			a_prime__11_94 := func() gopurs_runtime.Value {
				orig := struct {
					P_a string
				}{a_prime__11_95.StrVal()}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_a))
			}()
			__pctor_app_96_0 := a_prime__11_94
			f_prime__11_93 := gopurs_runtime.Func(func(__pa_96_900096 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_96_0, __pa_96_900096}))}
			})
			a_prime__11_92 := gopurs_runtime.Apply(f_prime__11_93, gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1))
			__unboxed_fn_97 := func(_dollar_rt0_1_12 gopurs_runtime.Value) GRec_Main_840511117 {
				return GRec_Main_840511117{Rebox_Main_138441832_2270700122(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_92)), gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_rt0_1_12)}
			}
			f_prime__11_91 := gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt0_1_12 gopurs_runtime.Value) gopurs_runtime.Value {
				return BoxRec_Main_840511117(__unboxed_fn_97(_dollar_rt0_1_12))
			}), __unboxed_fn_97)
			traverseEff_cb_102 := visit_10_71
			a_prime__12_101 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				traverseEff_src_102 := func(_ca_src []gopurs_runtime.Value) []int64 {
					_ca_out := make([]int64, len(_ca_src))
					for _ca_i, _ca_v := range _ca_src {
						_ca_out[_ca_i] = _ca_v.IntVal
					}
					return _ca_out
				}(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
				traverseEff_out_102 := make([]gopurs_runtime.Value, len(traverseEff_src_102))
				for traverseEff_i_102, traverseEff_v_102 := range traverseEff_src_102 {
					_ = traverseEff_i_102
					traverseEff_out_102[traverseEff_i_102] = gopurs_runtime.Apply2(traverseEff_cb_102, gopurs_runtime.Int(traverseEff_v_102), gopurs_runtime.Value{})
				}
				return gopurs_runtime.Array(traverseEff_out_102)
			}(gopurs_runtime.Value{})
			_ = a_prime__12_101
			a_prime__12_100 := func() gopurs_runtime.Value {
				orig := struct {
					P_a []string
				}{gopurs_runtime.BorrowStringArray(a_prime__12_101)}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.StringArray(orig.P_a))
			}()
			__pctor_app_103_0 := a_prime__12_100
			f_prime__12_99 := gopurs_runtime.Func(func(__pa_103_900103 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_103_0, __pa_103_900103}))}
			})
			a_prime__13_105 := gopurs_runtime.Apply(Call_local_Main_visit_10_71(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal), gopurs_runtime.Value{})
			_ = a_prime__13_105
			a_prime__13_104 := func() gopurs_runtime.Value {
				orig := struct {
					P_a string
				}{a_prime__13_105.StrVal()}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_a))
			}()
			a_prime__12_98 := gopurs_runtime.Apply(f_prime__12_99, a_prime__13_104)
			a_prime__11_90 := gopurs_runtime.Apply(f_prime__11_91, a_prime__12_98)
			__t106 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(a_prime__11_90)}))}
			goto end_branch_106
		}
	}
	{
		__t106 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
	}
end_branch_106:
	traversed_11_79 := __t106
	_ = traversed_11_79
	__ffi_effect_arg_108 := gopurs_runtime.ConcatString(name_0, " - traverse")
	_ = __ffi_effect_arg_108
	var _dollar_cse_2_12_109 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
	_ = _dollar_cse_2_12_109
	var __t110 bool
	{
		if traversed_11_79.Type == 9 && traversed_11_79.IntVal == 3720114489 {
			__t110 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
			goto end_branch_110
		}
	}
	{
		if traversed_11_79.Type == 9 && traversed_11_79.IntVal == 2375191994 {
			__t110 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_12_109.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
			goto end_branch_110
		}
	}
	{
		__t110 = (traversed_11_79.Type == 9 && traversed_11_79.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_12_109.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_79.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
	}
end_branch_110:
	__ffi_effect_arg_111 := __t110
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_108, __ffi_effect_arg_111)
	refRd_st_113 := gopurs_runtime.AsEffectRef(seen_9_70)
	refRd_st_113.Mu.Lock()
	refRd_val_113 := refRd_st_113.Val
	refRd_st_113.Mu.Unlock()
	visited_13_112 := refRd_val_113
	__ffi_effect_arg_115 := gopurs_runtime.ConcatString(name_0, " - traverse order")
	arrayEq_arg_116 := visited_13_112
	_ = arrayEq_arg_116
	arrayEq_arg_117 := expected_2
	_ = arrayEq_arg_117
	__ffi_effect_arg_118 := func() bool {
		arrayEq_leftValue := arrayEq_arg_116
		arrayEq_rightValue := arrayEq_arg_117
		return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
		return true
	}()
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_115, __ffi_effect_arg_118)
	refWr_st_120 := gopurs_runtime.AsEffectRef(seen_9_70)
	refWr_st_120.Mu.Lock()
	refWr_st_120.Val = gopurs_runtime.IntArray([]int64{})
	refWr_st_120.Mu.Unlock()
	var __t126 gopurs_runtime.Value
	if value_1.Type == 9 {
		switch value_1.IntVal {
		case 3720114489:
			__adt_pack_0 := new(struct {
				F0 Constructor_Main_Test1[gopurs_runtime.Value]
				F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
			})
			__adt_pack_0.F0.Rc = 1
			__adt_pack_0.F1.Rc = 1
			__adt_pack_0.F1.V0 = Call_local_Main_visit_10_71(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal)
			__adt_pack_0.F1.V1 = ((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1
			__adt_pack_0.F0.V0 = &__adt_pack_0.F1
			__t126 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
			goto end_branch_126
		case 2375191994:
			arrayIntrinsic_arg_122 := visit_10_71
			_ = arrayIntrinsic_arg_122
			arrayIntrinsic_arg_123 := func(_ca_src []gopurs_runtime.Value) []int64 {
				_ca_out := make([]int64, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = _ca_v.IntVal
				}
				return _ca_out
			}(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
			_ = arrayIntrinsic_arg_123
			__adt_pack_1 := new(struct {
				F0 Constructor_Main_Test2[gopurs_runtime.Value]
				F1 Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]
			})
			__adt_pack_1.F0.Rc = 1
			__adt_pack_1.F1.Rc = 1
			__adt_pack_1.F1.V0 = func() []gopurs_runtime.Value {
				arr_val_arrayMap15 := arrayIntrinsic_arg_123
				_ = arr_val_arrayMap15
				arrayIntrinsic_callback_124 := arrayIntrinsic_arg_122
				arr_go_arrayMap15 := arr_val_arrayMap15
				_ = arr_go_arrayMap15
				res_go_arrayMap15 := make([]gopurs_runtime.Value, len(arr_go_arrayMap15))
				for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15 {
					res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_124, gopurs_runtime.Int(v_arrayMap15))
				}
				return res_go_arrayMap15
			}()
			__adt_pack_1.F1.V1 = Call_local_Main_visit_10_71(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal)
			__adt_pack_1.F0.V0 = &__adt_pack_1.F1
			__t126 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer(&__adt_pack_1.F0)}
			goto end_branch_126
		case 227416251:
			arrayIntrinsic_arg_124 := visit_10_71
			_ = arrayIntrinsic_arg_124
			arrayIntrinsic_arg_125 := func(_ca_src []gopurs_runtime.Value) []int64 {
				_ca_out := make([]int64, len(_ca_src))
				for _ca_i, _ca_v := range _ca_src {
					_ca_out[_ca_i] = _ca_v.IntVal
				}
				return _ca_out
			}(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
			_ = arrayIntrinsic_arg_125
			__t126 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{Call_local_Main_visit_10_71(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal)}, ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{func() []gopurs_runtime.Value {
				arr_val_arrayMap17 := arrayIntrinsic_arg_125
				_ = arr_val_arrayMap17
				arrayIntrinsic_callback_126 := arrayIntrinsic_arg_124
				arr_go_arrayMap17 := arr_val_arrayMap17
				_ = arr_go_arrayMap17
				res_go_arrayMap17 := make([]gopurs_runtime.Value, len(arr_go_arrayMap17))
				for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
					res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_126, gopurs_runtime.Int(v_arrayMap17))
				}
				return res_go_arrayMap17
			}()}, GRec_Main_323473849{Call_local_Main_visit_10_71(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal)}})}}))}
			goto end_branch_126
		}
	}
	{
		__t126 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_126:
	__local_var_16_121 := __t126
	_ = __local_var_16_121
	var __t154 gopurs_runtime.Value
	if __local_var_16_121.Type == 9 {
		switch __local_var_16_121.IntVal {
		case 3720114489:
			a_prime__17_130 := gopurs_runtime.Apply(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0).V0, gopurs_runtime.Value{})
			__pctor_app_131_0 := a_prime__17_130
			f_prime__17_129 := gopurs_runtime.Func(func(__pa_131_900131 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_131_0, __pa_131_900131}))}
			})
			a_prime__17_128 := gopurs_runtime.Apply(f_prime__17_129, gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0).V1))
			__t154 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_128))}))}
			goto end_branch_154
		case 2375191994:
			a_prime__17_134 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				traverseEff_src_135 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0).V0
				traverseEff_out_135 := make([]gopurs_runtime.Value, len(traverseEff_src_135))
				for traverseEff_i_135, traverseEff_v_135 := range traverseEff_src_135 {
					_ = traverseEff_i_135
					traverseEff_out_135[traverseEff_i_135] = gopurs_runtime.Apply(traverseEff_v_135, gopurs_runtime.Value{})
				}
				return gopurs_runtime.Array(traverseEff_out_135)
			}(gopurs_runtime.Value{})
			__pctor_app_136_0 := a_prime__17_134
			f_prime__17_133 := gopurs_runtime.Func(func(__pa_136_900136 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_136_0, __pa_136_900136}))}
			})
			a_prime__18_137 := gopurs_runtime.Apply(((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0).V1, gopurs_runtime.Value{})
			a_prime__17_132 := gopurs_runtime.Apply(f_prime__17_133, a_prime__18_137)
			__t154 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_132))}))}
			goto end_branch_154
		case 227416251:
			a_prime__17_143 := gopurs_runtime.Apply(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0.P_x).V0.P_a, gopurs_runtime.Value{})
			_ = a_prime__17_143
			a_prime__17_142 := func() gopurs_runtime.Value {
				orig := struct {
					P_a string
				}{a_prime__17_143.StrVal()}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_a))
			}()
			__pctor_app_144_0 := a_prime__17_142
			f_prime__17_141 := gopurs_runtime.Func(func(__pa_144_900144 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_144_0, __pa_144_900144}))}
			})
			a_prime__17_140 := gopurs_runtime.Apply(f_prime__17_141, gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0.P_x).V1))
			__unboxed_fn_145 := func(_dollar_rt0_1_18 gopurs_runtime.Value) GRec_Main_840511117 {
				return GRec_Main_840511117{Rebox_Main_138441832_2270700122(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_140)), gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_rt0_1_18)}
			}
			f_prime__17_139 := gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_rt0_1_18 gopurs_runtime.Value) gopurs_runtime.Value {
				return BoxRec_Main_840511117(__unboxed_fn_145(_dollar_rt0_1_18))
			}), __unboxed_fn_145)
			a_prime__18_149 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				traverseEff_src_150 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0.P_y).V0.P_a
				traverseEff_out_150 := make([]gopurs_runtime.Value, len(traverseEff_src_150))
				for traverseEff_i_150, traverseEff_v_150 := range traverseEff_src_150 {
					_ = traverseEff_i_150
					traverseEff_out_150[traverseEff_i_150] = gopurs_runtime.Apply(traverseEff_v_150, gopurs_runtime.Value{})
				}
				return gopurs_runtime.Array(traverseEff_out_150)
			}(gopurs_runtime.Value{})
			_ = a_prime__18_149
			a_prime__18_148 := func() gopurs_runtime.Value {
				orig := struct {
					P_a []string
				}{gopurs_runtime.BorrowStringArray(a_prime__18_149)}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.StringArray(orig.P_a))
			}()
			__pctor_app_151_0 := a_prime__18_148
			f_prime__18_147 := gopurs_runtime.Func(func(__pa_151_900151 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_151_0, __pa_151_900151}))}
			})
			a_prime__19_153 := gopurs_runtime.Apply(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_121.UnsafePtr).V0.P_y).V1.P_a, gopurs_runtime.Value{})
			_ = a_prime__19_153
			a_prime__19_152 := func() gopurs_runtime.Value {
				orig := struct {
					P_a string
				}{a_prime__19_153.StrVal()}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_a))
			}()
			a_prime__18_146 := gopurs_runtime.Apply(f_prime__18_147, a_prime__19_152)
			a_prime__17_138 := gopurs_runtime.Apply(f_prime__17_139, a_prime__18_146)
			__t154 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(a_prime__17_138)}))}
			goto end_branch_154
		}
	}
	{
		__t154 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
	}
end_branch_154:
	sequenced_17_127 := __t154
	_ = sequenced_17_127
	__ffi_effect_arg_156 := gopurs_runtime.ConcatString(name_0, " - sequence")
	_ = __ffi_effect_arg_156
	var _dollar_cse_2_18_157 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
	_ = _dollar_cse_2_18_157
	var __t158 bool
	{
		if sequenced_17_127.Type == 9 && sequenced_17_127.IntVal == 3720114489 {
			__t158 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
			goto end_branch_158
		}
	}
	{
		if sequenced_17_127.Type == 9 && sequenced_17_127.IntVal == 2375191994 {
			__t158 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_18_157.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
			goto end_branch_158
		}
	}
	{
		__t158 = (sequenced_17_127.Type == 9 && sequenced_17_127.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_18_157.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_127.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
	}
end_branch_158:
	__ffi_effect_arg_159 := __t158
	_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_156, __ffi_effect_arg_159)
	refRd_st_161 := gopurs_runtime.AsEffectRef(seen_9_70)
	refRd_st_161.Mu.Lock()
	refRd_val_161 := refRd_st_161.Val
	refRd_st_161.Mu.Unlock()
	sequencedOrder_19_160 := refRd_val_161
	__ffi_effect_arg_163 := gopurs_runtime.ConcatString(name_0, " - sequence order")
	arrayEq_arg_164 := sequencedOrder_19_160
	_ = arrayEq_arg_164
	arrayEq_arg_165 := expected_2
	_ = arrayEq_arg_165
	__ffi_effect_arg_166 := func() bool {
		arrayEq_leftValue := arrayEq_arg_164
		arrayEq_rightValue := arrayEq_arg_165
		return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
		return true
	}()
	return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_163, __ffi_effect_arg_166)
}

func Call_Main_check(name_0 string, value_1 gopurs_runtime.Value, expected_2 []int64, mapped_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return Exec_Main_check(name_0, value_1, expected_2, mapped_3)
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("x", "y")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_138441832_2025483918(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_a []gopurs_runtime.Value
	}, struct {
		P_a gopurs_runtime.Value
	}]{}
	out.V0 = func() struct {
		P_a []gopurs_runtime.Value
	} {
		orig := in.V0
		_ = orig
		clone := struct {
			P_a []gopurs_runtime.Value
		}{}
		clone.P_a = gopurs_runtime.ArrayValues(gopurs_runtime.RecordGet(orig, "a"))
		return clone
	}()
	out.V1 = func() struct {
		P_a gopurs_runtime.Value
	} {
		orig := in.V1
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
	}()
	return out
}

func Rebox_Main_138441832_2270700122(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[GRec_Main_2885849030, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_a string
	}, int64]{}
	out.V0 = func() struct {
		P_a string
	} {
		orig := in.V0
		_ = orig
		clone := struct {
			P_a string
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "a" {
				clone.P_a = recordProjection_data.V0.StrVal()
				return clone
			}
		}
		clone.P_a = gopurs_runtime.RecordGet(orig, "a").StrVal()
		return clone
	}()
	out.V1 = in.V1.IntVal
	return out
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

func Rebox_Main_138441832_3791647502(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.ArrayValues(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_138441832_791414277(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_a gopurs_runtime.Value
	}, int64]{}
	out.V0 = func() struct {
		P_a gopurs_runtime.Value
	} {
		orig := in.V0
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
	}()
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_2270700122_138441832(in *Constructor_Data_Tuple_Tuple[GRec_Main_2885849030, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = func() gopurs_runtime.Value {
		orig := in.V0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_a))
	}()
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1939691112(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_2735668404(orig gopurs_runtime.Value) GRec_Main_2735668404 {
	_ = orig
	clone := struct {
		P_x *Constructor_Data_Tuple_Tuple[struct {
			P_a gopurs_runtime.Value
		}, int64]
		P_y *Constructor_Data_Tuple_Tuple[struct {
			P_a []gopurs_runtime.Value
		}, struct {
			P_a gopurs_runtime.Value
		}]
	}{}
	clone.P_x = Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "x")))
	clone.P_y = Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "y")))
	return clone
}

func BoxRec_Main_840511117(orig GRec_Main_840511117) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_2270700122_138441832(orig.P_x))}, gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(orig.P_y)})
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("a")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("x", "y")
