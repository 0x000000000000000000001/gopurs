package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showIntImpl()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

func Get_Main_Pair__1394429419() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer(Rebox_Main_1557125915_791404512(Call_Main_Pair__1394429419(__eta_norm_1_0_box.IntVal, __eta_norm_0_1_box.IntVal)))}
	})
}

func Get_Main_Name() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_Name(x_0_box.StrVal()))
	})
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

func Get_Main_Cons__41240261() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer(Rebox_Main_2737593216_176455803(Call_Main_Cons__41240261(__eta_norm_1_0_box.IntVal, Rebox_Main_176455803_2737593216(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_norm_0_unused_1_box)))))}
	})
}

func Get_Main_Cons__2678532228() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer(Rebox_Main_2737593216_176455803(Call_Main_Cons__2678532228(__eta_norm_1_0_box.IntVal, Rebox_Main_176455803_2737593216(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_norm_0_1_box)))))}
	})
}

func Get_Main_Left2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

func Get_Main_Left2__1237640998() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Left2__1237640998(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Main_Right2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4276485804, UnsafePtr: unsafe.Pointer((&Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value]{1, value0}))}
	})
}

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

func Get_Main_Full__3180329226() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer(Rebox_Main_2700107938_1539742553(Call_Main_Full__3180329226(__eta_norm_0_0_box.IntVal)))}
	})
}

var cache_Main_functorPair gopurs_runtime.Value
var once_Main_functorPair sync.Once

func Get_Main_functorPair() gopurs_runtime.Value {
	once_Main_functorPair.Do(func() {
		cache_Main_functorPair = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Main_451755851_2812149806((&Constructor_Data_Functor_Functor[*Constructor_Main_Pair[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair[gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_0, (*Constructor_Main_Pair[gopurs_runtime.Value])(m_1.UnsafePtr).V0), gopurs_runtime.Apply(f_0, (*Constructor_Main_Pair[gopurs_runtime.Value])(m_1.UnsafePtr).V1)}))}
		})})))}
	})
	return cache_Main_functorPair
}

var cache_Main_go__map gopurs_runtime.Value
var once_Main_go__map sync.Once

func Get_Main_go__map() gopurs_runtime.Value {
	once_Main_go__map.Do(func() {
		cache_Main_go__map = Rebox_Main_2812149806_451755851(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorPair())).V0
	})
	return cache_Main_go__map
}

var cache_Main_functorBox gopurs_runtime.Value
var once_Main_functorBox sync.Once

func Get_Main_functorBox() gopurs_runtime.Value {
	once_Main_functorBox.Do(func() {
		cache_Main_functorBox = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Main_2362652146_2812149806((&Constructor_Data_Functor_Functor[*Constructor_Main_Full[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if m_1.Type == 9 && m_1.IntVal == 1145268909 && m_1.UnsafePtr == nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((*Constructor_Main_Full[gopurs_runtime.Value])(nil))}
					goto end_branch_0
				}
			}
			{
				if m_1.Type == 9 && m_1.IntVal == 1145268909 && m_1.UnsafePtr != nil {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((&Constructor_Main_Full[gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_0, (*Constructor_Main_Full[gopurs_runtime.Value])(m_1.UnsafePtr).V0)}))}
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
	return cache_Main_functorBox
}

var cache_Main_map1 gopurs_runtime.Value
var once_Main_map1 sync.Once

func Get_Main_map1() gopurs_runtime.Value {
	once_Main_map1.Do(func() {
		cache_Main_map1 = Rebox_Main_2812149806_2362652146(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorBox())).V0
	})
	return cache_Main_map1
}

var cache_Main_foldableList gopurs_runtime.Value
var once_Main_foldableList sync.Once

func Get_Main_foldableList() gopurs_runtime.Value {
	once_Main_foldableList.Do(func() {
		cache_Main_foldableList = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_Main_464825424_1680800814((&Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
			mempty_1_0 := Call_Data_Monoid_mempty(dictMonoid_0)
			_ = mempty_1_0
			return gopurs_runtime.Func2(func(f_2 gopurs_runtime.Value, m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if m_3.Type == 9 && m_3.IntVal == 322902991 && m_3.UnsafePtr == nil {
						__t1 = mempty_1_0
						goto end_branch_1
					}
				}
				{
					if m_3.Type == 9 && m_3.IntVal == 322902991 && m_3.UnsafePtr != nil {
						__t1 = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}), "append"), gopurs_runtime.Apply(f_2, (*Constructor_Main_Cons[gopurs_runtime.Value])(m_3.UnsafePtr).V0), gopurs_runtime.Apply3(Rebox_Main_1680800814_464825424(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableList())).V0, dictMonoid_0, f_2, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(m_3.UnsafePtr).V1)}))
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})
		}), gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, z_1 gopurs_runtime.Value) gopurs_runtime.Value {
			f1_2_2 := gopurs_runtime.Apply(f_0, z_1)
			_ = f1_2_2
			return gopurs_runtime.Func(func(m_3 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t3 gopurs_runtime.Value
				{
					if m_3.Type == 9 && m_3.IntVal == 322902991 && m_3.UnsafePtr == nil {
						__t3 = z_1
						goto end_branch_3
					}
				}
				{
					if m_3.Type == 9 && m_3.IntVal == 322902991 && m_3.UnsafePtr != nil {
						__t3 = gopurs_runtime.Apply3(Rebox_Main_1680800814_464825424(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableList())).V1, f_0, gopurs_runtime.Apply(f1_2_2, (*Constructor_Main_Cons[gopurs_runtime.Value])(m_3.UnsafePtr).V0), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(m_3.UnsafePtr).V1)})
						goto end_branch_3
					}
				}
				{
					__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_3:
				return __t3
			})
		}), gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, z_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if m_2.Type == 9 && m_2.IntVal == 322902991 && m_2.UnsafePtr == nil {
					__t4 = z_1
					goto end_branch_4
				}
			}
			{
				if m_2.Type == 9 && m_2.IntVal == 322902991 && m_2.UnsafePtr != nil {
					__t4 = gopurs_runtime.Apply2(f_0, (*Constructor_Main_Cons[gopurs_runtime.Value])(m_2.UnsafePtr).V0, gopurs_runtime.Apply3(Rebox_Main_1680800814_464825424(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableList())).V2, f_0, z_1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(m_2.UnsafePtr).V1)}))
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
	return cache_Main_foldableList
}

