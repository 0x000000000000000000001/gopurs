package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_applyN gopurs_runtime.Value
var once_Main_applyN sync.Once

func Get_Main_applyN() gopurs_runtime.Value {
	once_Main_applyN.Do(func() {
		cache_Main_applyN = func() gopurs_runtime.Value {
			var Call_local_Main_go__go_0_0_0 func(gopurs_runtime.Value, int64, gopurs_runtime.Value) gopurs_runtime.Value = func(v_1_loop gopurs_runtime.Value, v1_2_loop int64, v2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
			go__go_0_0_0:
				for {
					if false {
						continue go__go_0_0_0
					}
					var v_1 gopurs_runtime.Value = v_1_loop
					_ = v_1
					var v1_2 int64 = v1_2_loop
					_ = v1_2
					var v2_3 gopurs_runtime.Value = v2_3_loop
					_ = v2_3
					var __t1 gopurs_runtime.Value
					{
						if (v1_2) <= (int64(0)) {
							__t1 = v_1
							goto end_branch_1
						}
					}
					{
						v_1_loop = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply(v2_3, gopurs_runtime.Apply(v_1, x_4))
						})
						v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
						v2_3_loop = v2_3
						continue go__go_0_0_0
						__t1 = func() gopurs_runtime.Value { panic("unreachable") }()
					}
				end_branch_1:
					return __t1
				}
			}
			_ = Call_local_Main_go__go_0_0_0
			var go__go_0_0_0 gopurs_runtime.Value
			_ = go__go_0_0_0
			go__go_0_0_0 = gopurs_runtime.Func3(func(v_1_loop_val gopurs_runtime.Value, v1_2_loop_val gopurs_runtime.Value, v2_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Main_go__go_0_0_0(v_1_loop_val, v1_2_loop_val.IntVal, v2_3_loop_val)
			})
			return gopurs_runtime.Apply(go__go_0_0_0, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_1
			}))
		}()
	})
	return cache_Main_applyN
}

func Get_Main_applyN__1066644181() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta_norm_2_0_box gopurs_runtime.Value, __eta_norm_1_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_applyN__1066644181(__eta_norm_2_0_box.IntVal, __eta_norm_1_1_box, __eta_norm_0_2_box.IntVal))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_6(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_1
		}), int64(0), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)))
		__local_var_1_4 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_4
		__local_var_2_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_9(gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_3
		}), int64(1), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = __local_var_2_5
		__local_var_3_9 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_12(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		}), int64(2), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = __local_var_3_9
		__local_var_4_13 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_15(gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_5
		}), int64(3), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = __local_var_4_13
		__local_var_5_17 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply(Call_Main___gopurs_localrec_18(gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_6
		}), int64(4), gopurs_runtime.IntAddFunc(int64(1))), gopurs_runtime.Int(int64(0))).IntVal)), gopurs_runtime.Value{})
		_ = __local_var_5_17
		nativePredicate_arg_22 := func(v1_6 int64) bool {
			return true
		}
		nativePredicate_arg_23 := gopurs_runtime.UncurriedApp2(Get_Data_Array_rangeImpl(), gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(10000)))
		__local_var_6_21 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(int64(len(Call_Data_Array_span__2676604243(nativePredicate_arg_22, gopurs_runtime.BorrowIntArray(nativePredicate_arg_23)).P_init)))), gopurs_runtime.Value{})
		_ = __local_var_6_21
		__local_var_7_24 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(Call_Main___gopurs_localrec_20(gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer((&Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Int(int64(1))}))}))), gopurs_runtime.Value{})
		_ = __local_var_7_24
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_localrec_3(v_4_loop gopurs_runtime.Value, v1_5_loop int64, v2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_3_0_1:
	for {
		if false {
			continue go__1633702519_3_0_1
		}
		var v_4 gopurs_runtime.Value = v_4_loop
		_ = v_4
		var v1_5 int64 = v1_5_loop
		_ = v1_5
		var v2_6 gopurs_runtime.Value = v2_6_loop
		_ = v2_6
		var __t2 gopurs_runtime.Value
		{
			if (v1_5) <= (int64(0)) {
				__t2 = v_4
				goto end_branch_2
			}
		}
		{
			v_4_loop = gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, x_7).IntVal))
			})
			v1_5_loop = gopurs_runtime.IntSub(v1_5, int64(1))
			v2_6_loop = v2_6
			continue go__1633702519_3_0_1
			__t2 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_2:
		return __t2
	}
}

