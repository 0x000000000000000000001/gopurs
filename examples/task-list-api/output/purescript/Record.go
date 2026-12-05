package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Record_insert() gopurs_runtime.Value {
	return gopurs_runtime.Func6(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, _dollar___unused_2_box gopurs_runtime.Value, l_3_box gopurs_runtime.Value, a_4_box gopurs_runtime.Value, r_5_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Record_insert(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, _dollar___unused_2_box, uint32(l_3_box.IntVal), a_4_box, r_5_box)
	})
}

func Get_Record_get() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(dictIsSymbol_0_box gopurs_runtime.Value, _dollar___unused_1_box gopurs_runtime.Value, l_2_box gopurs_runtime.Value, r_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Record_get(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](dictIsSymbol_0_box), _dollar___unused_1_box, uint32(l_2_box.IntVal), r_3_box)
	})
}

type Constructor_Record_EqualFields[T_rs any, T_row any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f005200650063006f00720064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f005200650063006f00720064005f0045007100750061006c004600690065006c00640073
func init() {
	gopurs_runtime.RegisterValueDict(2299966053, "Constructor_Record_EqualFields", "equalFields")
}

func Call_Record_insert(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value, l_3 uint32, a_4 gopurs_runtime.Value, r_5 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply3(Get_Record_Unsafe_unsafeSet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_3), UnsafePtr: nil})), a_4, r_5)
}

func Call_Record_get(dictIsSymbol_0 *Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value], _dollar___unused_1 gopurs_runtime.Value, l_2 uint32, r_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Record_Unsafe_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(dictIsSymbol_0.V0, gopurs_runtime.Value{Type: 9, IntVal: int64(l_2), UnsafePtr: nil})), r_3)
}
