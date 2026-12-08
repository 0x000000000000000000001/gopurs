package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_balanced() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar___unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced(_dollar___unused_0_box, uint32(v_1_box.IntVal)))
	})
}

func Get_Main_balanced__2682842417() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__2682842417(uint32(v_unused_0_box.IntVal)))
	})
}

func Get_Main_balanced__1633826001() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__1633826001(uint32(v_unused_0_box.IntVal)))
	})
}

func Get_Main_balanced__260463985() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__260463985(uint32(v_unused_0_box.IntVal)))
	})
}

func Get_Main_balanced__3984774097() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_balanced__3984774097(uint32(v_unused_0_box.IntVal)))
	})
}

var cache_Main_b3 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b3() gopurs_runtime.Value {
	return cache_Main_b3
}

var cache_Main_b2 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b2() gopurs_runtime.Value {
	return cache_Main_b2
}

var cache_Main_b1 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b1() gopurs_runtime.Value {
	return cache_Main_b1
}

var cache_Main_b0 gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("ok", 2)

func Get_Main_b0() gopurs_runtime.Value {
	return cache_Main_b0
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("ok", 2))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("ok", 2), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("ok", 2), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("ok", 2), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Balanced[T_sym any] struct {
	Rc uint32
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004d00610069006e:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004d00610069006e005f00420061006c0061006e006300650064
func init() {
	gopurs_runtime.RegisterValueDict(2947706876, "Constructor_Main_Balanced")
}

func Call_Main_balanced(_dollar___unused_0 gopurs_runtime.Value, v_1 uint32) string {
	return "ok"
}

func Call_Main_balanced__2682842417(v_unused_0 uint32) string {
	return "ok"
}

func Call_Main_balanced__1633826001(v_unused_0 uint32) string {
	return "ok"
}

func Call_Main_balanced__260463985(v_unused_0 uint32) string {
	return "ok"
}

func Call_Main_balanced__3984774097(v_unused_0 uint32) string {
	return "ok"
}
