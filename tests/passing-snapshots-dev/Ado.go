package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.StrWithCodeUnits("X", 1))
		r_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		__local_var_2_2 := gopurs_runtime.Apply3(Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Apply2(Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Apply2(Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Effect_monadEffect())), gopurs_runtime.Apply2(Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect())), gopurs_runtime.Func4(func(v_2 gopurs_runtime.Value, v1_3 gopurs_runtime.Value, v2_4 gopurs_runtime.Value, v3_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Str(gopurs_runtime.ConcatString4(v1_3.StrVal(), v2_4.StrVal(), "n", v3_5.StrVal()))
		}), gopurs_runtime.Apply2(Get_Effect_Ref_write(), gopurs_runtime.StrWithCodeUnits("D", 1), r_1_1)), gopurs_runtime.Apply(Get_Effect_Ref_read(), r_1_1)), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("o", 1)
		})), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("e", 1)
		}), gopurs_runtime.Value{})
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
