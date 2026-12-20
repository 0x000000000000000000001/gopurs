package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_3679746592 = struct {
	P_foo  string
	P_type string
}

var cache_Main_o gopurs_runtime.Value
var once_Main_o sync.Once

func Get_Main_o() gopurs_runtime.Value {
	once_Main_o.Do(func() {
		cache_Main_o = func() gopurs_runtime.Value {
			orig := struct {
				P_type string
			}{"o"}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_type))
		}()
	})
	return cache_Main_o
}

var cache_Main_p gopurs_runtime.Value
var once_Main_p sync.Once

func Get_Main_p() gopurs_runtime.Value {
	once_Main_p.Do(func() {
		cache_Main_p = func() gopurs_runtime.Value {
			orig := func() struct {
				P_type string
			} {
				clone := func() struct {
					P_type string
				} {
					orig := Get_Main_o()
					_ = orig
					clone := struct {
						P_type string
					}{}
					if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
						recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
						if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "type" {
							clone.P_type = recordProjection_data.V0.StrVal()
							return clone
						}
					}
					clone.P_type = gopurs_runtime.RecordGet(orig, "type").StrVal()
					return clone
				}()
				clone.P_type = "p"
				return clone
			}()
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Str(orig.P_type))
		}()
	})
	return cache_Main_p
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f(func() struct {
			P_type string
		} {
			orig := _dollar_clause0_0_box
			_ = orig
			clone := struct {
				P_type string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "type" {
					clone.P_type = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_type = gopurs_runtime.RecordGet(orig, "type").StrVal()
			return clone
		}()))
	})
}

func Get_Main_f__1963319190() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_f__1963319190(UnboxRec_Main_3679746592(_dollar_clause0_0_box)))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			var __t0 string
			{
				if (func() struct {
					P_type string
				} {
					orig := Get_Main_p()
					_ = orig
					clone := struct {
						P_type string
					}{}
					if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
						recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
						if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "type" {
							clone.P_type = recordProjection_data.V0.StrVal()
							return clone
						}
					}
					clone.P_type = gopurs_runtime.RecordGet(orig, "type").StrVal()
					return clone
				}().P_type) == ("p") {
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

func Call_Main_f(_dollar_clause0_0 struct {
	P_type string
}) string {
	{
		if (_dollar_clause0_0.P_type) == ("p") {
			return "Done"
		}
	}
	{
		return "Fail"
	}
}

func Call_Main_f__1963319190(_dollar_clause0_0 GRec_Main_3679746592) string {
	{
		if (_dollar_clause0_0.P_type) == ("p") {
			return "Done"
		}
	}
	{
		return "Fail"
	}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("foo", "type")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func UnboxRec_Main_3679746592(orig gopurs_runtime.Value) GRec_Main_3679746592 {
	_ = orig
	clone := struct {
		P_foo  string
		P_type string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "foo" && recordProjection_keys.K1 == "type") {
			clone.P_foo = recordProjection_value0.StrVal()
			clone.P_type = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").StrVal()
	clone.P_type = gopurs_runtime.RecordGet(orig, "type").StrVal()
	return clone
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("type")
