package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_partialTCO() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(_dollar___unused_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, v1_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_partialTCO(_dollar___unused_0_box, (v_1_box.IntVal) != (0), v1_2_box.IntVal))
	})
}

var cache_Main_partialTCO1 gopurs_runtime.Value
var once_Main_partialTCO1 sync.Once

func Get_Main_partialTCO1() gopurs_runtime.Value {
	once_Main_partialTCO1.Do(func() {
		cache_Main_partialTCO1 = gopurs_runtime.Apply(Get_Main_partialTCO(), gopurs_runtime.Value{})
	})
	return cache_Main_partialTCO1
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_partialTCO(_dollar___unused_0_loop gopurs_runtime.Value, v_1_loop bool, v1_2_loop int64) int64 {
	if (v1_2_loop) == (int64(int32(v1_2_loop))) {
		return func() int64 {
			v1_2_loop := int32(v1_2_loop)
			_ = v1_2_loop
		partialTCO:
			for {
				if false {
					continue partialTCO
				}
				var _dollar___unused_0 gopurs_runtime.Value = _dollar___unused_0_loop
				_ = _dollar___unused_0
				var v_1 bool = v_1_loop
				_ = v_1
				v1_2 := v1_2_loop
				_ = v1_2
				{
					if v_1 {
						{
							if (v1_2) == (int32(0)) {
								return int64(0)
							}
						}
						{
							_dollar___unused_0_loop = gopurs_runtime.Value{}
							v_1_loop = true
							v1_2_loop = (v1_2) - (int32(1))
							continue partialTCO
						}
					}
				}
				{
					return gopurs_runtime.Fail[int64]("Failed pattern match")
				}
			}
		}()
	}
partialTCO:
	for {
		if false {
			continue partialTCO
		}
		var _dollar___unused_0 gopurs_runtime.Value = _dollar___unused_0_loop
		_ = _dollar___unused_0
		var v_1 bool = v_1_loop
		_ = v_1
		var v1_2 int64 = v1_2_loop
		_ = v1_2
		{
			if v_1 {
				{
					if (v1_2) == (int64(0)) {
						return int64(0)
					}
				}
				{
					_dollar___unused_0_loop = gopurs_runtime.Value{}
					v_1_loop = true
					v1_2_loop = gopurs_runtime.IntSub(v1_2, int64(1))
					continue partialTCO
				}
			}
		}
		{
			return gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	}
}
