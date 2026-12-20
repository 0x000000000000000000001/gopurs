package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Thing() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_Thing(x_0_box.StrVal()))
	})
}

func Get_Main_Box() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_Box)
}

func Get_Main_showBox() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showBox)
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_3263178038_1386611502((&Constructor_Data_Show_Show[float64]{1, gopurs_runtime.Func(func(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", Data_Show_ShowNumberImpl(_arg0_0.FloatVal())))
		})})))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main_showThing gopurs_runtime.Value
var once_Main_showThing sync.Once

func Get_Main_showThing() gopurs_runtime.Value {
	once_Main_showThing.Do(func() {
		cache_Main_showThing = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1514099793_1386611502((&Constructor_Data_Show_Show[string]{1, gopurs_runtime.Func(func(_arg0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString("Thing ", Data_Show_ShowStringImpl(_arg0_0.StrVal())))
		})})))}
	})
	return cache_Main_showThing
}

func Get_Main_apply() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_apply)
}

var cache_Main_apply__23954870 gopurs_runtime.Value
var once_Main_apply__23954870 sync.Once

func Get_Main_apply__23954870() gopurs_runtime.Value {
	once_Main_apply__23954870.Do(func() {
		cache_Main_apply__23954870 = gopurs_runtime.CountedIntIteratorValue(int64(0))
	})
	return cache_Main_apply__23954870
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := gopurs_runtime.ConcatString("Thing ", Data_Show_ShowStringImpl("hello"))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := gopurs_runtime.ConcatString("Box ", Data_Show_ShowNumberImpl(42.0))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := gopurs_runtime.ConcatString("Box ", Data_Show_ShowNumberImpl(9000.0))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}

func Call_Main_Thing(x_0 string) string {
	return x_0
}

func Call_Main_Box(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_showBox(dict_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_arg0_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dict_0_0, "show"), _arg0_1).StrVal()))
	})}))}
}

func Call_Main_apply(f_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, x_1)
}

func Call_Main_apply__23954870(f_unused_0 func(float64) float64, x_1 float64) float64 {
	return x_1
}

func Rebox_Main_1514099793_1386611502(in *Constructor_Data_Show_Show[string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3263178038_1386611502(in *Constructor_Data_Show_Show[float64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}
