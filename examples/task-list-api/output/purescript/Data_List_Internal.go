package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_List_Internal_Leaf[T_k any] struct {
	Rc uint32
}

type Constructor_Data_List_Internal_Two[T_k any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_k
	V2 gopurs_runtime.Value
}

type Constructor_Data_List_Internal_Three[T_k any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_k
	V2 gopurs_runtime.Value
	V3 T_k
	V4 gopurs_runtime.Value
}

type Constructor_Data_List_Internal_TwoLeft[T_k any] struct {
	Rc uint32
	V0 T_k
	V1 gopurs_runtime.Value
}

type Constructor_Data_List_Internal_TwoRight[T_k any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_k
}

type Constructor_Data_List_Internal_ThreeLeft[T_k any] struct {
	Rc uint32
	V0 T_k
	V1 gopurs_runtime.Value
	V2 T_k
	V3 gopurs_runtime.Value
}

type Constructor_Data_List_Internal_ThreeMiddle[T_k any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_k
	V2 T_k
	V3 gopurs_runtime.Value
}

type Constructor_Data_List_Internal_ThreeRight[T_k any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_k
	V2 gopurs_runtime.Value
	V3 T_k
}

type Constructor_Data_List_Internal_KickUp[T_k any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_k
	V2 gopurs_runtime.Value
}
