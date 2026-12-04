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
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(func() struct {
			PX_0030 struct {
				PX_0031 string
			}
		} {
			orig := Get_Main_message()
			_ = orig
			clone := struct {
				PX_0030 struct {
					PX_0031 string
				}
			}{}
			clone.PX_0030 = func() struct {
				PX_0031 string
			} {
				orig := gopurs_runtime.RecordGet(orig, "0")
				_ = orig
				clone := struct {
					PX_0031 string
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "1" {
						clone.PX_0031 = recordProjection_data.V0.StrVal()
						return clone
					}
				}
				clone.PX_0031 = gopurs_runtime.RecordGet(orig, "1").StrVal()
				return clone
			}()
			return clone
		}().PX_0030.PX_0031))
	})
	return cache_Main_main
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("0")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("1")
