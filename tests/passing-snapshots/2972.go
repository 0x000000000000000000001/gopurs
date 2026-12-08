package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Id() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Id)
}

var cache_Main_Show_dollar_Dict gopurs_runtime.Value
var once_Main_Show_dollar_Dict sync.Once

func Get_Main_Show_dollar_Dict() gopurs_runtime.Value {
	once_Main_Show_dollar_Dict.Do(func() {
		cache_Main_Show_dollar_Dict = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("Done", 4)
		})}))}
	})
	return cache_Main_Show_dollar_Dict
}

func Get_Main_Id__4002761690() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_Id__4002761690(x_0_box.StrVal()))
	})
}

func Get_Main_foo() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_foo)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.StrWithCodeUnits("other", 5))))
	})
	return cache_Main_main
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Main_foo(gopurs_runtime.Value{})
	})
	return cache_Main___cached_dict_0
}

func Call_Main_Id(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Id__4002761690(x_0 string) string {
	return x_0
}

func Call_Main_foo(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_Show_dollar_Dict()))}
}
