package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Data_Symbol_IsSymbol[T_sym any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00530079006d0062006f006c:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00530079006d0062006f006c005f0049007300530079006d0062006f006c
func init() {
	gopurs_runtime.RegisterValueDict(2134024384, "Constructor_Data_Symbol_IsSymbol", "reflectSymbol")
}

func Get_Data_Symbol_unsafeCoerce() gopurs_runtime.Value {
	return _Gopurs_Data_Symbol_UnsafeCoerce
}
