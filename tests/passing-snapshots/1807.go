package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

func Get_Main_fn() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_fn)
}

func Get_Main_fn__2963922892() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_w0_unused_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_fn__2963922892(func() struct {
			P_b struct {
				P_c struct {
					P_d int64
				}
			}
		} {
			orig := _dollar_w0_unused_0_box
			_ = orig
			clone := struct {
				P_b struct {
					P_c struct {
						P_d int64
					}
				}
			}{}
			clone.P_b = func() struct {
				P_c struct {
					P_d int64
				}
			} {
				orig := gopurs_runtime.RecordGet(orig, "b")
				_ = orig
				clone := struct {
					P_c struct {
						P_d int64
					}
				}{}
				clone.P_c = func() struct {
					P_d int64
				} {
					orig := gopurs_runtime.RecordGet(orig, "c")
					_ = orig
					clone := struct {
						P_d int64
					}{}
					if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
						recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
						if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "d" {
							clone.P_d = recordProjection_data.V0.IntVal
							return clone
						}
					}
					clone.P_d = gopurs_runtime.RecordGet(orig, "d").IntVal
					return clone
				}()
				return clone
			}()
			return clone
		}()))
	})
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
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4))
	})
	return cache_Main_main
}

func Call_Main_fn(_dollar_w0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(_dollar_w0_0, "b"), "c"), "d")
}

func Call_Main_fn__2963922892(_dollar_w0_unused_0 struct {
	P_b struct {
		P_c struct {
			P_d int64
		}
	}
}) int64 {
	return int64(2)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("b")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("c")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("d")
