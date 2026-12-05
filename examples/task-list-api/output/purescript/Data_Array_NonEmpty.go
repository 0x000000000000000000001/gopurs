package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Data_Array_NonEmpty_fromJust gopurs_runtime.Value
var once_Data_Array_NonEmpty_fromJust sync.Once

func Get_Data_Array_NonEmpty_fromJust() gopurs_runtime.Value {
	once_Data_Array_NonEmpty_fromJust.Do(func() {
		cache_Data_Array_NonEmpty_fromJust = gopurs_runtime.Apply(Get_Data_Maybe_fromJust(), gopurs_runtime.Value{})
	})
	return cache_Data_Array_NonEmpty_fromJust
}

func Get_Data_Array_NonEmpty_toArray() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Data_Array_NonEmpty_toArray(gopurs_runtime.ArrayValues(v_0_box)))
	})
}

func Get_Data_Array_NonEmpty_adaptMaybe() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Array_NonEmpty_adaptMaybe(f_0_box, gopurs_runtime.ArrayValues(x_1_box))
	})
}

func Call_Data_Array_NonEmpty_toArray(v_0 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return v_0
}

func Call_Data_Array_NonEmpty_adaptMaybe(f_0 gopurs_runtime.Value, x_1 []gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Data_Maybe_fromJust(gopurs_runtime.Value{}, gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.Apply(f_0, gopurs_runtime.Array(x_1))))
}
