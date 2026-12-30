package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_count__3963975448() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(p_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_count__3963975448(func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(p_0_box))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__native_fn_3 := func(x_1 int64) int64 {
			return x_1
		}
		x_1_2 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_3(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_3(x_1.IntVal))
		}), __native_fn_3), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		__native_fn_7 := func(x_3 int64) int64 {
			return x_3
		}
		y_3_6 := gopurs_runtime.Apply(Call_Main___gopurs_localrec_5(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Int(__native_fn_7(x_3.IntVal))
		}), __native_fn_7), int64(7)), gopurs_runtime.Int(int64(3))).IntVal
		nativePredicate_arg_9 := func(_dollar_w0_4 int64) bool {
			return (_dollar_w0_4) > (int64(0))
		}
		nativePredicate_arg_10 := []int64{int64(-1), int64(0), int64(1)}
		z_4_8 := gopurs_runtime.Apply(Call_Main_count__3963975448(nativePredicate_arg_9), gopurs_runtime.IntArray(nativePredicate_arg_10)).IntVal
		__ffi_effect_arg_12 := Data_Show_ShowIntImpl(x_1_2)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		__ffi_effect_arg_14 := Data_Show_ShowIntImpl(y_3_6)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := Data_Show_ShowIntImpl(z_4_8)
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		var __t21 gopurs_runtime.Value
		{
			if ((x_1_2) == (int64(10))) && (((y_3_6) == (int64(10))) && ((z_4_8) == (int64(1)))) {
				__ffi_effect_arg_18 := "Done"
				__t21 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
				goto end_branch_21
			}
		}
		{
			__ffi_effect_arg_20 := "Fail"
			__t21 = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_20)
		}
	end_branch_21:
		return __t21
	})
}

func Call_Main___gopurs_localrec_1(__cap_0 func(int64) bool, _dollar_clause0_2_loop int64, _dollar_clause1_3_loop []int64) int64 {
count_prime__1_0_0:
	for {
		if false {
			continue count_prime__1_0_0
		}
		var _dollar_clause0_2 int64 = _dollar_clause0_2_loop
		_ = _dollar_clause0_2
		var _dollar_clause1_3 []int64 = _dollar_clause1_3_loop
		_ = _dollar_clause1_3
		{
			if (int64(len(_dollar_clause1_3))) == (int64(0)) {
				return _dollar_clause0_2
			}
		}
		{
			var __t1 int64
			{
				if __cap_0(gopurs_runtime.ArrayAccessInt(gopurs_runtime.IntArray(_dollar_clause1_3), 0)) {
					__t1 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(1))
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.IntAdd(_dollar_clause0_2, int64(0))
			}
		end_branch_1:
			_dollar_clause0_2_loop = __t1
			_dollar_clause1_3_loop = func() []int64 {
				sliceNat_src_2 := _dollar_clause1_3
				sliceNat_n_2 := len(sliceNat_src_2)
				sliceNat_s_2 := int(int64(1))
				_ = sliceNat_s_2
				sliceNat_e_2 := int(int64(len(_dollar_clause1_3)))
				_ = sliceNat_e_2
				if sliceNat_s_2 < 0 {
					sliceNat_s_2 = sliceNat_n_2 + sliceNat_s_2
				}
				if sliceNat_e_2 < 0 {
					sliceNat_e_2 = sliceNat_n_2 + sliceNat_e_2
				}
				if sliceNat_s_2 < 0 {
					sliceNat_s_2 = 0
				}
				if sliceNat_e_2 < 0 {
					sliceNat_e_2 = 0
				}
				if sliceNat_s_2 > sliceNat_n_2 {
					sliceNat_s_2 = sliceNat_n_2
				}
				if sliceNat_e_2 > sliceNat_n_2 {
					sliceNat_e_2 = sliceNat_n_2
				}
				if sliceNat_s_2 >= sliceNat_e_2 {
					return []int64{}
				}
				sliceNat_out_2 := make([]int64, sliceNat_e_2-sliceNat_s_2)
				copy(sliceNat_out_2, sliceNat_src_2[sliceNat_s_2:sliceNat_e_2])
				return sliceNat_out_2
			}()
			continue count_prime__1_0_0
		}
	}
}

func Call_Main_count__3963975448(p_0 func(int64) bool) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main___gopurs_localrec_1(p_0, int64(0), gopurs_runtime.BorrowIntArray(__eta_norm_0_2)))
	})
}

func Call_Main___gopurs_localrec_3(_dollar_clause0_1_loop gopurs_runtime.Value, _dollar_clause1_2_loop int64) gopurs_runtime.Value {
go__go_0_0_2:
	for {
		if false {
			continue go__go_0_0_2
		}
		var _dollar_clause0_1 gopurs_runtime.Value = _dollar_clause0_1_loop
		_ = _dollar_clause0_1
		var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
		_ = _dollar_clause1_2
		{
			if (_dollar_clause1_2) == (int64(0)) {
				return _dollar_clause0_1
			}
		}
		{
			_dollar_clause0_1_loop = gopurs_runtime.IntAddFunc(_dollar_clause1_2)
			_dollar_clause1_2_loop = int64(0)
			continue go__go_0_0_2
		}
	}
}

func Call_Main___gopurs_localrec_5(_dollar_clause0_3_loop gopurs_runtime.Value, _dollar_clause1_4_loop int64) gopurs_runtime.Value {
go__go_2_4_4:
	for {
		if false {
			continue go__go_2_4_4
		}
		var _dollar_clause0_3 gopurs_runtime.Value = _dollar_clause0_3_loop
		_ = _dollar_clause0_3
		var _dollar_clause1_4 int64 = _dollar_clause1_4_loop
		_ = _dollar_clause1_4
		{
			if (_dollar_clause1_4) == (int64(0)) {
				return _dollar_clause0_3
			}
		}
		{
			_dollar_clause0_3_loop = gopurs_runtime.IntAddFunc(_dollar_clause1_4)
			_dollar_clause1_4_loop = int64(0)
			continue go__go_2_4_4
		}
	}
}
