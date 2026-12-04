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

type Constructor_Main_C4 struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00430034
func init() {
	gopurs_runtime.RegisterValueDict(719882249, "Constructor_Main_C4", "c4")
}

type Constructor_Main_C3[T_a any, T_b any, T_c any] struct {
	Rc uint32
	V0 T_a
	V1 T_b
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
	V4 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00430033
func init() {
	gopurs_runtime.RegisterValueDict(2766571374, "Constructor_Main_C3", "c3", "c3'", "c3''", "c3'''", "c3''''")
}

type Constructor_Main_C2[T_a any, T_b any, T_c any] struct {
	Rc uint32
	V0 T_a
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00430032
func init() {
	gopurs_runtime.RegisterValueDict(2226553295, "Constructor_Main_C2", "c2", "c2'", "c2''", "c2'''")
}

type Constructor_Main_C1[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00430031
func init() {
	gopurs_runtime.RegisterValueDict(4264042284, "Constructor_Main_C1", "c1", "c1'")
}

type Constructor_Main_C0[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00430030
func init() {
	gopurs_runtime.RegisterValueDict(1613519245, "Constructor_Main_C0", "c0")
}
