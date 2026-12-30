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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused6_1_1 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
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

func Rebox_Main_464825424_1680800814(in *Constructor_Data_Foldable_Foldable[*Constructor_Main_Cons[gopurs_runtime.Value]]) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}
