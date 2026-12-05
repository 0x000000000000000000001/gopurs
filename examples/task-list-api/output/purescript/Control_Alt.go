package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Alt_1647504256 = struct {
	P_Functor0 gopurs_runtime.Value
	P_alt      gopurs_runtime.Value
}

func Get_Control_Alt_Alt_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer(Call_Control_Alt_Alt_dollar_Dict(UnboxRec_Control_Alt_1647504256(x_0_box)))}
	})
}

type Constructor_Control_Alt_Alt[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f0041006c0074:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f0041006c0074005f0041006c0074
func init() {
	gopurs_runtime.RegisterValueDict(4060500237, "Constructor_Control_Alt_Alt", "Functor0", "alt")
}

func Call_Control_Alt_Alt_dollar_Dict(x_0 GRec_Control_Alt_1647504256) *Constructor_Control_Alt_Alt[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](BoxRec_Control_Alt_1647504256(x_0))
}

func UnboxRec_Control_Alt_1647504256(orig gopurs_runtime.Value) GRec_Control_Alt_1647504256 {
	_ = orig
	clone := struct {
		P_Functor0 gopurs_runtime.Value
		P_alt      gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Functor0" && recordProjection_keys.K1 == "alt" {
			clone.P_Functor0 = recordProjection_value0
			clone.P_alt = recordProjection_value1
			return clone
		}
	}
	clone.P_Functor0 = gopurs_runtime.RecordGet(orig, "Functor0")
	clone.P_alt = gopurs_runtime.RecordGet(orig, "alt")
	return clone
}

func BoxRec_Control_Alt_1647504256(orig GRec_Control_Alt_1647504256) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f416c74_0, orig.P_Functor0, orig.P_alt)
}

var GopursRecordKeys_436f6e74726f6c5f416c74_0 = gopurs_runtime.InternRecordKeys2("Functor0", "alt")
