package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_4089854968 = struct {
	P_greeting string
	P_name     string
}

func Get_Main_greet() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_greet)
}

func Get_Main_greet__1733315404() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_arg2_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_greet__1733315404(UnboxRec_Main_4089854968(_arg2_0_box))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := gopurs_runtime.ConcatString("Hello", ", World.")
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_greet(_arg2_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString4(gopurs_runtime.RecordGet(_arg2_0, "greeting").StrVal(), ", ", gopurs_runtime.RecordGet(_arg2_0, "name").StrVal(), ".")))
}

func Call_Main_greet__1733315404(_arg2_0 GRec_Main_4089854968) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(gopurs_runtime.ConcatString4(_arg2_0.P_greeting, ", ", _arg2_0.P_name, ".")))
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("greeting", "name")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_4089854968(orig gopurs_runtime.Value) GRec_Main_4089854968 {
	_ = orig
	clone := struct {
		P_greeting string
		P_name     string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "greeting" && recordProjection_keys.K1 == "name") {
			clone.P_greeting = recordProjection_value0.StrVal()
			clone.P_name = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_greeting = gopurs_runtime.RecordGet(orig, "greeting").StrVal()
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}
