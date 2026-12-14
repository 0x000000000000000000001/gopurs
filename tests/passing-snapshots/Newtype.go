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

func Get_Main_Box__75739034() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_Box__75739034(x_0_box.FloatVal()))
	})
}

var cache_Main_showThing gopurs_runtime.Value
var once_Main_showThing sync.Once

func Get_Main_showThing() gopurs_runtime.Value {
	once_Main_showThing.Do(func() {
		cache_Main_showThing = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_1514099793_1386611502((&Constructor_Data_Show_Show[string]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString("Thing ", Data_Show_ShowStringImpl(v_0.StrVal())))
		})})))}
	})
	return cache_Main_showThing
}

func Get_Main_showBox() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showBox)
}

func Get_Main_logShow() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_logShow(a_0_box.FloatVal())
	})
}

var cache_Main_apply gopurs_runtime.Value
var once_Main_apply sync.Once

func Get_Main_apply() gopurs_runtime.Value {
	once_Main_apply.Do(func() {
		cache_Main_apply = gopurs_runtime.CountedIntIteratorValue(int64(1))
	})
	return cache_Main_apply
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Thing ", Data_Show_ShowStringImpl("hello"))))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", Data_Show_ShowNumberImpl(42.0))), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", Data_Show_ShowNumberImpl(Call_Main_apply(Get_Main_Box(), gopurs_runtime.Float(9000.0)).FloatVal()))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_Thing(x_0 string) string {
	return x_0
}

func Call_Main_Box(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Main_Box__75739034(x_0 float64) float64 {
	return x_0
}

func Call_Main_showBox(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow_0, "show"), v_1).StrVal()))
	})}))}
}

func Call_Main_logShow(a_0 float64) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString("Box ", Data_Show_ShowNumberImpl(a_0))))
}

func Call_Main_apply(f_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(f_0, x_1)
}

func Rebox_Main_1514099793_1386611502(in *Constructor_Data_Show_Show[string]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}
