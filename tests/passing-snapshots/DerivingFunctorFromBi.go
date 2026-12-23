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

type GRec_Main_2930934354 = struct {
	P_x *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]
	P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
}

type GRec_Main_323473849 = struct {
	P_a gopurs_runtime.Value
}

type GRec_Main_3624936159 = struct {
	P_a []gopurs_runtime.Value
}

var cache_Main__dollar_cse_5 gopurs_runtime.Value
var once_Main__dollar_cse_5 sync.Once

func Get_Main__dollar_cse_5() gopurs_runtime.Value {
	once_Main__dollar_cse_5.Do(func() {
		cache_Main__dollar_cse_5 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_5
}

var cache_Main__dollar_cse_8 gopurs_runtime.Value
var once_Main__dollar_cse_8 sync.Once

func Get_Main__dollar_cse_8() gopurs_runtime.Value {
	once_Main__dollar_cse_8.Do(func() {
		cache_Main__dollar_cse_8 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("y", 1)
		})}))})
	})
	return cache_Main__dollar_cse_8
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

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})}))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__dollar_cse_11 gopurs_runtime.Value
var once_Main__dollar_cse_11 sync.Once

func Get_Main__dollar_cse_11() gopurs_runtime.Value {
	once_Main__dollar_cse_11.Do(func() {
		cache_Main__dollar_cse_11 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))})
	})
	return cache_Main__dollar_cse_11
}

var cache_Main__dollar_cse_17 gopurs_runtime.Value
var once_Main__dollar_cse_17 sync.Once

func Get_Main__dollar_cse_17() gopurs_runtime.Value {
	once_Main__dollar_cse_17.Do(func() {
		cache_Main__dollar_cse_17 = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_3()))})
	})
	return cache_Main__dollar_cse_17
}

func Get_Main_derived_Eq_26() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Eq_26)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = func() gopurs_runtime.Value {
			var _dollar_cse_2_0_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = _dollar_cse_2_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 3720114489 {
						__t1 = gopurs_runtime.Bool((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).V1))))
						goto end_branch_1
					}
				}
				{
					if _dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 2375191994 {
						__t1 = gopurs_runtime.Bool((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_0_0.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).V1.StrVal()))))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Bool((_dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 227416251) && ((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_0_0.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0.P_y).V1.P_a.StrVal()))))))
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main__dollar_dict_1
}

var cache_Main_derived_Functor_23 gopurs_runtime.Value
var once_Main_derived_Functor_23 sync.Once

func Get_Main_derived_Functor_23() gopurs_runtime.Value {
	once_Main_derived_Functor_23.Do(func() {
		cache_Main_derived_Functor_23 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			if _dollar_m_1.Type == 9 {
				switch _dollar_m_1.IntVal {
				case 3720114489:
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.Apply(_dollar_f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V0), ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V1})}))}
					goto end_branch_4
				case 2375191994:
					arrayIntrinsic_arg_0 := _dollar_f_0
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V0
					_ = arrayIntrinsic_arg_1
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, func() []gopurs_runtime.Value {
						arr_val_arrayMap5 := arrayIntrinsic_arg_1
						_ = arr_val_arrayMap5
						arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
						arr_go_arrayMap5 := arr_val_arrayMap5
						_ = arr_go_arrayMap5
						res_go_arrayMap5 := make([]gopurs_runtime.Value, len(arr_go_arrayMap5))
						for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
							res_go_arrayMap5[i_arrayMap5] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, v_arrayMap5)
						}
						return res_go_arrayMap5
					}(), gopurs_runtime.Apply(_dollar_f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0).V1)})}))}
					goto end_branch_4
				case 227416251:
					arrayIntrinsic_arg_2 := _dollar_f_0
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arrayIntrinsic_arg_3
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{gopurs_runtime.Apply(_dollar_f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0.P_x).V0.P_a)}, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0.P_x).V1}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{func() []gopurs_runtime.Value {
						arr_val_arrayMap7 := arrayIntrinsic_arg_3
						_ = arr_val_arrayMap7
						arrayIntrinsic_callback_4 := arrayIntrinsic_arg_2
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]gopurs_runtime.Value, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = gopurs_runtime.Apply(arrayIntrinsic_callback_4, v_arrayMap7)
						}
						return res_go_arrayMap7
					}()}, GRec_Main_323473849{gopurs_runtime.Apply(_dollar_f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0.P_y).V1.P_a)}})}}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_4:
			return __t4
		})}))}
	})
	return cache_Main_derived_Functor_23
}

var cache_Main_derived_Foldable_24 gopurs_runtime.Value
var once_Main_derived_Foldable_24 sync.Once