func Call_Main_applyN__1066644181(__eta_norm_2_0 int64, __eta_norm_1_1 gopurs_runtime.Value, __eta_norm_0_2 int64) int64 {
	return gopurs_runtime.Apply(Call_Main___gopurs_localrec_3(gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_4
	}), __eta_norm_2_0, __eta_norm_1_1), gopurs_runtime.Int(__eta_norm_0_2)).IntVal
}

func Call_Main___gopurs_localrec_6(v_1_loop gopurs_runtime.Value, v1_2_loop int64, v2_3_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_0_1_4:
	for {
		if false {
			continue go__1633702519_0_1_4
		}
		var v_1 gopurs_runtime.Value = v_1_loop
		_ = v_1
		var v1_2 int64 = v1_2_loop
		_ = v1_2
		var v2_3 gopurs_runtime.Value = v2_3_loop
		_ = v2_3
		var __t3 gopurs_runtime.Value
		{
			if (v1_2) <= (int64(0)) {
				__t3 = v_1
				goto end_branch_3
			}
		}
		{
			v_1_loop = gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_3, gopurs_runtime.Int(gopurs_runtime.Apply(v_1, x_4).IntVal))
			})
			v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
			v2_3_loop = v2_3
			continue go__1633702519_0_1_4
			__t3 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_3:
		return __t3
	}
}

func Call_Main___gopurs_localrec_9(v_3_loop gopurs_runtime.Value, v1_4_loop int64, v2_5_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_2_6_7:
	for {
		if false {
			continue go__1633702519_2_6_7
		}
		var v_3 gopurs_runtime.Value = v_3_loop
		_ = v_3
		var v1_4 int64 = v1_4_loop
		_ = v1_4
		var v2_5 gopurs_runtime.Value = v2_5_loop
		_ = v2_5
		var __t8 gopurs_runtime.Value
		{
			if (v1_4) <= (int64(0)) {
				__t8 = v_3
				goto end_branch_8
			}
		}
		{
			v_3_loop = gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_5, gopurs_runtime.Int(gopurs_runtime.Apply(v_3, x_6).IntVal))
			})
			v1_4_loop = gopurs_runtime.IntSub(v1_4, int64(1))
			v2_5_loop = v2_5
			continue go__1633702519_2_6_7
			__t8 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_8:
		return __t8
	}
}

func Call_Main___gopurs_localrec_12(v_4_loop gopurs_runtime.Value, v1_5_loop int64, v2_6_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_3_10_10:
	for {
		if false {
			continue go__1633702519_3_10_10
		}
		var v_4 gopurs_runtime.Value = v_4_loop
		_ = v_4
		var v1_5 int64 = v1_5_loop
		_ = v1_5
		var v2_6 gopurs_runtime.Value = v2_6_loop
		_ = v2_6
		var __t12 gopurs_runtime.Value
		{
			if (v1_5) <= (int64(0)) {
				__t12 = v_4
				goto end_branch_12
			}
		}
		{
			v_4_loop = gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_6, gopurs_runtime.Int(gopurs_runtime.Apply(v_4, x_7).IntVal))
			})
			v1_5_loop = gopurs_runtime.IntSub(v1_5, int64(1))
			v2_6_loop = v2_6
			continue go__1633702519_3_10_10
			__t12 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_12:
		return __t12
	}
}

