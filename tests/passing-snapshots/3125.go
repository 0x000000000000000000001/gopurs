package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t1 string
		{
			if (gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main___cached_dict_0()).V0, gopurs_runtime.Array(nil), gopurs_runtime.Array(nil)).IntVal) != (0) {
				__t1 = "true"
				goto end_branch_1
			}
		}
		{
			__t1 = "false"
		}
	end_branch_1:
		__ffi_effect_arg_2 := __t1
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_2)
		__ffi_effect_arg_4 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_4)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqUnit()))})
	})
	return cache_Main___cached_dict_0
}

type Constructor_Main_B[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 T_a
}
