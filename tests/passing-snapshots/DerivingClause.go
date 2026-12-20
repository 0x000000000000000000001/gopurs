package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_Red gopurs_runtime.Value
var once_Main_Red sync.Once

func Get_Main_Red() gopurs_runtime.Value {
	once_Main_Red.Do(func() {
		cache_Main_Red = gopurs_runtime.Value{Type: 9, IntVal: int64(1227005933), UnsafePtr: nil}
	})
	return cache_Main_Red
}

var cache_Main_Green gopurs_runtime.Value
var once_Main_Green sync.Once

func Get_Main_Green() gopurs_runtime.Value {
	once_Main_Green.Do(func() {
		cache_Main_Green = gopurs_runtime.Value{Type: 9, IntVal: int64(3772422949), UnsafePtr: nil}
	})
	return cache_Main_Green
}

var cache_Main_Blue gopurs_runtime.Value
var once_Main_Blue sync.Once

func Get_Main_Blue() gopurs_runtime.Value {
	once_Main_Blue.Do(func() {
		cache_Main_Blue = gopurs_runtime.Value{Type: 9, IntVal: int64(3944123360), UnsafePtr: nil}
	})
	return cache_Main_Blue
}

var cache_Main_Nil gopurs_runtime.Value
var once_Main_Nil sync.Once

func Get_Main_Nil() gopurs_runtime.Value {
	once_Main_Nil.Do(func() {
		cache_Main_Nil = gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_Nil
}

//go:noinline
func Get_Main_Cons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](value1)}))}
		})
	})
}

func Get_Main_Left2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Right2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4276485804, UnsafePtr: unsafe.Pointer((&Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

var cache_Main_Empty gopurs_runtime.Value
var once_Main_Empty sync.Once

func Get_Main_Empty() gopurs_runtime.Value {
	once_Main_Empty.Do(func() {
		cache_Main_Empty = gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((*Constructor_Main_Full[gopurs_runtime.Value])(nil))}
	})
	return cache_Main_Empty
}

func Get_Main_Full() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((&Constructor_Main_Full[gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Name() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_Name(x_0_box.StrVal()))
	})
}

func Get_Main_derived_Eq_28() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Eq_28)
}

func Get_Main_derived_Eq_42() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Eq_42)
}

func Call_Main_derived_Eq_Color_17___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		var __t_tag_0 uint32 = uint32(_dollar_x_0.IntVal)
		_ = __t_tag_0
		if uint32(__t_tag_0) == 1227005933 {
			var __t_tag_1 uint32 = uint32(_dollar_y_1.IntVal)
			_ = __t_tag_1
			return (uint32(__t_tag_1) == 1227005933)
		}
	}
	{
		var __t_tag_2 uint32 = uint32(_dollar_x_0.IntVal)
		_ = __t_tag_2
		if uint32(__t_tag_2) == 3772422949 {
			var __t_tag_3 uint32 = uint32(_dollar_y_1.IntVal)
			_ = __t_tag_3
			return (uint32(__t_tag_3) == 3772422949)
		}
	}
	{
		var __t_tag_4 uint32 = uint32(_dollar_x_0.IntVal)
		_ = __t_tag_4
		var __t_and_6 bool = false
		if uint32(__t_tag_4) == 3944123360 {
			var __t_tag_5 uint32 = uint32(_dollar_y_1.IntVal)
			_ = __t_tag_5
			__t_and_6 = (uint32(__t_tag_5) == 3944123360)
		}
		return __t_and_6
	}
}

var cache_Main_derived_Eq_Color_17 gopurs_runtime.Value
var once_Main_derived_Eq_Color_17 sync.Once

