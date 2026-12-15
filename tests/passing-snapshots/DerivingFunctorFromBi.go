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

type GRec_Main_3884189631 = struct {
	P_x gopurs_runtime.Value
	P_y gopurs_runtime.Value
}

func Get_Main_bifoldl() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, z_2_box gopurs_runtime.Value, v_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_bifoldl(f_0_box, g_1_box, z_2_box, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_3_box)))
	})
}

func Get_Main_bifoldl1() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, z_2_box gopurs_runtime.Value, v_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_bifoldl1(f_0_box, g_1_box, z_2_box, Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_3_box)))
	})
}

func Get_Main_bifoldr() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, z_2_box gopurs_runtime.Value, v_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_bifoldr(f_0_box, g_1_box, z_2_box, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_3_box)))
	})
}

func Get_Main_bifoldr1() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(f_0_box gopurs_runtime.Value, g_1_box gopurs_runtime.Value, z_2_box gopurs_runtime.Value, v_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_bifoldr1(f_0_box, g_1_box, z_2_box, Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_3_box)))
	})
}

func Get_Main_bifoldMap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonoid_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_bifoldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](dictMonoid_0_box))
	})
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity)
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = gopurs_runtime.Apply3(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		})))
	})
	return cache_Main_eqRowCons
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})
	})
	return cache_Main_eqArray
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

var cache_Main_functorTest gopurs_runtime.Value
var once_Main_functorTest sync.Once

func Get_Main_functorTest() gopurs_runtime.Value {
	once_Main_functorTest.Do(func() {
		cache_Main_functorTest = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			if m_1.Type == 9 {
				switch m_1.IntVal {
				case 3720114489:
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.Apply(f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_1.UnsafePtr).V0).V0), ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_1.UnsafePtr).V0).V1})}))}
					goto end_branch_4
				case 2375191994:
					arrayIntrinsic_arg_0 := f_0
					_ = arrayIntrinsic_arg_0
					arrayIntrinsic_arg_1 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0).V0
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
					}(), gopurs_runtime.Apply(f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_1.UnsafePtr).V0).V1)})}))}
					goto end_branch_4
				case 227416251:
					arrayIntrinsic_arg_2 := f_0
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arrayIntrinsic_arg_3
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2930934354) GRec_Main_2735668404 {
						return GRec_Main_2735668404{record.P_x, Rebox_Main_138441832_2025483918(record.P_y)}
					}(func() GRec_Main_2930934354 {
						originalRecord := (*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x *Constructor_Data_Tuple_Tuple[struct {
								P_a gopurs_runtime.Value
							}, int64]
							P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
						}
						clone.P_x = (&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, func() GRec_Main_323473849 {
							clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_x).V0
							clone.P_a = gopurs_runtime.Apply(f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_x).V0.P_a)
							return clone
						}(), ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_x).V1})
						clone.P_y = (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
							orig := func() struct {
								P_a []gopurs_runtime.Value
							} {
								clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_y).V0
								clone.P_a = func() []gopurs_runtime.Value {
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
								}()
								return clone
							}()
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
						}(), func() gopurs_runtime.Value {
							orig := func() struct {
								P_a gopurs_runtime.Value
							} {
								clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_y).V1
								clone.P_a = gopurs_runtime.Apply(f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_y).V1.P_a)
								return clone
							}()
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
						}()})
						return clone
					}())}))}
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
	return cache_Main_functorTest
}

var cache_Main_foldableTest gopurs_runtime.Value
var once_Main_foldableTest sync.Once

