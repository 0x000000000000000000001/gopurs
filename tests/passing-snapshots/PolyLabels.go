package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_4064043045 = struct {
	P_foo int64
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Main_unsafeSet(), gopurs_runtime.StrWithCodeUnits("foo", 3))
		__callback_fn_2 := Get_Main_unsafeGet()
		__callback_arg_3 := "foo"
		__callback_arg_4 := GRec_Main_4064043045{int64(1)}
		a_prime__2_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(func(__native_callback func(string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_3, __callback_arg_4)
			}
			return gopurs_runtime.Apply2(__callback_fn_2, gopurs_runtime.Str(__callback_arg_3), func() gopurs_runtime.Value {
				orig := __callback_arg_4
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_2)).IntVal)), gopurs_runtime.Value{})
		__callback_fn_7 := __local_var_0_0
		__callback_arg_8 := a_prime__2_6
		__callback_arg_9 := GRec_Main_4064043045{int64(1)}
		_unused8_2_5 := func(__native_callback func(gopurs_runtime.Value, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_8, __callback_arg_9)
			}
			return gopurs_runtime.Apply2(__callback_fn_7, __callback_arg_8, func() gopurs_runtime.Value {
				orig := __callback_arg_9
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_7))
		_ = _unused8_2_5
		__callback_fn_11 := Get_Main_unsafeGet()
		__callback_arg_12 := "foo"
		__callback_fn_13 := Get_Main_unsafeSet()
		__callback_arg_14 := "foo"
		__callback_arg_15 := "Done"
		__callback_arg_16 := GRec_Main_4064043045{int64(1)}
		__callback_arg_17 := func(__native_callback func(string, string, GRec_Main_4064043045) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_14, __callback_arg_15, __callback_arg_16)
			}
			return gopurs_runtime.Apply3(__callback_fn_13, gopurs_runtime.Str(__callback_arg_14), gopurs_runtime.Str(__callback_arg_15), func() gopurs_runtime.Value {
				orig := __callback_arg_16
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_foo))
			}())
		}(gopurs_runtime.FunctionData[func(string, string, GRec_Main_4064043045) gopurs_runtime.Value](__callback_fn_13))
		__ffi_effect_arg_18 := gopurs_runtime.Apply2(__callback_fn_11, gopurs_runtime.Str(__callback_arg_12), __callback_arg_17).StrVal()
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
	})
}

func Get_Main_unsafeGet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeGet
}

func Get_Main_unsafeSet() gopurs_runtime.Value {
	return _Gopurs_Main_UnsafeSet
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
