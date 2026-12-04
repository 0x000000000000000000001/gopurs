package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_Foo_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2763139640, UnsafePtr: unsafe.Pointer(Call_Main_Foo_dollar_Dict(func() struct {
			P_foo gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_foo gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo")
			return clone
		}()))}
	})
}

func Get_Main_Foo_dollar_Dict__1254635007() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2763139640, UnsafePtr: unsafe.Pointer(Call_Main_Foo_dollar_Dict__1254635007(func() struct {
			P_foo gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_foo gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo")
			return clone
		}()))}
	})
}

var cache_Main_fooLogEff gopurs_runtime.Value
var once_Main_fooLogEff sync.Once

func Get_Main_fooLogEff() gopurs_runtime.Value {
	once_Main_fooLogEff.Do(func() {
		cache_Main_fooLogEff = gopurs_runtime.Value{Type: 9, IntVal: 2763139640, UnsafePtr: unsafe.Pointer((&Constructor_Main_Foo[gopurs_runtime.Value]{1, Get_Effect_Console_log()}))}
	})
	return cache_Main_fooLogEff
}

func Get_Main_foo() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foo(gopurs_runtime.CoerceToStruct[Constructor_Main_Foo[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Main_foo__2242393474() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_foo__2242393474(__eta_norm_0_0_box.StrVal())
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_Foo[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0046006f006f
func init() {
	gopurs_runtime.RegisterValueDict(2763139640, "Constructor_Main_Foo", "foo")
}

func Call_Main_Foo_dollar_Dict(x_0 struct {
	P_foo gopurs_runtime.Value
}) *Constructor_Main_Foo[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Foo[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_foo)
	}())
}

func Call_Main_Foo_dollar_Dict__1254635007(x_0 struct {
	P_foo gopurs_runtime.Value
}) *Constructor_Main_Foo[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Main_Foo[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_foo)
	}())
}

func Call_Main_foo(dict_0 *Constructor_Main_Foo[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Main_foo__2242393474(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__eta_norm_0_0))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
