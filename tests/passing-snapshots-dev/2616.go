package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_F() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_F)
}

var cache_Main_functorF gopurs_runtime.Value
var once_Main_functorF sync.Once

func Get_Main_functorF() gopurs_runtime.Value {
	once_Main_functorF.Do(func() {
		cache_Main_functorF = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_dollar_f_0 gopurs_runtime.Value, _dollar_m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordUpdate1(_dollar_m_1, "x", gopurs_runtime.Apply(_dollar_f_0, gopurs_runtime.RecordGet(_dollar_m_1, "x")))
		})}))}
	})
	return cache_Main_functorF
}

func Get_Main_unF() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_unF)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_F(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_unF(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return _arg0_0
}
