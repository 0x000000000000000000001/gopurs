package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

func Get_Main_derived_Eq_28() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Eq_28)
}

func Get_Main_derived_Eq_42() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_derived_Eq_42)
}

var cache_Main_derived_Foldable_List_23 gopurs_runtime.Value
var once_Main_derived_Foldable_List_23 sync.Once

func Get_Main_derived_Foldable_List_23() gopurs_runtime.Value {
	once_Main_derived_Foldable_List_23.Do(func() {
		cache_Main_derived_Foldable_List_23 = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer((&Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(mdict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			_dollar_cse_0_1_0 := Call_Data_Monoid_mempty(mdict_0_0)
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
						__t2 = gopurs_runtime.Apply2(Call_Data_Semigroup_go__append(_dollar_cse_1_2_1), gopurs_runtime.Apply(_dollar_f_3, (*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V0), gopurs_runtime.Apply3(Call_Data_Foldable_foldMap(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_List_23())), mdict_0_0, _dollar_f_3, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(_dollar_m_4.UnsafePtr).V1)}))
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
		})}))}
	})
	return cache_Main_derived_Foldable_List_23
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
		_unused34_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.ConcatString(Data_Show_ShowIntImpl(int64(1)), gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Main_derived_Foldable_List_23()).V0, gopurs_runtime.Value{Type: 9, IntVal: 1722653594, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Monoid_Monoid[gopurs_runtime.Value]](Get_Data_Monoid_monoidString()))}, Get_Data_Show_showIntImpl(), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}).StrVal())) == ("12")), gopurs_runtime.Value{})
		_ = _unused34_4_4
		_unused52_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_derived_Eq_28(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq"), gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4))}))}, gopurs_runtime.Value{Type: 9, IntVal: 3583471031, UnsafePtr: unsafe.Pointer((&Constructor_Main_Left2[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(4))}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused52_5_5
		_unused65_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Main_derived_Eq_42(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq"), gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((&Constructor_Main_Full[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2))}))}, gopurs_runtime.Value{Type: 9, IntVal: 1145268909, UnsafePtr: unsafe.Pointer((&Constructor_Main_Full[gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(2))}))}).IntVal) != (0)), gopurs_runtime.Value{})
		_ = _unused65_6_6
		_unused78_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused78_7_7
		__ffi_effect_arg_9 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
	})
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
	V1 *Constructor_Main_Cons[gopurs_runtime.Value]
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
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_x_1 gopurs_runtime.Value, _dollar_y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if _dollar_x_1.Type == 9 && _dollar_x_1.IntVal == 1145268909 && _dollar_x_1.UnsafePtr == nil {
				return gopurs_runtime.Bool((_dollar_y_2.Type == 9 && _dollar_y_2.IntVal == 1145268909 && _dollar_y_2.UnsafePtr == nil))
			}
		}
		return Call_Main___gopurs_cold_branch_0(_dollar_x_1, _dollar_y_2, dict_0_0)
	})}))}
}