func Get_Main_derived_Eq_Color_17() gopurs_runtime.Value {
	once_Main_derived_Eq_Color_17.Do(func() {
		cache_Main_derived_Eq_Color_17 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_derived_Eq_Color_17___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_derived_Eq_Color_17
}

var cache_Main_derived_Ord_Color_17 gopurs_runtime.Value
var once_Main_derived_Ord_Color_17 sync.Once

func Get_Main_derived_Ord_Color_17() gopurs_runtime.Value {
	once_Main_derived_Ord_Color_17.Do(func() {
		cache_Main_derived_Ord_Color_17 = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Main_3730953251_4177771502((&Constructor_Data_Ord_Ord[uint32]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_derived_Eq_Color_17()))}
		}), gopurs_runtime.Func2(func(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t11 gopurs_runtime.Value
			{
				var __t_tag_0 uint32 = uint32(_dollar_x_0.IntVal)
				_ = __t_tag_0
				if uint32(__t_tag_0) == 1227005933 {
					var __t2 gopurs_runtime.Value
					{
						var __t_tag_1 uint32 = uint32(_dollar_y_1.IntVal)
						_ = __t_tag_1
						if uint32(__t_tag_1) == 1227005933 {
							__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
							goto end_branch_2
						}
					}
					{
						__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}
					}
				end_branch_2:
					__t11 = __t2
					goto end_branch_11
				}
			}
			{
				var __t_tag_3 uint32 = uint32(_dollar_y_1.IntVal)
				_ = __t_tag_3
				if uint32(__t_tag_3) == 1227005933 {
					__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_11
				}
			}
			{
				var __t_tag_4 uint32 = uint32(_dollar_x_0.IntVal)
				_ = __t_tag_4
				if uint32(__t_tag_4) == 3772422949 {
					var __t6 gopurs_runtime.Value
					{
						var __t_tag_5 uint32 = uint32(_dollar_y_1.IntVal)
						_ = __t_tag_5
						if uint32(__t_tag_5) == 3772422949 {
							__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
							goto end_branch_6
						}
					}
					{
						__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}
					}
				end_branch_6:
					__t11 = __t6
					goto end_branch_11
				}
			}
			{
				var __t_tag_7 uint32 = uint32(_dollar_y_1.IntVal)
				_ = __t_tag_7
				if uint32(__t_tag_7) == 3772422949 {
					__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_11
				}
			}
			{
				var __t_tag_8 uint32 = uint32(_dollar_x_0.IntVal)
				_ = __t_tag_8
				var __t_and_10 bool = false
				if uint32(__t_tag_8) == 3944123360 {
					var __t_tag_9 uint32 = uint32(_dollar_y_1.IntVal)
					_ = __t_tag_9
					__t_and_10 = (uint32(__t_tag_9) == 3944123360)
				}
				if __t_and_10 {
					__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
					goto end_branch_11
				}
			}
			{
				__t11 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_11:
			return __t11
		})})))}
	})
	return cache_Main_derived_Ord_Color_17
}

func Call_Main_derived_Eq_Name_20___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	return (_dollar_x_0.StrVal()) == (_dollar_y_1.StrVal())
}

var cache_Main_derived_Eq_Name_20 gopurs_runtime.Value
var once_Main_derived_Eq_Name_20 sync.Once

