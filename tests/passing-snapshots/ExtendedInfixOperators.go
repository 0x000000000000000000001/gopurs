package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_test gopurs_runtime.Value
var once_Main_test sync.Once

func Get_Main_test() gopurs_runtime.Value {
	once_Main_test.Do(func() {
		cache_Main_test = gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 bool, ordCmp_y_0 bool) uint32 {
			if (!(ordCmp_x_0)) && (ordCmp_y_0) {
				return uint32(1527465420)
			}
			if (ordCmp_x_0) == (ordCmp_y_0) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(false, false)), UnsafePtr: nil}
	})
	return cache_Main_test
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t4 string
		{
			var __t_tag_1 uint32 = uint32(Get_Main_test().IntVal)
			_ = __t_tag_1
			if uint32(__t_tag_1) == 1527465420 {
				__t4 = "LT"
				goto end_branch_4
			}
		}
		{
			var __t_tag_2 uint32 = uint32(Get_Main_test().IntVal)
			_ = __t_tag_2
			if uint32(__t_tag_2) == 380165415 {
				__t4 = "GT"
				goto end_branch_4
			}
		}
		{
			var __t_tag_3 uint32 = uint32(Get_Main_test().IntVal)
			_ = __t_tag_3
			if uint32(__t_tag_3) == 902936544 {
				__t4 = "EQ"
				goto end_branch_4
			}
		}
		{
			__t4 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_4:
		__ffi_effect_arg_5 := __t4
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_5)
		__ffi_effect_arg_7 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
	})
}
