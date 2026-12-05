package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Show_Show_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Call_Data_Show_Show_dollar_Dict(func() struct {
			P_show gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_show gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "show" {
					clone.P_show = recordProjection_data.V0
					return clone
				}
			}
			clone.P_show = gopurs_runtime.RecordGet(orig, "show")
			return clone
		}()))}
	})
}

func Get_Data_Show_Show_dollar_Dict__1229644321() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Data_Show_1636311157_1386611502(Call_Data_Show_Show_dollar_Dict__1229644321(func() struct {
			P_show gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_show gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "show" {
					clone.P_show = recordProjection_data.V0
					return clone
				}
			}
			clone.P_show = gopurs_runtime.RecordGet(orig, "show")
			return clone
		}())))}
	})
}

var cache_Data_Show_showInt gopurs_runtime.Value
var once_Data_Show_showInt sync.Once

func Get_Data_Show_showInt() gopurs_runtime.Value {
	once_Data_Show_showInt.Do(func() {
		cache_Data_Show_showInt = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Data_Show_1636311157_1386611502((&Constructor_Data_Show_Show[int64]{1, Get_Data_Show_showIntImpl()})))}
	})
	return cache_Data_Show_showInt
}

func Get_Data_Show_show() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Show_show__1828968440() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_Show_show__1828968440(__eta_norm_0_0_box.IntVal))
	})
}

type Constructor_Data_Show_ShowRecordFields[T_rowlist any, T_row any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530068006f0077:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530068006f0077005f00530068006f0077005200650063006f00720064004600690065006c00640073
func init() {
	gopurs_runtime.RegisterValueDict(2498393510, "Constructor_Data_Show_ShowRecordFields", "showRecordFields")
}

type Constructor_Data_Show_Show[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530068006f0077:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530068006f0077005f00530068006f0077
func init() {
	gopurs_runtime.RegisterValueDict(1835580986, "Constructor_Data_Show_Show", "show")
}

func Call_Data_Show_Show_dollar_Dict(x_0 struct {
	P_show gopurs_runtime.Value
}) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f53686f77_0, orig.P_show)
	}())
}

func Call_Data_Show_Show_dollar_Dict__1229644321(x_0 struct {
	P_show gopurs_runtime.Value
}) *Constructor_Data_Show_Show[int64] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[int64]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f53686f77_0, orig.P_show)
	}())
}

func Call_Data_Show_show(dict_0 *Constructor_Data_Show_Show[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_Show_show__1828968440(__eta_norm_0_0 int64) string {
	return Data_Show_ShowIntImpl(__eta_norm_0_0)
}

func Rebox_Data_Show_1636311157_1386611502(in *Constructor_Data_Show_Show[int64]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Get_Data_Show_showArrayImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Show_ShowArrayImpl
}

func Get_Data_Show_showCharImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Show_ShowCharImpl
}

func Get_Data_Show_showIntImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Show_ShowIntImpl
}

func Get_Data_Show_showNumberImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Show_ShowNumberImpl
}

func Get_Data_Show_showStringImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Show_ShowStringImpl
}

var GopursRecordKeys_446174615f53686f77_0 = gopurs_runtime.InternRecordKeys1("show")
