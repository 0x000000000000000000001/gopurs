package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Data_Argonaut_Encode_Encoders_encodeString() gopurs_runtime.Value {
	return Get_Data_Argonaut_Core_fromString()
}

func Get_Data_Argonaut_Encode_Encoders_encodeBoolean() gopurs_runtime.Value {
	return Get_Data_Argonaut_Core_fromBoolean()
}

func Get_Data_Argonaut_Encode_Encoders_encodeArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Argonaut_Encode_Encoders_encodeArray)
}

func Call_Data_Argonaut_Encode_Encoders_encodeArray(encoder_0 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), encoder_0)
	return gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Apply(__local_var_1_0, x_2))
	})
}
