package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_4064043045 = struct {
	P_foo int64
}

var cache_Main_ordRecord gopurs_runtime.Value
var once_Main_ordRecord sync.Once

func Get_Main_ordRecord() gopurs_runtime.Value {
	once_Main_ordRecord.Do(func() {
		cache_Main_ordRecord = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Main_2117574404_4177771502((&Constructor_Data_Ord_Ord[GRec_Main_4064043045]{1, gopurs_runtime.MemoSuperclassThunk(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_1, "foo").IntVal) == (gopurs_runtime.RecordGet(rb_2, "foo").IntVal))
			})}))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_1, "foo").IntVal) == (gopurs_runtime.RecordGet(rb_2, "foo").IntVal))
			})}))}
		})), gopurs_runtime.Func2(func(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) gopurs_runtime.Value {
			left_2_0 := func(ordCmp_x_1 int64, ordCmp_y_1 int64) uint32 {
				if (ordCmp_x_1) < (ordCmp_y_1) {
					return uint32(1527465420)
				}
				if (ordCmp_x_1) == (ordCmp_y_1) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(gopurs_runtime.RecordGet(ra_0, "foo").IntVal, gopurs_runtime.RecordGet(rb_1, "foo").IntVal)
			_ = left_2_0
			var __t2 gopurs_runtime.Value
			{
				if (left_2_0 == 1527465420) || ((left_2_0 == 380165415) || ((left_2_0 == 902936544) != (true))) {
					__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(left_2_0), UnsafePtr: nil}
					goto end_branch_2
				}
			}
			{
				__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
			}
		end_branch_2:
			return __t2
		})})))}
	})
	return cache_Main_ordRecord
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

func Rebox_Main_2117574404_4177771502(in *Constructor_Data_Ord_Ord[GRec_Main_4064043045]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}
