package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Monad_2263543030 = struct {
	P_Applicative0 gopurs_runtime.Value
	P_Bind1        gopurs_runtime.Value
}

func Get_Control_Monad_Monad_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(Call_Control_Monad_Monad_dollar_Dict(UnboxRec_Control_Monad_2263543030(x_0_box)))}
	})
}

func Get_Control_Monad_Monad_dollar_Dict__2600779407() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(Call_Control_Monad_Monad_dollar_Dict__2600779407(UnboxRec_Control_Monad_2263543030(x_0_box)))}
	})
}

func Get_Control_Monad_Monad_dollar_Dict__2292485735() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(Call_Control_Monad_Monad_dollar_Dict__2292485735(UnboxRec_Control_Monad_2263543030(x_0_box)))}
	})
}

func Get_Control_Monad_ap() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Monad_ap(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
	})
}

type Constructor_Control_Monad_Monad[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004d006f006e00610064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004d006f006e00610064005f004d006f006e00610064
func init() {
	gopurs_runtime.RegisterValueDict(778916621, "Constructor_Control_Monad_Monad", "Applicative0", "Bind1")
}

func Call_Control_Monad_Monad_dollar_Dict(x_0 GRec_Control_Monad_2263543030) *Constructor_Control_Monad_Monad[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](BoxRec_Control_Monad_2263543030(x_0))
}

func Call_Control_Monad_Monad_dollar_Dict__2600779407(x_0 GRec_Control_Monad_2263543030) *Constructor_Control_Monad_Monad[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](BoxRec_Control_Monad_2263543030(x_0))
}

func Call_Control_Monad_Monad_dollar_Dict__2292485735(x_0 GRec_Control_Monad_2263543030) *Constructor_Control_Monad_Monad[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](BoxRec_Control_Monad_2263543030(x_0))
}

func Call_Control_Monad_ap(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Bind1_1_0 *Constructor_Control_Bind_Bind[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{}))
	_ = Bind1_1_0
	var Applicative0_2_1 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{}))
	_ = Applicative0_2_1
	return gopurs_runtime.Func2(func(f_3 gopurs_runtime.Value, a_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Bind1_1_0.V1, f_3, gopurs_runtime.Func(func(f_prime__5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Bind1_1_0.V1, a_4, gopurs_runtime.Func(func(a_prime__6 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(Applicative0_2_1.V1, gopurs_runtime.Apply(f_prime__5, a_prime__6))
			}))
		}))
	})
}

func UnboxRec_Control_Monad_2263543030(orig gopurs_runtime.Value) GRec_Control_Monad_2263543030 {
	_ = orig
	clone := struct {
		P_Applicative0 gopurs_runtime.Value
		P_Bind1        gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Applicative0" && recordProjection_keys.K1 == "Bind1" {
			clone.P_Applicative0 = recordProjection_value0
			clone.P_Bind1 = recordProjection_value1
			return clone
		}
	}
	clone.P_Applicative0 = gopurs_runtime.RecordGet(orig, "Applicative0")
	clone.P_Bind1 = gopurs_runtime.RecordGet(orig, "Bind1")
	return clone
}

func BoxRec_Control_Monad_2263543030(orig GRec_Control_Monad_2263543030) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4d6f6e6164_0, orig.P_Applicative0, orig.P_Bind1)
}

var GopursRecordKeys_436f6e74726f6c5f4d6f6e6164_0 = gopurs_runtime.InternRecordKeys2("Applicative0", "Bind1")
