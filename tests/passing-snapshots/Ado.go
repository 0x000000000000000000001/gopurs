package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.StrWithCodeUnits("X", 1))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refWr_st_7 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refWr_st_7.Mu.Lock()
		refWr_st_7.Val = gopurs_runtime.StrWithCodeUnits("D", 1)
		refWr_st_7.Mu.Unlock()
		f_prime__2_5 := gopurs_runtime.Func3(func(v1_3 gopurs_runtime.Value, v2_4 gopurs_runtime.Value, v3_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString4(v1_3.StrVal(), v2_4.StrVal(), "n", v3_5.StrVal()))
		})
		refRd_st_9 := gopurs_runtime.AsEffectRef(__local_var_1_1)
		refRd_st_9.Mu.Lock()
		refRd_val_9 := refRd_st_9.Val
		refRd_st_9.Mu.Unlock()
		a_prime__3_8 := refRd_val_9
		f_prime__2_4 := gopurs_runtime.Apply(f_prime__2_5, a_prime__3_8)
		f_prime__2_3 := gopurs_runtime.Apply(f_prime__2_4, gopurs_runtime.StrWithCodeUnits("o", 1))
		__local_var_2_2 := gopurs_runtime.Apply(f_prime__2_3, gopurs_runtime.StrWithCodeUnits("e", 1))
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), __local_var_2_2, gopurs_runtime.Value{})
	})
}

type Constructor_Main_Nothing[T_a any] struct {
	Rc uint32
}

type Constructor_Main_Just[T_a any] struct {
	Rc uint32
	V0 T_a
}
