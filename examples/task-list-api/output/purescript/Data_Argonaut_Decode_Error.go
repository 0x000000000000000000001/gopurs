package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Data_Argonaut_Decode_Error_TypeMismatch() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, value0.StrVal()}))}
	})
}

//go:noinline
func Get_Data_Argonaut_Decode_Error_AtIndex() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1044667600, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtIndex{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Data_Argonaut_Decode_Error_AtKey() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, value0.StrVal(), value1}))}
		})
	})
}

//go:noinline
func Get_Data_Argonaut_Decode_Error_Named() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2718035288, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_Named{1, value0.StrVal(), value1}))}
		})
	})
}

var cache_Data_Argonaut_Decode_Error_MissingValue gopurs_runtime.Value
var once_Data_Argonaut_Decode_Error_MissingValue sync.Once

func Get_Data_Argonaut_Decode_Error_MissingValue() gopurs_runtime.Value {
	once_Data_Argonaut_Decode_Error_MissingValue.Do(func() {
		cache_Data_Argonaut_Decode_Error_MissingValue = gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Data_Argonaut_Decode_Error_MissingValue
}

type Constructor_Data_Argonaut_Decode_Error_TypeMismatch struct {
	Rc uint32
	V0 string
}

type Constructor_Data_Argonaut_Decode_Error_UnexpectedValue struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Data_Argonaut_Decode_Error_AtIndex struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Data_Argonaut_Decode_Error_AtKey struct {
	Rc uint32
	V0 string
	V1 gopurs_runtime.Value
}

type Constructor_Data_Argonaut_Decode_Error_Named struct {
	Rc uint32
	V0 string
	V1 gopurs_runtime.Value
}

type Constructor_Data_Argonaut_Decode_Error_MissingValue struct {
	Rc uint32
}
