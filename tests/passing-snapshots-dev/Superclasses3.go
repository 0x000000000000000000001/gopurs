package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Done"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		__ffi_effect_arg_5 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
	})
}

type Constructor_Main_MTrace[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_MonadWriter[T_w any, T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f004d006f006e00610064005700720069007400650072
func init() {
	gopurs_runtime.RegisterValueDict(2544837208, "Constructor_Main_MonadWriter", "Monad0", "tell")
}
