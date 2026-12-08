package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
)

type GRec_Main_4064043045 = struct {
	P_foo int64
}

func Get_Main_lessThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThanOrEq(func() struct {
			P_foo int64
		} {
			orig := a1_0_box
			_ = orig
			clone := struct {
				P_foo int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
			return clone
		}(), func() struct {
			P_foo int64
		} {
			orig := a2_1_box
			_ = orig
			clone := struct {
				P_foo int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
			return clone
		}()))
	})
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_intSub()
}

func Get_Main_looper() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Str(Call_Main_looper(func() struct {
			P_foo int64
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_foo int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "foo" {
					clone.P_foo = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_foo = gopurs_runtime.RecordGet(orig, "foo").IntVal
			return clone
		}()))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Call_Main_looper(GRec_Main_4064043045{int64(100000)})))
	})
	return cache_Main_main
}

func Call_Main_lessThanOrEq(a1_0 GRec_Main_4064043045, a2_1 GRec_Main_4064043045) bool {
	left_2_0 := func(ordCmp_x_1 int64, ordCmp_y_1 int64) uint32 {
		if (ordCmp_x_1) < (ordCmp_y_1) {
			return uint32(1527465420)
		}
		if (ordCmp_x_1) == (ordCmp_y_1) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(a1_0.P_foo, a2_1.P_foo)
	_ = left_2_0
	return (((left_2_0 == 1527465420) || ((left_2_0 == 380165415) || ((left_2_0 == 902936544) != (true)))) && (left_2_0 == 380165415)) != (true)
}

func Call_Main_looper(x_0_loop GRec_Main_4064043045) string {
looper:
	for {
		if false {
			continue looper
		}
		var x_0 struct {
			P_foo int64
		} = x_0_loop
		_ = x_0
		{
			left_1_0 := func(ordCmp_x_1 int64, ordCmp_y_1 int64) uint32 {
				if (ordCmp_x_1) < (ordCmp_y_1) {
					return uint32(1527465420)
				}
				if (ordCmp_x_1) == (ordCmp_y_1) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(x_0.P_foo, int64(0))
			_ = left_1_0
			if (((left_1_0 == 1527465420) || ((left_1_0 == 380165415) || ((left_1_0 == 902936544) != (true)))) && (left_1_0 == 380165415)) != (true) {
				return "Done"
			}
		}
		{
			x_0_loop = GRec_Main_4064043045{gopurs_runtime.IntSub(x_0.P_foo, int64(1))}
			continue looper
		}
	}
}
