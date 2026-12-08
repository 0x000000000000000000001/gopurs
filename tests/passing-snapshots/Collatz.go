package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Main_bind() gopurs_runtime.Value {
	return Get_Control_Monad_ST_Internal_bind_()
}

func Get_Main_discard() gopurs_runtime.Value {
	return Get_Control_Monad_ST_Internal_bind_()
}

func Get_Main_go__map() gopurs_runtime.Value {
	return Get_Control_Monad_ST_Internal_map_()
}

func Get_Main_notEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_notEq(x_0_box.IntVal, y_1_box.IntVal))
	})
}

func Get_Main_bind1() gopurs_runtime.Value {
	return Get_Control_Monad_ST_Internal_bind_()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_void() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_void)
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

func Get_Main_mod() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_intMod()
}

func Get_Main_div() gopurs_runtime.Value {
	return Get_Data_EuclideanRing_intDiv()
}

func Get_Main_mul() gopurs_runtime.Value {
	return Get_Data_Semiring_intMul()
}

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

func Call_Main_notEq(x_0 int64, y_1 int64) bool {
	return ((x_0) == (y_1)) != (true)
}

func Exec_Main_void(__local_var_0 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(__local_var_0, gopurs_runtime.Value{})
	_ = __local_var_1_0
	return Get_Data_Unit_unit()
}

func Call_Main_void(__local_var_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_1_0 := gopurs_runtime.Apply(__local_var_0, gopurs_runtime.Value{})
		_ = __local_var_1_0
		return Get_Data_Unit_unit()
	})
}

func Call_Main_collatz(n_0 int64) int64 {
	__local_var_1_0 := gopurs_runtime.Apply(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(n_0))
	r_2_1 := gopurs_runtime.Apply(__local_var_1_0, gopurs_runtime.Value{})
	count_3_2 := gopurs_runtime.Apply2(Get_Control_Monad_ST_Internal_newImpl(), gopurs_runtime.Int(int64(0)), gopurs_runtime.Value{})
	_dollar___unused_4_3 := gopurs_runtime.Apply3(Get_Control_Monad_ST_Internal_while(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_4_4 := gopurs_runtime.ReadSTRef(r_2_1).IntVal
		return gopurs_runtime.Bool(((__local_var_4_4) == (int64(1))) != (true))
	}), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_4_6 := gopurs_runtime.ReadSTRef(count_3_2)
		_dollar___unused_4_5 := gopurs_runtime.WriteSTRef(count_3_2, gopurs_runtime.Int(gopurs_runtime.IntAdd(__local_var_4_6.IntVal, int64(1))))
		_ = _dollar___unused_4_5
		m_5_7 := gopurs_runtime.ReadSTRef(r_2_1)
		_ = m_5_7
		var __t9 int64
		{
			if ((m_5_7.IntVal) & (1)) == (0) {
				__t9 = (m_5_7.IntVal) >> (1)
				goto end_branch_9
			}
		}
		{
			__t9 = gopurs_runtime.IntAdd(func(guardedLeft int64, guardedRight int64) int64 {
				if (uint64((guardedRight) + ((int64(1)) << (51)))) <= ((uint64(2)) << (51)) {
					return int64(int32((guardedLeft) * (guardedRight)))
				}
				return gopurs_runtime.IntMul(guardedLeft, guardedRight)
			}(int64(3), m_5_7.IntVal), int64(1))
		}
	end_branch_9:
		__local_var_6_8 := gopurs_runtime.WriteSTRef(r_2_1, gopurs_runtime.Int(__t9)).IntVal
		_ = __local_var_6_8
		return Get_Data_Unit_unit()
	}), gopurs_runtime.Value{})
	_ = _dollar___unused_4_3
	return gopurs_runtime.ReadSTRef(count_3_2).IntVal
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}
