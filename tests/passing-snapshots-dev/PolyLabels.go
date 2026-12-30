package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_getFoo gopurs_runtime.Value
var once_Main_getFoo sync.Once

func Get_Main_getFoo() gopurs_runtime.Value {
	once_Main_getFoo.Do(func() {
		cache_Main_getFoo = gopurs_runtime.Apply(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	})
	return cache_Main_getFoo
}

var cache_Main_setFoo gopurs_runtime.Value
var once_Main_setFoo sync.Once

func Get_Main_setFoo() gopurs_runtime.Value {
	once_Main_setFoo.Do(func() {
		cache_Main_setFoo = gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
	})
	return cache_Main_setFoo
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_1 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
		__local_var_0_0 := gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func(func(a_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(__local_var_0_1, a_1, gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1))))
		}), Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(gopurs_runtime.Apply2(Get_Main_unsafeGet(), gopurs_runtime.StrWithCodeUnits("foo", 3), gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1)))).IntVal)))
		_unused8_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused8_1_2
		__ffi_effect_arg_4 := gopurs_runtime.Apply(Get_Main_getFoo(), gopurs_runtime.Apply2(Get_Main_setFoo(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(1))))).StrVal()
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

func Get_Main_unsafeGet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeGet
}

func Get_Main_unsafeSet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeSet
}
