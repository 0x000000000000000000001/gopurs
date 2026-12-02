package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Data_Functor_Functor_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Call_Data_Functor_Functor_dollar_Dict(func() struct {
			P_map gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_map gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "map" {
					clone.P_map = recordProjection_data.V0
					return clone
				}
			}
			clone.P_map = gopurs_runtime.RecordGet(orig, "map")
			return clone
		}()))}
	})
}

type Constructor_Data_Functor_Functor[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00460075006e00630074006f0072:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00460075006e00630074006f0072005f00460075006e00630074006f0072
func init() {
	gopurs_runtime.RegisterValueDict(929368378, "Constructor_Data_Functor_Functor", "map")
}

func Call_Data_Functor_Functor_dollar_Dict(x_0 struct {
	P_map gopurs_runtime.Value
}) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_446174615f46756e63746f72_0, orig.P_map)
	}())
}

func Get_Data_Functor_arrayMap() gopurs_runtime.Value {
	return _Gopurs_Data_Functor_ArrayMap
}

var GopursRecordKeys_446174615f46756e63746f72_0 = gopurs_runtime.InternRecordKeys1("map")
