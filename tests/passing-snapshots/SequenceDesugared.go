package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_void gopurs_runtime.Value
var once_Main_void sync.Once

func Get_Main_void() gopurs_runtime.Value {
	once_Main_void.Do(func() {
		cache_Main_void = gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Effect_functorEffect()).V0, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		}))
	})
	return cache_Main_void
}

func Get_Main_Sequence() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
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

func Get_Main_sequenceListSeq__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictMonad_0_box gopurs_runtime.Value, __eta_0_6_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq__gopurs_eta_0(dictMonad_0_box, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_0_6_box))
	})
}

func Get_Main_sequenceListSeq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictMonad_7_box gopurs_runtime.Value, __eta_0_8_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_7_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_0_8_box))
	})
}

func Get_Main_sequenceList_prime__prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Main_sequenceListSeq(), dictMonad_0)
	})
}

func Get_Main_sequenceList() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Main_sequenceListSeq(), dictMonad_0)
	})
}

func Get_Main_sequence() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_sequence)
}

//go:noinline
func Get_Main_sequenceList_prime__prime__prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
		var Applicative0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}))
		_ = Applicative0_1_0
		Bind1_2_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{})
		_ = Bind1_2_1
		var Apply0_3_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}))
		_ = Apply0_3_2
		var Functor0_4_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
		_ = Functor0_4_3
		return gopurs_runtime.Func(func(val_5 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if val_5.Type == 9 && val_5.IntVal == 322902991 && val_5.UnsafePtr == nil {
					__t4 = gopurs_runtime.Apply(Applicative0_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
					goto end_branch_4
				}
			}
			{
				if val_5.Type == 9 && val_5.IntVal == 322902991 && val_5.UnsafePtr != nil {
					__t4 = gopurs_runtime.Apply2(Apply0_3_2.V1, gopurs_runtime.Apply2(Functor0_4_3.V0, Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(val_5.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.Func(func(dictMonad_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Get_Main_sequenceList_prime__prime__prime_(), dictMonad_6)
					}), dictMonad_0, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(val_5.UnsafePtr).V1)}))
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_4:
			return __t4
		})
	})
}

func Get_Main_sequence__1493827645() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__1493827645)
}

func Get_Main_sequence__1737172794() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__1737172794)
}

func Get_Main_sequence__2437510554() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__2437510554)
}

//go:noinline
func Get_Main_sequenceList_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
		var Applicative0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}))
		_ = Applicative0_1_0
		Bind1_2_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{})
		_ = Bind1_2_1
		var Apply0_3_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}))
		_ = Apply0_3_2
		var Functor0_4_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
		_ = Functor0_4_3
		return gopurs_runtime.Func(func(val_5 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if val_5.Type == 9 && val_5.IntVal == 322902991 && val_5.UnsafePtr == nil {
					__t4 = gopurs_runtime.Apply(Applicative0_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
					goto end_branch_4
				}
			}
			{
				if val_5.Type == 9 && val_5.IntVal == 322902991 && val_5.UnsafePtr != nil {
					__t4 = gopurs_runtime.Apply2(Apply0_3_2.V1, gopurs_runtime.Apply2(Functor0_4_3.V0, Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(val_5.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.Func(func(dictMonad_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Get_Main_sequenceList_prime_(), dictMonad_6)
					}), dictMonad_0, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(val_5.UnsafePtr).V1)}))
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_4:
			return __t4
		})
	})
}

func Get_Main_sequence__3593665245() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__3593665245)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_1 := gopurs_runtime.Apply2(Get_Main_sequenceList(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))})
		__local_var_0_0 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			a_prime__1_2 := gopurs_runtime.Apply(__local_var_0_1, gopurs_runtime.Value{})
			_ = a_prime__1_2
			return Get_Data_Unit_unit()
		}
		_dollar___unused_1_3 := __local_var_0_0(gopurs_runtime.Value{})
		_ = _dollar___unused_1_3
		a_prime__2_5 := gopurs_runtime.Apply3(Get_Main_sequenceList_prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_ = a_prime__2_5
		_dollar___unused_2_4 := Get_Data_Unit_unit()
		_ = _dollar___unused_2_4
		a_prime__3_7 := gopurs_runtime.Apply3(Get_Main_sequenceList_prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_ = a_prime__3_7
		_dollar___unused_3_6 := Get_Data_Unit_unit()
		_ = _dollar___unused_3_6
		a_prime__4_8 := gopurs_runtime.Apply3(Get_Main_sequenceList_prime__prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_ = a_prime__4_8
		return Get_Data_Unit_unit()
	})
}

type Constructor_Main_Sequence[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[T_a]
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

func Call_Main_Cons__1817392478(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 *Constructor_Main_Cons[gopurs_runtime.Value]) *Constructor_Main_Cons[gopurs_runtime.Value] {
	return (&Constructor_Main_Cons[gopurs_runtime.Value]{1, __eta_norm_1_0, (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)})
}

func Call_Main_sequenceListSeq__gopurs_eta_0(dictMonad_0 gopurs_runtime.Value, __eta_0_6 *Constructor_Main_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Applicative0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Applicative0"), gopurs_runtime.Value{}))
	_ = Applicative0_1_0
	Bind1_2_1 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonad_0, "Bind1"), gopurs_runtime.Value{})
	_ = Bind1_2_1
	var Apply0_3_2 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}))
	_ = Apply0_3_2
	var Functor0_4_3 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(Bind1_2_1, "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{}))
	_ = Functor0_4_3
	if __eta_0_6 == nil {
		return gopurs_runtime.Apply(Applicative0_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
	} else {
		return gopurs_runtime.Apply2(Apply0_3_2.V1, gopurs_runtime.Apply2(Functor0_4_3.V0, Get_Main_Cons(), (__eta_0_6).V0), Call_Main_sequenceListSeq__gopurs_eta_0(dictMonad_0, (__eta_0_6).V1))
	}
}

func Call_Main_sequenceListSeq(dictMonad_7 *Constructor_Control_Monad_Monad[gopurs_runtime.Value], __eta_0_8 *Constructor_Main_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Main_sequenceListSeq__gopurs_eta_0(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(dictMonad_7)}, __eta_0_8)
}

func Call_Main_sequence(v_0 gopurs_runtime.Value, dictMonad_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, dictMonad_1)
}

func Call_Main_sequence__1493827645(v_unused_0 gopurs_runtime.Value, dictMonad_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList_prime__prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}

func Call_Main_sequence__1737172794(v_unused_0 gopurs_runtime.Value, dictMonad_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList_prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}

func Call_Main_sequence__2437510554(v_unused_0 gopurs_runtime.Value, dictMonad_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}

func Call_Main_sequence__3593665245(v_unused_0 gopurs_runtime.Value, dictMonad_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList_prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}
