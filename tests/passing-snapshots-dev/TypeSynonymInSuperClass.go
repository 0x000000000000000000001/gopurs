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

type Constructor_Main_MonadAsk[T_r any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d006f006e0061006400410073006b
func init() {
	gopurs_runtime.RegisterValueDict(1125470254, "Constructor_Main_MonadAsk", "Monad0", "ask")
}

type Constructor_Main_MonadAskEnv[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d006f006e0061006400410073006b0045006e0076
func init() {
	gopurs_runtime.RegisterValueDict(239845587, "Constructor_Main_MonadAskEnv", "Monad0", "MonadAsk1")
}
