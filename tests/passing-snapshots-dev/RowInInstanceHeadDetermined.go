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

type Constructor_Main_Empty struct {
	Rc uint32
}

type Constructor_Main_Cons struct {
	Rc uint32
}

type Constructor_Main_Transitive[T_a any, T_b any, T_c any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f005400720061006e007300690074006900760065
func init() {
	gopurs_runtime.RegisterValueDict(4241826851, "Constructor_Main_Transitive", "d")
}

type Constructor_Main_Simple[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00530069006d0070006c0065
func init() {
	gopurs_runtime.RegisterValueDict(2086942032, "Constructor_Main_Simple", "c")
}

type Constructor_Main_MultipleDeterminers[T_a any, T_b any, T_c any, T_d any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d0075006c007400690070006c006500440065007400650072006d0069006e006500720073
func init() {
	gopurs_runtime.RegisterValueDict(1290835010, "Constructor_Main_MultipleDeterminers")
}

type Constructor_Main_DeterminedCycle[T_a any, T_b any, T_c any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00440065007400650072006d0069006e00650064004300790063006c0065
func init() {
	gopurs_runtime.RegisterValueDict(1744313767, "Constructor_Main_DeterminedCycle")
}

type Constructor_Main_Cyclic[T_a any, T_b any, T_c any, T_d any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004300790063006c00690063
func init() {
	gopurs_runtime.RegisterValueDict(1751764097, "Constructor_Main_Cyclic")
}
