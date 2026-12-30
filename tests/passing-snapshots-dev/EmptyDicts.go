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

type Constructor_Main_Check struct {
	Rc uint32
}

type Constructor_Main_EmptyClass struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0045006d0070007400790043006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(394228773, "Constructor_Main_EmptyClass")
}

type Constructor_Main_HasEmptySuper struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0048006100730045006d00700074007900530075007000650072
func init() {
	gopurs_runtime.StructGetters[2786347248] = func(ptr unsafe.Pointer, key string) gopurs_runtime.Value {
		c := (*Constructor_Main_HasEmptySuper)(ptr)
		_ = c
		switch key {
		case "EmptyClass0":
			return c.V0
		case "hasEmptySuper":
			return gopurs_runtime.Value{Type: 9, IntVal: int64(c.V1)}
		default:
			panic("Key not found in dictionary Constructor_Main_HasEmptySuper: " + key)
		}
	}
}

type Constructor_Main_HasNonEmptySuper struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004800610073004e006f006e0045006d00700074007900530075007000650072
func init() {
	gopurs_runtime.RegisterValueDict(3506164383, "Constructor_Main_HasNonEmptySuper", "HasEmptySuper0")
}

type Constructor_Main_AliasEmptyClass struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0041006c0069006100730045006d0070007400790043006c006100730073
func init() {
	gopurs_runtime.RegisterValueDict(4080323731, "Constructor_Main_AliasEmptyClass", "EmptyClass0")
}

type Constructor_Main_WithArgEmpty[T_t any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00570069007400680041007200670045006d007000740079
func init() {
	gopurs_runtime.RegisterValueDict(207373949, "Constructor_Main_WithArgEmpty")
}

type Constructor_Main_WithArgHasEmptySuper[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_t
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00570069007400680041007200670048006100730045006d00700074007900530075007000650072
func init() {
	gopurs_runtime.RegisterValueDict(785089286, "Constructor_Main_WithArgHasEmptySuper", "WithArgEmpty0", "withArgHasEmptySuper")
}
