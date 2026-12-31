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

type Constructor_Main_Proxy[T_p any] struct {
	Rc uint32
}

type Constructor_Main_Arg[T_i any, T_o any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004100720067
func init() {
	gopurs_runtime.RegisterValueDict(3676657418, "Constructor_Main_Arg")
}

type Constructor_Main_IsEq[T_l any, T_r any, T_o any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0049007300450071
func init() {
	gopurs_runtime.RegisterValueDict(3793749168, "Constructor_Main_IsEq")
}

type Constructor_Main_Learn[T_a any, T_b any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004c006500610072006e
func init() {
	gopurs_runtime.RegisterValueDict(2338118058, "Constructor_Main_Learn")
}

type Constructor_Main_IsString[T_t any, T_o any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004900730053007400720069006e0067
func init() {
	gopurs_runtime.RegisterValueDict(2058630097, "Constructor_Main_IsString")
}

type Constructor_Main_IncomparableInstances[T_a any, T_b any, T_c any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0049006e0063006f006d00700061007200610062006c00650049006e007300740061006e006300650073
func init() {
	gopurs_runtime.RegisterValueDict(269324299, "Constructor_Main_IncomparableInstances")
}

type Constructor_Main_RevIncomparable[T_a any, T_b any, T_c any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f0052006500760049006e0063006f006d00700061007200610062006c0065
func init() {
	gopurs_runtime.RegisterValueDict(585293808, "Constructor_Main_RevIncomparable")
}
