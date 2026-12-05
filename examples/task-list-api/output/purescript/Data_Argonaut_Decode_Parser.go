package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Data_Argonaut_Decode_Parser_parseJson() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Argonaut_Decode_Parser_parseJson(x_0_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Call_Data_Argonaut_Decode_Parser_parseJson(x_0 string) struct {
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 bool
} {
	__local_var_1_0 := gopurs_runtime.UncurriedApp3(Get_Data_Argonaut_Parser__jsonParser(), Get_Data_Either_Left(), Get_Data_Either_Right(), gopurs_runtime.Str(x_0))
	_ = __local_var_1_0
	var __t1 struct {
		V0 gopurs_runtime.Value
		V1 gopurs_runtime.Value
		V2 bool
	}
	{
		if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382 {
			__t1 = struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			}{gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "JSON"}))}, gopurs_runtime.Value{}, false}
			goto end_branch_1
		}
	}
	{
		if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597 {
			__t1 = func() struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			} { _v := __local_var_1_0; if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
				return struct {
					V0 gopurs_runtime.Value
					V1 gopurs_runtime.Value
					V2 bool
				}{V0: gopurs_runtime.Value{}, V1: (*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V2: true}
			}; return struct {
				V0 gopurs_runtime.Value
				V1 gopurs_runtime.Value
				V2 bool
			}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: gopurs_runtime.Value{}, V2: false} }()
			goto end_branch_1
		}
	}
	{
		__t1 = gopurs_runtime.Fail[struct {
			V0 gopurs_runtime.Value
			V1 gopurs_runtime.Value
			V2 bool
		}]("Failed pattern match")
	}
end_branch_1:
	return __t1
}

func Get_Data_Argonaut_Decode_Parser_decodeJsonStringImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Decode_Parser_DecodeJsonStringImpl
}

func Get_Data_Argonaut_Decode_Parser_streamDecoderABI1() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Decode_Parser_StreamDecoderABI1
}

func Get_Data_Argonaut_Decode_Parser_streamDecoderABI2() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Decode_Parser_StreamDecoderABI2
}

func Get_Data_Argonaut_Decode_Parser_textDecoderABI1() gopurs_runtime.Value {
	return _Gopurs_Data_Argonaut_Decode_Parser_TextDecoderABI1
}