var cache_Main_foldMap gopurs_runtime.Value
var once_Main_foldMap sync.Once

func Get_Main_foldMap() gopurs_runtime.Value {
	once_Main_foldMap.Do(func() {
		cache_Main_foldMap = gopurs_runtime.Apply(Rebox_Main_1680800814_464825424(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableList())).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main_foldMap
}

func Call_Main_eqName___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	return (x_0.StrVal()) == (y_1.StrVal())
}

var cache_Main_eqName gopurs_runtime.Value
var once_Main_eqName sync.Once

func Get_Main_eqName() gopurs_runtime.Value {
	once_Main_eqName.Do(func() {
		cache_Main_eqName = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqName___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqName
}

func Get_Main_eq1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq1(x_0_box.StrVal(), y_1_box.StrVal()))
	})
}

func Get_Main_eqEither2() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqEither2)
}

func Get_Main_eq2() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq2(x_0_box, y_1_box))
	})
}

func Call_Main_eqColor___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		var __t_tag_3 uint32 = uint32(x_0.IntVal)
		_ = __t_tag_3
		if uint32(__t_tag_3) == 1227005933 {
			var __t_tag_4 uint32 = uint32(y_1.IntVal)
			_ = __t_tag_4
			return (uint32(__t_tag_4) == 1227005933)
		}
	}
	{
		var __t_tag_5 uint32 = uint32(x_0.IntVal)
		_ = __t_tag_5
		if uint32(__t_tag_5) == 3772422949 {
			var __t_tag_6 uint32 = uint32(y_1.IntVal)
			_ = __t_tag_6
			return (uint32(__t_tag_6) == 3772422949)
		}
	}
	{
		var __t_tag_0 uint32 = uint32(x_0.IntVal)
		_ = __t_tag_0
		var __t_and_2 bool = false
		if uint32(__t_tag_0) == 3944123360 {
			var __t_tag_1 uint32 = uint32(y_1.IntVal)
			_ = __t_tag_1
			__t_and_2 = (uint32(__t_tag_1) == 3944123360)
		}
		return __t_and_2
	}
}

var cache_Main_eqColor gopurs_runtime.Value
var once_Main_eqColor sync.Once

