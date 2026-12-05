package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Argonaut_Core_verbJsonType() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Data_Argonaut_Core_verbJsonType)
}

func Get_Data_Argonaut_Core_caseJsonObject() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Data_Argonaut_Core_caseJsonObject)
}

func Get_Data_Argonaut_Core_verbJsonType__1588320074() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(def_0_box gopurs_runtime.Value, f_unused_1_box gopurs_runtime.Value, g_unused_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Argonaut_Core_verbJsonType__1588320074(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](def_0_box), f_unused_1_box, g_unused_2_box)
	})
}

func Get_Data_Argonaut_Core_toJsonType() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Argonaut_Core_toJsonType)
}

func Get_Data_Argonaut_Core_toJsonType__1322236059() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Argonaut_Core_toJsonType__1322236059)
}

func Get_Data_Argonaut_Core_caseJsonString() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Data_Argonaut_Core_caseJsonString)
}

var cache_Data_Argonaut_Core_toObject gopurs_runtime.Value
var once_Data_Argonaut_Core_toObject sync.Once

func Get_Data_Argonaut_Core_toObject() gopurs_runtime.Value {
	once_Data_Argonaut_Core_toObject.Do(func() {
		cache_Data_Argonaut_Core_toObject = Call_Data_Argonaut_Core_toJsonType__1322236059(gopurs_runtime.Value{})
	})
	return cache_Data_Argonaut_Core_toObject
}

func Get_Data_Argonaut_Core_caseJsonBoolean() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Data_Argonaut_Core_caseJsonBoolean)
}

func Call_Data_Argonaut_Core_verbJsonType(def_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value, g_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(g_2, def_0, f_1)
}

func Call_Data_Argonaut_Core_caseJsonObject(d_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value, j_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return Data_Argonaut_Core__CaseJsonObject(d_0, f_1, j_2)
}

func Call_Data_Argonaut_Core_verbJsonType__1588320074(def_0 *Constructor_Data_Maybe_Just[gopurs_runtime.Value], f_unused_1 gopurs_runtime.Value, g_unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonObject(), gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(def_0)}, Get_Data_Maybe_Just())
}

func Call_Data_Argonaut_Core_toJsonType(g_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(g_0, gopurs_runtime.Value{Type: 9, IntVal: 930809136}, Get_Data_Maybe_Just())
}

func Call_Data_Argonaut_Core_toJsonType__1322236059(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Data_Argonaut_Core_verbJsonType__1588320074(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Value{Type: 9, IntVal: 930809136}), gopurs_runtime.Value{}, gopurs_runtime.Value{})
}

func Call_Data_Argonaut_Core_caseJsonString(d_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value, j_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return Data_Argonaut_Core__CaseJsonString(d_0, f_1, j_2)
}

func Call_Data_Argonaut_Core_caseJsonBoolean(d_0 gopurs_runtime.Value, f_1 gopurs_runtime.Value, j_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return Data_Argonaut_Core__CaseJsonBoolean(d_0, f_1, j_2)
}

func Get_Data_Argonaut_Core__caseJsonArray() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__CaseJsonArray
}

func Get_Data_Argonaut_Core__caseJsonBoolean() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__CaseJsonBoolean
}

func Get_Data_Argonaut_Core__caseJsonNull() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__CaseJsonNull
}

func Get_Data_Argonaut_Core__caseJsonNumber() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__CaseJsonNumber
}

func Get_Data_Argonaut_Core__caseJsonObject() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__CaseJsonObject
}

func Get_Data_Argonaut_Core__caseJsonString() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__CaseJsonString
}

func Get_Data_Argonaut_Core__compare() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core__Compare
}

func Get_Data_Argonaut_Core_caseJsonImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_CaseJsonImpl
}

func Get_Data_Argonaut_Core_fromArray() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_FromArray
}

func Get_Data_Argonaut_Core_fromBoolean() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_FromBoolean
}

func Get_Data_Argonaut_Core_fromNumber() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_FromNumber
}

func Get_Data_Argonaut_Core_fromObject() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_FromObject
}

func Get_Data_Argonaut_Core_fromString() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_FromString
}

func Get_Data_Argonaut_Core_jsonNull() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_JsonNull
}

func Get_Data_Argonaut_Core_stringify() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_Stringify
}

func Get_Data_Argonaut_Core_stringifyWithIndent() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Core_StringifyWithIndent
}