func Get_Main_derived_Eq_Name_20() gopurs_runtime.Value {
	once_Main_derived_Eq_Name_20.Do(func() {
		cache_Main_derived_Eq_Name_20 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_derived_Eq_Name_20___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_derived_Eq_Name_20
}

var cache_Main_derived_Foldable_List_23 gopurs_runtime.Value
var once_Main_derived_Foldable_List_23 sync.Once

func Get_Main_derived_Foldable_List_23() gopurs_runtime.Value {
	once_Main_derived_Foldable_List_23.Do(func() {
		cache_Main_derived_Foldable_List_23 = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_Main_464825424_1680800814((&Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar_cse_0_1_0 := gopurs_runtime.RecordGet(mdict_0_0, "mempty")
			_ = _dollar_cse_0_1_0
			var _dollar_cse_1_2_1 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(mdict_0_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = _dollar_cse_1_2_1
			return gopurs_runtime.Func2(func(_dollar_f_3 gopurs_runtime.Value, _dollar_m_4 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t2 gopurs_runtime.Value
				{
					if _dollar_m_4.Type == 9 && _dollar_m_4.IntVal == 322902991 && _dollar_m_4.UnsafePtr == nil {
						__t2 = _dollar_cse_0_1_0
						goto end_branch_2
					}
				}
				{
					if _dollar_m_4.Type == 9 && _dollar_m_4.IntVal == 322902991 && _dollar_m_4.UnsafePtr != nil {
						__t2 = gopurs_runtime.Apply2(_dollar_cse_1_2_1.V0, gopurs_runtime.Apply(_dollar_f_3, (*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0), gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_List_23())), mdict_0_0, _dollar_f_3, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V1)}))
						goto end_branch_2
					}
				}
				{
					__t2 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_2:
				return __t2
			})
		}), gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_z_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if _dollar_m_2.Type == 9 && _dollar_m_2.IntVal == 322902991 && _dollar_m_2.UnsafePtr == nil {
					__t3 = _dollar_z_1
					goto end_branch_3
				}
			}
			{
				if _dollar_m_2.Type == 9 && _dollar_m_2.IntVal == 322902991 && _dollar_m_2.UnsafePtr != nil {
					__t3 = gopurs_runtime.Apply3(Call_Data_Foldable_foldl(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_List_23())), _dollar_f_0, gopurs_runtime.Apply2(_dollar_f_0, _dollar_z_1, (*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1)})
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return __t3
		}), gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_z_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if _dollar_m_2.Type == 9 && _dollar_m_2.IntVal == 322902991 && _dollar_m_2.UnsafePtr == nil {
					__t4 = _dollar_z_1
					goto end_branch_4
				}
			}
			{
				if _dollar_m_2.Type == 9 && _dollar_m_2.IntVal == 322902991 && _dollar_m_2.UnsafePtr != nil {
					__t4 = gopurs_runtime.Apply2(_dollar_f_0, (*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0, gopurs_runtime.Apply3(Call_Data_Foldable_foldr(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_List_23())), _dollar_f_0, _dollar_z_1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V1)}))
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_4:
			return __t4
		})})))}
	})
	return cache_Main_derived_Foldable_List_23
}

var cache_Main_derived_Bifunctor_Either2_26 gopurs_runtime.Value
var once_Main_derived_Bifunctor_Either2_26 sync.Once

func Get_Main_derived_Bifunctor_Either2_26() gopurs_runtime.Value {
	once_Main_derived_Bifunctor_Either2_26.Do(func() {
		cache_Main_derived_Bifunctor_Either2_26 = gopurs_runtime.Value{Type: 9, IntVal: 4141114362, UnsafePtr: unsafe.Pointer((&Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(_dollar_f_0 gopurs_runtime.Value, _dollar_g_1 gopurs_runtime.Value, _dollar_m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_m_2.Type == 9 && _dollar_m_2.IntVal == 3583471031 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_0, (*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
					goto end_branch_0
				}
			}
			{
				if _dollar_m_2.Type == 9 && _dollar_m_2.IntVal == 4276485804 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 4276485804, UnsafePtr: unsafe.Pointer((&Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_g_1, (*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_m_2.UnsafePtr).V0)}))}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_derived_Bifunctor_Either2_26
}

var cache_Main_derived_Functor_Pair_37 gopurs_runtime.Value
var once_Main_derived_Functor_Pair_37 sync.Once

func Get_Main_derived_Functor_Pair_37() gopurs_runtime.Value {
	once_Main_derived_Functor_Pair_37.Do(func() {
		cache_Main_derived_Functor_Pair_37 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Main_451755851_2812149806((&Constructor_Data_Functor_Functor[*Constructor_Main_Pair[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_0, (*Constructor_Main_Pair[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0), gopurs_runtime.Apply(_dollar_f_0, (*Constructor_Main_Pair[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V1)}))}
		})})))}
	})
	return cache_Main_derived_Functor_Pair_37
}

var cache_Main_derived_Functor_Box_40 gopurs_runtime.Value
var once_Main_derived_Functor_Box_40 sync.Once

