package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

func Get_Main_sequenceListSeq() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
	})
}

func Get_Main_sequenceList_prime__prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0))
	})
}

func Get_Main_sequenceList() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0))
	})
}

func Get_Main_sequence() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_sequence)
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
					__t4 = gopurs_runtime.Apply2(Call_Control_Apply_apply(Apply0_3_2), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_4_3), Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(val_5.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.Func(func(dictMonad_6 gopurs_runtime.Value) gopurs_runtime.Value {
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
					__t4 = gopurs_runtime.Apply2(Call_Control_Apply_apply(Apply0_3_2), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_4_3), Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(val_5.UnsafePtr).V0), gopurs_runtime.Apply2(gopurs_runtime.Func(func(dictMonad_6 gopurs_runtime.Value) gopurs_runtime.Value {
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

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_ = gopurs_runtime.Apply3(Get_Main_sequenceList(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_dollar___unused_1_0 := gopurs_runtime.Value{}
		_ = _dollar___unused_1_0
		_ = gopurs_runtime.Apply3(Get_Main_sequenceList_prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_dollar___unused_2_1 := gopurs_runtime.Value{}
		_ = _dollar___unused_2_1
		_ = gopurs_runtime.Apply3(Get_Main_sequenceList_prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_dollar___unused_3_2 := gopurs_runtime.Value{}
		_ = _dollar___unused_3_2
		_ = gopurs_runtime.Apply3(Get_Main_sequenceList_prime__prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		return gopurs_runtime.Value{}
	})
}

type Constructor_Main_Sequence[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Main_Cons[gopurs_runtime.Value]
}

type Constructor_Main_Nil[T_a any] struct {
	Rc uint32
}

func Call_Main_sequenceListSeq(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Applicative0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{}))
	_ = Applicative0_1_0
	Bind1_2_1 := gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{})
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
				__t4 = gopurs_runtime.Apply2(Call_Control_Apply_apply(Apply0_3_2), gopurs_runtime.Apply2(Call_Data_Functor_go__map(Functor0_4_3), Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(v_5.UnsafePtr).V0), gopurs_runtime.Apply(Call_Main_sequenceListSeq(dictMonad_0), gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(v_5.UnsafePtr).V1)}))
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_4:
		return __t4
	})
}

func Call_Main_sequence(v_0 gopurs_runtime.Value, dictMonad_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(v_0, dictMonad_1)
}
