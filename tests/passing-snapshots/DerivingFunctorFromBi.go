package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1804489954 = struct {
	P_a int64
}

type GRec_Main_2735668404 = struct {
	P_x *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64]
	P_y *Constructor_Data_Tuple_Tuple[GRec_Main_3624936159, GRec_Main_323473849]
}

type GRec_Main_2885849030 = struct {
	P_a string
}

type GRec_Main_2904340489 = struct {
	P_x *Constructor_Data_Tuple_Tuple[GRec_Main_1804489954, int64]
	P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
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

type GRec_Main_840511117 = struct {
	P_x *Constructor_Data_Tuple_Tuple[GRec_Main_2885849030, int64]
	P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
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

func Get_Main_Test1__3723567844() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test1__3723567844(Rebox_Main_138441832_3363075976(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
	})
}

func Get_Main_Test1__1738194564() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test1__1738194564(Rebox_Main_138441832_1830029836(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
	})
}

func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value0))}))}
	})
}

func Get_Main_Test2__2545363874() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test2__2545363874(Rebox_Main_138441832_1259605934(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
	})
}

func Get_Main_Test2__877929284() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test2__877929284(Rebox_Main_138441832_839290894(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_0_box)))
	})
}

func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, UnboxRec_Main_2735668404(value0)}))}
	})
}

func Get_Main_Test3__2986798300() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test3__2986798300(UnboxRec_Main_840511117(__eta_norm_0_0_box))
	})
}

func Get_Main_Test3__3463130812() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test3__3463130812(UnboxRec_Main_2904340489(__eta_norm_0_0_box))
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
		cache_Main_traversableTest = gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableTest()))}
		}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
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
		cache_Main_eqTest1 = Call_Main_eqTest(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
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
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main_Test1__3723567844(__eta_norm_0_0 *Constructor_Data_Tuple_Tuple[int64, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_3363075976_3415943795(__eta_norm_0_0)}))}
}

func Call_Main_Test1__1738194564(__eta_norm_0_0 *Constructor_Data_Tuple_Tuple[string, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_1830029836_3415943795(__eta_norm_0_0)}))}
}

func Call_Main_Test2__2545363874(__eta_norm_0_0 *Constructor_Data_Tuple_Tuple[[]int64, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_1259605934_3791647502(__eta_norm_0_0)}))}
}

func Call_Main_Test2__877929284(__eta_norm_0_0 *Constructor_Data_Tuple_Tuple[[]string, string]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_839290894_3791647502(__eta_norm_0_0)}))}
}

func Call_Main_Test3__2986798300(__eta_norm_0_0 GRec_Main_840511117) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_840511117) GRec_Main_2735668404 {
		return GRec_Main_2735668404{Rebox_Main_2270700122_791414277(record.P_x), Rebox_Main_138441832_2025483918(record.P_y)}
	}(__eta_norm_0_0)}))}
}