func Get_Main_eqColor() gopurs_runtime.Value {
	once_Main_eqColor.Do(func() {
		cache_Main_eqColor = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqColor___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqColor
}

var cache_Main_ordColor gopurs_runtime.Value
var once_Main_ordColor sync.Once

func Get_Main_ordColor() gopurs_runtime.Value {
	once_Main_ordColor.Do(func() {
		cache_Main_ordColor = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Main_3730953251_4177771502((&Constructor_Data_Ord_Ord[uint32]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqColor()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqColor()))}
		}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t11 gopurs_runtime.Value
			{
				var __t_tag_0 uint32 = uint32(x_0.IntVal)
				_ = __t_tag_0
				if uint32(__t_tag_0) == 1227005933 {
					var __t2 gopurs_runtime.Value
					{
						var __t_tag_1 uint32 = uint32(y_1.IntVal)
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
				var __t_tag_3 uint32 = uint32(y_1.IntVal)
				_ = __t_tag_3
				if uint32(__t_tag_3) == 1227005933 {
					__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_11
				}
			}
			{
				var __t_tag_4 uint32 = uint32(x_0.IntVal)
				_ = __t_tag_4
				if uint32(__t_tag_4) == 3772422949 {
					var __t6 gopurs_runtime.Value
					{
						var __t_tag_5 uint32 = uint32(y_1.IntVal)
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
				var __t_tag_7 uint32 = uint32(y_1.IntVal)
				_ = __t_tag_7
				if uint32(__t_tag_7) == 3772422949 {
					__t11 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_11
				}
			}
			{
				var __t_tag_8 uint32 = uint32(x_0.IntVal)
				_ = __t_tag_8
				var __t_and_10 bool = false
				if uint32(__t_tag_8) == 3944123360 {
					var __t_tag_9 uint32 = uint32(y_1.IntVal)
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
	return cache_Main_ordColor
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(uint32(a1_0_box.IntVal), uint32(a2_1_box.IntVal)))
	})
}

func Get_Main_eqBox() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqBox)
}

func Get_Main_eq3() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq3(Rebox_Main_1539742553_2700107938(gopurs_runtime.CoerceToStruct[Constructor_Main_Full[gopurs_runtime.Value]](x_0_box)), Rebox_Main_1539742553_2700107938(gopurs_runtime.CoerceToStruct[Constructor_Main_Full[gopurs_runtime.Value]](y_1_box))))
	})
}

var cache_Main_bifunctorEither2 gopurs_runtime.Value
var once_Main_bifunctorEither2 sync.Once

func Get_Main_bifunctorEither2() gopurs_runtime.Value {
	once_Main_bifunctorEither2.Do(func() {
		cache_Main_bifunctorEither2 = gopurs_runtime.Value{Type: 9, IntVal: 4141114362, UnsafePtr: unsafe.Pointer((&Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, m_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if m_2.Type == 9 && m_2.IntVal == 3583471031 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(f_0, (*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
					goto end_branch_0
				}
			}
			{
				if m_2.Type == 9 && m_2.IntVal == 4276485804 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 4276485804, UnsafePtr: unsafe.Pointer((&Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Apply(g_1, (*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(m_2.UnsafePtr).V0)}))}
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
	return cache_Main_bifunctorEither2
}

var cache_Main_bimap gopurs_runtime.Value
var once_Main_bimap sync.Once

func Get_Main_bimap() gopurs_runtime.Value {
	once_Main_bimap.Do(func() {
		cache_Main_bimap = gopurs_runtime.CoerceToStruct[Constructor_Data_Bifunctor_Bifunctor[gopurs_runtime.Value]](Get_Main_bifunctorEither2()).V0
	})
	return cache_Main_bimap
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(Get_Main___cached_dict_0(), Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1)), (&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})}))}).StrVal()) == ("12")), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = gopurs_runtime.Apply(Rebox_Main_1680800814_464825424(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_foldableList())).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))})
	})
	return cache_Main___cached_dict_0
}

