package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Example_HTTP_2476523829 = struct {
	P_completed gopurs_runtime.Value
	P_failed    gopurs_runtime.Value
	P_killed    gopurs_runtime.Value
}

func Get_Example_HTTP_serve() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(address_0_box gopurs_runtime.Value, handler_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Example_HTTP_serve(address_0_box.StrVal(), handler_1_box)
	})
}

func Call_Example_HTTP_serve(address_0 string, handler_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__callback_fn_0 := Get_Effect_Aff_generalBracket()
	__callback_arg_4 := Call_Effect_Aff_Compat_fromEffectFnAff__2688986814(gopurs_runtime.Apply2(Get_Example_HTTP_startImpl(), gopurs_runtime.Str(address_0), gopurs_runtime.Func2(func(request_2 gopurs_runtime.Value, __local_var_3 gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := handler_1
		__callback_arg_2 := request_2
		__callback_arg_3 := gopurs_runtime.Apply(Get_Effect_Uncurried_runEffectFn1(), __local_var_3)
		return gopurs_runtime.Apply(gopurs_runtime.Apply2(__callback_fn_1, __callback_arg_2, __callback_arg_3), gopurs_runtime.Value{})
	})))
	__callback_arg_5 := GRec_Example_HTTP_2476523829{gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, x_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Example_HTTP_stopImpl(), x_3))
	}), gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, x_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Example_HTTP_stopImpl(), x_3))
	}), gopurs_runtime.Func2(func(v_2 gopurs_runtime.Value, x_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Example_HTTP_stopImpl(), x_3))
	})}
	__callback_arg_6 := gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Example_HTTP_waitImpl(), x_2))
	})
	return func(__native_callback func(gopurs_runtime.Value, GRec_Example_HTTP_2476523829, gopurs_runtime.Value) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_4, __callback_arg_5, __callback_arg_6)
		}
		return gopurs_runtime.Apply3(__callback_fn_0, __callback_arg_4, BoxRec_Example_HTTP_2476523829(__callback_arg_5), __callback_arg_6)
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Example_HTTP_2476523829, gopurs_runtime.Value) gopurs_runtime.Value](__callback_fn_0))
}

func BoxRec_Example_HTTP_2476523829(orig GRec_Example_HTTP_2476523829) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4578616d706c655f48545450_0, orig.P_completed, orig.P_failed, orig.P_killed)
}

func Get_Example_HTTP_startImpl() gopurs_runtime.Value {
	return _Gopurs_Example_HTTP_StartImpl
}

func Get_Example_HTTP_stopImpl() gopurs_runtime.Value {
	return _Gopurs_Example_HTTP_StopImpl
}

func Get_Example_HTTP_waitImpl() gopurs_runtime.Value {
	return _Gopurs_Example_HTTP_WaitImpl
}

var GopursRecordKeys_4578616d706c655f48545450_0 = gopurs_runtime.InternRecordKeys3("completed", "failed", "killed")
