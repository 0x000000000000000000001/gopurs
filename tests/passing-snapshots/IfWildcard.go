package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_X gopurs_runtime.Value
var once_Main_X sync.Once

func Get_Main_X() gopurs_runtime.Value {
	once_Main_X.Do(func() {
		cache_Main_X = gopurs_runtime.Value{Type: 9, IntVal: int64(1409933510), UnsafePtr: nil}
	})
	return cache_Main_X
}

var cache_Main_Y gopurs_runtime.Value
var once_Main_Y sync.Once

func Get_Main_Y() gopurs_runtime.Value {
	once_Main_Y.Do(func() {
		cache_Main_Y = gopurs_runtime.Value{Type: 9, IntVal: int64(1682951303), UnsafePtr: nil}
	})
	return cache_Main_Y
}

func Get_Main_cond() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_w0_0_box gopurs_runtime.Value, _dollar_w1_1_box gopurs_runtime.Value, _dollar_w2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_cond((_dollar_w0_0_box.IntVal) != (0), _dollar_w1_1_box, _dollar_w2_2_box)
	})
}

func Get_Main_cond__2804882735() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar_w0_0_box gopurs_runtime.Value, _dollar_w1_1_box gopurs_runtime.Value, _dollar_w2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_cond__2804882735((_dollar_w0_0_box.IntVal) != (0), _dollar_w1_1_box.IntVal, _dollar_w2_2_box.IntVal))
	})
}

func Get_Main_what() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_w0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: int64(Call_Main_what((_dollar_w0_0_box.IntVal) != (0))), UnsafePtr: nil}
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

type Constructor_Main_X struct {
	Rc uint32
}

type Constructor_Main_Y struct {
	Rc uint32
}

func Call_Main_cond(_dollar_w0_0 bool, _dollar_w1_1 gopurs_runtime.Value, _dollar_w2_2 gopurs_runtime.Value) gopurs_runtime.Value {
	{
		if _dollar_w0_0 {
			return _dollar_w1_1
		}
	}
	{
		return _dollar_w2_2
	}
}

func Call_Main_cond__2804882735(_dollar_w0_0 bool, _dollar_w1_1 int64, _dollar_w2_2 int64) int64 {
	{
		if _dollar_w0_0 {
			return _dollar_w1_1
		}
	}
	{
		return _dollar_w2_2
	}
}

func Call_Main_what(_dollar_w0_0 bool) uint32 {
	{
		if _dollar_w0_0 {
			return uint32(1409933510)
		}
	}
	{
		return uint32(1682951303)
	}
}
