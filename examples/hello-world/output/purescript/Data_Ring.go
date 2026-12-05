package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Data_Ring_3339157834 = struct {
	P_Semiring0 gopurs_runtime.Value
	P_sub       gopurs_runtime.Value
}

func Get_Data_Ring_Ring_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3955491866, UnsafePtr: unsafe.Pointer(Call_Data_Ring_Ring_dollar_Dict(UnboxRec_Data_Ring_3339157834(x_0_box)))}
	})
}

func Get_Data_Ring_sub() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Ring_sub(gopurs_runtime.CoerceToStruct[Constructor_Data_Ring_Ring[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Ring_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictRing_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Ring_negate(gopurs_runtime.CoerceToStruct[Constructor_Data_Ring_Ring[gopurs_runtime.Value]](dictRing_0_box))
	})
}

type Constructor_Data_Ring_RingRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00520069006e0067:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00520069006e0067005f00520069006e0067005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(4246880791, "Constructor_Data_Ring_RingRecord", "SemiringRecord0", "subRecord")
}

type Constructor_Data_Ring_Ring[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00520069006e0067:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00520069006e0067005f00520069006e0067
func init() {
	gopurs_runtime.RegisterValueDict(3955491866, "Constructor_Data_Ring_Ring", "Semiring0", "sub")
}

func Call_Data_Ring_Ring_dollar_Dict(x_0 GRec_Data_Ring_3339157834) *Constructor_Data_Ring_Ring[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Ring_Ring[gopurs_runtime.Value]](BoxRec_Data_Ring_3339157834(x_0))
}

func Call_Data_Ring_sub(dict_0 *Constructor_Data_Ring_Ring[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Data_Ring_negate(dictRing_0 *Constructor_Data_Ring_Ring[gopurs_runtime.Value]) gopurs_runtime.Value {
	Semiring0_1_0 := gopurs_runtime.Apply(dictRing_0.V0, gopurs_runtime.Value{})
	return gopurs_runtime.Func(func(a_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(dictRing_0.V1, gopurs_runtime.RecordGet(Semiring0_1_0, "zero"), a_2)
	})
}

func UnboxRec_Data_Ring_3339157834(orig gopurs_runtime.Value) GRec_Data_Ring_3339157834 {
	_ = orig
	clone := struct {
		P_Semiring0 gopurs_runtime.Value
		P_sub       gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Semiring0" && recordProjection_keys.K1 == "sub" {
			clone.P_Semiring0 = recordProjection_value0
			clone.P_sub = recordProjection_value1
			return clone
		}
	}
	clone.P_Semiring0 = gopurs_runtime.RecordGet(orig, "Semiring0")
	clone.P_sub = gopurs_runtime.RecordGet(orig, "sub")
	return clone
}

func BoxRec_Data_Ring_3339157834(orig GRec_Data_Ring_3339157834) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_446174615f52696e67_0, orig.P_Semiring0, orig.P_sub)
}

func Get_Data_Ring_intSub() gopurs_runtime.Value {
	return _Gopurs_Data_Ring_IntSub
}

func Get_Data_Ring_numSub() gopurs_runtime.Value {
	return _Gopurs_Data_Ring_NumSub
}

var GopursRecordKeys_446174615f52696e67_0 = gopurs_runtime.InternRecordKeys2("Semiring0", "sub")
