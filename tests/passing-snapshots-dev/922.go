package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_I() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return value0
	})
}

var cache_Main_defaultString gopurs_runtime.Value
var once_Main_defaultString sync.Once

func Get_Main_defaultString() gopurs_runtime.Value {
	once_Main_defaultString.Do(func() {
		cache_Main_defaultString = gopurs_runtime.Value{Type: 9, IntVal: 1853528597, UnsafePtr: unsafe.Pointer(Rebox_Main_998170654_401051297((&Constructor_Main_Default[string]{1, "Done"})))}
	})
	return cache_Main_defaultString
}

func Get_Main_def() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_def)
}

func Get_Main_defaultI() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_defaultI)
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.RecordGet(Call_Main_defaultI(gopurs_runtime.Value{Type: 9, IntVal: 1853528597, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Main_Default[gopurs_runtime.Value]](Get_Main_defaultString()))}), "def")))
	})
	return cache_Main_main
}

type Constructor_Main_I[T_a any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_Default[T_a any] struct {
	Rc uint32
	V0 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00440065006600610075006c0074
func init() {
	gopurs_runtime.RegisterValueDict(1853528597, "Constructor_Main_Default", "def")
}

func Call_Main_def(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "def")
}

func Call_Main_defaultI(dictDefault_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1853528597, UnsafePtr: unsafe.Pointer((&Constructor_Main_Default[gopurs_runtime.Value]{1, gopurs_runtime.RecordGet(dictDefault_0, "def")}))}
}

func Rebox_Main_401051297_998170654(in *Constructor_Main_Default[gopurs_runtime.Value]) *Constructor_Main_Default[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Default[string]{}
	out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Main_998170654_401051297(in *Constructor_Main_Default[string]) *Constructor_Main_Default[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Main_Default[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	return out
}