func Get_Main_derived_Foldable_24() gopurs_runtime.Value {
	once_Main_derived_Foldable_24.Do(func() {
		cache_Main_derived_Foldable_24 = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar_cse_31_1_0 := gopurs_runtime.RecordGet(mdict_0_0, "mempty")
			_ = _dollar_cse_31_1_0
			var _dollar_cse_32_2_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_32_2_1
			return gopurs_runtime.Func2(func(_dollar_f_3 gopurs_runtime.Value, _dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t6 gopurs_runtime.Value
				if _dollar_m_4.Type == 9 {
					switch _dollar_m_4.IntVal {
					case 3720114489:
						__t6 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0), _dollar_cse_31_1_0)
						goto end_branch_6
					case 2375191994:
						var _dollar_cse_0_5_2 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_0_5_2
						__t6 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), func() gopurs_runtime.Value {
							arr_val_fr_3 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0
							_ = arr_val_fr_3
							res_go_fr_3 := gopurs_runtime.RecordGet(mdict_0_0, "mempty")
							arr_go_fr_3 := arr_val_fr_3
							_ = arr_go_fr_3
							for i_fr_3 := len(arr_go_fr_3) - 1; i_fr_3 >= 0; i_fr_3-- {
								acc_fr_3 := res_go_fr_3
								_ = acc_fr_3
								v_fr_3 := arr_go_fr_3[i_fr_3]
								_ = v_fr_3
								res_go_fr_3 = gopurs_runtime.Apply2(_dollar_cse_0_5_2.V0, gopurs_runtime.Apply(_dollar_f_3, v_fr_3), acc_fr_3)
							}
							return res_go_fr_3
						}(), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V1))
						goto end_branch_6
					case 227416251:
						var _dollar_cse_0_5_4 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_0_5_4
						__t6 = gopurs_runtime.Apply2(_dollar_cse_32_2_1.V0, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_x).V0.P_a), _dollar_cse_31_1_0), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), func() gopurs_runtime.Value {
							arr_val_fr_5 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_y).V0.P_a
							_ = arr_val_fr_5
							res_go_fr_5 := gopurs_runtime.RecordGet(mdict_0_0, "mempty")
							arr_go_fr_5 := arr_val_fr_5
							_ = arr_go_fr_5
							for i_fr_5 := len(arr_go_fr_5) - 1; i_fr_5 >= 0; i_fr_5-- {
								acc_fr_5 := res_go_fr_5
								_ = acc_fr_5
								v_fr_5 := arr_go_fr_5[i_fr_5]
								_ = v_fr_5
								res_go_fr_5 = gopurs_runtime.Apply2(_dollar_cse_0_5_4.V0, gopurs_runtime.Apply(_dollar_f_3, v_fr_5), acc_fr_5)
							}
							return res_go_fr_5
						}(), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_y).V1.P_a)))
						goto end_branch_6
					}
				}
				{
					__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_6:
				return __t6
			})
		}), gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_z_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t13 gopurs_runtime.Value
			if _dollar_m_2.Type == 9 {
				switch _dollar_m_2.IntVal {
				case 3720114489:
					__t13 = gopurs_runtime.Apply2(_dollar_f_0, _dollar_z_1, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0)
					goto end_branch_13
				case 2375191994:
					arrayIntrinsic_arg_7 := _dollar_f_0
					arrayIntrinsic_arg_8 := _dollar_z_1
					arrayIntrinsic_arg_9 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0)
					__t13 = gopurs_runtime.Apply2(_dollar_f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_9
						res_go_foldlArray4 := arrayIntrinsic_arg_8
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_7, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V1)
					goto end_branch_13
				case 227416251:
					arrayIntrinsic_arg_10 := _dollar_f_0
					arrayIntrinsic_arg_11 := gopurs_runtime.Apply2(_dollar_f_0, _dollar_z_1, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_x).V0.P_a)
					arrayIntrinsic_arg_12 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_y).V0.P_a)
					__t13 = gopurs_runtime.Apply2(_dollar_f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_12
						res_go_foldlArray4 := arrayIntrinsic_arg_11
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_10, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_y).V1.P_a)
					goto end_branch_13
				}
			}
			{
				__t13 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_13:
			return __t13
		}), gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_z_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t20 gopurs_runtime.Value
			if _dollar_m_2.Type == 9 {
				switch _dollar_m_2.IntVal {
				case 3720114489:
					__t20 = gopurs_runtime.Apply2(_dollar_f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0, _dollar_z_1)
					goto end_branch_20
				case 2375191994:
					arrayIntrinsic_arg_14 := _dollar_f_0
					arrayIntrinsic_arg_15 := gopurs_runtime.Apply2(_dollar_f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V1, _dollar_z_1)
					arrayIntrinsic_arg_16 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0).V0)
					__t20 = func() gopurs_runtime.Value {
						arr_val_foldrArray3 := arrayIntrinsic_arg_16
						res_go_foldrArray3 := arrayIntrinsic_arg_15
						arr_go_foldrArray3 := gopurs_runtime.ArrayValues(arr_val_foldrArray3)
						_ = arr_go_foldrArray3
						for i_foldrArray3 := len(arr_go_foldrArray3) - 1; i_foldrArray3 >= 0; i_foldrArray3-- {
							res_go_foldrArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_14, arr_go_foldrArray3[i_foldrArray3], res_go_foldrArray3)
						}
						return res_go_foldrArray3
					}()
					goto end_branch_20
				case 227416251:
					arrayIntrinsic_arg_17 := _dollar_f_0
					arrayIntrinsic_arg_18 := gopurs_runtime.Apply2(_dollar_f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_y).V1.P_a, _dollar_z_1)
					arrayIntrinsic_arg_19 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_y).V0.P_a)
					__t20 = gopurs_runtime.Apply2(_dollar_f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0.P_x).V0.P_a, func() gopurs_runtime.Value {
						arr_val_foldrArray4 := arrayIntrinsic_arg_19
						res_go_foldrArray4 := arrayIntrinsic_arg_18
						arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
						_ = arr_go_foldrArray4
						for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
							res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_17, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
						}
						return res_go_foldrArray4
					}())
					goto end_branch_20
				}
			}
			{
				__t20 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_20:
			return __t20
		})}))}
	})
	return cache_Main_derived_Foldable_24
}

var cache_Main_derived_Traversable_25 gopurs_runtime.Value
var once_Main_derived_Traversable_25 sync.Once

