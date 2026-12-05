package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_looper() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_looper(x_0_box))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Call_Main_looper(gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(100000))))))
	})
	return cache_Main_main
}

func Call_Main_looper(x_0_loop gopurs_runtime.Value) string {
looper:
	for {
		if false {
			continue looper
		}
		var x_0 gopurs_runtime.Value = x_0_loop
		_ = x_0
		var __t1 string
		{
			var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.Apply2(gopurs_runtime.RecordGet(Call_Data_Ord_ordRecord(gopurs_runtime.Value{}, gopurs_runtime.Apply3(Call_Data_Ord_ordRecordCons(Get_Data_Ord_ordRecordNil()), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.StrWithCodeUnits("foo", 3)
			})), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt()))})), "compare"), x_0, gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(int64(0))))
			_ = __t_tag_0
			if (uint32(__t_tag_0.IntVal) == 380165415) != (true) {
				__t1 = "Done"
				goto end_branch_1
			}
		}
		{
			x_0_loop = gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(gopurs_runtime.IntSub(gopurs_runtime.RecordGet(x_0, "foo").IntVal, int64(1))))
			continue looper
			__t1 = func() string { panic("unreachable") }()
		}
	end_branch_1:
		return __t1
	}
}
