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
		__ffi_effect_arg_1 := Data_Show_ShowIntImpl(Call_Main_collatz(int64(1000)))
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_collatz(n_0 int64) int64 {
	r_2_0 := gopurs_runtime.NewSTRef(gopurs_runtime.Int(n_0))
	count_3_2 := gopurs_runtime.NewSTRef(gopurs_runtime.Int(int64(0)))
	for {
		__local_var_4_6 := gopurs_runtime.ReadSTRef(r_2_0).IntVal
		if !((gopurs_runtime.Bool(((__local_var_4_6) == (int64(1))) != (true)).IntVal) != (0)) {
			break
		}
		__local_var_4_8 := gopurs_runtime.ReadSTRef(count_3_2)
		_unused28_4_7 := gopurs_runtime.WriteSTRef(count_3_2, gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_4_8.IntVal, int64(1))))
		_ = _unused28_4_7
		m_5_9 := gopurs_runtime.ReadSTRef(r_2_0)
		_ = m_5_9
		var __t11 int64
		{
			if ((m_5_9.IntVal) & (1)) == (0) {
				__t11 = (m_5_9.IntVal) >> (1)
				goto end_branch_11
			}
		}
		{
			__t11 = gopurs_runtime.IntAdd(gopurs_runtime.IntMulGuardedRight(int64(3), m_5_9.IntVal, (int64(1))<<(51)), int64(1))
		}
	end_branch_11:
		__local_var_6_10 := gopurs_runtime.WriteSTRef(r_2_0, gopurs_runtime.Int(__t11)).IntVal
		_ = __local_var_6_10
		_ = Get_Data_Unit_unit()
	}
	_unused45_4_4 := gopurs_runtime.Value{}
	_ = _unused45_4_4
	return gopurs_runtime.ReadSTRef(count_3_2).IntVal
}
