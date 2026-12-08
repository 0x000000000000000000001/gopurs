package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_identity)
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_MonoAndPro() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_MonoAndPro)
}

func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Test3)
}

func Get_Main_MonoAndBi() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_MonoAndBi)
}

func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Test1)
}

var cache_Main_functorMonoAndPro gopurs_runtime.Value
var once_Main_functorMonoAndPro sync.Once

func Get_Main_functorMonoAndPro() gopurs_runtime.Value {
	once_Main_functorMonoAndPro.Do(func() {
		cache_Main_functorMonoAndPro = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return m_1
		})}))}
	})
	return cache_Main_functorMonoAndPro
}

var cache_Main_go__map gopurs_runtime.Value
var once_Main_go__map sync.Once

func Get_Main_go__map() gopurs_runtime.Value {
	once_Main_go__map.Do(func() {
		cache_Main_go__map = gopurs_runtime.RecordGet(Get_Main_functorMonoAndPro(), "map")
	})
	return cache_Main_go__map
}

var cache_Main_functorTest3 gopurs_runtime.Value
var once_Main_functorTest3 sync.Once

func Get_Main_functorTest3() gopurs_runtime.Value {
	once_Main_functorTest3.Do(func() {
		cache_Main_functorTest3 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return m_1
		})}))}
	})
	return cache_Main_functorTest3
}

var cache_Main_map1 gopurs_runtime.Value
var once_Main_map1 sync.Once

func Get_Main_map1() gopurs_runtime.Value {
	once_Main_map1.Do(func() {
		cache_Main_map1 = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Main_functorTest3()).V0
	})
	return cache_Main_map1
}

var cache_Main_functorMonoAndBi gopurs_runtime.Value
var once_Main_functorMonoAndBi sync.Once

func Get_Main_functorMonoAndBi() gopurs_runtime.Value {
	once_Main_functorMonoAndBi.Do(func() {
		cache_Main_functorMonoAndBi = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return m_1
		})}))}
	})
	return cache_Main_functorMonoAndBi
}

var cache_Main_map2 gopurs_runtime.Value
var once_Main_map2 sync.Once

func Get_Main_map2() gopurs_runtime.Value {
	once_Main_map2.Do(func() {
		cache_Main_map2 = gopurs_runtime.RecordGet(Get_Main_functorMonoAndBi(), "map")
	})
	return cache_Main_map2
}

var cache_Main_functorTest1 gopurs_runtime.Value
var once_Main_functorTest1 sync.Once

func Get_Main_functorTest1() gopurs_runtime.Value {
	once_Main_functorTest1.Do(func() {
		cache_Main_functorTest1 = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return m_1
		})}))}
	})
	return cache_Main_functorTest1
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_identity(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_MonoAndPro(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Test3(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_MonoAndBi(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Test1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}
