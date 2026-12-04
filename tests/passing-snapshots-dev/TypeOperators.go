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

type Constructor_Main_UseOperatorInDataParamKind[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Compose[T_f any, T_g any, T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_UseOperatorInClassParamKind[T_a any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f005500730065004f00700065007200610074006f00720049006e0043006c0061007300730050006100720061006d004b0069006e0064
func init() {
	gopurs_runtime.RegisterValueDict(40269555, "Constructor_Main_UseOperatorInClassParamKind")
}