func Get_Main_derived_Traversable_25() gopurs_runtime.Value {
	once_Main_derived_Traversable_25.Do(func() {
		cache_Main_derived_Traversable_25 = gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_24()))}
		}), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_derived_Functor_23()))}
		}), gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var _dollar_cse_35_1_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_35_1_0
			var _dollar_cse_36_2_1 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_35_1_0.V0, gopurs_runtime.Value{}))
			_ = _dollar_cse_36_2_1
			return gopurs_runtime.Func(func(_dollar_m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t6 gopurs_runtime.Value
				if _dollar_m_3.Type == 9 {
					switch _dollar_m_3.IntVal {
					case 3720114489:
						var _dollar_cse_40_4_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_2
						__t6 = gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.Func(func(_dollar_t0_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_4))}))}
						}), gopurs_runtime.Apply2(_dollar_cse_40_4_2.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_4_2.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V0), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V1))))
						goto end_branch_6
					case 2375191994:
						var _dollar_cse_40_4_3 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_3
						__t6 = gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.Func(func(_dollar_t0_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_4))}))}
						}), gopurs_runtime.Apply2(_dollar_cse_40_4_3.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_4_3.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, gopurs_runtime.Func(func(_dollar_id_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return _dollar_id_5
						}), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V0))), ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0).V1))
						goto end_branch_6
					case 227416251:
						var _dollar_cse_40_4_4 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_4
						var _dollar_cse_40_4_5 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_4_5
						__t6 = gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(_dollar_t0_4)}))}
						}), func(_dollar_t0_4 GRec_Main_2930934354) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2930934354) GRec_Main_2735668404 {
								return GRec_Main_2735668404{record.P_x, Rebox_Main_138441832_2025483918(record.P_y)}
							}(_dollar_t0_4)}))}
						}), gopurs_runtime.Apply2(_dollar_cse_35_1_0.V1, gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.Func2(func(_dollar_rt0_0_4 gopurs_runtime.Value, _dollar_rt0_1_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, _dollar_rt0_0_4, _dollar_rt0_1_5)
						}), gopurs_runtime.Apply2(_dollar_cse_40_4_4.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_4_4.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.Func(func(_dollar_rt2_0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, _dollar_rt2_0_5)
						}), ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_x).V0.P_a)), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_x).V1)))), gopurs_runtime.Apply2(_dollar_cse_40_4_5.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_4_5.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.Func(func(_dollar_rt2_0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, _dollar_rt2_0_5)
						}), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, gopurs_runtime.Func(func(_dollar_id_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return _dollar_id_5
						}), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_y).V0.P_a)))), gopurs_runtime.Apply2(_dollar_cse_36_2_1.V0, gopurs_runtime.Func(func(_dollar_rt2_0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, _dollar_rt2_0_5)
						}), ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_3.UnsafePtr).V0.P_y).V1.P_a))))
						goto end_branch_6
					}
				}
				{
					__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_6:
				return __t6
			})
		}), gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var _dollar_cse_33_1_7 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_33_1_7
			var _dollar_cse_34_2_8 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_33_1_7.V0, gopurs_runtime.Value{}))
			_ = _dollar_cse_34_2_8
			return gopurs_runtime.Func2(func(_dollar_f_3 gopurs_runtime.Value, _dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t13 gopurs_runtime.Value
				if _dollar_m_4.Type == 9 {
					switch _dollar_m_4.IntVal {
					case 3720114489:
						var _dollar_cse_40_5_9 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_9
						__t13 = gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.Func(func(_dollar_t0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_5))}))}
						}), gopurs_runtime.Apply2(_dollar_cse_40_5_9.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_5_9.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0)), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V1))))
						goto end_branch_13
					case 2375191994:
						var _dollar_cse_40_5_10 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_10
						__t13 = gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.Func(func(_dollar_t0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_dollar_t0_5))}))}
						}), gopurs_runtime.Apply2(_dollar_cse_40_5_10.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_5_10.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, _dollar_f_3, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V0))), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0).V1)))
						goto end_branch_13
					case 227416251:
						var _dollar_cse_40_5_11 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_11
						var _dollar_cse_40_5_12 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Apply0"), gopurs_runtime.Value{}))
						_ = _dollar_cse_40_5_12
						__t13 = gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar_t0_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(_dollar_t0_5)}))}
						}), func(_dollar_t0_5 GRec_Main_2930934354) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2930934354) GRec_Main_2735668404 {
								return GRec_Main_2735668404{record.P_x, Rebox_Main_138441832_2025483918(record.P_y)}
							}(_dollar_t0_5)}))}
						}), gopurs_runtime.Apply2(_dollar_cse_33_1_7.V1, gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.Func2(func(_dollar_rt0_0_5 gopurs_runtime.Value, _dollar_rt0_1_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, _dollar_rt0_0_5, _dollar_rt0_1_6)
						}), gopurs_runtime.Apply2(_dollar_cse_40_5_11.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_5_11.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.Func(func(_dollar_rt2_0_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, _dollar_rt2_0_6)
						}), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_x).V0.P_a))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_x).V1)))), gopurs_runtime.Apply2(_dollar_cse_40_5_12.V1, gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(_dollar_cse_40_5_12.V0, gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.Func(func(_dollar_rt2_0_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, _dollar_rt2_0_6)
						}), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, mdict_0_0, _dollar_f_3, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_y).V0.P_a)))), gopurs_runtime.Apply2(_dollar_cse_34_2_8.V0, gopurs_runtime.Func(func(_dollar_rt2_0_6 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, _dollar_rt2_0_6)
						}), gopurs_runtime.Apply(_dollar_f_3, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0.P_y).V1.P_a)))))
						goto end_branch_13
					}
				}
				{
					__t13 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_13:
				return __t13
			})
		})}))}
	})
	return cache_Main_derived_Traversable_25
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(name_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value, expected_2_box gopurs_runtime.Value, mapped_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(name_0_box.StrVal(), value_1_box, gopurs_runtime.UnboxIntArray(expected_2_box), mapped_3_box)
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		_unused18_2_3 := gopurs_runtime.Apply(Call_Main_check("left argument", gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, n_1_1, int64(42)})}))}, []int64{int64(7)}, gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.StrWithCodeUnits("7", 1), int64(42)})}))}), gopurs_runtime.Value{})
		_ = _unused18_2_3
		_unused33_3_4 := gopurs_runtime.Apply(Call_Main_check("both arguments", gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))})), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2)))})}))}, []int64{int64(7), int64(8), int64(9)}, gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"7", "8"})), gopurs_runtime.StrWithCodeUnits("9", 1)})}))}), gopurs_runtime.Value{})
		_ = _unused33_3_4
		_unused53_4_5 := gopurs_runtime.Apply(Call_Main_check("nested records", gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{n_1_1}, int64(42)}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)), gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2))}))}, GRec_Main_323473849{gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(3)))}})}}))}, []int64{int64(7), int64(8), int64(9), int64(10)}, gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{gopurs_runtime.StrWithCodeUnits("7", 1)}, int64(42)}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"8", "9"}))}, GRec_Main_323473849{gopurs_runtime.StrWithCodeUnits("10", 2)}})}}))}), gopurs_runtime.Value{})
		_ = _unused53_4_5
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

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main___cached_dict_3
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

func Call_Main_derived_Eq_26(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var _dollar_cse_2_1_0 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(dict_0_0)))
	_ = _dollar_cse_2_1_0
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_2 gopurs_runtime.Value, _dollar_y_3 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_x_2.Type == 9 && _dollar_x_2.IntVal == 3720114489 {
				return gopurs_runtime.Bool((_dollar_y_3.Type == 9 && _dollar_y_3.IntVal == 3720114489) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0).V0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0).V0).IntVal) != (0)) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0).V1))))
			}
		}
		{
			if _dollar_x_2.Type == 9 && _dollar_x_2.IntVal == 2375191994 {
				return gopurs_runtime.Bool((_dollar_y_3.Type == 9 && _dollar_y_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_1_0.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0).V1, ((*Constructor_Main_Test2[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0).V1).IntVal) != (0))))
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_2.Type == 9 && _dollar_x_2.IntVal == 227416251) && ((_dollar_y_3.Type == 9 && _dollar_y_3.IntVal == 227416251) && ((((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0.P_x).V0.P_a, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0.P_x).V0.P_a).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_1_0.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_x_2.UnsafePtr).V0.P_y).V1.P_a, ((*Constructor_Main_Test3[gopurs_runtime.Value])(_dollar_y_3.UnsafePtr).V0.P_y).V1.P_a).IntVal) != (0))))))
		}
	})}))}
}

