package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Node_Encoding_ASCII struct {
	Rc uint32
}

type Constructor_Node_Encoding_UTF8 struct {
	Rc uint32
}

type Constructor_Node_Encoding_UTF16LE struct {
	Rc uint32
}

type Constructor_Node_Encoding_UCS2 struct {
	Rc uint32
}

type Constructor_Node_Encoding_Base64 struct {
	Rc uint32
}

type Constructor_Node_Encoding_Base64Url struct {
	Rc uint32
}

type Constructor_Node_Encoding_Latin1 struct {
	Rc uint32
}

type Constructor_Node_Encoding_Binary struct {
	Rc uint32
}

type Constructor_Node_Encoding_Hex struct {
	Rc uint32
}

func Get_Node_Encoding_byteLengthImpl() gopurs_runtime.Value {
	return _Gopurs_Node_Encoding_ByteLengthImpl
}
