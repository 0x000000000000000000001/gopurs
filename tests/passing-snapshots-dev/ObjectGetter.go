package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_getX() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_getX)
}

var cache_Main_point gopurs_runtime.Value
var once_Main_point sync.Once

func Get_Main_point() gopurs_runtime.Value {
	once_Main_point.Do(func() {
		cache_Main_point = gopurs_runtime.RecordDict2("x", "y", gopurs_runtime.Float(1.0), gopurs_runtime.Float(0.0))
	})
	return cache_Main_point
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(1.0))
		_unused9_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused9_1_1
		__ffi_effect_arg_3 := "OK"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_3)
		_dollar_w0_3_6 := gopurs_runtime.RecordDict1("x", gopurs_runtime.RecordDict1("y", gopurs_runtime.StrWithCodeUnits("Nested", 6)))
		_dollar_w0_3_5 := func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if _rec.Type == gopurs_runtime.TypeRecord1 && _rec.UnsafePtr != nil {
				_d := (*gopurs_runtime.RecordData1)(_rec.UnsafePtr)
				if (_d.RecordKeys1) == (Get___gopurs_record_keys_Main_0()) {
					return _d.V0
				}
			}
			return gopurs_runtime.RecordGet(_rec, "x")
		}(_dollar_w0_3_6)
		__ffi_effect_arg_7 := gopurs_runtime.RecordGet(_dollar_w0_3_5, "y").StrVal()
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		__ffi_effect_arg_9 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_9)
	})
}

func Call_Main_getX(_dollar_w0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(_dollar_w0_0, "x")
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys1 = gopurs_runtime.InternRecordKeys1("x")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys1 {
	return cache___gopurs_record_keys_Main_0
}