func Get_Main_foldableTest() gopurs_runtime.Value {
	once_Main_foldableTest.Do(func() {
		cache_Main_foldableTest = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Semigroup0_1_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_1_0
			var Semigroup0_2_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_2_1
			var Semigroup0_3_2 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_3_2
			return gopurs_runtime.Func2(func(f_4 gopurs_runtime.Value, m_5 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t7 gopurs_runtime.Value
				if m_5.Type == 9 {
					switch m_5.IntVal {
					case 3720114489:
						__t7 = gopurs_runtime.Apply2(Semigroup0_1_0.V0, gopurs_runtime.Apply(f_4, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_5.UnsafePtr).V0).V0), gopurs_runtime.RecordGet(dictMonoid_0, "mempty"))
						goto end_branch_7
					case 2375191994:
						var Semigroup0_6_3 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
						_ = Semigroup0_6_3
						__t7 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), func() gopurs_runtime.Value {
							arr_val_fr_4 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_5.UnsafePtr).V0).V0
							_ = arr_val_fr_4
							res_go_fr_4 := gopurs_runtime.RecordGet(dictMonoid_0, "mempty")
							arr_go_fr_4 := arr_val_fr_4
							_ = arr_go_fr_4
							for i_fr_4 := len(arr_go_fr_4) - 1; i_fr_4 >= 0; i_fr_4-- {
								acc_fr_4 := res_go_fr_4
								_ = acc_fr_4
								v_fr_4 := arr_go_fr_4[i_fr_4]
								_ = v_fr_4
								res_go_fr_4 = gopurs_runtime.Apply2(Semigroup0_6_3.V0, gopurs_runtime.Apply(f_4, v_fr_4), acc_fr_4)
							}
							return res_go_fr_4
						}(), gopurs_runtime.Apply(f_4, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_5.UnsafePtr).V0).V1))
						goto end_branch_7
					case 227416251:
						var Semigroup0_6_5 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
						_ = Semigroup0_6_5
						__t7 = gopurs_runtime.Apply2(Semigroup0_2_1.V0, gopurs_runtime.Apply2(Semigroup0_3_2.V0, gopurs_runtime.Apply(f_4, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_x).V0.P_a), gopurs_runtime.RecordGet(dictMonoid_0, "mempty")), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), func() gopurs_runtime.Value {
							arr_val_fr_6 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_y).V0.P_a
							_ = arr_val_fr_6
							res_go_fr_6 := gopurs_runtime.RecordGet(dictMonoid_0, "mempty")
							arr_go_fr_6 := arr_val_fr_6
							_ = arr_go_fr_6
							for i_fr_6 := len(arr_go_fr_6) - 1; i_fr_6 >= 0; i_fr_6-- {
								acc_fr_6 := res_go_fr_6
								_ = acc_fr_6
								v_fr_6 := arr_go_fr_6[i_fr_6]
								_ = v_fr_6
								res_go_fr_6 = gopurs_runtime.Apply2(Semigroup0_6_5.V0, gopurs_runtime.Apply(f_4, v_fr_6), acc_fr_6)
							}
							return res_go_fr_6
						}(), gopurs_runtime.Apply(f_4, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_5.UnsafePtr).V0.P_y).V1.P_a)))
						goto end_branch_7
					}
				}
				{
					__t7 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_7:
				return __t7
			})
		}), gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, z_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t14 gopurs_runtime.Value
			if m_2.Type == 9 {
				switch m_2.IntVal {
				case 3720114489:
					__t14 = gopurs_runtime.Apply2(f_0, z_1, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0)
					goto end_branch_14
				case 2375191994:
					arrayIntrinsic_arg_8 := f_0
					arrayIntrinsic_arg_9 := z_1
					arrayIntrinsic_arg_10 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0)
					__t14 = gopurs_runtime.Apply2(f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_10
						res_go_foldlArray4 := arrayIntrinsic_arg_9
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_8, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V1)
					goto end_branch_14
				case 227416251:
					arrayIntrinsic_arg_11 := f_0
					arrayIntrinsic_arg_12 := gopurs_runtime.Apply2(f_0, z_1, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_x).V0.P_a)
					arrayIntrinsic_arg_13 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_y).V0.P_a)
					__t14 = gopurs_runtime.Apply2(f_0, func() gopurs_runtime.Value {
						arr_val_foldlArray4 := arrayIntrinsic_arg_13
						res_go_foldlArray4 := arrayIntrinsic_arg_12
						arr_go_foldlArray4 := gopurs_runtime.ArrayValues(arr_val_foldlArray4)
						_ = arr_go_foldlArray4
						for _, v_foldlArray4 := range arr_go_foldlArray4 {
							res_go_foldlArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_11, res_go_foldlArray4, v_foldlArray4)
						}
						return res_go_foldlArray4
					}(), ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_y).V1.P_a)
					goto end_branch_14
				}
			}
			{
				__t14 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_14:
			return __t14
		}), gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, z_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t21 gopurs_runtime.Value
			if m_2.Type == 9 {
				switch m_2.IntVal {
				case 3720114489:
					__t21 = gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0, z_1)
					goto end_branch_21
				case 2375191994:
					arrayIntrinsic_arg_15 := f_0
					arrayIntrinsic_arg_16 := gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V1, z_1)
					arrayIntrinsic_arg_17 := gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(m_2.UnsafePtr).V0).V0)
					__t21 = func() gopurs_runtime.Value {
						arr_val_foldrArray3 := arrayIntrinsic_arg_17
						res_go_foldrArray3 := arrayIntrinsic_arg_16
						arr_go_foldrArray3 := gopurs_runtime.ArrayValues(arr_val_foldrArray3)
						_ = arr_go_foldrArray3
						for i_foldrArray3 := len(arr_go_foldrArray3) - 1; i_foldrArray3 >= 0; i_foldrArray3-- {
							res_go_foldrArray3 = gopurs_runtime.Apply2(arrayIntrinsic_arg_15, arr_go_foldrArray3[i_foldrArray3], res_go_foldrArray3)
						}
						return res_go_foldrArray3
					}()
					goto end_branch_21
				case 227416251:
					arrayIntrinsic_arg_18 := f_0
					arrayIntrinsic_arg_19 := gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_y).V1.P_a, z_1)
					arrayIntrinsic_arg_20 := gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_y).V0.P_a)
					__t21 = gopurs_runtime.Apply2(f_0, ((*Constructor_Main_Test3[gopurs_runtime.Value])(m_2.UnsafePtr).V0.P_x).V0.P_a, func() gopurs_runtime.Value {
						arr_val_foldrArray4 := arrayIntrinsic_arg_20
						res_go_foldrArray4 := arrayIntrinsic_arg_19
						arr_go_foldrArray4 := gopurs_runtime.ArrayValues(arr_val_foldrArray4)
						_ = arr_go_foldrArray4
						for i_foldrArray4 := len(arr_go_foldrArray4) - 1; i_foldrArray4 >= 0; i_foldrArray4-- {
							res_go_foldrArray4 = gopurs_runtime.Apply2(arrayIntrinsic_arg_18, arr_go_foldrArray4[i_foldrArray4], res_go_foldrArray4)
						}
						return res_go_foldrArray4
					}())
					goto end_branch_21
				}
			}
			{
				__t21 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_21:
			return __t21
		})}))}
	})
	return cache_Main_foldableTest
}

var cache_Main_traversableTest gopurs_runtime.Value
var once_Main_traversableTest sync.Once

