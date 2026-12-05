package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Data_String_Pattern_Pattern() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Data_String_Pattern_Pattern(x_0_box.StrVal()))
	})
}

func Call_Data_String_Pattern_Pattern(x_0 string) string {
	return x_0
}
