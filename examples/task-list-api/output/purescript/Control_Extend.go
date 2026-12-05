package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Control_Extend_Extend[T_w any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f0045007800740065006e0064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f0045007800740065006e0064005f0045007800740065006e0064
func init() {
	gopurs_runtime.RegisterValueDict(3028639021, "Constructor_Control_Extend_Extend", "Functor0", "extend")
}

func Get_Control_Extend_arrayExtend() gopurs_runtime.Value {
	return _Gopurs_Control_Extend_ArrayExtend
}