//go:noinline
func Call_Main_check(name_0 string, value_1 gopurs_runtime.Value, expected_2 []int64, mapped_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := gopurs_runtime.ConcatString(name_0, " - map")
		_ = __ffi_effect_arg_1
		var _dollar_cse_2_4_2 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_1()))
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
					arrayIntrinsic_arg_4 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
					_ = arrayIntrinsic_arg_4
					__t_and_5 = ((gopurs_runtime.Apply2(_dollar_cse_2_4_2.V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_4
						_ = arr_val_arrayMap6
						var res_go_arrayMap6 []string
						if arr_go_arrayMap6_i32, arr_go_arrayMap6_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok32 {
							res_go_arrayMap6 = make([]string, len(arr_go_arrayMap6_i32))
							for i_arrayMap6, v_arrayMap6_i32 := range arr_go_arrayMap6_i32 {
								v_arrayMap6 := int64(v_arrayMap6_i32)
								res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6)
							}
						} else {
							if arr_go_arrayMap6_i64, arr_go_arrayMap6_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap6); arr_go_arrayMap6_ok64 {
								res_go_arrayMap6 = make([]string, len(arr_go_arrayMap6_i64))
								for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6_i64 {
									res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6)
								}
							} else {
								arr_go_arrayMap6_box := gopurs_runtime.ArrayValues(arr_val_arrayMap6)
								_ = arr_go_arrayMap6_box
								res_go_arrayMap6 = make([]string, len(arr_go_arrayMap6_box))
								for i_arrayMap6, v_arrayMap6_box := range arr_go_arrayMap6_box {
									v_arrayMap6 := v_arrayMap6_box.IntVal
									res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6)
								}
							}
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
						arrayIntrinsic_arg_7 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
						_ = arrayIntrinsic_arg_7
						__t_and_8 = ((gopurs_runtime.Apply2(_dollar_cse_2_4_2.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_7
							_ = arr_val_arrayMap7
							var res_go_arrayMap7 []string
							if arr_go_arrayMap7_i32, arr_go_arrayMap7_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap7); arr_go_arrayMap7_ok32 {
								res_go_arrayMap7 = make([]string, len(arr_go_arrayMap7_i32))
								for i_arrayMap7, v_arrayMap7_i32 := range arr_go_arrayMap7_i32 {
									v_arrayMap7 := int64(v_arrayMap7_i32)
									res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7)
								}
							} else {
								if arr_go_arrayMap7_i64, arr_go_arrayMap7_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap7); arr_go_arrayMap7_ok64 {
									res_go_arrayMap7 = make([]string, len(arr_go_arrayMap7_i64))
									for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7_i64 {
										res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7)
									}
								} else {
									arr_go_arrayMap7_box := gopurs_runtime.ArrayValues(arr_val_arrayMap7)
									_ = arr_go_arrayMap7_box
									res_go_arrayMap7 = make([]string, len(arr_go_arrayMap7_box))
									for i_arrayMap7, v_arrayMap7_box := range arr_go_arrayMap7_box {
										v_arrayMap7 := v_arrayMap7_box.IntVal
										res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7)
									}
								}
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
					arr_val_fl_14 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
					_ = arr_val_fl_14
					res_go_fl_14 := []int64{}
					arr_go_fl_14 := gopurs_runtime.BorrowIntArray(arr_val_fl_14)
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
					arr_val_fl_21 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
					_ = arr_val_fl_21
					res_go_fl_21 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
					arr_go_fl_21 := gopurs_runtime.BorrowIntArray(arr_val_fl_21)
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
		var __t51 []int64
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t51 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
				goto end_branch_51
			case 2375191994:
				__t51 = func() []int64 {
					arr_val_fr_34 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
					_ = arr_val_fr_34
					res_go_fr_34 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
					if arr_val_fr_34.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_34_32 := gopurs_runtime.Int32Slice(arr_val_fr_34)
						_ = arr_go_fr_34_32
						for i_fr_34 := len(arr_go_fr_34_32) - 1; i_fr_34 >= 0; i_fr_34-- {
							acc_fr_34 := res_go_fr_34
							_ = acc_fr_34
							v_fr_34 := int64(arr_go_fr_34_32[i_fr_34])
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
					} else {
						arr_go_fr_34 := gopurs_runtime.BorrowIntArray(arr_val_fr_34)
						_ = arr_go_fr_34
						for i_fr_34 := len(arr_go_fr_34) - 1; i_fr_34 >= 0; i_fr_34-- {
							acc_fr_34 := res_go_fr_34
							_ = acc_fr_34
							v_fr_34 := arr_go_fr_34[i_fr_34]
							_ = v_fr_34
							concatArr_arg_38 := []int64{v_fr_34}
							concatArr_arg_39 := acc_fr_34
							res_go_fr_34 = func() []int64 {
								concatNat_l_40 := concatArr_arg_38
								concatNat_r_40 := concatArr_arg_39
								if len(concatNat_l_40) == 0 {
									return concatNat_r_40
								}
								if len(concatNat_r_40) == 0 {
									return concatNat_l_40
								}
								concatNat_out_40 := make([]int64, len(concatNat_l_40)+len(concatNat_r_40))
								copy(concatNat_out_40, concatNat_l_40)
								copy(concatNat_out_40[len(concatNat_l_40):], concatNat_r_40)
								return concatNat_out_40
							}()
						}
					}
					return res_go_fr_34
				}()
				goto end_branch_51
			case 227416251:
				concatArr_arg_41 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
				concatArr_arg_49 := func() []int64 {
					arr_val_fr_42 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
					_ = arr_val_fr_42
					res_go_fr_42 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
					if arr_val_fr_42.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_42_32 := gopurs_runtime.Int32Slice(arr_val_fr_42)
						_ = arr_go_fr_42_32
						for i_fr_42 := len(arr_go_fr_42_32) - 1; i_fr_42 >= 0; i_fr_42-- {
							acc_fr_42 := res_go_fr_42
							_ = acc_fr_42
							v_fr_42 := int64(arr_go_fr_42_32[i_fr_42])
							_ = v_fr_42
							concatArr_arg_43 := []int64{v_fr_42}
							concatArr_arg_44 := acc_fr_42
							res_go_fr_42 = func() []int64 {
								concatNat_l_45 := concatArr_arg_43
								concatNat_r_45 := concatArr_arg_44
								if len(concatNat_l_45) == 0 {
									return concatNat_r_45
								}
								if len(concatNat_r_45) == 0 {
									return concatNat_l_45
								}
								concatNat_out_45 := make([]int64, len(concatNat_l_45)+len(concatNat_r_45))
								copy(concatNat_out_45, concatNat_l_45)
								copy(concatNat_out_45[len(concatNat_l_45):], concatNat_r_45)
								return concatNat_out_45
							}()
						}
					} else {
						arr_go_fr_42 := gopurs_runtime.BorrowIntArray(arr_val_fr_42)
						_ = arr_go_fr_42
						for i_fr_42 := len(arr_go_fr_42) - 1; i_fr_42 >= 0; i_fr_42-- {
							acc_fr_42 := res_go_fr_42
							_ = acc_fr_42
							v_fr_42 := arr_go_fr_42[i_fr_42]
							_ = v_fr_42
							concatArr_arg_46 := []int64{v_fr_42}
							concatArr_arg_47 := acc_fr_42
							res_go_fr_42 = func() []int64 {
								concatNat_l_48 := concatArr_arg_46
								concatNat_r_48 := concatArr_arg_47
								if len(concatNat_l_48) == 0 {
									return concatNat_r_48
								}
								if len(concatNat_r_48) == 0 {
									return concatNat_l_48
								}
								concatNat_out_48 := make([]int64, len(concatNat_l_48)+len(concatNat_r_48))
								copy(concatNat_out_48, concatNat_l_48)
								copy(concatNat_out_48[len(concatNat_l_48):], concatNat_r_48)
								return concatNat_out_48
							}()
						}
					}
					return res_go_fr_42
				}()
				__t51 = func() []int64 {
					concatNat_l_50 := concatArr_arg_41
					concatNat_r_50 := concatArr_arg_49
					if len(concatNat_l_50) == 0 {
						return concatNat_r_50
					}
					if len(concatNat_r_50) == 0 {
						return concatNat_l_50
					}
					concatNat_out_50 := make([]int64, len(concatNat_l_50)+len(concatNat_r_50))
					copy(concatNat_out_50, concatNat_l_50)
					copy(concatNat_out_50[len(concatNat_l_50):], concatNat_r_50)
					return concatNat_out_50
				}()
				goto end_branch_51
			}
		}
		{
			__t51 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
		}
	end_branch_51:
		arrayEq_arg_52 := __t51
		_ = arrayEq_arg_52
		arrayEq_arg_53 := expected_2
		_ = arrayEq_arg_53
		__ffi_effect_arg_54 := func() bool {
			arrayEq_leftValue := arrayEq_arg_52
			arrayEq_rightValue := arrayEq_arg_53
			arrayEq_left_54 := arrayEq_leftValue
			_ = arrayEq_left_54
			arrayEq_right_54 := arrayEq_rightValue
			_ = arrayEq_right_54
			return gopurs_runtime.EqualIntArray(arrayEq_left_54, arrayEq_right_54)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_33, __ffi_effect_arg_54)
		__ffi_effect_arg_56 := gopurs_runtime.ConcatString(name_0, " - foldMap")
		_ = __ffi_effect_arg_56
		var __t78 []int64
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t78 = []int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal}
				goto end_branch_78
			case 2375191994:
				concatArr_arg_64 := func() gopurs_runtime.Value {
					arr_val_fr_57 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
					_ = arr_val_fr_57
					res_go_fr_57 := gopurs_runtime.Array(nil)
					if arr_val_fr_57.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_57_32 := gopurs_runtime.Int32Slice(arr_val_fr_57)
						_ = arr_go_fr_57_32
						for i_fr_57 := len(arr_go_fr_57_32) - 1; i_fr_57 >= 0; i_fr_57-- {
							acc_fr_57 := res_go_fr_57
							_ = acc_fr_57
							v_fr_57 := int64(arr_go_fr_57_32[i_fr_57])
							_ = v_fr_57
							concatArr_arg_58 := []int64{v_fr_57}
							concatArr_arg_59 := acc_fr_57
							res_go_fr_57 = gopurs_runtime.IntArray(func() []int64 {
								concatNat_l_60 := concatArr_arg_58
								concatNat_r_60 := gopurs_runtime.BorrowIntArray(concatArr_arg_59)
								if len(concatNat_l_60) == 0 {
									return concatNat_r_60
								}
								if len(concatNat_r_60) == 0 {
									return concatNat_l_60
								}
								concatNat_out_60 := make([]int64, len(concatNat_l_60)+len(concatNat_r_60))
								copy(concatNat_out_60, concatNat_l_60)
								copy(concatNat_out_60[len(concatNat_l_60):], concatNat_r_60)
								return concatNat_out_60
							}())
						}
					} else {
						arr_go_fr_57 := gopurs_runtime.BorrowIntArray(arr_val_fr_57)
						_ = arr_go_fr_57
						for i_fr_57 := len(arr_go_fr_57) - 1; i_fr_57 >= 0; i_fr_57-- {
							acc_fr_57 := res_go_fr_57
							_ = acc_fr_57
							v_fr_57 := arr_go_fr_57[i_fr_57]
							_ = v_fr_57
							concatArr_arg_61 := []int64{v_fr_57}
							concatArr_arg_62 := acc_fr_57
							res_go_fr_57 = gopurs_runtime.IntArray(func() []int64 {
								concatNat_l_63 := concatArr_arg_61
								concatNat_r_63 := gopurs_runtime.BorrowIntArray(concatArr_arg_62)
								if len(concatNat_l_63) == 0 {
									return concatNat_r_63
								}
								if len(concatNat_r_63) == 0 {
									return concatNat_l_63
								}
								concatNat_out_63 := make([]int64, len(concatNat_l_63)+len(concatNat_r_63))
								copy(concatNat_out_63, concatNat_l_63)
								copy(concatNat_out_63[len(concatNat_l_63):], concatNat_r_63)
								return concatNat_out_63
							}())
						}
					}
					return res_go_fr_57
				}()
				concatArr_arg_65 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
				__t78 = func() []int64 {
					concatNat_l_66 := gopurs_runtime.BorrowIntArray(concatArr_arg_64)
					concatNat_r_66 := concatArr_arg_65
					if len(concatNat_l_66) == 0 {
						return concatNat_r_66
					}
					if len(concatNat_r_66) == 0 {
						return concatNat_l_66
					}
					concatNat_out_66 := make([]int64, len(concatNat_l_66)+len(concatNat_r_66))
					copy(concatNat_out_66, concatNat_l_66)
					copy(concatNat_out_66[len(concatNat_l_66):], concatNat_r_66)
					return concatNat_out_66
				}()
				goto end_branch_78
			case 227416251:
				concatArr_arg_67 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
				concatArr_arg_75 := func() gopurs_runtime.Value {
					arr_val_fr_68 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
					_ = arr_val_fr_68
					res_go_fr_68 := gopurs_runtime.Array(nil)
					if arr_val_fr_68.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_68_32 := gopurs_runtime.Int32Slice(arr_val_fr_68)
						_ = arr_go_fr_68_32
						for i_fr_68 := len(arr_go_fr_68_32) - 1; i_fr_68 >= 0; i_fr_68-- {
							acc_fr_68 := res_go_fr_68
							_ = acc_fr_68
							v_fr_68 := int64(arr_go_fr_68_32[i_fr_68])
							_ = v_fr_68
							concatArr_arg_69 := []int64{v_fr_68}
							concatArr_arg_70 := acc_fr_68
							res_go_fr_68 = gopurs_runtime.IntArray(func() []int64 {
								concatNat_l_71 := concatArr_arg_69
								concatNat_r_71 := gopurs_runtime.BorrowIntArray(concatArr_arg_70)
								if len(concatNat_l_71) == 0 {
									return concatNat_r_71
								}
								if len(concatNat_r_71) == 0 {
									return concatNat_l_71
								}
								concatNat_out_71 := make([]int64, len(concatNat_l_71)+len(concatNat_r_71))
								copy(concatNat_out_71, concatNat_l_71)
								copy(concatNat_out_71[len(concatNat_l_71):], concatNat_r_71)
								return concatNat_out_71
							}())
						}
					} else {
						arr_go_fr_68 := gopurs_runtime.BorrowIntArray(arr_val_fr_68)
						_ = arr_go_fr_68
						for i_fr_68 := len(arr_go_fr_68) - 1; i_fr_68 >= 0; i_fr_68-- {
							acc_fr_68 := res_go_fr_68
							_ = acc_fr_68
							v_fr_68 := arr_go_fr_68[i_fr_68]
							_ = v_fr_68
							concatArr_arg_72 := []int64{v_fr_68}
							concatArr_arg_73 := acc_fr_68
							res_go_fr_68 = gopurs_runtime.IntArray(func() []int64 {
								concatNat_l_74 := concatArr_arg_72
								concatNat_r_74 := gopurs_runtime.BorrowIntArray(concatArr_arg_73)
								if len(concatNat_l_74) == 0 {
									return concatNat_r_74
								}
								if len(concatNat_r_74) == 0 {
									return concatNat_l_74
								}
								concatNat_out_74 := make([]int64, len(concatNat_l_74)+len(concatNat_r_74))
								copy(concatNat_out_74, concatNat_l_74)
								copy(concatNat_out_74[len(concatNat_l_74):], concatNat_r_74)
								return concatNat_out_74
							}())
						}
					}
					return res_go_fr_68
				}()
				concatArr_arg_76 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
				__t78 = func() []int64 {
					concatNat_p0_77 := concatArr_arg_67
					concatNat_p1_77 := gopurs_runtime.BorrowIntArray(concatArr_arg_75)
					concatNat_p2_77 := concatArr_arg_76
					concatNat_n_77 := ((len(concatNat_p0_77)) + (len(concatNat_p1_77))) + (len(concatNat_p2_77))
					_ = concatNat_n_77
					if concatNat_n_77 == 0 {
						return []int64{}
					}
					concatNat_out_77 := make([]int64, concatNat_n_77)
					concatNat_pos_77 := 0
					concatNat_pos_77 += copy(concatNat_out_77[concatNat_pos_77:], concatNat_p0_77)
					concatNat_pos_77 += copy(concatNat_out_77[concatNat_pos_77:], concatNat_p1_77)
					concatNat_pos_77 += copy(concatNat_out_77[concatNat_pos_77:], concatNat_p2_77)
					_ = concatNat_pos_77
					return concatNat_out_77
				}()
				goto end_branch_78
			}
		}
		{
			__t78 = gopurs_runtime.Fail[[]int64]("Failed pattern match")
		}
	end_branch_78:
		arrayEq_arg_79 := __t78
		_ = arrayEq_arg_79
		arrayEq_arg_80 := expected_2
		_ = arrayEq_arg_80
		__ffi_effect_arg_81 := func() bool {
			arrayEq_leftValue := arrayEq_arg_79
			arrayEq_rightValue := arrayEq_arg_80
			arrayEq_left_81 := arrayEq_leftValue
			_ = arrayEq_left_81
			arrayEq_right_81 := arrayEq_rightValue
			_ = arrayEq_right_81
			return gopurs_runtime.EqualIntArray(arrayEq_left_81, arrayEq_right_81)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_81)
		seen_9_82 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_10_83 func(int64) gopurs_runtime.Value = func(x_10 int64) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_11_84 := Data_Show_ShowIntImpl(x_10)
				refMod_ref_87 := seen_9_82
				refMod_st_87 := gopurs_runtime.AsEffectRef(refMod_ref_87)
				refMod_st_87.Mu.Lock()
				refMod_cur_87 := refMod_st_87.Val
				concatArr_arg_88 := refMod_cur_87
				concatArr_arg_89 := []int64{x_10}
				refMod_st_87.Val = gopurs_runtime.IntArray(func() []int64 {
					concatNat_l_90 := gopurs_runtime.BorrowIntArray(concatArr_arg_88)
					concatNat_r_90 := concatArr_arg_89
					if len(concatNat_l_90) == 0 {
						return concatNat_r_90
					}
					if len(concatNat_r_90) == 0 {
						return concatNat_l_90
					}
					concatNat_out_90 := make([]int64, len(concatNat_l_90)+len(concatNat_r_90))
					copy(concatNat_out_90, concatNat_l_90)
					copy(concatNat_out_90[len(concatNat_l_90):], concatNat_r_90)
					return concatNat_out_90
				}())
				refMod_val_87 := gopurs_runtime.Value{}
				_ = refMod_val_87
				refMod_st_87.Mu.Unlock()
				f_prime__13_85 := func(x_14 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_14
				}
				return gopurs_runtime.NormalizeStringValue(f_prime__13_85(gopurs_runtime.Str(__local_var_11_84)))
			})
		}
		_ = Call_local_Main_visit_10_83
		var visit_10_83 gopurs_runtime.Value
		_ = visit_10_83
		visit_10_83 = gopurs_runtime.Func(func(x_10_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_10_83(x_10_loop_val.IntVal)
		})
		var __t117 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t117 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__11_94 := gopurs_runtime.Apply(Call_local_Main_visit_10_83(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal), gopurs_runtime.Value{})
					__pctor_app_95_0 := a_prime__11_94
					f_prime__11_93 := func(__pa_95_900095 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_95_0, __pa_95_900095}))}
					}
					a_prime__11_92 := f_prime__11_93(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_92))}))}
				})
				goto end_branch_117
			case 2375191994:
				__t117 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_cb_99 := visit_10_83
					a_prime__11_98 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_99 := gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0))
						traverseEff_out_99 := make([]gopurs_runtime.Value, len(traverseEff_src_99))
						for traverseEff_i_99, traverseEff_v_99 := range traverseEff_src_99 {
							_ = traverseEff_i_99
							traverseEff_out_99[traverseEff_i_99] = gopurs_runtime.Apply2(traverseEff_cb_99, gopurs_runtime.Int(traverseEff_v_99), gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_99)
					}(gopurs_runtime.Value{})
					__pctor_app_100_0 := a_prime__11_98
					f_prime__11_97 := func(__pa_100_900100 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_100_0, __pa_100_900100}))}
					}
					a_prime__12_101 := gopurs_runtime.Apply(Call_local_Main_visit_10_83(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal), gopurs_runtime.Value{})
					a_prime__11_96 := f_prime__11_97(a_prime__12_101)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_96))}))}
				})
				goto end_branch_117
			case 227416251:
				__t117 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__11_107 := gopurs_runtime.Apply(Call_local_Main_visit_10_83(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal), gopurs_runtime.Value{})
					a_prime__11_106 := GRec_Main_2885849030{a_prime__11_107.StrVal()}
					__pctor_app_108_0 := a_prime__11_106
					_ = __pctor_app_108_0
					f_prime__11_105 := func(__pa_108_900108 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_108_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
						}(), __pa_108_900108}))}
					}
					a_prime__11_104 := f_prime__11_105(gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1))
					f_prime__11_103 := func(_dollar_rt0_1_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, a_prime__11_104, _dollar_rt0_1_12)
					}
					traverseEff_cb_113 := visit_10_83
					a_prime__12_112 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_113 := gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a))
						traverseEff_out_113 := make([]gopurs_runtime.Value, len(traverseEff_src_113))
						for traverseEff_i_113, traverseEff_v_113 := range traverseEff_src_113 {
							_ = traverseEff_i_113
							traverseEff_out_113[traverseEff_i_113] = gopurs_runtime.Apply2(traverseEff_cb_113, gopurs_runtime.Int(traverseEff_v_113), gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_113)
					}(gopurs_runtime.Value{})
					a_prime__12_111 := struct {
						P_a []string
					}{gopurs_runtime.BorrowStringArray(a_prime__12_112)}
					__pctor_app_114_0 := a_prime__12_111
					_ = __pctor_app_114_0
					f_prime__12_110 := func(__pa_114_900114 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_114_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.StringArray(orig.P_a))
						}(), __pa_114_900114}))}
					}
					a_prime__13_116 := gopurs_runtime.Apply(Call_local_Main_visit_10_83(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal), gopurs_runtime.Value{})
					a_prime__13_115 := GRec_Main_2885849030{a_prime__13_116.StrVal()}
					_ = a_prime__13_115
					a_prime__12_109 := f_prime__12_110(func() gopurs_runtime.Value {
						orig := a_prime__13_115
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
					}())
					a_prime__11_102 := f_prime__11_103(a_prime__12_109)
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(a_prime__11_102)}))}
				})
				goto end_branch_117
			}
		}
		{
			__t117 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_117:
		traversed_11_91 := gopurs_runtime.Apply(__t117, gopurs_runtime.Value{})
		_ = traversed_11_91
		__ffi_effect_arg_119 := gopurs_runtime.ConcatString(name_0, " - traverse")
		_ = __ffi_effect_arg_119
		var _dollar_cse_2_12_120 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = _dollar_cse_2_12_120
		var __t121 bool
		{
			if traversed_11_91.Type == 9 && traversed_11_91.IntVal == 3720114489 {
				__t121 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_121
			}
		}
		{
			if traversed_11_91.Type == 9 && traversed_11_91.IntVal == 2375191994 {
				__t121 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_12_120.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_121
			}
		}
		{
			__t121 = (traversed_11_91.Type == 9 && traversed_11_91.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_12_120.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_91.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_121:
		__ffi_effect_arg_122 := __t121
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_119, __ffi_effect_arg_122)
		refRd_st_124 := gopurs_runtime.AsEffectRef(seen_9_82)
		refRd_st_124.Mu.Lock()
		refRd_val_124 := refRd_st_124.Val
		refRd_st_124.Mu.Unlock()
		visited_13_123 := refRd_val_124
		__ffi_effect_arg_126 := gopurs_runtime.ConcatString(name_0, " - traverse order")
		arrayEq_arg_127 := visited_13_123
		_ = arrayEq_arg_127
		arrayEq_arg_128 := expected_2
		_ = arrayEq_arg_128
		__ffi_effect_arg_129 := func() bool {
			arrayEq_leftValue := arrayEq_arg_127
			arrayEq_rightValue := arrayEq_arg_128
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_126, __ffi_effect_arg_129)
		refWr_st_131 := gopurs_runtime.AsEffectRef(seen_9_82)
		refWr_st_131.Mu.Lock()
		refWr_st_131.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_131.Mu.Unlock()
		var __t137 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test1[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = Call_local_Main_visit_10_83(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal)
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1
				__adt_pack_0.F0.V0 = &__adt_pack_0.F1
				__t137 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
				goto end_branch_137
			case 2375191994:
				arrayIntrinsic_arg_133 := visit_10_83
				_ = arrayIntrinsic_arg_133
				arrayIntrinsic_arg_134 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				_ = arrayIntrinsic_arg_134
				__adt_pack_1 := new(struct {
					F0 Constructor_Main_Test2[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]
				})
				__adt_pack_1.F0.Rc = 1
				__adt_pack_1.F1.Rc = 1
				__adt_pack_1.F1.V0 = func() []gopurs_runtime.Value {
					arr_val_arrayMap15 := arrayIntrinsic_arg_134
					_ = arr_val_arrayMap15
					arrayIntrinsic_callback_135 := arrayIntrinsic_arg_133
					_ = arrayIntrinsic_callback_135
					var res_go_arrayMap15 []gopurs_runtime.Value
					if arr_go_arrayMap15_i32, arr_go_arrayMap15_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok32 {
						res_go_arrayMap15 = make([]gopurs_runtime.Value, len(arr_go_arrayMap15_i32))
						for i_arrayMap15, v_arrayMap15_i32 := range arr_go_arrayMap15_i32 {
							v_arrayMap15 := int64(v_arrayMap15_i32)
							res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_135, gopurs_runtime.Int(v_arrayMap15))
						}
					} else {
						if arr_go_arrayMap15_i64, arr_go_arrayMap15_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok64 {
							res_go_arrayMap15 = make([]gopurs_runtime.Value, len(arr_go_arrayMap15_i64))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15_i64 {
								res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_135, gopurs_runtime.Int(v_arrayMap15))
							}
						} else {
							arr_go_arrayMap15_box := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
							_ = arr_go_arrayMap15_box
							res_go_arrayMap15 = make([]gopurs_runtime.Value, len(arr_go_arrayMap15_box))
							for i_arrayMap15, v_arrayMap15_box := range arr_go_arrayMap15_box {
								v_arrayMap15 := v_arrayMap15_box.IntVal
								res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_135, gopurs_runtime.Int(v_arrayMap15))
							}
						}
					}
					return res_go_arrayMap15
				}()
				__adt_pack_1.F1.V1 = Call_local_Main_visit_10_83(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal)
				__adt_pack_1.F0.V0 = &__adt_pack_1.F1
				__t137 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer(&__adt_pack_1.F0)}
				goto end_branch_137
			case 227416251:
				arrayIntrinsic_arg_135 := visit_10_83
				_ = arrayIntrinsic_arg_135
				arrayIntrinsic_arg_136 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
				_ = arrayIntrinsic_arg_136
				__t137 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{Call_local_Main_visit_10_83(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal)}, ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{func() []gopurs_runtime.Value {
					arr_val_arrayMap17 := arrayIntrinsic_arg_136
					_ = arr_val_arrayMap17
					arrayIntrinsic_callback_137 := arrayIntrinsic_arg_135
					_ = arrayIntrinsic_callback_137
					var res_go_arrayMap17 []gopurs_runtime.Value
					if arr_go_arrayMap17_i32, arr_go_arrayMap17_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap17); arr_go_arrayMap17_ok32 {
						res_go_arrayMap17 = make([]gopurs_runtime.Value, len(arr_go_arrayMap17_i32))
						for i_arrayMap17, v_arrayMap17_i32 := range arr_go_arrayMap17_i32 {
							v_arrayMap17 := int64(v_arrayMap17_i32)
							res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_137, gopurs_runtime.Int(v_arrayMap17))
						}
					} else {
						if arr_go_arrayMap17_i64, arr_go_arrayMap17_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap17); arr_go_arrayMap17_ok64 {
							res_go_arrayMap17 = make([]gopurs_runtime.Value, len(arr_go_arrayMap17_i64))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17_i64 {
								res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_137, gopurs_runtime.Int(v_arrayMap17))
							}
						} else {
							arr_go_arrayMap17_box := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
							_ = arr_go_arrayMap17_box
							res_go_arrayMap17 = make([]gopurs_runtime.Value, len(arr_go_arrayMap17_box))
							for i_arrayMap17, v_arrayMap17_box := range arr_go_arrayMap17_box {
								v_arrayMap17 := v_arrayMap17_box.IntVal
								res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_137, gopurs_runtime.Int(v_arrayMap17))
							}
						}
					}
					return res_go_arrayMap17
				}()}, GRec_Main_323473849{Call_local_Main_visit_10_83(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal)}})}}))}
				goto end_branch_137
			}
		}
		{
			__t137 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_137:
		__local_var_16_132 := __t137
		_ = __local_var_16_132
		var __t164 gopurs_runtime.Value
		if __local_var_16_132.Type == 9 {
			switch __local_var_16_132.IntVal {
			case 3720114489:
				__t164 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__17_141 := gopurs_runtime.Apply(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0).V0, gopurs_runtime.Value{})
					__pctor_app_142_0 := a_prime__17_141
					f_prime__17_140 := func(__pa_142_900142 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_142_0, __pa_142_900142}))}
					}
					a_prime__17_139 := f_prime__17_140(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_139))}))}
				})
				goto end_branch_164
			case 2375191994:
				__t164 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__17_145 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_146 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0).V0
						traverseEff_out_146 := make([]gopurs_runtime.Value, len(traverseEff_src_146))
						for traverseEff_i_146, traverseEff_v_146 := range traverseEff_src_146 {
							_ = traverseEff_i_146
							traverseEff_out_146[traverseEff_i_146] = gopurs_runtime.Apply(traverseEff_v_146, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_146)
					}(gopurs_runtime.Value{})
					__pctor_app_147_0 := a_prime__17_145
					f_prime__17_144 := func(__pa_147_900147 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_147_0, __pa_147_900147}))}
					}
					a_prime__18_148 := gopurs_runtime.Apply(((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0).V1, gopurs_runtime.Value{})
					a_prime__17_143 := f_prime__17_144(a_prime__18_148)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_143))}))}
				})
				goto end_branch_164
			case 227416251:
				__t164 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__17_154 := gopurs_runtime.Apply(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0.P_x).V0.P_a, gopurs_runtime.Value{})
					a_prime__17_153 := GRec_Main_2885849030{a_prime__17_154.StrVal()}
					__pctor_app_155_0 := a_prime__17_153
					_ = __pctor_app_155_0
					f_prime__17_152 := func(__pa_155_900155 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_155_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
						}(), __pa_155_900155}))}
					}
					a_prime__17_151 := f_prime__17_152(gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0.P_x).V1))
					f_prime__17_150 := func(_dollar_rt0_1_18 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, a_prime__17_151, _dollar_rt0_1_18)
					}
					a_prime__18_159 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_160 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0.P_y).V0.P_a
						traverseEff_out_160 := make([]gopurs_runtime.Value, len(traverseEff_src_160))
						for traverseEff_i_160, traverseEff_v_160 := range traverseEff_src_160 {
							_ = traverseEff_i_160
							traverseEff_out_160[traverseEff_i_160] = gopurs_runtime.Apply(traverseEff_v_160, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_160)
					}(gopurs_runtime.Value{})
					a_prime__18_158 := struct {
						P_a []string
					}{gopurs_runtime.BorrowStringArray(a_prime__18_159)}
					__pctor_app_161_0 := a_prime__18_158
					_ = __pctor_app_161_0
					f_prime__18_157 := func(__pa_161_900161 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_161_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.StringArray(orig.P_a))
						}(), __pa_161_900161}))}
					}
					a_prime__19_163 := gopurs_runtime.Apply(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_132.UnsafePtr).V0.P_y).V1.P_a, gopurs_runtime.Value{})
					a_prime__19_162 := GRec_Main_2885849030{a_prime__19_163.StrVal()}
					_ = a_prime__19_162
					a_prime__18_156 := f_prime__18_157(func() gopurs_runtime.Value {
						orig := a_prime__19_162
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
					}())
					a_prime__17_149 := f_prime__17_150(a_prime__18_156)
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(a_prime__17_149)}))}
				})
				goto end_branch_164
			}
		}
		{
			__t164 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_164:
		sequenced_17_138 := gopurs_runtime.Apply(__t164, gopurs_runtime.Value{})
		_ = sequenced_17_138
		__ffi_effect_arg_166 := gopurs_runtime.ConcatString(name_0, " - sequence")
		_ = __ffi_effect_arg_166
		var _dollar_cse_2_18_167 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = _dollar_cse_2_18_167
		var __t168 bool
		{
			if sequenced_17_138.Type == 9 && sequenced_17_138.IntVal == 3720114489 {
				__t168 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_168
			}
		}
		{
			if sequenced_17_138.Type == 9 && sequenced_17_138.IntVal == 2375191994 {
				__t168 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_18_167.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_168
			}
		}
		{
			__t168 = (sequenced_17_138.Type == 9 && sequenced_17_138.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_18_167.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_138.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_168:
		__ffi_effect_arg_169 := __t168
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_166, __ffi_effect_arg_169)
		refRd_st_171 := gopurs_runtime.AsEffectRef(seen_9_82)
		refRd_st_171.Mu.Lock()
		refRd_val_171 := refRd_st_171.Val
		refRd_st_171.Mu.Unlock()
		sequencedOrder_19_170 := refRd_val_171
		__ffi_effect_arg_173 := gopurs_runtime.ConcatString(name_0, " - sequence order")
		arrayEq_arg_174 := sequencedOrder_19_170
		_ = arrayEq_arg_174
		arrayEq_arg_175 := expected_2
		_ = arrayEq_arg_175
		__ffi_effect_arg_176 := func() bool {
			arrayEq_leftValue := arrayEq_arg_174
			arrayEq_rightValue := arrayEq_arg_175
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_173, __ffi_effect_arg_176)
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("x", "y")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("a")