func Get_Main_derived_Functor_Box_40() gopurs_runtime.Value {
	once_Main_derived_Functor_Box_40.Do(func() {
		cache_Main_derived_Functor_Box_40 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Main_2362652146_2812149806((&Constructor_Data_Functor_Functor[*Constructor_Main_Full[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_m_1.Type == 9 && _dollar_m_1.IntVal == 1145268909 && _dollar_m_1.UnsafePtr == nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((*Constructor_Main_Full[gopurs_runtime.Value])(nil))}
					goto end_branch_0
				}
			}
			{
				if _dollar_m_1.Type == 9 && _dollar_m_1.IntVal == 1145268909 && _dollar_m_1.UnsafePtr != nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((&Constructor_Main_Full[gopurs_runtime.Value]{1, gopurs_runtime.Apply(_dollar_f_0, (*Constructor_Main_Full[gopurs_runtime.Value])(_dollar_m_1.UnsafePtr).V0)}))}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main_derived_Functor_Box_40
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_unused6_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused6_1_1
		_unused13_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused13_2_2
		_unused20_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused20_3_3
		_unused34_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.ConcatString(Data_Show_ShowIntImpl(int64(1)), gopurs_runtime.Apply2(Get_Main___cached_dict_0(), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}).StrVal())) == ("12")), gopurs_runtime.Value{})
		_ = _unused34_4_4
		_unused52_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused52_5_5
		_unused65_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused65_6_6
		_unused78_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused78_7_7
		__ffi_effect_arg_9 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = gopurs_runtime.Apply(Rebox_Main_1680800814_464825424(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_List_23())).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_0
}

type Constructor_Main_Red struct {
	Rc uint32
}

type Constructor_Main_Green struct {
	Rc uint32
}

type Constructor_Main_Blue struct {
	Rc uint32
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[T_a]
}

type Constructor_Main_Left2[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_Right2[T_a any, T_b any] struct {
	Rc uint32
	V0 T_b
}

type Constructor_Main_North struct {
	Rc uint32
}

type Constructor_Main_South struct {
	Rc uint32
}

type Constructor_Main_East struct {
	Rc uint32
}

type Constructor_Main_West struct {
	Rc uint32
}

type Constructor_Main_Pair[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 T_a
}

type Constructor_Main_Empty[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Full[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Main_Name(x_0 string) string {
	return x_0
}

func Call_Main_derived_Eq_28(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 3583471031 {
				return gopurs_runtime.Bool((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 3583471031) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), (*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0, (*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).IntVal) != (0)))
			}
		}
		{
			return gopurs_runtime.Bool((_dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 4276485804) && ((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 4276485804) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dict_0_0, "eq"), (*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_x_1.UnsafePtr).V0, (*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(_dollar_y_2.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_0.Type == 9 && cold_arg_0.IntVal == 1145268909 && cold_arg_0.UnsafePtr != nil) && ((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 1145268909 && cold_arg_1.UnsafePtr != nil) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(cold_arg_2, "eq"), (*Constructor_Main_Full[gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0, (*Constructor_Main_Full[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0).IntVal) != (0))))
}

func Call_Main_derived_Eq_42(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_966678290_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Full[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 1145268909 && _dollar_x_1.UnsafePtr == nil {
				return gopurs_runtime.Bool((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 1145268909 && _dollar_y_2.UnsafePtr == nil))
			}
		}
		return Call_Main___gopurs_cold_branch_0(_dollar_x_1, _dollar_y_2, dict_0_0)
	})})))}
}

func Rebox_Main_1201789390_1950344881(in *Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]) *Constructor_Data_Monoid_Monoid[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Monoid_Monoid[string]{}
	out.V0 = in.V0
	out.V1 = in.V1.StrVal()
	return out
}

func Rebox_Main_1680800814_464825424(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_2362652146_2812149806(in *Constructor_Data_Functor_Functor[*Constructor_Main_Full[gopurs_runtime.Value]]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3730953251_4177771502(in *Constructor_Data_Ord_Ord[uint32]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_3768443459(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[uint32] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[uint32])(unsafe.Pointer(in))
}

func Rebox_Main_451755851_2812149806(in *Constructor_Data_Functor_Functor[*Constructor_Main_Pair[gopurs_runtime.Value]]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_464825424_1680800814(in *Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]]) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_966678290_3790796878(in *Constructor_Data_Eq_Eq[*Constructor_Main_Full[gopurs_runtime.Value]]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}
