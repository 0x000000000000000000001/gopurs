package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("foo", 3)
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("bar", 3)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_dict_3 gopurs_runtime.Value
var once_Main__dollar_dict_3 sync.Once

func Get_Main__dollar_dict_3() gopurs_runtime.Value {
	once_Main__dollar_dict_3.Do(func() {
		cache_Main__dollar_dict_3 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_949660775_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[string, int64]]{1, gopurs_runtime.Func(func(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_0.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(_arg0_0.UnsafePtr).V1.IntVal)), ")"))
		})})))}
	})
	return cache_Main__dollar_dict_3
}

var cache_Main__foo gopurs_runtime.Value
var once_Main__foo sync.Once

func Get_Main__foo() gopurs_runtime.Value {
	once_Main__foo.Do(func() {
		cache_Main__foo = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main__foo
}

var cache_Main__bar gopurs_runtime.Value
var once_Main__bar sync.Once

func Get_Main__bar() gopurs_runtime.Value {
	once_Main__bar.Do(func() {
		cache_Main__bar = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}
	})
	return cache_Main__bar
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_949660775_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[string, int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}
