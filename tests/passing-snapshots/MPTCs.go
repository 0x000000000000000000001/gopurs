package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_NullaryTypeClass struct {
	Rc uint32
	V0 string
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004e0075006c006c00610072007900540079007000650043006c006100730073
func init() {
	gopurs_runtime.StructGetters[2059088857] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_NullaryTypeClass)(ptr)
		_ = c
		switch key {
		case "greeting":
			return gopurs_runtime.Str(c.V0)
		default:
			panic("Key not found in dictionary Constructor_Main_NullaryTypeClass: " + key)
		}
	}
}

type Constructor_Main_Coerce[T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0043006f0065007200630065
func init() {
	gopurs_runtime.RegisterValueDict(2049652419, "Constructor_Main_Coerce", "coerce")
}
