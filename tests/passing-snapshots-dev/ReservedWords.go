package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_o gopurs_runtime.Value
var once_Main_o sync.Once

func Get_Main_o() gopurs_runtime.Value {
	once_Main_o.Do(func() {
		cache_Main_o = gopurs_runtime.RecordDict1("type", gopurs_runtime.StrWithCodeUnits("o", 1))
	})
	return cache_Main_o
}

var cache_Main_p gopurs_runtime.Value
var once_Main_p sync.Once

func Get_Main_p() gopurs_runtime.Value {
	once_Main_p.Do(func() {
		cache_Main_p = gopurs_runtime.RecordUpdate1(Get_Main_o(), "type", gopurs_runtime.StrWithCodeUnits("p", 1))
	})
	return cache_Main_p
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __t0 string
			{
				if (gopurs_runtime.RecordGet(Get_Main_p(), "type").StrVal()) == ("p") {
					__t0 = "Done"
					goto end_branch_0
				}
			}
			{
				__t0 = "Fail"
			}
		end_branch_0:
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t0))
		}()
	})
	return cache_Main_main
}