func Get_Main_traversableTest() gopurs_runtime.Value {
	once_Main_traversableTest.Do(func() {
		cache_Main_traversableTest = gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()))}
		}), gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()))}
		}), gopurs_runtime.Func2(func(dictApplicative_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply3(Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Main_traversableTest())), dictApplicative_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_2
			}), v_1)
		}), gopurs_runtime.Func(func(dictApplicative_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Functor0_1_0 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
			_ = Functor0_1_0
			var Apply0_2_1 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}))
			_ = Apply0_2_1
			return gopurs_runtime.Func2(func(f_3 gopurs_runtime.Value, m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t6 gopurs_runtime.Value
				if m_4.Type == 9 {
					switch m_4.IntVal {
					case 3720114489:
						__t6 = gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v1_5))}))}
						}), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply(f_3, ((*Constructor_Main_Test1[gopurs_runtime.Value])(m_4.UnsafePtr).V0).V0)), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "pure"), gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(m_4.UnsafePtr).V0).V1))))
						goto end_branch_6
					case 2375191994:
						__t6 = gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func(func(v1_5 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v1_5))}))}
						}), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_0, f_3, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(m_4.UnsafePtr).V0).V0))), gopurs_runtime.Apply(f_3, ((*Constructor_Main_Test2[gopurs_runtime.Value])(m_4.UnsafePtr).V0).V1)))
						goto end_branch_6
					case 227416251:
						__local_var_5_2 := (*Constructor_Main_Test3[gopurs_runtime.Value])(m_4.UnsafePtr).V0
						__local_var_6_3 := (__local_var_5_2.P_x).V0
						__local_var_6_4 := (__local_var_5_2.P_y).V0
						__local_var_6_5 := (__local_var_5_2.P_y).V1
						__t6 = gopurs_runtime.Apply2(Apply0_2_1.V1, gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func2(func(v1_6 gopurs_runtime.Value, v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
								return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
							}(func() GRec_Main_3884189631 {
								originalRecord := __local_var_5_2
								_ = originalRecord
								_ = originalRecord
								var clone struct {
									P_x gopurs_runtime.Value
									P_y gopurs_runtime.Value
								}
								clone.P_x = v1_6
								clone.P_y = v2_7
								return clone
							}())}))}
						}), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_a gopurs_runtime.Value
								} {
									clone := __local_var_6_3
									clone.P_a = v2_7
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
							}()
						}), gopurs_runtime.Apply(f_3, __local_var_6_3.P_a))), gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "pure"), gopurs_runtime.Int((__local_var_5_2.P_x).V1)))), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}), "map"), Get_Data_Tuple_Tuple(), gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_a []gopurs_runtime.Value
								} {
									clone := __local_var_6_4
									clone.P_a = gopurs_runtime.ArrayValues(v2_7)
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
							}()
						}), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, dictApplicative_0, f_3, gopurs_runtime.Array(__local_var_6_4.P_a)))), gopurs_runtime.Apply2(Functor0_1_0.V0, gopurs_runtime.Func(func(v2_7 gopurs_runtime.Value) gopurs_runtime.Value {
							return func() gopurs_runtime.Value {
								orig := func() struct {
									P_a gopurs_runtime.Value
								} {
									clone := __local_var_6_5
									clone.P_a = v2_7
									return clone
								}()
								_ = orig
								return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
							}()
						}), gopurs_runtime.Apply(f_3, __local_var_6_5.P_a))))
						goto end_branch_6
					}
				}
				{
					__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_6:
				return __t6
			})
		})}))}
	})
	return cache_Main_traversableTest
}

func Get_Main_eqTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqTest)
}

var cache_Main_eqTest1 gopurs_runtime.Value
var once_Main_eqTest1 sync.Once

func Get_Main_eqTest1() gopurs_runtime.Value {
	once_Main_eqTest1.Do(func() {
		cache_Main_eqTest1 = func() gopurs_runtime.Value {
			var eqArray1_0_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
			_ = eqArray1_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if x_1.Type == 9 && x_1.IntVal == 3720114489 {
						__t1 = gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(x_1.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(y_2.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(x_1.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(y_2.UnsafePtr).V0).V1))))
						goto end_branch_1
					}
				}
				{
					if x_1.Type == 9 && x_1.IntVal == 2375191994 {
						__t1 = gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_0_0.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(x_1.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(y_2.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(x_1.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(y_2.UnsafePtr).V0).V1.StrVal()))))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Bool((x_1.Type == 9 && x_1.IntVal == 227416251) && ((y_2.Type == 9 && y_2.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(x_1.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(y_2.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(x_1.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(y_2.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_0_0.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(x_1.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(y_2.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(x_1.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(y_2.UnsafePtr).V0.P_y).V1.P_a.StrVal()))))))
				}
			end_branch_1:
				return __t1
			})}))}
		}()
	})
	return cache_Main_eqTest1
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
		_dollar___unused_2_3 := gopurs_runtime.Apply(Call_Main_check("left argument", gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, n_1_1, int64(42)})}))}, []int64{int64(7)}, gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.StrWithCodeUnits("7", 1), int64(42)})}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		_dollar___unused_3_4 := gopurs_runtime.Apply(Call_Main_check("both arguments", gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{n_1_1.IntVal, gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1))})), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2)))})}))}, []int64{int64(7), int64(8), int64(9)}, gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, (&Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"7", "8"})), gopurs_runtime.StrWithCodeUnits("9", 1)})}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		_dollar___unused_4_5 := gopurs_runtime.Apply(Call_Main_check("nested records", gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{n_1_1}, int64(42)}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{gopurs_runtime.ArrayValues(gopurs_runtime.IntArray([]int64{gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)), gopurs_runtime.IntAdd(n_1_1.IntVal, int64(2))}))}, GRec_Main_323473849{gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(3)))}})}}))}, []int64{int64(7), int64(8), int64(9), int64(10)}, gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, GRec_Main_2735668404{(&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, GRec_Main_323473849{gopurs_runtime.StrWithCodeUnits("7", 1)}, int64(42)}), (&Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]{1, GRec_Main_3624936159{gopurs_runtime.ArrayValues(gopurs_runtime.StringArray([]string{"8", "9"}))}, GRec_Main_323473849{gopurs_runtime.StrWithCodeUnits("10", 2)}})}}))}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_5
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

