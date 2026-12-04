package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_collatz() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(n_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_collatz(n_0_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(Call_Main_collatz(int64(1000))))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_collatz(n_0 int64) int64 {
	return gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_run(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		r_1_0 := gopurs_runtime.NewSTRef(gopurs_runtime.Int(n_0))
		count_2_2 := gopurs_runtime.NewSTRef(gopurs_runtime.Int(int64(0)))
		_dollar___unused_3_4 := gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_while(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_3_5 := gopurs_runtime.ReadSTRef(r_1_0)
			return gopurs_runtime.Bool(((__local_var_3_5.IntVal) == (int64(1))) != (true))
		}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_3_7 := gopurs_runtime.ReadSTRef(count_2_2)
			_dollar___unused_3_6 := gopurs_runtime.WriteSTRef(count_2_2, gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_3_7.IntVal, int64(1))))
			_ = _dollar___unused_3_6
			m_4_8 := gopurs_runtime.ReadSTRef(r_1_0)
			_ = m_4_8
			var __t10 int64
			{
				if ((m_4_8.IntVal) & (1)) == (0) {
					__t10 = (m_4_8.IntVal) >> (1)
					goto end_branch_10
				}
			}
			{
				__t10 = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
					if (uint64((guardedRight) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
						return int64(int32((guardedLeft) * (guardedRight)))
					}
					return gopurs_runtime.IntMul(guardedLeft, guardedRight)
				}(int64(3), m_4_8.IntVal), int64(1))
			}
		end_branch_10:
			__local_var_5_9 := __t10
			return gopurs_runtime.Apply2(Call_Data_Functor_void(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Control_Monad_ST_Internal_functorST())), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.WriteSTRef(r_1_0, gopurs_runtime.Int(__local_var_5_9))
			}), gopurs_runtime.Value{})
		}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		return gopurs_runtime.ReadSTRef(count_2_2)
	})).IntVal
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}