func Call_Main___gopurs_localrec_15(v_5_loop gopurs_runtime.Value, v1_6_loop int64, v2_7_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_4_14_13:
	for {
		if false {
			continue go__1633702519_4_14_13
		}
		var v_5 gopurs_runtime.Value = v_5_loop
		_ = v_5
		var v1_6 int64 = v1_6_loop
		_ = v1_6
		var v2_7 gopurs_runtime.Value = v2_7_loop
		_ = v2_7
		var __t16 gopurs_runtime.Value
		{
			if (v1_6) <= (int64(0)) {
				__t16 = v_5
				goto end_branch_16
			}
		}
		{
			v_5_loop = gopurs_runtime.Func(func(x_8 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_7, gopurs_runtime.Int(gopurs_runtime.Apply(v_5, x_8).IntVal))
			})
			v1_6_loop = gopurs_runtime.IntSub(v1_6, int64(1))
			v2_7_loop = v2_7
			continue go__1633702519_4_14_13
			__t16 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_16:
		return __t16
	}
}

func Call_Main___gopurs_localrec_18(v_6_loop gopurs_runtime.Value, v1_7_loop int64, v2_8_loop gopurs_runtime.Value) gopurs_runtime.Value {
go__1633702519_5_18_16:
	for {
		if false {
			continue go__1633702519_5_18_16
		}
		var v_6 gopurs_runtime.Value = v_6_loop
		_ = v_6
		var v1_7 int64 = v1_7_loop
		_ = v1_7
		var v2_8 gopurs_runtime.Value = v2_8_loop
		_ = v2_8
		var __t20 gopurs_runtime.Value
		{
			if (v1_7) <= (int64(0)) {
				__t20 = v_6
				goto end_branch_20
			}
		}
		{
			v_6_loop = gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(v2_8, gopurs_runtime.Int(gopurs_runtime.Apply(v_6, x_9).IntVal))
			})
			v1_7_loop = gopurs_runtime.IntSub(v1_7, int64(1))
			v2_8_loop = v2_8
			continue go__1633702519_5_18_16
			__t20 = func() gopurs_runtime.Value { panic("unreachable") }()
		}
	end_branch_20:
		return __t20
	}
}

func Call_Main___gopurs_localrec_20(v_8_loop gopurs_runtime.Value) int64 {
go__go_7_25_19:
	for {
		if false {
			continue go__go_7_25_19
		}
		var v_8 gopurs_runtime.Value = v_8_loop
		_ = v_8
		var __t27 int64
		{
			if v_8.Type == 9 && v_8.IntVal == 525585346 {
				var __t26 gopurs_runtime.Value
				{
					if ((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0.IntVal) < (int64(10000)) {
						__t26 = gopurs_runtime.Value{Type: 9, IntVal: 525585346, UnsafePtr: unsafe.Pointer(Rebox_Main_2795810992_4008603408((&Constructor_Control_Monad_Rec_Class_Loop[int64, int64]{1, gopurs_runtime.IntAdd((*Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0.IntVal, int64(1))})))}
						goto end_branch_26
					}
				}
				{
					__t26 = gopurs_runtime.Value{Type: 9, IntVal: 60402430, UnsafePtr: unsafe.Pointer(Rebox_Main_1462327052_3603546092((&Constructor_Control_Monad_Rec_Class_Done[int64, int64]{1, int64(42)})))}
				}
			end_branch_26:
				v_8_loop = __t26
				continue go__go_7_25_19
				__t27 = func() int64 { panic("unreachable") }()
				goto end_branch_27
			}
		}
		{
			if v_8.Type == 9 && v_8.IntVal == 60402430 {
				__t27 = (*Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value])(v_8.UnsafePtr).V0.IntVal
				goto end_branch_27
			}
		}
		{
			__t27 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_27:
		return __t27
	}
}

func Rebox_Main_1462327052_3603546092(in *Constructor_Control_Monad_Rec_Class_Done[int64, int64]) *Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Control_Monad_Rec_Class_Done[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}

func Rebox_Main_2795810992_4008603408(in *Constructor_Control_Monad_Rec_Class_Loop[int64, int64]) *Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Control_Monad_Rec_Class_Loop[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	return out
}