func Call_Main_bifoldl(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, v_3 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(g_1, gopurs_runtime.Apply2(f_0, z_2, (v_3).V0), gopurs_runtime.Int((v_3).V1))
}

func Call_Main_bifoldl1(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, v_3 *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(g_1, gopurs_runtime.Apply2(f_0, z_2, func() gopurs_runtime.Value {
		orig := (v_3).V0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
	}()), gopurs_runtime.Int((v_3).V1))
}

func Call_Main_bifoldr(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, v_3 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(f_0, (v_3).V0, gopurs_runtime.Apply2(g_1, gopurs_runtime.Int((v_3).V1), z_2))
}

func Call_Main_bifoldr1(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, z_2 gopurs_runtime.Value, v_3 *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(f_0, func() gopurs_runtime.Value {
		orig := (v_3).V0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
	}(), gopurs_runtime.Apply2(g_1, gopurs_runtime.Int((v_3).V1), z_2))
}

func Call_Main_bifoldMap(dictMonoid_0 *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Semigroup0_1_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonoid_0.V0, gopurs_runtime.Value{}))
	_ = Semigroup0_1_0
	return gopurs_runtime.Func3(func(f_2 gopurs_runtime.Value, g_3 gopurs_runtime.Value, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Semigroup0_1_0.V0, gopurs_runtime.Apply(f_2, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V0), gopurs_runtime.Apply(g_3, (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_4.UnsafePtr).V1))
	})
}

func Call_Main_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_eqTest(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	eqArray1_1_0 := Call_Data_Eq_eqArray(dictEq_0)
	_ = eqArray1_1_0
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_2 gopurs_runtime.Value, y_3 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_2.Type == 9 && x_2.IntVal == 3720114489 {
				return gopurs_runtime.Bool((y_3.Type == 9 && y_3.IntVal == 3720114489) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), ((*Constructor_Main_Test1[gopurs_runtime.Value])(x_2.UnsafePtr).V0).V0, ((*Constructor_Main_Test1[gopurs_runtime.Value])(y_3.UnsafePtr).V0).V0).IntVal) != (0)) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(x_2.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(y_3.UnsafePtr).V0).V1))))
			}
		}
		{
			if x_2.Type == 9 && x_2.IntVal == 2375191994 {
				return gopurs_runtime.Bool((y_3.Type == 9 && y_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(eqArray1_1_0, "eq"), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(x_2.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(y_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), ((*Constructor_Main_Test2[gopurs_runtime.Value])(x_2.UnsafePtr).V0).V1, ((*Constructor_Main_Test2[gopurs_runtime.Value])(y_3.UnsafePtr).V0).V1).IntVal) != (0))))
			}
		}
		{
			return gopurs_runtime.Bool((x_2.Type == 9 && x_2.IntVal == 227416251) && ((y_3.Type == 9 && y_3.IntVal == 227416251) && ((((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), ((*Constructor_Main_Test3[gopurs_runtime.Value])(x_2.UnsafePtr).V0.P_x).V0.P_a, ((*Constructor_Main_Test3[gopurs_runtime.Value])(y_3.UnsafePtr).V0.P_x).V0.P_a).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(x_2.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(y_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(eqArray1_1_0, "eq"), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(x_2.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(y_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), ((*Constructor_Main_Test3[gopurs_runtime.Value])(x_2.UnsafePtr).V0.P_y).V1.P_a, ((*Constructor_Main_Test3[gopurs_runtime.Value])(y_3.UnsafePtr).V0.P_y).V1.P_a).IntVal) != (0))))))
		}
	})}))}
}