type Constructor_Main_Pair[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 T_a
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

type Constructor_Main_Red struct {
	Rc uint32
}

type Constructor_Main_Green struct {
	Rc uint32
}

type Constructor_Main_Blue struct {
	Rc uint32
}

type Constructor_Main_Empty[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Full[T_a any] struct {
	Rc uint32
	V0 T_a
}

func Call_Main_Pair__1394429419(__eta_norm_1_0 int64, __eta_norm_0_1 int64) *Constructor_Main_Pair[int64] {
	return (&Constructor_Main_Pair[int64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_Name(x_0 string) string {
	return x_0
}

func Call_Main_Cons__41240261(__eta_norm_1_0 int64, __eta_norm_0_unused_1 *Constructor_Main_Cons[int64]) *Constructor_Main_Cons[int64] {
	return (&Constructor_Main_Cons[int64]{1, __eta_norm_1_0, (*Constructor_Main_Cons[int64])(nil)})
}

func Call_Main_Cons__2678532228(__eta_norm_1_0 int64, __eta_norm_0_1 *Constructor_Main_Cons[int64]) *Constructor_Main_Cons[int64] {
	return (&Constructor_Main_Cons[int64]{1, __eta_norm_1_0, __eta_norm_0_1})
}

func Call_Main_Left2__1237640998(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(__eta_norm_0_0)}))}
}

func Call_Main_Full__3180329226(__eta_norm_0_0 int64) *Constructor_Main_Full[int64] {
	return (&Constructor_Main_Full[int64]{1, __eta_norm_0_0})
}

func Call_Main_eq1(x_0 string, y_1 string) bool {
	return (x_0) == (y_1)
}

func Call_Main_eqEither2(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_1.Type == 9 && x_1.IntVal == 3583471031 {
				return gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 3583471031) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), (*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0, (*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0).IntVal) != (0)))
			}
		}
		{
			return gopurs_runtime.Bool((x_1.Type == 9 && x_1.IntVal == 4276485804) && ((y_2.Type == 9 && y_2.IntVal == 4276485804) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq_0, "eq"), (*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0, (*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

func Call_Main_eq2(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 3583471031 {
			return (y_1.Type == 9 && y_1.IntVal == 3583471031) && (((*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal))
		}
	}
	{
		return (x_0.Type == 9 && x_0.IntVal == 4276485804) && ((y_1.Type == 9 && y_1.IntVal == 4276485804) && (((*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Main_Right2[gopurs_runtime.Value, gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal)))
	}
}

func Call_Main_lessThan(a1_0 uint32, a2_1 uint32) bool {
	{
		if a1_0 == 1227005933 {
			return (a2_1 == 1227005933) != (true)
		}
	}
	{
		if a2_1 == 1227005933 {
			return false
		}
	}
	{
		if a1_0 == 3772422949 {
			return (a2_1 == 3772422949) != (true)
		}
	}
	{
		if a2_1 == 3772422949 {
			return false
		}
	}
	{
		if (a1_0 == 3944123360) && (a2_1 == 3944123360) {
			return false
		}
	}
	{
		return gopurs_runtime.Fail[bool]("Failed pattern match")
	}
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value, cold_arg_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Bool((cold_arg_1.Type == 9 && cold_arg_1.IntVal == 1145268909 && cold_arg_1.UnsafePtr != nil) && ((cold_arg_2.Type == 9 && cold_arg_2.IntVal == 1145268909 && cold_arg_2.UnsafePtr != nil) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(cold_arg_0, "eq"), (*Constructor_Main_Full[gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V0, (*Constructor_Main_Full[gopurs_runtime.Value])(cold_arg_2.UnsafePtr).V0).IntVal) != (0))))
}

func Call_Main_eqBox(dictEq_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_966678290_3790796878((&Constructor_Data_Eq_Eq[*Constructor_Main_Full[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_1.Type == 9 && x_1.IntVal == 1145268909 && x_1.UnsafePtr == nil {
				return gopurs_runtime.Bool((y_2.Type == 9 && y_2.IntVal == 1145268909 && y_2.UnsafePtr == nil))
			}
		}
		return Call_Main___gopurs_cold_branch_0(dictEq_0, x_1, y_2)
	})})))}
}

func Call_Main_eq3(x_0 *Constructor_Main_Full[int64], y_1 *Constructor_Main_Full[int64]) bool {
	{
		if x_0 == nil {
			return (y_1 == nil)
		}
	}
	{
		return (x_0 != nil) && ((y_1 != nil) && (((x_0).V0) == ((y_1).V0)))
	}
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

func Rebox_Main_1539742553_2700107938(in *Constructor_Main_Full[gopurs_runtime.Value]) *Constructor_Main_Full[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Full[int64]{}
	out.V0 = in.V0.IntVal
	return out
}

func Rebox_Main_1557125915_791404512(in *Constructor_Main_Pair[int64]) *Constructor_Main_Pair[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Pair[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = gopurs_runtime.Int(in.V1)
	return out
}

func Rebox_Main_1680800814_464825424(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_176455803_2737593216(in *Constructor_Main_Cons[gopurs_runtime.Value]) *Constructor_Main_Cons[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Cons[int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = Rebox_Main_176455803_2737593216(in.V1)
	return out
}

func Rebox_Main_2362652146_2812149806(in *Constructor_Data_Functor_Functor[*Constructor_Main_Full[gopurs_runtime.Value]]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2700107938_1539742553(in *Constructor_Main_Full[int64]) *Constructor_Main_Full[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Full[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Main_2737593216_176455803(in *Constructor_Main_Cons[int64]) *Constructor_Main_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = Rebox_Main_2737593216_176455803(in.V1)
	return out
}

func Rebox_Main_2812149806_2362652146(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[*Constructor_Main_Full[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[*Constructor_Main_Full[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Main_2812149806_451755851(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[*Constructor_Main_Pair[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[*Constructor_Main_Pair[gopurs_runtime.Value]])(unsafe.Pointer(in))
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
