package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Main_collatz() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_collatz(n_0_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(Call_Main_collatz(int64(1000))))
		_unused7_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused7_1_1
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_collatz(n_0 int64) int64 {
	__st_ref0 := int64(n_0)
	__st_ref1 := int64(int64(0))
	for {
		__st_value2 := int64(__st_ref0)
		if !(((__st_value2) == (int64(1))) != (true)) {
			break
		}
		__st_value3 := int64(__st_ref1)
		__st_ref1 = gopurs_runtime.IntAdd(__st_value3, int64(1))
		__st_value4 := int64(__st_ref1)
		_ = __st_value4
		__st_value5 := int64(__st_ref0)
		_ = __st_value5
		var __t6 int64
		{
			if ((__st_value5) & (1)) == (0) {
				__t6 = (__st_value5) >> (1)
				goto end_branch_6
			}
		}
		{
			__t6 = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMulSlow(guardedLeft, guardedRight)
			}(int64(3), __st_value5), int64(1))
		}
	end_branch_6:
		__st_ref0 = __t6
		__st_value7 := int64(__st_ref0)
		_ = __st_value7
		_ = Get_Data_Unit_unit()
	}
	__st_value8 := gopurs_runtime.Value{}
	_ = __st_value8
	return __st_ref1
}