func Call_Main_Test3__3463130812(__eta_norm_0_0 GRec_Main_2904340489) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2904340489) GRec_Main_2735668404 {
		return GRec_Main_2735668404{Rebox_Main_350262590_791414277(record.P_x), Rebox_Main_138441832_2025483918(record.P_y)}
	}(__eta_norm_0_0)}))}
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
		var __t9 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t9 = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - map")), gopurs_runtime.Bool((mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((Data_Show_ShowIntImpl(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal)) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))))
				goto end_branch_9
			case 2375191994:
				var __t_and_4 bool = false
				if mapped_3.Type == 9 && mapped_3.IntVal == 2375191994 {
					arrayIntrinsic_arg_2 := Get_Data_Show_showIntImpl()
					_ = arrayIntrinsic_arg_2
					arrayIntrinsic_arg_3 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arrayIntrinsic_arg_3
					__t_and_4 = ((gopurs_runtime.Apply2(eqArray1_4_0.V0, gopurs_runtime.StringArray(func() []string {
						arr_val_arrayMap7 := arrayIntrinsic_arg_3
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
				__t9 = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - map")), gopurs_runtime.Bool(__t_and_4))
				goto end_branch_9
			case 227416251:
				var __t_and_8 bool = false
				if mapped_3.Type == 9 && mapped_3.IntVal == 227416251 {
					var __t_and_7 bool = false
					if ((Data_Show_ShowIntImpl(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal)) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1)) {
						arrayIntrinsic_arg_5 := Get_Data_Show_showIntImpl()
						_ = arrayIntrinsic_arg_5
						arrayIntrinsic_arg_6 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
						_ = arrayIntrinsic_arg_6
						__t_and_7 = ((gopurs_runtime.Apply2(eqArray1_4_0.V0, gopurs_runtime.StringArray(func() []string {
							arr_val_arrayMap8 := arrayIntrinsic_arg_6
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
					__t_and_8 = __t_and_7
				}
				__t9 = gopurs_runtime.Apply2(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - map")), gopurs_runtime.Bool(__t_and_8))
				goto end_branch_9
			}
		}
		{
			__t9 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_9:
		__local_var_5_1 := __t9
		_dollar___unused_6_10 := gopurs_runtime.Apply(__local_var_5_1, gopurs_runtime.Value{})
		_ = _dollar___unused_6_10
		var __t14 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t14 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_14
			case 2375191994:
				__t14 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(func() []int64 {
					arr_val_fl_12 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fl_12
					res_go_fl_12 := []int64{}
					arr_go_fl_12 := arr_val_fl_12
					_ = arr_go_fl_12
					for _, v_fl_12 := range arr_go_fl_12 {
						acc_fl_12 := res_go_fl_12
						_ = acc_fl_12
						_ = v_fl_12
						res_go_fl_12 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(acc_fl_12), gopurs_runtime.IntArray([]int64{v_fl_12.IntVal})))
					}
					return res_go_fl_12
				}()), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}))
				goto end_branch_14
			case 227416251:
				__t14 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(func() []int64 {
					arr_val_fl_13 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fl_13
					res_go_fl_13 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}
					arr_go_fl_13 := arr_val_fl_13
					_ = arr_go_fl_13
					for _, v_fl_13 := range arr_go_fl_13 {
						acc_fl_13 := res_go_fl_13
						_ = acc_fl_13
						_ = v_fl_13
						res_go_fl_13 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray(acc_fl_13), gopurs_runtime.IntArray([]int64{v_fl_13.IntVal})))
					}
					return res_go_fl_13
				}()), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}))
				goto end_branch_14
			}
		}
		{
			__t14 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_14:
		arrayEq_arg_15 := __t14
		_ = arrayEq_arg_15
		arrayEq_arg_16 := expected_2
		_ = arrayEq_arg_16
		_dollar___unused_7_11 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldl")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_15
			arrayEq_rightValue := arrayEq_arg_16
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_7_11
		var __t20 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t20 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_20
			case 2375191994:
				__t20 = gopurs_runtime.IntArray(func() []int64 {
					arr_val_fr_18 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_18
					res_go_fr_18 := []int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}
					arr_go_fr_18 := arr_val_fr_18
					_ = arr_go_fr_18
					for i_fr_18 := len(arr_go_fr_18) - 1; i_fr_18 >= 0; i_fr_18-- {
						acc_fr_18 := res_go_fr_18
						_ = acc_fr_18
						v_fr_18 := arr_go_fr_18[i_fr_18]
						_ = v_fr_18
						res_go_fr_18 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_18.IntVal}), gopurs_runtime.IntArray(acc_fr_18)))
					}
					return res_go_fr_18
				}())
				goto end_branch_20
			case 227416251:
				__t20 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}), gopurs_runtime.IntArray(func() []int64 {
					arr_val_fr_19 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fr_19
					res_go_fr_19 := []int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}
					arr_go_fr_19 := arr_val_fr_19
					_ = arr_go_fr_19
					for i_fr_19 := len(arr_go_fr_19) - 1; i_fr_19 >= 0; i_fr_19-- {
						acc_fr_19 := res_go_fr_19
						_ = acc_fr_19
						v_fr_19 := arr_go_fr_19[i_fr_19]
						_ = v_fr_19
						res_go_fr_19 = gopurs_runtime.UnboxIntArray(gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_19.IntVal}), gopurs_runtime.IntArray(acc_fr_19)))
					}
					return res_go_fr_19
				}()))
				goto end_branch_20
			}
		}
		{
			__t20 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_20:
		arrayEq_arg_21 := __t20
		_ = arrayEq_arg_21
		arrayEq_arg_22 := expected_2
		_ = arrayEq_arg_22
		_dollar___unused_8_17 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldr")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_21
			arrayEq_rightValue := arrayEq_arg_22
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_8_17
		var __t26 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t26 = gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0.IntVal})
				goto end_branch_26
			case 2375191994:
				__t26 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), func() gopurs_runtime.Value {
					arr_val_fr_24 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
					_ = arr_val_fr_24
					res_go_fr_24 := gopurs_runtime.Array(nil)
					arr_go_fr_24 := arr_val_fr_24
					_ = arr_go_fr_24
					for i_fr_24 := len(arr_go_fr_24) - 1; i_fr_24 >= 0; i_fr_24-- {
						acc_fr_24 := res_go_fr_24
						_ = acc_fr_24
						v_fr_24 := arr_go_fr_24[i_fr_24]
						_ = v_fr_24
						res_go_fr_24 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_24.IntVal}), acc_fr_24)
					}
					return res_go_fr_24
				}(), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1.IntVal}))
				goto end_branch_26
			case 227416251:
				__t26 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a.IntVal}), func() gopurs_runtime.Value {
					arr_val_fr_25 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
					_ = arr_val_fr_25
					res_go_fr_25 := gopurs_runtime.Array(nil)
					arr_go_fr_25 := arr_val_fr_25
					_ = arr_go_fr_25
					for i_fr_25 := len(arr_go_fr_25) - 1; i_fr_25 >= 0; i_fr_25-- {
						acc_fr_25 := res_go_fr_25
						_ = acc_fr_25
						v_fr_25 := arr_go_fr_25[i_fr_25]
						_ = v_fr_25
						res_go_fr_25 = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), gopurs_runtime.IntArray([]int64{v_fr_25.IntVal}), acc_fr_25)
					}
					return res_go_fr_25
				}()), gopurs_runtime.IntArray([]int64{((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a.IntVal}))
				goto end_branch_26
			}
		}
		{
			__t26 = gopurs_runtime.IntArray(gopurs_runtime.Fail[[]int64]("Failed pattern match"))
		}
	end_branch_26:
		arrayEq_arg_27 := __t26
		_ = arrayEq_arg_27
		arrayEq_arg_28 := expected_2
		_ = arrayEq_arg_28
		_dollar___unused_9_23 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - foldMap")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_27
			arrayEq_rightValue := arrayEq_arg_28
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_9_23
		seen_10_29 := gopurs_runtime.NewEffectRef(gopurs_runtime.IntArray([]int64{}))
		var Call_local_Main_visit_11_30 func(gopurs_runtime.Value) gopurs_runtime.Value = func(x_11 gopurs_runtime.Value) gopurs_runtime.Value {
			refMod_ref_31 := seen_10_29
			return Call_Control_Apply_applySecond__2098820311(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				refMod_st_31 := gopurs_runtime.AsEffectRef(refMod_ref_31)
				refMod_st_31.Mu.Lock()
				refMod_cur_31 := refMod_st_31.Val
				refMod_st_31.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_31, gopurs_runtime.IntArray([]int64{x_11.IntVal}))
				refMod_val_31 := gopurs_runtime.Value{}
				refMod_st_31.Mu.Unlock()
				return refMod_val_31
			}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_12_32 := Data_Show_ShowIntImpl(x_11.IntVal)
				return gopurs_runtime.Str(__local_var_12_32)
			}))
		}
		_ = Call_local_Main_visit_11_30
		var visit_11_30 gopurs_runtime.Value
		_ = visit_11_30
		visit_11_30 = gopurs_runtime.Func(func(x_11_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_local_Main_visit_11_30(x_11_loop_val)
		})
		var __t59 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__t59 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__12_36 := gopurs_runtime.Apply(Call_local_Main_visit_11_30(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0), gopurs_runtime.Value{})
					__pctor_app_37_0 := a_prime__12_36
					f_prime__12_35 := func(__pa_37_900037 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_37_0, __pa_37_900037}))}
					}
					a_prime__12_34 := f_prime__12_35(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__12_34))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_59
			case 2375191994:
				__t59 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_cb_41 := visit_11_30
					a_prime__12_40 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_41 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
						traverseEff_out_41 := make([]gopurs_runtime.Value, len(traverseEff_src_41))
						for traverseEff_i_41, traverseEff_v_41 := range traverseEff_src_41 {
							_ = traverseEff_i_41
							traverseEff_out_41[traverseEff_i_41] = gopurs_runtime.Apply2(traverseEff_cb_41, traverseEff_v_41, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_41)
					}(gopurs_runtime.Value{})
					__pctor_app_42_0 := a_prime__12_40
					f_prime__12_39 := func(__pa_42_900042 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_42_0, __pa_42_900042}))}
					}
					a_prime__13_43 := gopurs_runtime.Apply(Call_local_Main_visit_11_30(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1), gopurs_runtime.Value{})
					a_prime__12_38 := f_prime__12_39(a_prime__13_43)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__12_38))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_59
			case 227416251:
				__local_var_12_44 := (*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0
				a_prime__13_49 := gopurs_runtime.Apply(Call_local_Main_visit_11_30((__local_var_12_44.P_x).V0.P_a), gopurs_runtime.Value{})
				a_prime__13_48 := func() GRec_Main_323473849 {
					clone := (__local_var_12_44.P_x).V0
					clone.P_a = a_prime__13_49
					return clone
				}()
				__pctor_app_50_0 := a_prime__13_48
				_ = __pctor_app_50_0
				f_prime__13_47 := gopurs_runtime.Func(func(__pa_50_900050 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_50_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}(), __pa_50_900050}))}
				})
				a_prime__13_46 := gopurs_runtime.Apply(f_prime__13_47, gopurs_runtime.Int((__local_var_12_44.P_x).V1))
				_ = a_prime__13_46
				f_prime__13_45 := gopurs_runtime.Func(func(v2_14 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
						return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
					}(func() GRec_Main_3884189631 {
						originalRecord := __local_var_12_44
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x gopurs_runtime.Value
							P_y gopurs_runtime.Value
						}
						clone.P_x = a_prime__13_46
						clone.P_y = v2_14
						return clone
					}())}))}
				})
				traverseEff_cb_55 := visit_11_30
				a_prime__14_54 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_src_55 := (__local_var_12_44.P_y).V0.P_a
					traverseEff_out_55 := make([]gopurs_runtime.Value, len(traverseEff_src_55))
					for traverseEff_i_55, traverseEff_v_55 := range traverseEff_src_55 {
						_ = traverseEff_i_55
						traverseEff_out_55[traverseEff_i_55] = gopurs_runtime.Apply2(traverseEff_cb_55, traverseEff_v_55, gopurs_runtime.Value{})
					}
					return gopurs_runtime.Array(traverseEff_out_55)
				}(gopurs_runtime.Value{})
				a_prime__14_53 := func() GRec_Main_3624936159 {
					clone := (__local_var_12_44.P_y).V0
					clone.P_a = gopurs_runtime.ArrayValues(a_prime__14_54)
					return clone
				}()
				__pctor_app_56_0 := a_prime__14_53
				_ = __pctor_app_56_0
				f_prime__14_52 := gopurs_runtime.Func(func(__pa_56_900056 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_56_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), __pa_56_900056}))}
				})
				a_prime__15_58 := gopurs_runtime.Apply(Call_local_Main_visit_11_30((__local_var_12_44.P_y).V1.P_a), gopurs_runtime.Value{})
				a_prime__15_57 := func() GRec_Main_323473849 {
					clone := (__local_var_12_44.P_y).V1
					clone.P_a = a_prime__15_58
					return clone
				}()
				_ = a_prime__15_57
				a_prime__14_51 := gopurs_runtime.Apply(f_prime__14_52, func() gopurs_runtime.Value {
					orig := a_prime__15_57
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
				}())
				__t59 = gopurs_runtime.Apply(f_prime__13_45, a_prime__14_51)
				goto end_branch_59
			}
		}
		{
			__t59 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_59:
		traversed_12_33 := __t59
		_ = traversed_12_33
		var eqArray1_13_60 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_13_60
		var __t62 bool
		{
			if traversed_12_33.Type == 9 && traversed_12_33.IntVal == 3720114489 {
				__t62 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_62
			}
		}
		{
			if traversed_12_33.Type == 9 && traversed_12_33.IntVal == 2375191994 {
				__t62 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_13_60.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_62
			}
		}
		{
			__t62 = (traversed_12_33.Type == 9 && traversed_12_33.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_13_60.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(traversed_12_33.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_62:
		_dollar___unused_14_61 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse")), gopurs_runtime.Bool(__t62), gopurs_runtime.Value{})
		_ = _dollar___unused_14_61
		refRd_st_64 := gopurs_runtime.AsEffectRef(seen_10_29)
		refRd_st_64.Mu.Lock()
		refRd_val_64 := refRd_st_64.Val
		refRd_st_64.Mu.Unlock()
		visited_15_63 := refRd_val_64
		arrayEq_arg_66 := visited_15_63
		_ = arrayEq_arg_66
		arrayEq_arg_67 := expected_2
		_ = arrayEq_arg_67
		_dollar___unused_16_65 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - traverse order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_66
			arrayEq_rightValue := arrayEq_arg_67
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
		_ = _dollar___unused_16_65
		refWr_st_69 := gopurs_runtime.AsEffectRef(seen_10_29)
		refWr_st_69.Mu.Lock()
		refWr_st_69.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_69.Mu.Unlock()
		var __t75 gopurs_runtime.Value
		if value_1.Type == 9 {
			switch value_1.IntVal {
			case 3720114489:
				__adt_pack_0 := new(struct {
					F0 Constructor_Main_Test1[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]
				})
				__adt_pack_0.F0.Rc = 1
				__adt_pack_0.F1.Rc = 1
				__adt_pack_0.F1.V0 = Call_local_Main_visit_11_30(((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0)
				__adt_pack_0.F1.V1 = ((*Constructor_Main_Test1[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1
				__adt_pack_0.F0.V0 = &__adt_pack_0.F1
				__t75 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer(&__adt_pack_0.F0)}
				goto end_branch_75
			case 2375191994:
				arrayIntrinsic_arg_71 := visit_11_30
				_ = arrayIntrinsic_arg_71
				arrayIntrinsic_arg_72 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V0
				_ = arrayIntrinsic_arg_72
				__adt_pack_1 := new(struct {
					F0 Constructor_Main_Test2[gopurs_runtime.Value]
					F1 Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]
				})
				__adt_pack_1.F0.Rc = 1
				__adt_pack_1.F1.Rc = 1
				__adt_pack_1.F1.V0 = func() []gopurs_runtime.Value {
					arr_val_arrayMap18 := arrayIntrinsic_arg_72
					_ = arr_val_arrayMap18
					arrayIntrinsic_callback_73 := arrayIntrinsic_arg_71
					arr_go_arrayMap18 := arr_val_arrayMap18
					_ = arr_go_arrayMap18
					res_go_arrayMap18 := make([]gopurs_runtime.Value, len(arr_go_arrayMap18))
					for i_arrayMap18, v_arrayMap18 := range arr_go_arrayMap18 {
						res_go_arrayMap18[i_arrayMap18] = gopurs_runtime.Apply(arrayIntrinsic_callback_73, v_arrayMap18)
					}
					return res_go_arrayMap18
				}()
				__adt_pack_1.F1.V1 = Call_local_Main_visit_11_30(((*Constructor_Main_Test2[gopurs_runtime.Value])(value_1.UnsafePtr).V0).V1)
				__adt_pack_1.F0.V0 = &__adt_pack_1.F1
				__t75 = gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer(&__adt_pack_1.F0)}
				goto end_branch_75
			case 227416251:
				arrayIntrinsic_arg_73 := visit_11_30
				_ = arrayIntrinsic_arg_73
				arrayIntrinsic_arg_74 := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0.P_a
				_ = arrayIntrinsic_arg_74
				__t75 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_2930934354) GRec_Main_2735668404 {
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
						clone.P_a = Call_local_Main_visit_11_30(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V0.P_a)
						return clone
					}(), ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_x).V1})
					clone.P_y = (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := func() struct {
							P_a []gopurs_runtime.Value
						} {
							clone := ((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V0
							clone.P_a = func() []gopurs_runtime.Value {
								arr_val_arrayMap20 := arrayIntrinsic_arg_74
								_ = arr_val_arrayMap20
								arrayIntrinsic_callback_75 := arrayIntrinsic_arg_73
								arr_go_arrayMap20 := arr_val_arrayMap20
								_ = arr_go_arrayMap20
								res_go_arrayMap20 := make([]gopurs_runtime.Value, len(arr_go_arrayMap20))
								for i_arrayMap20, v_arrayMap20 := range arr_go_arrayMap20 {
									res_go_arrayMap20[i_arrayMap20] = gopurs_runtime.Apply(arrayIntrinsic_callback_75, v_arrayMap20)
								}
								return res_go_arrayMap20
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
							clone.P_a = Call_local_Main_visit_11_30(((*Constructor_Main_Test3[gopurs_runtime.Value])(value_1.UnsafePtr).V0.P_y).V1.P_a)
							return clone
						}()
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}()})
					return clone
				}())}))}
				goto end_branch_75
			}
		}
		{
			__t75 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_75:
		__local_var_18_70 := __t75
		_ = __local_var_18_70
		var __t102 gopurs_runtime.Value
		if __local_var_18_70.Type == 9 {
			switch __local_var_18_70.IntVal {
			case 3720114489:
				__t102 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__19_79 := gopurs_runtime.Apply(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_18_70.UnsafePtr).V0).V0, gopurs_runtime.Value{})
					__pctor_app_80_0 := a_prime__19_79
					f_prime__19_78 := func(__pa_80_900080 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_80_0, __pa_80_900080}))}
					}
					a_prime__19_77 := f_prime__19_78(gopurs_runtime.Int(((*Constructor_Main_Test1[gopurs_runtime.Value])(__local_var_18_70.UnsafePtr).V0).V1))
					return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value]{1, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__19_77))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_102
			case 2375191994:
				__t102 = gopurs_runtime.Apply(gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__19_83 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						traverseEff_src_84 := ((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_18_70.UnsafePtr).V0).V0
						traverseEff_out_84 := make([]gopurs_runtime.Value, len(traverseEff_src_84))
						for traverseEff_i_84, traverseEff_v_84 := range traverseEff_src_84 {
							_ = traverseEff_i_84
							traverseEff_out_84[traverseEff_i_84] = gopurs_runtime.Apply(traverseEff_v_84, gopurs_runtime.Value{})
						}
						return gopurs_runtime.Array(traverseEff_out_84)
					}(gopurs_runtime.Value{})
					__pctor_app_85_0 := a_prime__19_83
					f_prime__19_82 := func(__pa_85_900085 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, __pctor_app_85_0, __pa_85_900085}))}
					}
					a_prime__20_86 := gopurs_runtime.Apply(((*Constructor_Main_Test2[gopurs_runtime.Value])(__local_var_18_70.UnsafePtr).V0).V1, gopurs_runtime.Value{})
					a_prime__19_81 := f_prime__19_82(a_prime__20_86)
					return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value]{1, Rebox_Main_138441832_3791647502(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](a_prime__19_81))}))}
				}), gopurs_runtime.Value{})
				goto end_branch_102
			case 227416251:
				__local_var_19_87 := (*Constructor_Main_Test3[gopurs_runtime.Value])(__local_var_18_70.UnsafePtr).V0
				a_prime__20_92 := gopurs_runtime.Apply((__local_var_19_87.P_x).V0.P_a, gopurs_runtime.Value{})
				a_prime__20_91 := func() GRec_Main_323473849 {
					clone := (__local_var_19_87.P_x).V0
					clone.P_a = a_prime__20_92
					return clone
				}()
				__pctor_app_93_0 := a_prime__20_91
				_ = __pctor_app_93_0
				f_prime__20_90 := gopurs_runtime.Func(func(__pa_93_900093 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_93_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
					}(), __pa_93_900093}))}
				})
				a_prime__20_89 := gopurs_runtime.Apply(f_prime__20_90, gopurs_runtime.Int((__local_var_19_87.P_x).V1))
				_ = a_prime__20_89
				f_prime__20_88 := gopurs_runtime.Func(func(v2_21 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value]{1, func(record GRec_Main_3884189631) GRec_Main_2735668404 {
						return GRec_Main_2735668404{Rebox_Main_138441832_791414277(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_x)), Rebox_Main_138441832_2025483918(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](record.P_y))}
					}(func() GRec_Main_3884189631 {
						originalRecord := __local_var_19_87
						_ = originalRecord
						_ = originalRecord
						var clone struct {
							P_x gopurs_runtime.Value
							P_y gopurs_runtime.Value
						}
						clone.P_x = a_prime__20_89
						clone.P_y = v2_21
						return clone
					}())}))}
				})
				a_prime__21_97 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					traverseEff_src_98 := (__local_var_19_87.P_y).V0.P_a
					traverseEff_out_98 := make([]gopurs_runtime.Value, len(traverseEff_src_98))
					for traverseEff_i_98, traverseEff_v_98 := range traverseEff_src_98 {
						_ = traverseEff_i_98
						traverseEff_out_98[traverseEff_i_98] = gopurs_runtime.Apply(traverseEff_v_98, gopurs_runtime.Value{})
					}
					return gopurs_runtime.Array(traverseEff_out_98)
				}(gopurs_runtime.Value{})
				a_prime__21_96 := func() GRec_Main_3624936159 {
					clone := (__local_var_19_87.P_y).V0
					clone.P_a = gopurs_runtime.ArrayValues(a_prime__21_97)
					return clone
				}()
				__pctor_app_99_0 := a_prime__21_96
				_ = __pctor_app_99_0
				f_prime__21_95 := gopurs_runtime.Func(func(__pa_99_900099 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer((&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{1, func() gopurs_runtime.Value {
						orig := __pctor_app_99_0
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Array(orig.P_a))
					}(), __pa_99_900099}))}
				})
				a_prime__22_101 := gopurs_runtime.Apply((__local_var_19_87.P_y).V1.P_a, gopurs_runtime.Value{})
				a_prime__22_100 := func() GRec_Main_323473849 {
					clone := (__local_var_19_87.P_y).V1
					clone.P_a = a_prime__22_101
					return clone
				}()
				_ = a_prime__22_100
				a_prime__21_94 := gopurs_runtime.Apply(f_prime__21_95, func() gopurs_runtime.Value {
					orig := a_prime__22_100
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_a)
				}())
				__t102 = gopurs_runtime.Apply(f_prime__20_88, a_prime__21_94)
				goto end_branch_102
			}
		}
		{
			__t102 = gopurs_runtime.Apply(gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match"), gopurs_runtime.Value{})
		}
	end_branch_102:
		sequenced_19_76 := __t102
		_ = sequenced_19_76
		var eqArray1_20_103 *Constructor_Data_Eq_Eq[[]string] = Rebox_Main_3790796878_131790935(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()))
		_ = eqArray1_20_103
		var __t105 bool
		{
			if sequenced_19_76.Type == 9 && sequenced_19_76.IntVal == 3720114489 {
				__t105 = (mapped_3.Type == 9 && mapped_3.IntVal == 3720114489) && (((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0).V0.StrVal()) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0.StrVal())) && ((((*Constructor_Main_Test1[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0).V1) == (((*Constructor_Main_Test1[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1)))
				goto end_branch_105
			}
		}
		{
			if sequenced_19_76.Type == 9 && sequenced_19_76.IntVal == 2375191994 {
				__t105 = (mapped_3.Type == 9 && mapped_3.IntVal == 2375191994) && (((gopurs_runtime.Apply2(eqArray1_20_103.V0, gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0).V0), gopurs_runtime.Array(((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V0)).IntVal) != (0)) && ((((*Constructor_Main_Test2[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0).V1.StrVal()) == (((*Constructor_Main_Test2[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0).V1.StrVal())))
				goto end_branch_105
			}
		}
		{
			__t105 = (sequenced_19_76.Type == 9 && sequenced_19_76.IntVal == 227416251) && ((mapped_3.Type == 9 && mapped_3.IntVal == 227416251) && ((((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0.P_x).V0.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V0.P_a.StrVal())) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0.P_x).V1) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_x).V1))) && (((gopurs_runtime.Apply2(eqArray1_20_103.V0, gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0.P_y).V0.P_a), gopurs_runtime.Array(((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V0.P_a)).IntVal) != (0)) && ((((*Constructor_Main_Test3[gopurs_runtime.Value])(sequenced_19_76.UnsafePtr).V0.P_y).V1.P_a.StrVal()) == (((*Constructor_Main_Test3[gopurs_runtime.Value])(mapped_3.UnsafePtr).V0.P_y).V1.P_a.StrVal())))))
		}
	end_branch_105:
		_dollar___unused_21_104 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence")), gopurs_runtime.Bool(__t105), gopurs_runtime.Value{})
		_ = _dollar___unused_21_104
		refRd_st_107 := gopurs_runtime.AsEffectRef(seen_10_29)
		refRd_st_107.Mu.Lock()
		refRd_val_107 := refRd_st_107.Val
		refRd_st_107.Mu.Unlock()
		sequencedOrder_22_106 := refRd_val_107
		arrayEq_arg_108 := sequencedOrder_22_106
		_ = arrayEq_arg_108
		arrayEq_arg_109 := expected_2
		_ = arrayEq_arg_109
		return gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(gopurs_runtime.ConcatString(name_0, " - sequence order")), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_108
			arrayEq_rightValue := arrayEq_arg_109
			return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
			return true
		}()), gopurs_runtime.Value{})
	})
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("x", "y")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1259605934_3791647502(in *Constructor_Data_Tuple_Tuple[[]int64, int64]) *Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.ArrayValues(gopurs_runtime.IntArray(in.V0))
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Main_138441832_1259605934(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]int64, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[[]int64, int64]{}
	out.V0 = gopurs_runtime.UnboxIntArray(in.V0)
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_138441832_1830029836(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[string, int64]{}
	out.V0 = in.V0.StrVal()
	out.V1 = in.V1.IntVal
	return out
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

func Rebox_Main_138441832_3363075976(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, int64]{}
	out.V0 = in.V0.IntVal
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

func Rebox_Main_138441832_350262590(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[GRec_Main_1804489954, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_a int64
	}, int64]{}
	out.V0 = func() struct {
		P_a int64
	} {
		orig := in.V0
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
	}()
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

func Rebox_Main_138441832_839290894(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[[]string, string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[[]string, string]{}
	out.V0 = gopurs_runtime.BorrowStringArray(in.V0)
	out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Main_1830029836_3415943795(in *Constructor_Data_Tuple_Tuple[string, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_2270700122_791414277(in *Constructor_Data_Tuple_Tuple[GRec_Main_2885849030, int64]) *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_a gopurs_runtime.Value
	}, int64]{}
	out.V0 = func(record struct {
		P_a string
	}) struct {
		P_a gopurs_runtime.Value
	} {
		return struct {
			P_a gopurs_runtime.Value
		}{gopurs_runtime.Str(record.P_a)}
	}(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_3363075976_3415943795(in *Constructor_Data_Tuple_Tuple[int64, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_350262590_791414277(in *Constructor_Data_Tuple_Tuple[GRec_Main_1804489954, int64]) *Constructor_Data_Tuple_Tuple[GRec_Main_323473849, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_a gopurs_runtime.Value
	}, int64]{}
	out.V0 = func(record struct {
		P_a int64
	}) struct {
		P_a gopurs_runtime.Value
	} {
		return struct {
			P_a gopurs_runtime.Value
		}{gopurs_runtime.Int(record.P_a)}
	}(in.V0)
	out.V1 = in.V1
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

func Rebox_Main_839290894_3791647502(in *Constructor_Data_Tuple_Tuple[[]string, string]) *Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[[]gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.ArrayValues(gopurs_runtime.StringArray(in.V0))
	out.V1 = gopurs_runtime.Str(in.V1)
	return out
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

func UnboxRec_Main_2904340489(orig gopurs_runtime.Value) GRec_Main_2904340489 {
	_ = orig
	clone := struct {
		P_x *Constructor_Data_Tuple_Tuple[struct {
			P_a int64
		}, int64]
		P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
	}{}
	clone.P_x = Rebox_Main_138441832_350262590(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "x")))
	clone.P_y = gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "y"))
	return clone
}

func UnboxRec_Main_840511117(orig gopurs_runtime.Value) GRec_Main_840511117 {
	_ = orig
	clone := struct {
		P_x *Constructor_Data_Tuple_Tuple[struct {
			P_a string
		}, int64]
		P_y *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]
	}{}
	clone.P_x = Rebox_Main_138441832_2270700122(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "x")))
	clone.P_y = gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "y"))
	return clone
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("a")
