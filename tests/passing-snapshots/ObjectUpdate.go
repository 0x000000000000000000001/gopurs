package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Main_2346983297 = struct {
	P_foo string
}

func Get_Main_update1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_update1)
}

func Get_Main_update1__2464527642() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(o_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			orig := Call_Main_update1__2464527642(func() struct {
				P_foo string
			} {
				orig := o_0_box
				_ = orig
				clone := struct {
					P_foo string
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
						clone.P_foo = recordProjection_data.V0.StrVal()
						return clone
					}
				}
				clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").StrVal()
				return clone
			}())
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_foo))
		}()
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__ffi_effect_arg_1 := "Foo"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_1)
		__ffi_effect_arg_3 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
	})
}

func Call_Main_update1(o_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordUpdate1(o_0, "foo", gopurs_runtime.StrWithCodeUnits("Foo", 3))
}

func Call_Main_update1__2464527642(o_0 GRec_Main_2346983297) GRec_Main_2346983297 {
	return func() GRec_Main_2346983297 {
		clone := o_0
		clone.P_foo = "Foo"
		return clone
	}()
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("foo")
