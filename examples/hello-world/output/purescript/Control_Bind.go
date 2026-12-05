package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Control_Bind_997250075 = struct {
	P_Apply0 gopurs_runtime.Value
	P_bind   gopurs_runtime.Value
}

func Get_Control_Bind_Bind_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer(Call_Control_Bind_Bind_dollar_Dict(UnboxRec_Control_Bind_997250075(x_0_box)))}
	})
}

func Get_Control_Bind_Discard_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2260728934, UnsafePtr: unsafe.Pointer(Call_Control_Bind_Discard_dollar_Dict(func() struct {
			P_discard gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_discard gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "discard" {
					clone.P_discard = recordProjection_data.V0
					return clone
				}
			}
			clone.P_discard = gopurs_runtime.RecordGet(orig, "discard")
			return clone
		}()))}
	})
}

func Get_Control_Bind_discard() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Bind_discard(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Discard[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Bind_bind() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Bind_bind(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](dict_0_box))
	})
}

var cache_Control_Bind_discardUnit gopurs_runtime.Value
var once_Control_Bind_discardUnit sync.Once

func Get_Control_Bind_discardUnit() gopurs_runtime.Value {
	once_Control_Bind_discardUnit.Do(func() {
		cache_Control_Bind_discardUnit = gopurs_runtime.Value{Type: 9, IntVal: 2260728934, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Discard[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(dictBind_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordGet(dictBind_0, "bind")
		})}))}
	})
	return cache_Control_Bind_discardUnit
}

func Get_Control_Bind_discard__2191706663() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Control_Bind_discard__2191706663)
}

type Constructor_Control_Bind_Bind[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00420069006e0064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00420069006e0064005f00420069006e0064
func init() {
	gopurs_runtime.RegisterValueDict(4032919565, "Constructor_Control_Bind_Bind", "Apply0", "bind")
}

type Constructor_Control_Bind_Discard[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00420069006e0064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00420069006e0064005f0044006900730063006100720064
func init() {
	gopurs_runtime.RegisterValueDict(2260728934, "Constructor_Control_Bind_Discard", "discard")
}

func Call_Control_Bind_Bind_dollar_Dict(x_0 GRec_Control_Bind_997250075) *Constructor_Control_Bind_Bind[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](BoxRec_Control_Bind_997250075(x_0))
}

func Call_Control_Bind_Discard_dollar_Dict(x_0 struct {
	P_discard gopurs_runtime.Value
}) *Constructor_Control_Bind_Discard[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Discard[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f42696e64_0, orig.P_discard)
	}())
}

func Call_Control_Bind_discard(dict_0 *Constructor_Control_Bind_Discard[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Control_Bind_bind(dict_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Bind_discard__2191706663(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1, __eta_norm_1_0, __eta_norm_0_1)
}

func UnboxRec_Control_Bind_997250075(orig gopurs_runtime.Value) GRec_Control_Bind_997250075 {
	_ = orig
	clone := struct {
		P_Apply0 gopurs_runtime.Value
		P_bind   gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Apply0" && recordProjection_keys.K1 == "bind" {
			clone.P_Apply0 = recordProjection_value0
			clone.P_bind = recordProjection_value1
			return clone
		}
	}
	clone.P_Apply0 = gopurs_runtime.RecordGet(orig, "Apply0")
	clone.P_bind = gopurs_runtime.RecordGet(orig, "bind")
	return clone
}

func BoxRec_Control_Bind_997250075(orig GRec_Control_Bind_997250075) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f42696e64_1, orig.P_Apply0, orig.P_bind)
}

func Get_Control_Bind_arrayBind() gopurs_runtime.Value {
	return _Gopurs_Control_Bind_ArrayBind
}

var GopursRecordKeys_436f6e74726f6c5f42696e64_0 = gopurs_runtime.InternRecordKeys1("discard")

var GopursRecordKeys_436f6e74726f6c5f42696e64_1 = gopurs_runtime.InternRecordKeys2("Apply0", "bind")
