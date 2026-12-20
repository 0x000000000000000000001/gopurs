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
		var __t73 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t73 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_73
			case 2375191994:
				concatArr_arg_62 := func() gopurs_runtime.Value {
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
							res_go_fr_57 = gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_58), concatArr_arg_59)
						}
					} else {
						arr_go_fr_57 := gopurs_runtime.BorrowIntArray(arr_val_fr_57)
						_ = arr_go_fr_57
						for i_fr_57 := len(arr_go_fr_57) - 1; i_fr_57 >= 0; i_fr_57-- {
							acc_fr_57 := res_go_fr_57
							_ = acc_fr_57
							v_fr_57 := arr_go_fr_57[i_fr_57]
							_ = v_fr_57
							concatArr_arg_60 := []int64{v_fr_57}
							concatArr_arg_61 := acc_fr_57
							res_go_fr_57 = gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_60), concatArr_arg_61)
						}
					}
					return res_go_fr_57
				}()
				concatArr_arg_63 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
				__t73 = gopurs_runtime.ConcatArrayPair(concatArr_arg_62, gopurs_runtime.IntArray(concatArr_arg_63))
				goto end_branch_73
			case 227416251:
				concatArr_arg_64 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
				concatArr_arg_70 := func() gopurs_runtime.Value {
					arr_val_fr_65 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
					_ = arr_val_fr_65
					res_go_fr_65 := gopurs_runtime.Array(nil)
					if arr_val_fr_65.Type == gopurs_runtime.TypeInt32Array {
						arr_go_fr_65_32 := gopurs_runtime.Int32Slice(arr_val_fr_65)
						_ = arr_go_fr_65_32
						for i_fr_65 := len(arr_go_fr_65_32) - 1; i_fr_65 >= 0; i_fr_65-- {
							acc_fr_65 := res_go_fr_65
							_ = acc_fr_65
							v_fr_65 := int64(arr_go_fr_65_32[i_fr_65])
							_ = v_fr_65
							concatArr_arg_66 := []int64{v_fr_65}
							concatArr_arg_67 := acc_fr_65
							res_go_fr_65 = gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_66), concatArr_arg_67)
						}
					} else {
						arr_go_fr_65 := gopurs_runtime.BorrowIntArray(arr_val_fr_65)
						_ = arr_go_fr_65
						for i_fr_65 := len(arr_go_fr_65) - 1; i_fr_65 >= 0; i_fr_65-- {
							acc_fr_65 := res_go_fr_65
							_ = acc_fr_65
							v_fr_65 := arr_go_fr_65[i_fr_65]
							_ = v_fr_65
							concatArr_arg_68 := []int64{v_fr_65}
							concatArr_arg_69 := acc_fr_65
							res_go_fr_65 = gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_68), concatArr_arg_69)
						}
					}
					return res_go_fr_65
				}()
				concatArr_arg_71 := gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_64), concatArr_arg_70)
				concatArr_arg_72 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
				__t73 = gopurs_runtime.ConcatArrayPair(concatArr_arg_71, gopurs_runtime.IntArray(concatArr_arg_72))
				goto end_branch_73
			}
		}
		{
			__t73 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_73:
		arrayEq_arg_74 := __t73
		_ = arrayEq_arg_74
		arrayEq_arg_75 := expected_2
		_ = arrayEq_arg_75
		__ffi_effect_arg_76 := func() bool {
			arrayEq_leftValue := arrayEq_arg_74
			arrayEq_rightValue := arrayEq_arg_75
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_56, __ffi_effect_arg_76)
		seen_9_77 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_10_78 func(int64) gopurs_runtime.Value = func(x_10 int64) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_11_79 := Data_Show_ShowIntImpl(x_10)
				refMod_ref_82 := seen_9_77
				refMod_st_82 := gopurs_runtime.AsEffectRef(refMod_ref_82)
				refMod_st_82.Mu.Lock()
				refMod_cur_82 := refMod_st_82.Val
				concatArr_arg_83 := refMod_cur_82
				concatArr_arg_84 := []int64{x_10}
				refMod_st_82.Val = gopurs_runtime.ConcatArrayPair(concatArr_arg_83, gopurs_runtime.IntArray(concatArr_arg_84))
				refMod_val_82 := gopurs_runtime.Value{}
				_ = refMod_val_82
				refMod_st_82.Mu.Unlock()
				f_prime__13_80 := func(x_14 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_14
				}
				return gopurs_runtime.NormalizeStringValue(f_prime__13_80(gopurs_runtime.Str(__local_var_11_79)))
			})
		}
		_ = Call_local_Main_visit_10_78
		var visit_10_78 gopurs_runtime.Value
		_ = visit_10_78
		visit_10_78 = gopurs_runtime.Func(func(x_10_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_10_78(x_10_loop_val.IntVal)
		})
		var __t111 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t111 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__11_88 := gopurs_runtime.Apply(Call_local_Main_visit_10_78(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal), gopurs_runtime.Value{})
					__pctor_app_89_0 := a_prime__11_88
					f_prime__11_87 := func(__pa_89_900089 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_89_0, __pa_89_900089}))}
					}
					a_prime__11_86 := f_prime__11_87(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_86))}))}
				})
				goto end_branch_111
			case 2375191994:
				__t111 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_cb_93 := visit_10_78
					a_prime__11_92 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_93 := gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0))
						traverseEff_out_93 := make([]gopurs_runtime.Value, len(traverseEff_src_93))
						for traverseEff_i_93, traverseEff_v_93 := range traverseEff_src_93 {
							_ = traverseEff_i_93
							traverseEff_out_93[traverseEff_i_93] = gopurs_runtime.Apply2(traverseEff_cb_93, gopurs_runtime.Int(traverseEff_v_93), gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_93)
					}(gopurs_runtime.Value{})
					__pctor_app_94_0 := a_prime__11_92
					f_prime__11_91 := func(__pa_94_900094 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_94_0, __pa_94_900094}))}
					}
					a_prime__12_95 := gopurs_runtime.Apply(Call_local_Main_visit_10_78(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal), gopurs_runtime.Value{})
					a_prime__11_90 := f_prime__11_91(a_prime__12_95)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__11_90))}))}
				})
				goto end_branch_111
			case 227416251:
				__t111 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__11_101 := gopurs_runtime.Apply(Call_local_Main_visit_10_78(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal), gopurs_runtime.Value{})
					a_prime__11_100 := GRec_Main_2885849030{a_prime__11_101.StrVal()}
					__pctor_app_102_0 := a_prime__11_100
					_ = __pctor_app_102_0
					f_prime__11_99 := func(__pa_102_900102 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_102_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
						}(), __pa_102_900102}))}
					}
					a_prime__11_98 := f_prime__11_99(gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1))
					f_prime__11_97 := func(_dollar_rt0_1_12 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, a_prime__11_98, _dollar_rt0_1_12)
					}
					traverseEff_cb_107 := visit_10_78
					a_prime__12_106 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_107 := gopurs_runtime.UnboxIntArray(gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a))
						traverseEff_out_107 := make([]gopurs_runtime.Value, len(traverseEff_src_107))
						for traverseEff_i_107, traverseEff_v_107 := range traverseEff_src_107 {
							_ = traverseEff_i_107
							traverseEff_out_107[traverseEff_i_107] = gopurs_runtime.Apply2(traverseEff_cb_107, gopurs_runtime.Int(traverseEff_v_107), gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_107)
					}(gopurs_runtime.Value{})
					a_prime__12_105 := struct {
						P_a []string
					}{gopurs_runtime.BorrowStringArray(a_prime__12_106)}
					__pctor_app_108_0 := a_prime__12_105
					_ = __pctor_app_108_0
					f_prime__12_104 := func(__pa_108_900108 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_108_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.StringArray(orig.P_a))
						}(), __pa_108_900108}))}
					}
					a_prime__13_110 := gopurs_runtime.Apply(Call_local_Main_visit_10_78(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal), gopurs_runtime.Value{})
					a_prime__13_109 := GRec_Main_2885849030{a_prime__13_110.StrVal()}
					_ = a_prime__13_109
					a_prime__12_103 := f_prime__12_104(func() gopurs_runtime.Value {
						orig := a_prime__13_109
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
					}())
					a_prime__11_96 := f_prime__11_97(a_prime__12_103)
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(a_prime__11_96)}))}
				})
				goto end_branch_111
			}
		}
		{
			__t111 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_111:
		traversed_11_85 := gopurs_runtime.Apply(__t111, gopurs_runtime.Value{})
		_ = traversed_11_85
		__ffi_effect_arg_113 := gopurs_runtime.ConcatString(name_0, " - traverse")
		_ = __ffi_effect_arg_113
		var _dollar_cse_2_12_114 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_2()))
		_ = _dollar_cse_2_12_114
		var __t115 bool
		{
			if traversed_11_85.Type == 9 && traversed_11_85.IntVal == 3720114489 {
				__t115 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_115
			}
		}
		{
			if traversed_11_85.Type == 9 && traversed_11_85.IntVal == 2375191994 {
				__t115 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_12_114.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_115
			}
		}
		{
			__t115 = (traversed_11_85.Type == 9 && traversed_11_85.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_12_114.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_11_85.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_115:
		__ffi_effect_arg_116 := __t115
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_113, __ffi_effect_arg_116)
		refRd_st_118 := gopurs_runtime.AsEffectRef(seen_9_77)
		refRd_st_118.Mu.Lock()
		refRd_val_118 := refRd_st_118.Val
		refRd_st_118.Mu.Unlock()
		visited_13_117 := refRd_val_118
		__ffi_effect_arg_120 := gopurs_runtime.ConcatString(name_0, " - traverse order")
		arrayEq_arg_121 := visited_13_117
		_ = arrayEq_arg_121
		arrayEq_arg_122 := expected_2
		_ = arrayEq_arg_122
		__ffi_effect_arg_123 := func() bool {
			arrayEq_leftValue := arrayEq_arg_121
			arrayEq_rightValue := arrayEq_arg_122
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_120, __ffi_effect_arg_123)
		refWr_st_125 := gopurs_runtime.AsEffectRef(seen_9_77)
		refWr_st_125.Mu.Lock()
		refWr_st_125.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_125.Mu.Unlock()
		var __t131 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test1[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = Call_local_Main_visit_10_78(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal)
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1
				__adt_pack_0.F0.V0 = &__adt_pack_0.F1
				__t131 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
				goto end_branch_131
			case 2375191994:
				arrayIntrinsic_arg_127 := visit_10_78
				_ = arrayIntrinsic_arg_127
				arrayIntrinsic_arg_128 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				_ = arrayIntrinsic_arg_128
				__adt_pack_1 := new(struct {
					F0 Constructor_Main_Test2[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]
				})
				__adt_pack_1.F0.Rc = 1
				__adt_pack_1.F1.Rc = 1
				__adt_pack_1.F1.V0 = func() []gopurs_runtime.Value {
					arr_val_arrayMap15 := arrayIntrinsic_arg_128
					_ = arr_val_arrayMap15
					arrayIntrinsic_callback_129 := arrayIntrinsic_arg_127
					_ = arrayIntrinsic_callback_129
					var res_go_arrayMap15 []gopurs_runtime.Value
					if arr_go_arrayMap15_i32, arr_go_arrayMap15_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok32 {
						res_go_arrayMap15 = make([]gopurs_runtime.Value, len(arr_go_arrayMap15_i32))
						for i_arrayMap15, v_arrayMap15_i32 := range arr_go_arrayMap15_i32 {
							v_arrayMap15 := int64(v_arrayMap15_i32)
							res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_129, gopurs_runtime.Int(v_arrayMap15))
						}
					} else {
						if arr_go_arrayMap15_i64, arr_go_arrayMap15_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap15); arr_go_arrayMap15_ok64 {
							res_go_arrayMap15 = make([]gopurs_runtime.Value, len(arr_go_arrayMap15_i64))
							for i_arrayMap15, v_arrayMap15 := range arr_go_arrayMap15_i64 {
								res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_129, gopurs_runtime.Int(v_arrayMap15))
							}
						} else {
							arr_go_arrayMap15_box := gopurs_runtime.ArrayValues(arr_val_arrayMap15)
							_ = arr_go_arrayMap15_box
							res_go_arrayMap15 = make([]gopurs_runtime.Value, len(arr_go_arrayMap15_box))
							for i_arrayMap15, v_arrayMap15_box := range arr_go_arrayMap15_box {
								v_arrayMap15 := v_arrayMap15_box.IntVal
								res_go_arrayMap15[i_arrayMap15] = gopurs_runtime.Apply(arrayIntrinsic_callback_129, gopurs_runtime.Int(v_arrayMap15))
							}
						}
					}
					return res_go_arrayMap15
				}()
				__adt_pack_1.F1.V1 = Call_local_Main_visit_10_78(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal)
				__adt_pack_1.F0.V0 = &__adt_pack_1.F1
				__t131 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer(&__adt_pack_1.F0)}
				goto end_branch_131
			case 227416251:
				arrayIntrinsic_arg_129 := visit_10_78
				_ = arrayIntrinsic_arg_129
				arrayIntrinsic_arg_130 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a)
				_ = arrayIntrinsic_arg_130
				__t131 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{Call_local_Main_visit_10_78(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal)}, ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{func() []gopurs_runtime.Value {
					arr_val_arrayMap17 := arrayIntrinsic_arg_130
					_ = arr_val_arrayMap17
					arrayIntrinsic_callback_131 := arrayIntrinsic_arg_129
					_ = arrayIntrinsic_callback_131
					var res_go_arrayMap17 []gopurs_runtime.Value
					if arr_go_arrayMap17_i32, arr_go_arrayMap17_ok32 := gopurs_runtime.BorrowInt32Slice(arr_val_arrayMap17); arr_go_arrayMap17_ok32 {
						res_go_arrayMap17 = make([]gopurs_runtime.Value, len(arr_go_arrayMap17_i32))
						for i_arrayMap17, v_arrayMap17_i32 := range arr_go_arrayMap17_i32 {
							v_arrayMap17 := int64(v_arrayMap17_i32)
							res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_131, gopurs_runtime.Int(v_arrayMap17))
						}
					} else {
						if arr_go_arrayMap17_i64, arr_go_arrayMap17_ok64 := gopurs_runtime.BorrowInt64Slice(arr_val_arrayMap17); arr_go_arrayMap17_ok64 {
							res_go_arrayMap17 = make([]gopurs_runtime.Value, len(arr_go_arrayMap17_i64))
							for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17_i64 {
								res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_131, gopurs_runtime.Int(v_arrayMap17))
							}
						} else {
							arr_go_arrayMap17_box := gopurs_runtime.ArrayValues(arr_val_arrayMap17)
							_ = arr_go_arrayMap17_box
							res_go_arrayMap17 = make([]gopurs_runtime.Value, len(arr_go_arrayMap17_box))
							for i_arrayMap17, v_arrayMap17_box := range arr_go_arrayMap17_box {
								v_arrayMap17 := v_arrayMap17_box.IntVal
								res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_131, gopurs_runtime.Int(v_arrayMap17))
							}
						}
					}
					return res_go_arrayMap17
				}()}, GRec_Main_323473849{Call_local_Main_visit_10_78(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal)}})}}))}
				goto end_branch_131
			}
		}
		{
			__t131 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_131:
		__local_var_16_126 := __t131
		_ = __local_var_16_126
		var __t158 gopurs_runtime.Value
		if __local_var_16_126.Type == 9 {
			switch __local_var_16_126.IntVal {
			case 3720114489:
				__t158 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__17_135 := gopurs_runtime.Apply(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0).V0, gopurs_runtime.Value{})
					__pctor_app_136_0 := a_prime__17_135
					f_prime__17_134 := func(__pa_136_900136 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_136_0, __pa_136_900136}))}
					}
					a_prime__17_133 := f_prime__17_134(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_133))}))}
				})
				goto end_branch_158
			case 2375191994:
				__t158 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__17_139 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_140 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0).V0
						traverseEff_out_140 := make([]gopurs_runtime.Value, len(traverseEff_src_140))
						for traverseEff_i_140, traverseEff_v_140 := range traverseEff_src_140 {
							_ = traverseEff_i_140
							traverseEff_out_140[traverseEff_i_140] = gopurs_runtime.Apply(traverseEff_v_140, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_140)
					}(gopurs_runtime.Value{})
					__pctor_app_141_0 := a_prime__17_139
					f_prime__17_138 := func(__pa_141_900141 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_141_0, __pa_141_900141}))}
					}
					a_prime__18_142 := gopurs_runtime.Apply(((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0).V1, gopurs_runtime.Value{})
					a_prime__17_137 := f_prime__17_138(a_prime__18_142)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__17_137))}))}
				})
				goto end_branch_158
			case 227416251:
				__t158 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__17_148 := gopurs_runtime.Apply(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0.P_x).V0.P_a, gopurs_runtime.Value{})
					a_prime__17_147 := GRec_Main_2885849030{a_prime__17_148.StrVal()}
					__pctor_app_149_0 := a_prime__17_147
					_ = __pctor_app_149_0
					f_prime__17_146 := func(__pa_149_900149 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_149_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
						}(), __pa_149_900149}))}
					}
					a_prime__17_145 := f_prime__17_146(gopurs_runtime.Int(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0.P_x).V1))
					f_prime__17_144 := func(_dollar_rt0_1_18 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, a_prime__17_145, _dollar_rt0_1_18)
					}
					a_prime__18_153 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_154 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0.P_y).V0.P_a
						traverseEff_out_154 := make([]gopurs_runtime.Value, len(traverseEff_src_154))
						for traverseEff_i_154, traverseEff_v_154 := range traverseEff_src_154 {
							_ = traverseEff_i_154
							traverseEff_out_154[traverseEff_i_154] = gopurs_runtime.Apply(traverseEff_v_154, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_154)
					}(gopurs_runtime.Value{})
					a_prime__18_152 := struct {
						P_a []string
					}{gopurs_runtime.BorrowStringArray(a_prime__18_153)}
					__pctor_app_155_0 := a_prime__18_152
					_ = __pctor_app_155_0
					f_prime__18_151 := func(__pa_155_900155 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := __pctor_app_155_0
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.StringArray(orig.P_a))
						}(), __pa_155_900155}))}
					}
					a_prime__19_157 := gopurs_runtime.Apply(((*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_16_126.UnsafePtr).V0.P_y).V1.P_a, gopurs_runtime.Value{})
					a_prime__19_156 := GRec_Main_2885849030{a_prime__19_157.StrVal()}
					_ = a_prime__19_156
					a_prime__18_150 := f_prime__18_151(func() gopurs_runtime.Value {
						orig := a_prime__19_156
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_a))
					}())
					a_prime__17_143 := f_prime__17_144(a_prime__18_150)
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(a_prime__17_143)}))}
				})
				goto end_branch_158
			}
		}
		{
			__t158 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_158:
		sequenced_17_132 := gopurs_runtime.Apply(__t158, gopurs_runtime.Value{})
		_ = sequenced_17_132
		__ffi_effect_arg_160 := gopurs_runtime.ConcatString(name_0, " - sequence")
		_ = __ffi_effect_arg_160
		var _dollar_cse_2_18_161 *Constructor_Data_Eq_Eq[[]gopurs_runtime.Value] = Rebox_Main_3790796878_1939691112(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_3()))
		_ = _dollar_cse_2_18_161
		var __t162 bool
		{
			if sequenced_17_132.Type == 9 && sequenced_17_132.IntVal == 3720114489 {
				__t162 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_162
			}
		}
		{
			if sequenced_17_132.Type == 9 && sequenced_17_132.IntVal == 2375191994 {
				__t162 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(_dollar_cse_2_18_161.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_162
			}
		}
		{
			__t162 = (sequenced_17_132.Type == 9 && sequenced_17_132.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(_dollar_cse_2_18_161.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_17_132.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_162:
		__ffi_effect_arg_163 := __t162
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_160, __ffi_effect_arg_163)
		refRd_st_165 := gopurs_runtime.AsEffectRef(seen_9_77)
		refRd_st_165.Mu.Lock()
		refRd_val_165 := refRd_st_165.Val
		refRd_st_165.Mu.Unlock()
		sequencedOrder_19_164 := refRd_val_165
		__ffi_effect_arg_167 := gopurs_runtime.ConcatString(name_0, " - sequence order")
		arrayEq_arg_168 := sequencedOrder_19_164
		_ = arrayEq_arg_168
		arrayEq_arg_169 := expected_2
		_ = arrayEq_arg_169
		__ffi_effect_arg_170 := func() bool {
			arrayEq_leftValue := arrayEq_arg_168
			arrayEq_rightValue := arrayEq_arg_169
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_167, __ffi_effect_arg_170)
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
