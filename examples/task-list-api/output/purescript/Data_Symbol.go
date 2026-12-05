package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Data_Symbol_IsSymbol_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(Call_Data_Symbol_IsSymbol_dollar_Dict(func() struct {
			P_reflectSymbol gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_reflectSymbol gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "reflectSymbol" {
					clone.P_reflectSymbol = recordProjection_data.V0
					return clone
				}
			}
			clone.P_reflectSymbol = gopurs_runtime.RecordGet(orig, "reflectSymbol")
			return clone
		}()))}
	})
}

func Get_Data_Symbol_reflectSymbol() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Symbol_reflectSymbol(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dict_0_box))
	})
}

type Constructor_Data_Symbol_IsSymbol[T_sym any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530079006d0062006f006c:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530079006d0062006f006c005f0049007300530079006d0062006f006c
func init() {
	gopurs_runtime.RegisterValueDict(2134024384, "Constructor_Data_Symbol_IsSymbol", "reflectSymbol")
}

func Call_Data_Symbol_IsSymbol_dollar_Dict(x_0 struct {
	P_reflectSymbol gopurs_runtime.Value
}) *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f53796d626f6c_0, orig.P_reflectSymbol)
	}())
}

func Call_Data_Symbol_reflectSymbol(dict_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Get_Data_Symbol_unsafeCoerce() gopurs_runtime.Value {
	return _Gopurs_Data_Symbol_UnsafeCoerce
}

var GopursRecordKeys_446174615f53796d626f6c_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")
