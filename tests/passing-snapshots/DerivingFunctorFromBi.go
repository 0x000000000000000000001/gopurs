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
		__ffi_effect_arg_2 := gopurs_runtime.ConcatString(name_0, " - map")
		_ = __ffi_effect_arg_2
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
					arrayIntrinsic_arg_4 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arrayIntrinsic_arg_4
					__t_and_5 = ((gopurs_runtime.Apply2(eqArray1_4_0.V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap6 := arrayIntrinsic_arg_4
						_ = arr_val_arrayMap6
						arr_go_arrayMap6 := arr_val_arrayMap6
						_ = arr_go_arrayMap6
						res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
						for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
							res_go_arrayMap6[i_arrayMap6] = Data_Show_ShowIntImpl(v_arrayMap6.IntVal)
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
						arrayIntrinsic_arg_7 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
						_ = arrayIntrinsic_arg_7
						__t_and_8 = ((gopurs_runtime.Apply2(eqArray1_4_0.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap7 := arrayIntrinsic_arg_7
							_ = arr_val_arrayMap7
							arr_go_arrayMap7 := arr_val_arrayMap7
							_ = arr_go_arrayMap7
							res_go_arrayMap7 := make([]string, len(arr_go_arrayMap7))
							for i_arrayMap7, v_arrayMap7 := range arr_go_arrayMap7 {
								res_go_arrayMap7[i_arrayMap7] = Data_Show_ShowIntImpl(v_arrayMap7.IntVal)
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
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_2, __ffi_effect_arg_11)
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
					arr_val_fl_14 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fl_14
					res_go_fl_14 := []int64{}
					arr_go_fl_14 := arr_val_fl_14
					_ = arr_go_fl_14
					for _, v_fl_14 := range arr_go_fl_14 {
						acc_fl_14 := res_go_fl_14
						_ = acc_fl_14
						_ = v_fl_14
						concatArr_arg_15 := acc_fl_14
						concatArr_arg_16 := []int64{v_fl_14.IntVal}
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
					arr_val_fl_21 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fl_21
					res_go_fl_21 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
					arr_go_fl_21 := arr_val_fl_21
					_ = arr_go_fl_21
					for _, v_fl_21 := range arr_go_fl_21 {
						acc_fl_21 := res_go_fl_21
						_ = acc_fl_21
						_ = v_fl_21
						concatArr_arg_22 := acc_fl_21
						concatArr_arg_23 := []int64{v_fl_21.IntVal}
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
					arr_val_fr_34 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_34
					res_go_fr_34 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
					arr_go_fr_34 := arr_val_fr_34
					_ = arr_go_fr_34
					for i_fr_34 := len(arr_go_fr_34) - 1; i_fr_34 >= 0; i_fr_34-- {
						acc_fr_34 := res_go_fr_34
						_ = acc_fr_34
						v_fr_34 := arr_go_fr_34[i_fr_34]
						_ = v_fr_34
						concatArr_arg_35 := []int64{v_fr_34.IntVal}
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
					arr_val_fr_39 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fr_39
					res_go_fr_39 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
					arr_go_fr_39 := arr_val_fr_39
					_ = arr_go_fr_39
					for i_fr_39 := len(arr_go_fr_39) - 1; i_fr_39 >= 0; i_fr_39-- {
						acc_fr_39 := res_go_fr_39
						_ = acc_fr_39
						v_fr_39 := arr_go_fr_39[i_fr_39]
						_ = v_fr_39
						concatArr_arg_40 := []int64{v_fr_39.IntVal}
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
		var __t63 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t63 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_63
			case 2375191994:
				concatArr_arg_54 := func() gopurs_runtime.Value {
					arr_val_fr_51 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_51
					res_go_fr_51 := gopurs_runtime.Array(nil)
					arr_go_fr_51 := arr_val_fr_51
					_ = arr_go_fr_51
					for i_fr_51 := len(arr_go_fr_51) - 1; i_fr_51 >= 0; i_fr_51-- {
						acc_fr_51 := res_go_fr_51
						_ = acc_fr_51
						v_fr_51 := arr_go_fr_51[i_fr_51]
						_ = v_fr_51
						concatArr_arg_52 := []int64{v_fr_51.IntVal}
						concatArr_arg_53 := acc_fr_51
						res_go_fr_51 = gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_52), concatArr_arg_53)
					}
					return res_go_fr_51
				}()
				concatArr_arg_55 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
				__t63 = gopurs_runtime.ConcatArrayPair(concatArr_arg_54, gopurs_runtime.IntArray(concatArr_arg_55))
				goto end_branch_63
			case 227416251:
				concatArr_arg_56 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
				concatArr_arg_60 := func() gopurs_runtime.Value {
					arr_val_fr_57 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fr_57
					res_go_fr_57 := gopurs_runtime.Array(nil)
					arr_go_fr_57 := arr_val_fr_57
					_ = arr_go_fr_57
					for i_fr_57 := len(arr_go_fr_57) - 1; i_fr_57 >= 0; i_fr_57-- {
						acc_fr_57 := res_go_fr_57
						_ = acc_fr_57
						v_fr_57 := arr_go_fr_57[i_fr_57]
						_ = v_fr_57
						concatArr_arg_58 := []int64{v_fr_57.IntVal}
						concatArr_arg_59 := acc_fr_57
						res_go_fr_57 = gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_58), concatArr_arg_59)
					}
					return res_go_fr_57
				}()
				concatArr_arg_61 := gopurs_runtime.ConcatArrayPair(gopurs_runtime.IntArray(concatArr_arg_56), concatArr_arg_60)
				concatArr_arg_62 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
				__t63 = gopurs_runtime.ConcatArrayPair(concatArr_arg_61, gopurs_runtime.IntArray(concatArr_arg_62))
				goto end_branch_63
			}
		}
		{
			__t63 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_63:
		arrayEq_arg_64 := __t63
		_ = arrayEq_arg_64
		arrayEq_arg_65 := expected_2
		_ = arrayEq_arg_65
		__ffi_effect_arg_66 := func() bool {
			arrayEq_leftValue := arrayEq_arg_64
			arrayEq_rightValue := arrayEq_arg_65
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_50, __ffi_effect_arg_66)
		seen_10_67 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_11_68 func(gopurs_runtime.Value) gopurs_runtime.Value = func(x_11 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_12_69 := Data_Show_ShowIntImpl(x_11.IntVal)
				refMod_ref_72 := seen_10_67
				refMod_st_72 := gopurs_runtime.AsEffectRef(refMod_ref_72)
				refMod_st_72.Mu.Lock()
				refMod_cur_72 := refMod_st_72.Val
				concatArr_arg_73 := refMod_cur_72
				concatArr_arg_74 := []int64{x_11.IntVal}
				refMod_st_72.Val = gopurs_runtime.ConcatArrayPair(concatArr_arg_73, gopurs_runtime.IntArray(concatArr_arg_74))
				refMod_val_72 := gopurs_runtime.Value{}
				_ = refMod_val_72
				refMod_st_72.Mu.Unlock()
				f_prime__14_70 := func(x_15 gopurs_runtime.Value) gopurs_runtime.Value {
					return x_15
				}
				return gopurs_runtime.NormalizeStringValue(f_prime__14_70(gopurs_runtime.Str(__local_var_12_69)))
			})
		}
		_ = Call_local_Main_visit_11_68
		var visit_11_68 gopurs_runtime.Value
		_ = visit_11_68
		visit_11_68 = gopurs_runtime.Func(func(x_11_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_11_68(x_11_loop_val)
		})
		var __t101 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t101 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__12_78 := gopurs_runtime.Apply(Call_local_Main_visit_11_68(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0), gopurs_runtime.Value{})
					__pctor_app_79_0 := a_prime__12_78
					f_prime__12_77 := func(__pa_79_900079 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_79_0, __pa_79_900079}))}
					}
					a_prime__12_76 := f_prime__12_77(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__12_76))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_101
			case 2375191994:
				__t101 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_cb_83 := visit_11_68
					a_prime__12_82 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_83 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
						traverseEff_out_83 := make([]gopurs_runtime.Value, len(traverseEff_src_83))
						for traverseEff_i_83, traverseEff_v_83 := range traverseEff_src_83 {
							_ = traverseEff_i_83
							traverseEff_out_83[traverseEff_i_83] = gopurs_runtime.Apply2(traverseEff_cb_83, traverseEff_v_83, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_83)
					}(gopurs_runtime.Value{})
					__pctor_app_84_0 := a_prime__12_82
					f_prime__12_81 := func(__pa_84_900084 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_84_0, __pa_84_900084}))}
					}
					a_prime__13_85 := gopurs_runtime.Apply(Call_local_Main_visit_11_68(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1), gopurs_runtime.Value{})
					a_prime__12_80 := f_prime__12_81(a_prime__13_85)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__12_80))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_101
			case 227416251:
				__local_var_12_86 := (*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0
				a_prime__13_91 := gopurs_runtime.Apply(Call_local_Main_visit_11_68((__local_var_12_86.P_x).V0.P_a), gopurs_runtime.Value{})
				a_prime__13_90 := func() GRec_Main_323473849 {
					clone := (__local_var_12_86.P_x).V0
					clone.P_a = a_prime__13_91
					return clone
				}()
				__pctor_app_92_0 := a_prime__13_90
				_ = __pctor_app_92_0
				f_prime__13_89 := gopurs_runtime.Func(func(__pa_92_900092 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_92_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}(), __pa_92_900092}))}
				})
				a_prime__13_88 := gopurs_runtime.Apply(f_prime__13_89, gopurs_runtime.Int((__local_var_12_86.P_x).V1))
				_ = a_prime__13_88
				f_prime__13_87 := gopurs_runtime.Func(func(v2_14 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
						return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
					}(func() GRec_Main_3884189631 {
						originalRecord := __local_var_12_86
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x gopurs_runtime.Value
							P_y gopurs_runtime.Value
						}
						clone.P_x = a_prime__13_88
						clone.P_y = v2_14
						return clone
					}())}))}
				})
				traverseEff_cb_97 := visit_11_68
				a_prime__14_96 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_src_97 := (__local_var_12_86.P_y).V0.P_a
					traverseEff_out_97 := make([]gopurs_runtime.Value, len(traverseEff_src_97))
					for traverseEff_i_97, traverseEff_v_97 := range traverseEff_src_97 {
						_ = traverseEff_i_97
						traverseEff_out_97[traverseEff_i_97] = gopurs_runtime.Apply2(traverseEff_cb_97, traverseEff_v_97, gopurs_runtime.Value{})
					}
					return gopurs_runtime.Array(traverseEff_out_97)
				}(gopurs_runtime.Value{})
				a_prime__14_95 := func() GRec_Main_3624936159 {
					clone := (__local_var_12_86.P_y).V0
					clone.P_a = gopurs_runtime.ArrayValues(a_prime__14_96)
					return clone
				}()
				__pctor_app_98_0 := a_prime__14_95
				_ = __pctor_app_98_0
				f_prime__14_94 := gopurs_runtime.Func(func(__pa_98_900098 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_98_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), __pa_98_900098}))}
				})
				a_prime__15_100 := gopurs_runtime.Apply(Call_local_Main_visit_11_68((__local_var_12_86.P_y).V1.P_a), gopurs_runtime.Value{})
				a_prime__15_99 := func() GRec_Main_323473849 {
					clone := (__local_var_12_86.P_y).V1
					clone.P_a = a_prime__15_100
					return clone
				}()
				_ = a_prime__15_99
				a_prime__14_93 := gopurs_runtime.Apply(f_prime__14_94, func() gopurs_runtime.Value {
					orig := a_prime__15_99
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
				}())
				__t101 = gopurs_runtime.Apply(f_prime__13_87, a_prime__14_93)
				goto end_branch_101
			}
		}
		{
			__t101 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_101:
		traversed_12_75 := __t101
		_ = traversed_12_75
		var eqArray1_13_102 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_13_102
		__ffi_effect_arg_104 := gopurs_runtime.ConcatString(name_0, " - traverse")
		_ = __ffi_effect_arg_104
		var __t105 bool
		{
			if traversed_12_75.Type == 9 && traversed_12_75.IntVal == 3720114489 {
				__t105 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_105
			}
		}
		{
			if traversed_12_75.Type == 9 && traversed_12_75.IntVal == 2375191994 {
				__t105 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_13_102.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_105
			}
		}
		{
			__t105 = (traversed_12_75.Type == 9 && traversed_12_75.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_13_102.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_75.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_105:
		__ffi_effect_arg_106 := __t105
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_104, __ffi_effect_arg_106)
		refRd_st_108 := gopurs_runtime.AsEffectRef(seen_10_67)
		refRd_st_108.Mu.Lock()
		refRd_val_108 := refRd_st_108.Val
		refRd_st_108.Mu.Unlock()
		visited_15_107 := refRd_val_108
		__ffi_effect_arg_110 := gopurs_runtime.ConcatString(name_0, " - traverse order")
		arrayEq_arg_111 := visited_15_107
		_ = arrayEq_arg_111
		arrayEq_arg_112 := expected_2
		_ = arrayEq_arg_112
		__ffi_effect_arg_113 := func() bool {
			arrayEq_leftValue := arrayEq_arg_111
			arrayEq_rightValue := arrayEq_arg_112
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_110, __ffi_effect_arg_113)
		refWr_st_115 := gopurs_runtime.AsEffectRef(seen_10_67)
		refWr_st_115.Mu.Lock()
		refWr_st_115.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_115.Mu.Unlock()
		var __t121 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test1[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = Call_local_Main_visit_11_68(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1
				__adt_pack_0.F0.V0 = &__adt_pack_0.F1
				__t121 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
				goto end_branch_121
			case 2375191994:
				arrayIntrinsic_arg_117 := visit_11_68
				_ = arrayIntrinsic_arg_117
				arrayIntrinsic_arg_118 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
				_ = arrayIntrinsic_arg_118
				__adt_pack_1 := new(struct {
					F0 Constructor_Main_Test2[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]
				})
				__adt_pack_1.F0.Rc = 1
				__adt_pack_1.F1.Rc = 1
				__adt_pack_1.F1.V0 = func() []gopurs_runtime.Value {
					arr_val_arrayMap17 := arrayIntrinsic_arg_118
					_ = arr_val_arrayMap17
					arrayIntrinsic_callback_119 := arrayIntrinsic_arg_117
					arr_go_arrayMap17 := arr_val_arrayMap17
					_ = arr_go_arrayMap17
					res_go_arrayMap17 := make([]gopurs_runtime.Value, len(arr_go_arrayMap17))
					for i_arrayMap17, v_arrayMap17 := range arr_go_arrayMap17 {
						res_go_arrayMap17[i_arrayMap17] = gopurs_runtime.Apply(arrayIntrinsic_callback_119, v_arrayMap17)
					}
					return res_go_arrayMap17
				}()
				__adt_pack_1.F1.V1 = Call_local_Main_visit_11_68(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1)
				__adt_pack_1.F0.V0 = &__adt_pack_1.F1
				__t121 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer(&__adt_pack_1.F0)}
				goto end_branch_121
			case 227416251:
				arrayIntrinsic_arg_119 := visit_11_68
				_ = arrayIntrinsic_arg_119
				arrayIntrinsic_arg_120 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
				_ = arrayIntrinsic_arg_120
				__t121 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2930934354) GRec_Main_2735668404 {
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
						clone.P_a = Call_local_Main_visit_11_68(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a)
						return clone
					}(), ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1})
					clone.P_y = (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := func() struct {
							P_a []gopurs_runtime.Value
						} {
							clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0
							clone.P_a = func() []gopurs_runtime.Value {
								arr_val_arrayMap19 := arrayIntrinsic_arg_120
								_ = arr_val_arrayMap19
								arrayIntrinsic_callback_121 := arrayIntrinsic_arg_119
								arr_go_arrayMap19 := arr_val_arrayMap19
								_ = arr_go_arrayMap19
								res_go_arrayMap19 := make([]gopurs_runtime.Value, len(arr_go_arrayMap19))
								for i_arrayMap19, v_arrayMap19 := range arr_go_arrayMap19 {
									res_go_arrayMap19[i_arrayMap19] = gopurs_runtime.Apply(arrayIntrinsic_callback_121, v_arrayMap19)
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
							clone.P_a = Call_local_Main_visit_11_68(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}()})
					return clone
				}())}))}
				goto end_branch_121
			}
		}
		{
			__t121 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_121:
		__local_var_18_116 := __t121
		_ = __local_var_18_116
		var __t148 gopurs_runtime.Value
		if __local_var_18_116.Type == 9 {
			switch __local_var_18_116.IntVal {
			case 3720114489:
				__t148 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__19_125 := gopurs_runtime.Apply(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_18_116.UnsafePtr).V0).V0, gopurs_runtime.Value{})
					__pctor_app_126_0 := a_prime__19_125
					f_prime__19_124 := func(__pa_126_900126 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_126_0, __pa_126_900126}))}
					}
					a_prime__19_123 := f_prime__19_124(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_18_116.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__19_123))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_148
			case 2375191994:
				__t148 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__19_129 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_130 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_18_116.UnsafePtr).V0).V0
						traverseEff_out_130 := make([]gopurs_runtime.Value, len(traverseEff_src_130))
						for traverseEff_i_130, traverseEff_v_130 := range traverseEff_src_130 {
							_ = traverseEff_i_130
							traverseEff_out_130[traverseEff_i_130] = gopurs_runtime.Apply(traverseEff_v_130, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_130)
					}(gopurs_runtime.Value{})
					__pctor_app_131_0 := a_prime__19_129
					f_prime__19_128 := func(__pa_131_900131 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_131_0, __pa_131_900131}))}
					}
					a_prime__20_132 := gopurs_runtime.Apply(((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_18_116.UnsafePtr).V0).V1, gopurs_runtime.Value{})
					a_prime__19_127 := f_prime__19_128(a_prime__20_132)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__19_127))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_148
			case 227416251:
				__local_var_19_133 := (*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_18_116.UnsafePtr).V0
				a_prime__20_138 := gopurs_runtime.Apply((__local_var_19_133.P_x).V0.P_a, gopurs_runtime.Value{})
				a_prime__20_137 := func() GRec_Main_323473849 {
					clone := (__local_var_19_133.P_x).V0
					clone.P_a = a_prime__20_138
					return clone
				}()
				__pctor_app_139_0 := a_prime__20_137
				_ = __pctor_app_139_0
				f_prime__20_136 := gopurs_runtime.Func(func(__pa_139_900139 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_139_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}(), __pa_139_900139}))}
				})
				a_prime__20_135 := gopurs_runtime.Apply(f_prime__20_136, gopurs_runtime.Int((__local_var_19_133.P_x).V1))
				_ = a_prime__20_135
				f_prime__20_134 := gopurs_runtime.Func(func(v2_21 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
						return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
					}(func() GRec_Main_3884189631 {
						originalRecord := __local_var_19_133
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x gopurs_runtime.Value
							P_y gopurs_runtime.Value
						}
						clone.P_x = a_prime__20_135
						clone.P_y = v2_21
						return clone
					}())}))}
				})
				a_prime__21_143 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_src_144 := (__local_var_19_133.P_y).V0.P_a
					traverseEff_out_144 := make([]gopurs_runtime.Value, len(traverseEff_src_144))
					for traverseEff_i_144, traverseEff_v_144 := range traverseEff_src_144 {
						_ = traverseEff_i_144
						traverseEff_out_144[traverseEff_i_144] = gopurs_runtime.Apply(traverseEff_v_144, gopurs_runtime.Value{})
					}
					return gopurs_runtime.Array(traverseEff_out_144)
				}(gopurs_runtime.Value{})
				a_prime__21_142 := func() GRec_Main_3624936159 {
					clone := (__local_var_19_133.P_y).V0
					clone.P_a = gopurs_runtime.ArrayValues(a_prime__21_143)
					return clone
				}()
				__pctor_app_145_0 := a_prime__21_142
				_ = __pctor_app_145_0
				f_prime__21_141 := gopurs_runtime.Func(func(__pa_145_900145 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_145_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), __pa_145_900145}))}
				})
				a_prime__22_147 := gopurs_runtime.Apply((__local_var_19_133.P_y).V1.P_a, gopurs_runtime.Value{})
				a_prime__22_146 := func() GRec_Main_323473849 {
					clone := (__local_var_19_133.P_y).V1
					clone.P_a = a_prime__22_147
					return clone
				}()
				_ = a_prime__22_146
				a_prime__21_140 := gopurs_runtime.Apply(f_prime__21_141, func() gopurs_runtime.Value {
					orig := a_prime__22_146
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
				}())
				__t148 = gopurs_runtime.Apply(f_prime__20_134, a_prime__21_140)
				goto end_branch_148
			}
		}
		{
			__t148 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_148:
		sequenced_19_122 := __t148
		_ = sequenced_19_122
		var eqArray1_20_149 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_20_149
		__ffi_effect_arg_151 := gopurs_runtime.ConcatString(name_0, " - sequence")
		_ = __ffi_effect_arg_151
		var __t152 bool
		{
			if sequenced_19_122.Type == 9 && sequenced_19_122.IntVal == 3720114489 {
				__t152 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_152
			}
		}
		{
			if sequenced_19_122.Type == 9 && sequenced_19_122.IntVal == 2375191994 {
				__t152 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_20_149.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_152
			}
		}
		{
			__t152 = (sequenced_19_122.Type == 9 && sequenced_19_122.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_20_149.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_122.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_152:
		__ffi_effect_arg_153 := __t152
		_ = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_151, __ffi_effect_arg_153)
		refRd_st_155 := gopurs_runtime.AsEffectRef(seen_10_67)
		refRd_st_155.Mu.Lock()
		refRd_val_155 := refRd_st_155.Val
		refRd_st_155.Mu.Unlock()
		sequencedOrder_22_154 := refRd_val_155
		__ffi_effect_arg_157 := gopurs_runtime.ConcatString(name_0, " - sequence order")
		arrayEq_arg_158 := sequencedOrder_22_154
		_ = arrayEq_arg_158
		arrayEq_arg_159 := expected_2
		_ = arrayEq_arg_159
		__ffi_effect_arg_160 := func() bool {
			arrayEq_leftValue := arrayEq_arg_158
			arrayEq_rightValue := arrayEq_arg_159
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()
		return Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_157, __ffi_effect_arg_160)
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
