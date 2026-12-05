package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_Argonaut_Decode_Decoders_decodeString gopurs_runtime.Value
var once_Data_Argonaut_Decode_Decoders_decodeString sync.Once

func Get_Data_Argonaut_Decode_Decoders_decodeString() gopurs_runtime.Value {
	once_Data_Argonaut_Decode_Decoders_decodeString.Do(func() {
		cache_Data_Argonaut_Decode_Decoders_decodeString = gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonString(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "String"}))}})}, Get_Data_Either_Right())
	})
	return cache_Data_Argonaut_Decode_Decoders_decodeString
}

var cache_Data_Argonaut_Decode_Decoders_decodeBoolean gopurs_runtime.Value
var once_Data_Argonaut_Decode_Decoders_decodeBoolean sync.Once

func Get_Data_Argonaut_Decode_Decoders_decodeBoolean() gopurs_runtime.Value {
	once_Data_Argonaut_Decode_Decoders_decodeBoolean.Do(func() {
		cache_Data_Argonaut_Decode_Decoders_decodeBoolean = gopurs_runtime.Apply2(Get_Data_Argonaut_Core_caseJsonBoolean(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "Boolean"}))}})}, Get_Data_Either_Right())
	})
	return cache_Data_Argonaut_Decode_Decoders_decodeBoolean
}
