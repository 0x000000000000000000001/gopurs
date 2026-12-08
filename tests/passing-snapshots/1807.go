package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_fn() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_fn)
}

var cache_Main_a gopurs_runtime.Value
var once_Main_a sync.Once

func Get_Main_a() gopurs_runtime.Value {
	once_Main_a.Do(func() {
		cache_Main_a = func() gopurs_runtime.Value {
			orig := struct {
				P_b struct {
					P_c struct {
						P_d int64
					}
				}
			}{struct {
				P_c struct {
					P_d int64
				}
			}{struct {
				P_d int64
			}{int64(2)}}}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, func() gopurs_runtime.Value {
				orig := orig.P_b
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, func() gopurs_runtime.Value {
					orig := orig.P_c
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_d))
				}())
			}())
		}()
	})
	return cache_Main_a
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if (int64(4)) == (int64(4)) {
					__t0 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Fail", 4))
			}
		end_branch_0:
			return __t0
		}()
	})
	return cache_Main_main
}

func Call_Main_fn(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(v_0, "b"), "c"), "d")
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("b")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("c")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("d")
