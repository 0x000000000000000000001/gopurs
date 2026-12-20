package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_partialTCO() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dict_0_0_box gopurs_runtime.Value, _dollar_clause0_1_box gopurs_runtime.Value, _dollar_clause1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_partialTCO(dict_0_0_box, (_dollar_clause0_1_box.IntVal) != (0), _dollar_clause1_2_box.IntVal))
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

func Call_Main_partialTCO(dict_0_0_loop gopurs_runtime.Value, _dollar_clause0_1_loop bool, _dollar_clause1_2_loop int64) int64 {
	if (_dollar_clause1_2_loop) == (int64(int32(_dollar_clause1_2_loop))) {
		_dollar_clause1_2_loop := int32(_dollar_clause1_2_loop)
		_ = _dollar_clause1_2_loop
	partialTCO__i32:
		for {
			if false {
				continue partialTCO__i32
			}
			var dict_0_0 gopurs_runtime.Value = dict_0_0_loop
			_ = dict_0_0
			var _dollar_clause0_1 bool = _dollar_clause0_1_loop
			_ = _dollar_clause0_1
			_dollar_clause1_2 := _dollar_clause1_2_loop
			_ = _dollar_clause1_2
			{
				if _dollar_clause0_1 {
					{
						if (_dollar_clause1_2) == (int32(0)) {
							return int64(0)
						}
					}
					{
						dict_0_0_loop = dict_0_0
						_dollar_clause0_1_loop = true
						_dollar_clause1_2_loop = (_dollar_clause1_2) - (int32(1))
						continue partialTCO__i32
					}
				}
			}
			{
				return gopurs_runtime.Fail[int64]("Failed pattern match")
			}
		}
	} else {
	partialTCO:
		for {
			if false {
				continue partialTCO
			}
			var dict_0_0 gopurs_runtime.Value = dict_0_0_loop
			_ = dict_0_0
			var _dollar_clause0_1 bool = _dollar_clause0_1_loop
			_ = _dollar_clause0_1
			var _dollar_clause1_2 int64 = _dollar_clause1_2_loop
			_ = _dollar_clause1_2
			{
				if _dollar_clause0_1 {
					{
						if (_dollar_clause1_2) == (int64(0)) {
							return int64(0)
						}
					}
					{
						dict_0_0_loop = dict_0_0
						_dollar_clause0_1_loop = true
						_dollar_clause1_2_loop = gopurs_runtime.IntSub(_dollar_clause1_2, int64(1))
						continue partialTCO
					}
				}
			}
			{
				return gopurs_runtime.Fail[int64]("Failed pattern match")
			}
		}
	}
}
