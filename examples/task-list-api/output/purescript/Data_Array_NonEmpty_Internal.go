package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Data_Array_NonEmpty_Internal_NonEmptyArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Data_Array_NonEmpty_Internal_NonEmptyArray(gopurs_runtime.ArrayValues(x_0_box)))
	})
}

func Call_Data_Array_NonEmpty_Internal_NonEmptyArray(x_0 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return x_0
}

func Get_Data_Array_NonEmpty_Internal_foldl1Impl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_NonEmpty_Internal_Foldl1Impl
}

func Get_Data_Array_NonEmpty_Internal_foldr1Impl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_NonEmpty_Internal_Foldr1Impl
}

func Get_Data_Array_NonEmpty_Internal_traverse1Impl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_NonEmpty_Internal_Traverse1Impl
}
