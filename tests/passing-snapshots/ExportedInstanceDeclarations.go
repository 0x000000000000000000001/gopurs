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

type Constructor_Main_NonexportedType struct {
	Rc uint32
}

type Constructor_Main_Const[T_a any, T_b any] struct {
	Rc uint32
	V0 T_a
}

type Constructor_Main_NonexportedClass[T_a any] struct {
	Rc uint32
	V0 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004e006f006e006500780070006f00720074006500640043006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(888703674, "Constructor_Main_NonexportedClass", "notExported")
}

type Constructor_Main_Foo[T_a any] struct {
	Rc uint32
	V0 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0046006f006f
func init() {
	gopurs_runtime.RegisterValueDict(2763139640, "Constructor_Main_Foo", "foo")
}
