package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

func Get_Main_eq1() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_testRunFn() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		str_0_0 := gopurs_runtime.UncurriedApp3(Get_Main_add3(), gopurs_runtime.StrWithCodeUnits("a", 1), gopurs_runtime.StrWithCodeUnits("b", 1), gopurs_runtime.StrWithCodeUnits("c", 1))
		return gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((str_0_0.StrVal()) == ("abc")), gopurs_runtime.Value{})
	})
}

func Get_Main_testBothWays() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Get_Main_testBothWays(), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		_dollar___unused_1_1 := gopurs_runtime.Apply(Get_Main_testRunFn(), gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Get_Main_add3() gopurs_runtime.Value {
	return _Gopurs_Main_Add3
}
