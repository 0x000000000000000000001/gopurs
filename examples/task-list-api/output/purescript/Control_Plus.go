package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Plus_376088066 = struct {
	P_Alt0  gopurs_runtime.Value
	P_empty gopurs_runtime.Value
}

func Get_Control_Plus_Plus_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3709470893, UnsafePtr: unsafe.Pointer(Call_Control_Plus_Plus_dollar_Dict(UnboxRec_Control_Plus_376088066(x_0_box)))}
	})
}

func Get_Control_Plus_empty() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Plus_empty)
}

type Constructor_Control_Plus_Plus[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f0050006c00750073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f0050006c00750073005f0050006c00750073
func init() {
	gopurs_runtime.RegisterValueDict(3709470893, "Constructor_Control_Plus_Plus", "Alt0", "empty")
}

func Call_Control_Plus_Plus_dollar_Dict(x_0 GRec_Control_Plus_376088066) *Constructor_Control_Plus_Plus[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Plus_Plus[gopurs_runtime.Value]](BoxRec_Control_Plus_376088066(x_0))
}

func Call_Control_Plus_empty(dict_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(dict_0, "empty")
}

func UnboxRec_Control_Plus_376088066(orig gopurs_runtime.Value) GRec_Control_Plus_376088066 {
	_ = orig
	clone := struct {
		P_Alt0  gopurs_runtime.Value
		P_empty gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Alt0" && recordProjection_keys.K1 == "empty" {
			clone.P_Alt0 = recordProjection_value0
			clone.P_empty = recordProjection_value1
			return clone
		}
	}
	clone.P_Alt0 = gopurs_runtime.RecordGet(orig, "Alt0")
	clone.P_empty = gopurs_runtime.RecordGet(orig, "empty")
	return clone
}

func BoxRec_Control_Plus_376088066(orig GRec_Control_Plus_376088066) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f506c7573_0, orig.P_Alt0, orig.P_empty)
}

var GopursRecordKeys_436f6e74726f6c5f506c7573_0 = gopurs_runtime.InternRecordKeys2("Alt0", "empty")
