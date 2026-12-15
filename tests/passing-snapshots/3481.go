package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

var cache_Main_message gopurs_runtime.Value
var once_Main_message sync.Once

func Get_Main_message() gopurs_runtime.Value {
	once_Main_message.Do(func() {
		cache_Main_message = func() gopurs_runtime.Value {
			orig := struct {
				PX_0030 struct {
					PX_0031 string
				}
			}{struct {
				PX_0031 string
			}{"Done"}}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, func() gopurs_runtime.Value {
				orig := orig.PX_0030
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.PX_0031))
			}())
		}()
	})
	return cache_Main_message
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("0")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("1")