//go:noinline
func Call_Main_check(name_0 string, value_1 gopurs_runtime.Value, expected_2 []int64, mapped_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var eqArray1_4_0 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_4_0
		var __t18 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__ffi_effect_arg_3 := gopurs_runtime.ConcatString(name_0, " - map")
				__ffi_effect_arg_4 := (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((Data_Show_ShowIntImpl(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal)) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				__t18 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_3, __ffi_effect_arg_4)
				goto end_branch_18
			case 2375191994:
				__ffi_effect_arg_6 := gopurs_runtime.ConcatString(name_0, " - map")
				_ = __ffi_effect_arg_6
				var __t_and_9 bool = false
				if mapped_3.Type == 9 && mapped_3.IntVal == 2375191994 {
					arrayIntrinsic_arg_7 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_7
					arrayIntrinsic_arg_8 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arrayIntrinsic_arg_8
					__t_and_9 = ((gopurs_runtime.Apply2(eqArray1_4_0.V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_8
						_ = arr_val_arrayMap7
						arr_go_arrayMap7 := arr_val_arrayMap7
						_ = arr_go_arrayMap7
						res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
						for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
							res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
						}
						return res_go_arrayMap7
					}()), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((Data_Show_ShowIntImpl(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal)) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal()))
				}
				__ffi_effect_arg_10 := __t_and_9
				__t18 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_6, __ffi_effect_arg_10)
				goto end_branch_18
			case 227416251:
				__ffi_effect_arg_12 := gopurs_runtime.ConcatString(name_0, " - map")
				_ = __ffi_effect_arg_12
				var __t_and_16 bool = false
				if mapped_3.Type == 9 && mapped_3.IntVal == 227416251 {
					var __t_and_15 bool = false
					if ((Data_Show_ShowIntImpl(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal)) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1)) {
						arrayIntrinsic_arg_13 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_13
						arrayIntrinsic_arg_14 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
						_ = arrayIntrinsic_arg_14
						__t_and_15 = ((gopurs_runtime.Apply2(eqArray1_4_0.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_14
							_ = arr_val_arrayMap8
							arr_go_arrayMap8 := arr_val_arrayMap8
							_ = arr_go_arrayMap8
							res_go_arrayMap8 := make([]string, len(arr_go_arrayMap8))
							for i_arrayMap8, v_arrayMap8 := range arr_go_arrayMap8 {
								res_go_arrayMap8[i_arrayMap8] = Data_Show_ShowIntImpl(v_arrayMap8.IntVal)
							}
							return res_go_arrayMap8
						}()), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((Data_Show_ShowIntImpl(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal)) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal()))
					}
					__t_and_16 = __t_and_15
				}
				__ffi_effect_arg_17 := __t_and_16
				__t18 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_12, __ffi_effect_arg_17)
				goto end_branch_18
			}
		}
		{
			__t18 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_18:
		_dollar___unused_6_1 := __t18
		_ = _dollar___unused_6_1
		__ffi_effect_arg_20 := gopurs_runtime.ConcatString(name_0, " - foldl")
		_ = __ffi_effect_arg_20
		var __t23 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t23 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_23
			case 2375191994:
				__t23 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(func() []int64 {
					arr_val_fl_21 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fl_21
					res_go_fl_21 := []int64{}
					arr_go_fl_21 := arr_val_fl_21
					_ = arr_go_fl_21
					for _, v_fl_21 := range arr_go_fl_21 {
						acc_fl_21 := res_go_fl_21
						_ = acc_fl_21
						_ = v_fl_21
						res_go_fl_21 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(acc_fl_21), gopurs_runtime.IntArray([]int64{v_fl_21.IntVal})))
					}
					return res_go_fl_21
				}()), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}))
				goto end_branch_23
			case 227416251:
				__t23 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(func() []int64 {
					arr_val_fl_22 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fl_22
					res_go_fl_22 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
					arr_go_fl_22 := arr_val_fl_22
					_ = arr_go_fl_22
					for _, v_fl_22 := range arr_go_fl_22 {
						acc_fl_22 := res_go_fl_22
						_ = acc_fl_22
						_ = v_fl_22
						res_go_fl_22 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(acc_fl_22), gopurs_runtime.IntArray([]int64{v_fl_22.IntVal})))
					}
					return res_go_fl_22
				}()), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}))
				goto end_branch_23
			}
		}
		{
			__t23 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_23:
		arrayEq_arg_24 := __t23
		_ = arrayEq_arg_24
		arrayEq_arg_25 := expected_2
		_ = arrayEq_arg_25
		__ffi_effect_arg_26 := func() bool {
			arrayEq_leftValue := arrayEq_arg_24
			arrayEq_rightValue := arrayEq_arg_25
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_20, __ffi_effect_arg_26)
		__ffi_effect_arg_28 := gopurs_runtime.ConcatString(name_0, " - foldr")
		_ = __ffi_effect_arg_28
		var __t31 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t31 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_31
			case 2375191994:
				__t31 = gopurs_runtime.IntArray(func() []int64 {
					arr_val_fr_29 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_29
					res_go_fr_29 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
					arr_go_fr_29 := arr_val_fr_29
					_ = arr_go_fr_29
					for i_fr_29 := len(arr_go_fr_29) - 1; i_fr_29 >= 0; i_fr_29-- {
						acc_fr_29 := res_go_fr_29
						_ = acc_fr_29
						v_fr_29 := arr_go_fr_29[i_fr_29]
						_ = v_fr_29
						res_go_fr_29 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_29.IntVal}), gopurs_runtime.IntArray(acc_fr_29)))
					}
					return res_go_fr_29
				}())
				goto end_branch_31
			case 227416251:
				__t31 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}), gopurs_runtime.IntArray(func() []int64 {
					arr_val_fr_30 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fr_30
					res_go_fr_30 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
					arr_go_fr_30 := arr_val_fr_30
					_ = arr_go_fr_30
					for i_fr_30 := len(arr_go_fr_30) - 1; i_fr_30 >= 0; i_fr_30-- {
						acc_fr_30 := res_go_fr_30
						_ = acc_fr_30
						v_fr_30 := arr_go_fr_30[i_fr_30]
						_ = v_fr_30
						res_go_fr_30 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_30.IntVal}), gopurs_runtime.IntArray(acc_fr_30)))
					}
					return res_go_fr_30
				}()))
				goto end_branch_31
			}
		}
		{
			__t31 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_31:
		arrayEq_arg_32 := __t31
		_ = arrayEq_arg_32
		arrayEq_arg_33 := expected_2
		_ = arrayEq_arg_33
		__ffi_effect_arg_34 := func() bool {
			arrayEq_leftValue := arrayEq_arg_32
			arrayEq_rightValue := arrayEq_arg_33
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_28, __ffi_effect_arg_34)
		__ffi_effect_arg_36 := gopurs_runtime.ConcatString(name_0, " - foldMap")
		_ = __ffi_effect_arg_36
		var __t39 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t39 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_39
			case 2375191994:
				__t39 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), func() gopurs_runtime.Value {
					arr_val_fr_37 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_37
					res_go_fr_37 := gopurs_runtime.Array(nil)
					arr_go_fr_37 := arr_val_fr_37
					_ = arr_go_fr_37
					for i_fr_37 := len(arr_go_fr_37) - 1; i_fr_37 >= 0; i_fr_37-- {
						acc_fr_37 := res_go_fr_37
						_ = acc_fr_37
						v_fr_37 := arr_go_fr_37[i_fr_37]
						_ = v_fr_37
						res_go_fr_37 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_37.IntVal}), acc_fr_37)
					}
					return res_go_fr_37
				}(), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}))
				goto end_branch_39
			case 227416251:
				__t39 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}), func() gopurs_runtime.Value {
					arr_val_fr_38 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fr_38
					res_go_fr_38 := gopurs_runtime.Array(nil)
					arr_go_fr_38 := arr_val_fr_38
					_ = arr_go_fr_38
					for i_fr_38 := len(arr_go_fr_38) - 1; i_fr_38 >= 0; i_fr_38-- {
						acc_fr_38 := res_go_fr_38
						_ = acc_fr_38
						v_fr_38 := arr_go_fr_38[i_fr_38]
						_ = v_fr_38
						res_go_fr_38 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_38.IntVal}), acc_fr_38)
					}
					return res_go_fr_38
				}()), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}))
				goto end_branch_39
			}
		}
		{
			__t39 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_39:
		arrayEq_arg_40 := __t39
		_ = arrayEq_arg_40
		arrayEq_arg_41 := expected_2
		_ = arrayEq_arg_41
		__ffi_effect_arg_42 := func() bool {
			arrayEq_leftValue := arrayEq_arg_40
			arrayEq_rightValue := arrayEq_arg_41
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_42)
		seen_10_43 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_11_44 func(gopurs_runtime.Value) gopurs_runtime.Value = func(x_11 gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_45 := seen_10_43
			return Call_Control_Apply_applySecond__2098820311(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_45 := gopurs_runtime.AsEffectRef(refMod_ref_45)
				refMod_st_45.Mu.Lock()
				refMod_cur_45 := refMod_st_45.Val
				refMod_st_45.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_45, gopurs_runtime.IntArray([]int64{x_11.IntVal}))
				refMod_val_45 := gopurs_runtime.Value{}
				refMod_st_45.Mu.Unlock()
				return refMod_val_45
			}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_12_46 := Data_Show_ShowIntImpl(x_11.IntVal)
				return gopurs_runtime.Str(__local_var_12_46)
			}))
		}
		_ = Call_local_Main_visit_11_44
		var visit_11_44 gopurs_runtime.Value
		_ = visit_11_44
		visit_11_44 = gopurs_runtime.Func(func(x_11_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_11_44(x_11_loop_val)
		})
		var __t73 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t73 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__12_50 := gopurs_runtime.Apply(Call_local_Main_visit_11_44(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0), gopurs_runtime.Value{})
					__pctor_app_51_0 := a_prime__12_50
					f_prime__12_49 := func(__pa_51_900051 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_51_0, __pa_51_900051}))}
					}
					a_prime__12_48 := f_prime__12_49(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__12_48))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_73
			case 2375191994:
				__t73 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_cb_55 := visit_11_44
					a_prime__12_54 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_55 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
						traverseEff_out_55 := make([]gopurs_runtime.Value, len(traverseEff_src_55))
						for traverseEff_i_55, traverseEff_v_55 := range traverseEff_src_55 {
							_ = traverseEff_i_55
							traverseEff_out_55[traverseEff_i_55] = gopurs_runtime.Apply2(traverseEff_cb_55, traverseEff_v_55, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_55)
					}(gopurs_runtime.Value{})
					__pctor_app_56_0 := a_prime__12_54
					f_prime__12_53 := func(__pa_56_900056 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_56_0, __pa_56_900056}))}
					}
					a_prime__13_57 := gopurs_runtime.Apply(Call_local_Main_visit_11_44(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1), gopurs_runtime.Value{})
					a_prime__12_52 := f_prime__12_53(a_prime__13_57)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__12_52))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_73
			case 227416251:
				__local_var_12_58 := (*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0
				a_prime__13_63 := gopurs_runtime.Apply(Call_local_Main_visit_11_44((__local_var_12_58.P_x).V0.P_a), gopurs_runtime.Value{})
				a_prime__13_62 := func() GRec_Main_323473849 {
					clone := (__local_var_12_58.P_x).V0
					clone.P_a = a_prime__13_63
					return clone
				}()
				__pctor_app_64_0 := a_prime__13_62
				_ = __pctor_app_64_0
				f_prime__13_61 := gopurs_runtime.Func(func(__pa_64_900064 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_64_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}(), __pa_64_900064}))}
				})
				a_prime__13_60 := gopurs_runtime.Apply(f_prime__13_61, gopurs_runtime.Int((__local_var_12_58.P_x).V1))
				_ = a_prime__13_60
				f_prime__13_59 := gopurs_runtime.Func(func(v2_14 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
						return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
					}(func() GRec_Main_3884189631 {
						originalRecord := __local_var_12_58
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x gopurs_runtime.Value
							P_y gopurs_runtime.Value
						}
						clone.P_x = a_prime__13_60
						clone.P_y = v2_14
						return clone
					}())}))}
				})
				traverseEff_cb_69 := visit_11_44
				a_prime__14_68 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_src_69 := (__local_var_12_58.P_y).V0.P_a
					traverseEff_out_69 := make([]gopurs_runtime.Value, len(traverseEff_src_69))
					for traverseEff_i_69, traverseEff_v_69 := range traverseEff_src_69 {
						_ = traverseEff_i_69
						traverseEff_out_69[traverseEff_i_69] = gopurs_runtime.Apply2(traverseEff_cb_69, traverseEff_v_69, gopurs_runtime.Value{})
					}
					return gopurs_runtime.Array(traverseEff_out_69)
				}(gopurs_runtime.Value{})
				a_prime__14_67 := func() GRec_Main_3624936159 {
					clone := (__local_var_12_58.P_y).V0
					clone.P_a = gopurs_runtime.ArrayValues(a_prime__14_68)
					return clone
				}()
				__pctor_app_70_0 := a_prime__14_67
				_ = __pctor_app_70_0
				f_prime__14_66 := gopurs_runtime.Func(func(__pa_70_900070 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_70_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), __pa_70_900070}))}
				})
				a_prime__15_72 := gopurs_runtime.Apply(Call_local_Main_visit_11_44((__local_var_12_58.P_y).V1.P_a), gopurs_runtime.Value{})
				a_prime__15_71 := func() GRec_Main_323473849 {
					clone := (__local_var_12_58.P_y).V1
					clone.P_a = a_prime__15_72
					return clone
				}()
				_ = a_prime__15_71
				a_prime__14_65 := gopurs_runtime.Apply(f_prime__14_66, func() gopurs_runtime.Value {
					orig := a_prime__15_71
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
				}())
				__t73 = gopurs_runtime.Apply(f_prime__13_59, a_prime__14_65)
				goto end_branch_73
			}
		}
		{
			__t73 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_73:
		traversed_12_47 := __t73
		_ = traversed_12_47
		var eqArray1_13_74 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_13_74
		__ffi_effect_arg_76 := gopurs_runtime.ConcatString(name_0, " - traverse")
		_ = __ffi_effect_arg_76
		var __t77 bool
		{
			if traversed_12_47.Type == 9 && traversed_12_47.IntVal == 3720114489 {
				__t77 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_77
			}
		}
		{
			if traversed_12_47.Type == 9 && traversed_12_47.IntVal == 2375191994 {
				__t77 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_13_74.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_77
			}
		}
		{
			__t77 = (traversed_12_47.Type == 9 && traversed_12_47.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_13_74.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_47.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_77:
		__ffi_effect_arg_78 := __t77
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_76, __ffi_effect_arg_78)
		refRd_st_80 := gopurs_runtime.AsEffectRef(seen_10_43)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		visited_15_79 := refRd_val_80
		__ffi_effect_arg_82 := gopurs_runtime.ConcatString(name_0, " - traverse order")
		arrayEq_arg_83 := visited_15_79
		_ = arrayEq_arg_83
		arrayEq_arg_84 := expected_2
		_ = arrayEq_arg_84
		__ffi_effect_arg_85 := func() bool {
			arrayEq_leftValue := arrayEq_arg_83
			arrayEq_rightValue := arrayEq_arg_84
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_82, __ffi_effect_arg_85)
		refWr_st_87 := gopurs_runtime.AsEffectRef(seen_10_43)
		refWr_st_87.Mu.Lock()
		refWr_st_87.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_87.Mu.Unlock()
		var __t93 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test1[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = Call_local_Main_visit_11_44(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1
				__adt_pack_0.F0.V0 = &__adt_pack_0.F1
				__t93 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
				goto end_branch_93
			case 2375191994:
				arrayIntrinsic_arg_89 := visit_11_44
				_ = arrayIntrinsic_arg_89
				arrayIntrinsic_arg_90 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
				_ = arrayIntrinsic_arg_90
				__adt_pack_1 := new(struct {
					F0 Constructor_Main_Test2[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]
				})
				__adt_pack_1.F0.Rc = 1
				__adt_pack_1.F1.Rc = 1
				__adt_pack_1.F1.V0 = func() []gopurs_runtime.Value {
					arr_val_arrayMap17 := arrayIntrinsic_arg_90
					_ = arr_val_arrayMap17
					arrayIntrinsic_callback_91 := arrayIntrinsic_arg_89
					arr_go_arrayMap17 := arr_val_arrayMap17
					_ = arr_go_arrayMap17
					res_go_arrayMap17 := make([]gopurs_runtime.Value, len(arr_go_arrayMap17))
					for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
						res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_91, v_arrayMap17)
					}
					return res_go_arrayMap17
				}()
				__adt_pack_1.F1.V1 = Call_local_Main_visit_11_44(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1)
				__adt_pack_1.F0.V0 = &__adt_pack_1.F1
				__t93 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer(&__adt_pack_1.F0)}
				goto end_branch_93
			case 227416251:
				arrayIntrinsic_arg_91 := visit_11_44
				_ = arrayIntrinsic_arg_91
				arrayIntrinsic_arg_92 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
				_ = arrayIntrinsic_arg_92
				__t93 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2930934354) GRec_Main_2735668404 {
					return GRec_Main_2735668404{record.P_x, Rebox_Main_138441832_2025483918(record.P_y)}
				}(func() GRec_Main_2930934354 {
					originalRecord := (*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0
					_ = originalRecord
					_ = originalRecord
					var clone struct {
						P_x *Constructor_Data_Tuple_Tuple[struct {
							P_a gopurs_runtime.Value
						}, int64]
						P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
					}
					clone.P_x = (&Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]{1, func() GRec_Main_323473849 {
						clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0
						clone.P_a = Call_local_Main_visit_11_44(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a)
						return clone
					}(), ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1})
					clone.P_y = (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := func() struct {
							P_a []gopurs_runtime.Value
						} {
							clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0
							clone.P_a = func() []gopurs_runtime.Value {
								arr_val_arrayMap19 := arrayIntrinsic_arg_92
								_ = arr_val_arrayMap19
								arrayIntrinsic_callback_93 := arrayIntrinsic_arg_91
								arr_go_arrayMap19 := arr_val_arrayMap19
								_ = arr_go_arrayMap19
								res_go_arrayMap19 := make([]gopurs_runtime.Value, len(arr_go_arrayMap19))
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									res_go_arrayMap19[i_arrayMap19] = gopurs_runtime.Apply(arrayIntrinsic_callback_93, v_arrayMap19)
								}
								return res_go_arrayMap19
							}()
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), func() gopurs_runtime.Value {
						orig := func() struct {
							P_a gopurs_runtime.Value
						} {
							clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1
							clone.P_a = Call_local_Main_visit_11_44(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}()})
					return clone
				}())}))}
				goto end_branch_93
			}
		}
		{
			__t93 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_93:
		__local_var_18_88 := __t93
		_ = __local_var_18_88
		var __t120 gopurs_runtime.Value
		if __local_var_18_88.Type == 9 {
			switch __local_var_18_88.IntVal {
			case 3720114489:
				__t120 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__19_97 := gopurs_runtime.Apply(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_18_88.UnsafePtr).V0).V0, gopurs_runtime.Value{})
					__pctor_app_98_0 := a_prime__19_97
					f_prime__19_96 := func(__pa_98_900098 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_98_0, __pa_98_900098}))}
					}
					a_prime__19_95 := f_prime__19_96(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_18_88.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__19_95))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_120
			case 2375191994:
				__t120 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__19_101 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_102 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_18_88.UnsafePtr).V0).V0
						traverseEff_out_102 := make([]gopurs_runtime.Value, len(traverseEff_src_102))
						for traverseEff_i_102, traverseEff_v_102 := range traverseEff_src_102 {
							_ = traverseEff_i_102
							traverseEff_out_102[traverseEff_i_102] = gopurs_runtime.Apply(traverseEff_v_102, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_102)
					}(gopurs_runtime.Value{})
					__pctor_app_103_0 := a_prime__19_101
					f_prime__19_100 := func(__pa_103_900103 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_103_0, __pa_103_900103}))}
					}
					a_prime__20_104 := gopurs_runtime.Apply(((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_18_88.UnsafePtr).V0).V1, gopurs_runtime.Value{})
					a_prime__19_99 := f_prime__19_100(a_prime__20_104)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__19_99))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_120
			case 227416251:
				__local_var_19_105 := (*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_18_88.UnsafePtr).V0
				a_prime__20_110 := gopurs_runtime.Apply((__local_var_19_105.P_x).V0.P_a, gopurs_runtime.Value{})
				a_prime__20_109 := func() GRec_Main_323473849 {
					clone := (__local_var_19_105.P_x).V0
					clone.P_a = a_prime__20_110
					return clone
				}()
				__pctor_app_111_0 := a_prime__20_109
				_ = __pctor_app_111_0
				f_prime__20_108 := gopurs_runtime.Func(func(__pa_111_900111 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_111_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}(), __pa_111_900111}))}
				})
				a_prime__20_107 := gopurs_runtime.Apply(f_prime__20_108, gopurs_runtime.Int((__local_var_19_105.P_x).V1))
				_ = a_prime__20_107
				f_prime__20_106 := gopurs_runtime.Func(func(v2_21 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
						return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
					}(func() GRec_Main_3884189631 {
						originalRecord := __local_var_19_105
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x gopurs_runtime.Value
							P_y gopurs_runtime.Value
						}
						clone.P_x = a_prime__20_107
						clone.P_y = v2_21
						return clone
					}())}))}
				})
				a_prime__21_115 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_src_116 := (__local_var_19_105.P_y).V0.P_a
					traverseEff_out_116 := make([]gopurs_runtime.Value, len(traverseEff_src_116))
					for traverseEff_i_116, traverseEff_v_116 := range traverseEff_src_116 {
						_ = traverseEff_i_116
						traverseEff_out_116[traverseEff_i_116] = gopurs_runtime.Apply(traverseEff_v_116, gopurs_runtime.Value{})
					}
					return gopurs_runtime.Array(traverseEff_out_116)
				}(gopurs_runtime.Value{})
				a_prime__21_114 := func() GRec_Main_3624936159 {
					clone := (__local_var_19_105.P_y).V0
					clone.P_a = gopurs_runtime.ArrayValues(a_prime__21_115)
					return clone
				}()
				__pctor_app_117_0 := a_prime__21_114
				_ = __pctor_app_117_0
				f_prime__21_113 := gopurs_runtime.Func(func(__pa_117_900117 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_117_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), __pa_117_900117}))}
				})
				a_prime__22_119 := gopurs_runtime.Apply((__local_var_19_105.P_y).V1.P_a, gopurs_runtime.Value{})
				a_prime__22_118 := func() GRec_Main_323473849 {
					clone := (__local_var_19_105.P_y).V1
					clone.P_a = a_prime__22_119
					return clone
				}()
				_ = a_prime__22_118
				a_prime__21_112 := gopurs_runtime.Apply(f_prime__21_113, func() gopurs_runtime.Value {
					orig := a_prime__22_118
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
				}())
				__t120 = gopurs_runtime.Apply(f_prime__20_106, a_prime__21_112)
				goto end_branch_120
			}
		}
		{
			__t120 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_120:
		sequenced_19_94 := __t120
		_ = sequenced_19_94
		var eqArray1_20_121 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_20_121
		__ffi_effect_arg_123 := gopurs_runtime.ConcatString(name_0, " - sequence")
		_ = __ffi_effect_arg_123
		var __t124 bool
		{
			if sequenced_19_94.Type == 9 && sequenced_19_94.IntVal == 3720114489 {
				__t124 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_124
			}
		}
		{
			if sequenced_19_94.Type == 9 && sequenced_19_94.IntVal == 2375191994 {
				__t124 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_20_121.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_124
			}
		}
		{
			__t124 = (sequenced_19_94.Type == 9 && sequenced_19_94.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_20_121.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_94.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_124:
		__ffi_effect_arg_125 := __t124
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_123, __ffi_effect_arg_125)
		refRd_st_127 := gopurs_runtime.AsEffectRef(seen_10_43)
		refRd_st_127.Mu.Lock()
		refRd_val_127 := refRd_st_127.Val
		refRd_st_127.Mu.Unlock()
		sequencedOrder_22_126 := refRd_val_127
		__ffi_effect_arg_129 := gopurs_runtime.ConcatString(name_0, " - sequence order")
		arrayEq_arg_130 := sequencedOrder_22_126
		_ = arrayEq_arg_130
		arrayEq_arg_131 := expected_2
		_ = arrayEq_arg_131
		__ffi_effect_arg_132 := func() bool {
			arrayEq_leftValue := arrayEq_arg_130
			arrayEq_rightValue := arrayEq_arg_131
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_129, __ffi_effect_arg_132)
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

func Rebox_Main_3790796878_131790935(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[[]string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[[]string])(unsafe.Pointer(in))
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

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("a")
