package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Sequence_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3858394017, UnsafePtr: unsafe.Pointer(Call_Main_Sequence_dollar_Dict(func() struct {
			P_sequence gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_sequence gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "sequence" {
					clone.P_sequence = recordProjection_data.V0
					return clone
				}
			}
			clone.P_sequence = gopurs_runtime.RecordGet(orig, "sequence")
			return clone
		}()))}
	})
}

//go:noinline
func Get_Main_Cons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](value1)}))}
		})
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

func Get_Main_Cons__1817392478() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer(Call_Main_Cons__1817392478(__eta_norm_1_0_box, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_norm_0_unused_1_box)))}
	})
}

func Get_Main_sequence() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequence(gopurs_runtime.CoerceToStruct[Constructor_Main_Sequence[gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Main_sequenceList gopurs_runtime.Value
var once_Main_sequenceList sync.Once

func Get_Main_sequenceList() gopurs_runtime.Value {
	once_Main_sequenceList.Do(func() {
		cache_Main_sequenceList = gopurs_runtime.Value{Type: 9, IntVal: 3858394017, UnsafePtr: unsafe.Pointer(Rebox_Main_2264881643_916613845((&Constructor_Main_Sequence[*Constructor_Main_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Applicative0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}))
			_ = Applicative0_1_0
			Bind1_2_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{})
			_ = Bind1_2_1
			var Apply0_3_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}))
			_ = Apply0_3_2
			var Functor0_4_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
			_ = Functor0_4_3
			return gopurs_runtime.Func(func(v_5 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t4 gopurs_runtime.Value
				{
					if v_5.Type == 9 && v_5.IntVal == 322902991 && v_5.UnsafePtr == nil {
						__t4 = gopurs_runtime.Apply(Applicative0_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
						goto end_branch_4
					}
				}
				{
					if v_5.Type == 9 && v_5.IntVal == 322902991 && v_5.UnsafePtr != nil {
						__t4 = gopurs_runtime.Apply2(Apply0_3_2.V1, gopurs_runtime.Apply2(Functor0_4_3.V0, Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(v_5.UnsafePtr).V0), gopurs_runtime.Apply2(Rebox_Main_916613845_2264881643(gopurs_runtime.CoerceToStruct[Constructor_Main_Sequence[gopurs_runtime.Value]](Get_Main_sequenceList())).V0, dictMonad_0, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(v_5.UnsafePtr).V1)}))
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_4:
				return __t4
			})
		})})))}
	})
	return cache_Main_sequenceList
}

func Get_Main_sequence__2209183161() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequence__2209183161(gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_norm_0_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_1 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
		__local_var_0_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			a_prime__1_2 := gopurs_runtime.Apply(__local_var_0_1, gopurs_runtime.Value{})
			__pctor_app_3_0 := a_prime__1_2
			return gopurs_runtime.Func(func(__pa_3_900003 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, __pctor_app_3_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__pa_3_900003)}))}
			})
		}
		__local_var_1_4 := gopurs_runtime.Apply(Get_Main___cached_dict_1(), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
		f_prime__2_5 := __local_var_0_0(gopurs_runtime.Value{})
		a_prime__3_6 := gopurs_runtime.Apply(__local_var_1_4, gopurs_runtime.Value{})
		return gopurs_runtime.Apply(f_prime__2_5, a_prime__3_6)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = gopurs_runtime.Apply(Rebox_Main_916613845_2264881643(gopurs_runtime.CoerceToStruct[Constructor_Main_Sequence[gopurs_runtime.Value]](Get_Main_sequenceList())).V0, gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = gopurs_runtime.Apply(Rebox_Main_916613845_2264881643(gopurs_runtime.CoerceToStruct[Constructor_Main_Sequence[gopurs_runtime.Value]](Get_Main_sequenceList())).V0, gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))})
	})
	return cache_Main___cached_dict_1
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[T_a]
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Sequence[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530065007100750065006e00630065
func init() {
	gopurs_runtime.RegisterValueDict(3858394017, "Constructor_Main_Sequence", "sequence")
}

func Call_Main_Sequence_dollar_Dict(x_0 struct {
	P_sequence gopurs_runtime.Value
}) *Constructor_Main_Sequence[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Sequence[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_sequence)
	}())
}

func Call_Main_Cons__1817392478(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 *Constructor_Main_Cons[gopurs_runtime.Value]) *Constructor_Main_Cons[gopurs_runtime.Value] {
	return (&Constructor_Main_Cons[gopurs_runtime.Value]{1, __eta_norm_1_0, (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})
}

func Call_Main_sequence(dict_0 *Constructor_Main_Sequence[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_sequence__2209183161(__eta_norm_0_0 *Constructor_Main_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	var __t7 gopurs_runtime.Value
	{
		if __eta_norm_0_0 == nil {
			__t7 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))}
			})
			goto end_branch_7
		}
	}
	{
		if __eta_norm_0_0 != nil {
			__t7 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_1_1 := (__eta_norm_0_0).V0
				__local_var_1_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					a_prime__2_2 := gopurs_runtime.Apply(__local_var_1_1, gopurs_runtime.Value{})
					__pctor_app_3_0 := a_prime__2_2
					return gopurs_runtime.Func(func(__pa_3_900003 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, __pctor_app_3_0, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__pa_3_900003)}))}
					})
				}
				__local_var_2_4 := gopurs_runtime.Apply(Get_Main___cached_dict_0(), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((__eta_norm_0_0).V1)})
				f_prime__3_5 := __local_var_1_0(gopurs_runtime.Value{})
				a_prime__4_6 := gopurs_runtime.Apply(__local_var_2_4, gopurs_runtime.Value{})
				return gopurs_runtime.Apply(f_prime__3_5, a_prime__4_6)
			})
			goto end_branch_7
		}
	}
	{
		__t7 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
	}
end_branch_7:
	return __t7
}

func Rebox_Main_2264881643_916613845(in *Constructor_Main_Sequence[*Constructor_Main_Cons[gopurs_runtime.Value]]) *Constructor_Main_Sequence[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Sequence[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_916613845_2264881643(in *Constructor_Main_Sequence[gopurs_runtime.Value]) *Constructor_Main_Sequence[*Constructor_Main_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Main_Sequence[*Constructor_Main_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("sequence")
