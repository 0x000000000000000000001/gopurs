package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		r_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.StrWithCodeUnits("X", 1))
		refWr_st_6 := gopurs_runtime.AsEffectRef(r_1_0)
		refWr_st_6.Mu.Lock()
		refWr_st_6.Val = gopurs_runtime.StrWithCodeUnits("D", 1)
		refWr_st_6.Mu.Unlock()
		f_prime__2_4 := gopurs_runtime.Func3(func(a_3 gopurs_runtime.Value, b_4 gopurs_runtime.Value, d_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString4(a_3.StrVal(), b_4.StrVal(), "n", d_5.StrVal()))
		})
		refRd_st_8 := gopurs_runtime.AsEffectRef(r_1_0)
		refRd_st_8.Mu.Lock()
		refRd_val_8 := refRd_st_8.Val
		refRd_st_8.Mu.Unlock()
		a_prime__3_7 := refRd_val_8
		f_prime__2_3 := gopurs_runtime.Apply(f_prime__2_4, a_prime__3_7)
		f_prime__2_2 := gopurs_runtime.Apply(f_prime__2_3, gopurs_runtime.StrWithCodeUnits("o", 1))
		__local_var_2_1 := gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(f_prime__2_2, gopurs_runtime.StrWithCodeUnits("e", 1)))
		__ffi_effect_arg_10 := __local_var_2_1.StrVal()
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
	})
}

type Constructor_Main_Nothing[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Just[T_a any] struct {
	Rc uint32
	V0 T_a
}
