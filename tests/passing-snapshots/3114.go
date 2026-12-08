package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_barIsSymbol gopurs_runtime.Value
var once_Main_barIsSymbol sync.Once

func Get_Main_barIsSymbol() gopurs_runtime.Value {
	once_Main_barIsSymbol.Do(func() {
		cache_Main_barIsSymbol = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("bar", 3)
		})}))}
	})
	return cache_Main_barIsSymbol
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatString()
}

func Get_Main_showTuple() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showTuple)
}

func Get_Main_show() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_show(v_0_box))
	})
}

var cache_Main_fooIsSymbol gopurs_runtime.Value
var once_Main_fooIsSymbol sync.Once

func Get_Main_fooIsSymbol() gopurs_runtime.Value {
	once_Main_fooIsSymbol.Do(func() {
		cache_Main_fooIsSymbol = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("foo", 3)
		})}))}
	})
	return cache_Main_fooIsSymbol
}

func Get_Main_show1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_show1(v_0_box))
	})
}

func Get_Main_show2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_show2(Rebox_Main_138441832_1830029836(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_0_box))))
	})
}

func Get_Main_show3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_show3(Rebox_Main_3094389156_1170268447(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](v_0_box))))
	})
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

func Call_Main_showTuple(dictShow1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1829442467_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0.StrVal()), " ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow1_0, "show"), (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V1).StrVal()), ")"))
	})})))}
}

func Call_Main_show(v_0 gopurs_runtime.Value) string {
	return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0.StrVal()), " ", Data_Show_ShowIntImpl((*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1.IntVal)), ")")
}

func Call_Main_show1(v_0 gopurs_runtime.Value) string {
	{
		if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
			return gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")")
		}
	}
	{
		if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
			return "Nothing"
		}
	}
	{
		return gopurs_runtime.Fail[string]("Failed pattern match")
	}
}

func Call_Main_show2(v_0 *Constructor_Data_Tuple_Tuple[string, int64]) string {
	return gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(Tuple ", Data_Show_ShowStringImpl((v_0).V0), " ", Data_Show_ShowIntImpl((v_0).V1)), ")")
}

func Call_Main_show3(v_0 *Constructor_Data_Maybe_Just[int64]) string {
	if v_0 != nil {
		return gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((v_0).V0), ")")
	} else {
		return "Nothing"
	}
}

func Rebox_Main_138441832_1830029836(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[string, int64]{}
	out.V0 = in.V0.StrVal()
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_1829442467_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3094389156_1170268447(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[int64]{}
	out.V0 = in.V0.IntVal
	return out
}
