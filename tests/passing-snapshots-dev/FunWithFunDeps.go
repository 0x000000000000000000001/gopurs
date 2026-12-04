package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_NatPlus[T_l any, T_r any, T_o any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004e006100740050006c00750073
func init() {
	gopurs_runtime.RegisterValueDict(3417617535, "Constructor_Main_NatPlus")
}

type Constructor_Main_NatMult[T_l any, T_r any, T_o any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004e00610074004d0075006c0074
func init() {
	gopurs_runtime.RegisterValueDict(2508830309, "Constructor_Main_NatMult")
}

func Get_Main_fappendImpl() gopurs_runtime.Value {
	return _Gopurs_Main_FappendImpl
}

func Get_Main_fcons() gopurs_runtime.Value {
	return _Gopurs_Main_Fcons
}

func Get_Main_fflattenImpl() gopurs_runtime.Value {
	return _Gopurs_Main_FflattenImpl
}

func Get_Main_fnil() gopurs_runtime.Value {
	return _Gopurs_Main_Fnil
}

func Get_Main_ftoArray() gopurs_runtime.Value {
	return _Gopurs_Main_FtoArray
}
