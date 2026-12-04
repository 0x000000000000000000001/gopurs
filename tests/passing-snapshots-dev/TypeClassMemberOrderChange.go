package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_val() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_val)
}

var cache_Main_testBoolean gopurs_runtime.Value
var once_Main_testBoolean sync.Once

func Get_Main_testBoolean() gopurs_runtime.Value {
	once_Main_testBoolean.Do(func() {
		cache_Main_testBoolean = gopurs_runtime.Value{Type: 9, IntVal: 3423238824, UnsafePtr: unsafe.Pointer(Rebox_Main_1531651672_2549914428((&Constructor_Main_Test[bool]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return y_1
		}), true})))}
	})
	return cache_Main_testBoolean
}

func Get_Main_fn() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_fn(gopurs_runtime.CoerceToStruct[Constructor_Main_Test[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("true", 4))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0054006500730074
func init() {
	gopurs_runtime.RegisterValueDict(3423238824, "Constructor_Main_Test", "fn", "val")
}

func Call_Main_val(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "val")
}

func Call_Main_fn(dict_0 *Constructor_Main_Test[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Rebox_Main_1531651672_2549914428(in *Constructor_Main_Test[bool]) *Constructor_Main_Test[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Test[gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = gopurs_runtime.Bool(in.V1)
	return out
}
