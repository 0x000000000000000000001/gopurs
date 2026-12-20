package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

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

func Get_Main_Sequence() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

func Get_Main_sequence() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_sequence)
}

//go:noinline
func Get_Main_sequenceList_prime__prime__prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_rdict_0_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		var _dollar_cse_6_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(_dollar_rdict_0_0_0, "Applicative0"), gopurs_runtime.Value{}))
		_ = _dollar_cse_6_1_0
		var _dollar_cse_7_2_1 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_6_1_0.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_7_2_1
		var _dollar_cse_8_3_2 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_7_2_1.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_8_3_2
		return gopurs_runtime.Func(func(val_4 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if val_4.Type == 9 && val_4.IntVal == 322902991 && val_4.UnsafePtr == nil {
					__t3 = gopurs_runtime.Apply(_dollar_cse_6_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
					goto end_branch_3
				}
			}
			{
				if val_4.Type == 9 && val_4.IntVal == 322902991 && val_4.UnsafePtr != nil {
					__t3 = gopurs_runtime.Apply2(_dollar_cse_7_2_1.V1, gopurs_runtime.Apply2(_dollar_cse_8_3_2.V0, Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(val_4.UnsafePtr).V0), gopurs_runtime.Apply2(Get_Main_sequenceList_prime__prime__prime_(), _dollar_rdict_0_0_0, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(val_4.UnsafePtr).V1)}))
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return __t3
		})
	})
}

func Get_Main_sequence__1493827645() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__1493827645)
}

func Get_Main_sequenceListSeq__gopurs_eta_0() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_0_box gopurs_runtime.Value, __eta_0_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq__gopurs_eta_0(dict_0_0_box, gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_0_5_box))
	})
}

func Get_Main_sequenceListSeq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dict_0_6_box gopurs_runtime.Value, __eta_0_7_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_sequenceListSeq(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dict_0_6_box), gopurs_runtime.CoerceToStruct[Constructor_Main_Cons[gopurs_runtime.Value]](__eta_0_7_box))
	})
}

func Get_Main_sequenceList_prime__prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_rdict_0_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Main_sequenceListSeq(), _dollar_rdict_0_0_0)
	})
}

func Get_Main_sequence__1737172794() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__1737172794)
}

func Get_Main_sequenceList() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_rdict_0_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Get_Main_sequenceListSeq(), _dollar_rdict_0_0_0)
	})
}

func Get_Main_sequence__2437510554() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__2437510554)
}

//go:noinline
func Get_Main_sequenceList_prime_() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_rdict_0_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		var _dollar_cse_3_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(_dollar_rdict_0_0_0, "Applicative0"), gopurs_runtime.Value{}))
		_ = _dollar_cse_3_1_0
		var _dollar_cse_4_2_1 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_3_1_0.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_4_2_1
		var _dollar_cse_5_3_2 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_4_2_1.V0, gopurs_runtime.Value{}))
		_ = _dollar_cse_5_3_2
		return gopurs_runtime.Func(func(val_4 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if val_4.Type == 9 && val_4.IntVal == 322902991 && val_4.UnsafePtr == nil {
					__t3 = gopurs_runtime.Apply(_dollar_cse_3_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
					goto end_branch_3
				}
			}
			{
				if val_4.Type == 9 && val_4.IntVal == 322902991 && val_4.UnsafePtr != nil {
					__t3 = gopurs_runtime.Apply2(_dollar_cse_4_2_1.V1, gopurs_runtime.Apply2(_dollar_cse_5_3_2.V0, Get_Main_Cons(), (*Constructor_Main_Cons[gopurs_runtime.Value])(val_4.UnsafePtr).V0), gopurs_runtime.Apply2(Get_Main_sequenceList_prime_(), _dollar_rdict_0_0_0, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(val_4.UnsafePtr).V1)}))
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return __t3
		})
	})
}

func Get_Main_sequence__3593665245() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_sequence__3593665245)
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply2(Get_Main_sequenceList(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))})
		a_prime__1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = a_prime__1_2
		_unused15_1_1 := Get_Data_Unit_unit()
		_ = _unused15_1_1
		a_prime__2_4 := gopurs_runtime.Apply3(Get_Main_sequenceList_prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_ = a_prime__2_4
		_unused30_2_3 := Get_Data_Unit_unit()
		_ = _unused30_2_3
		a_prime__3_6 := gopurs_runtime.Apply3(Get_Main_sequenceList_prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_ = a_prime__3_6
		_unused45_3_5 := Get_Data_Unit_unit()
		_ = _unused45_3_5
		a_prime__4_7 := gopurs_runtime.Apply3(Get_Main_sequenceList_prime__prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((&Constructor_Main_Cons[gopurs_runtime.Value]{1, gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4)), (*Constructor_Main_Cons[gopurs_runtime.Value])(nil)}))}, gopurs_runtime.Value{})
		_ = a_prime__4_7
		return Get_Data_Unit_unit()
	})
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

func Call_Main_sequence(_arg0_0 gopurs_runtime.Value, _dollar_rdict_0_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(_arg0_0, _dollar_rdict_0_0_1)
}

func Call_Main_sequence__1493827645(_arg0_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList_prime__prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}

func Call_Main_sequenceListSeq__gopurs_eta_0(dict_0_0 gopurs_runtime.Value, __eta_0_5 *Constructor_Main_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	var _dollar_cse_0_1_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "Applicative0"), gopurs_runtime.Value{}))
	_ = _dollar_cse_0_1_0
	var _dollar_cse_1_2_1 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_0_1_0.V0, gopurs_runtime.Value{}))
	_ = _dollar_cse_1_2_1
	var _dollar_cse_2_3_2 *Constructor_Data_Functor_Functor[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(_dollar_cse_1_2_1.V0, gopurs_runtime.Value{}))
	_ = _dollar_cse_2_3_2
	if __eta_0_5 == nil {
		return gopurs_runtime.Apply(_dollar_cse_0_1_0.V1, gopurs_runtime.Value{Type: 9, IntVal: 322902991, UnsafePtr: unsafe.Pointer((*Constructor_Main_Cons[gopurs_runtime.Value])(nil))})
	} else {
		return gopurs_runtime.Apply2(_dollar_cse_1_2_1.V1, gopurs_runtime.Apply2(_dollar_cse_2_3_2.V0, Get_Main_Cons(), (__eta_0_5).V0), Call_Main_sequenceListSeq__gopurs_eta_0(dict_0_0, (__eta_0_5).V1))
	}
}

func Call_Main_sequenceListSeq(dict_0_6 *Constructor_Control_Monad_Monad[gopurs_runtime.Value], __eta_0_7 *Constructor_Main_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
	return Call_Main_sequenceListSeq__gopurs_eta_0(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(dict_0_6)}, __eta_0_7)
}

func Call_Main_sequence__1737172794(_arg0_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList_prime__prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}

func Call_Main_sequence__2437510554(_arg0_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}

func Call_Main_sequence__3593665245(_arg0_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Main_sequenceList_prime_(), gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect()))}, __eta_norm_0_2)
}
