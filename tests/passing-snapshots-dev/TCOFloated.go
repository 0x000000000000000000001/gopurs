package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_4064043045 = struct {
	P_foo int64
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
		var __t4 string
		{
			__callback_fn_0 := gopurs_runtime.RecordGet(Call_Data_Ord_ordRecord(gopurs_runtime.Value{}, gopurs_runtime.Apply3(Call_Data_Ord_ordRecordCons(Get_Data_Ord_ordRecordNil()), gopurs_runtime.Value{}, gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.StrWithCodeUnits("foo", 3)
			})), gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordInt()))})), "compare")
			_ = __callback_fn_0
			__callback_arg_1 := x_0
			_ = __callback_arg_1
			__callback_arg_2 := GRec_Main_4064043045{int64(0)}
			_ = __callback_arg_2
			var __t_tag_3 gopurs_runtime.Value = func(__native_callback func(struct {
				P_foo int64
			}, struct {
				P_foo int64
			}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_1, __callback_arg_2)
				}
				return gopurs_runtime.Apply2(__callback_fn_0, func() gopurs_runtime.Value {
					orig := __callback_arg_1
					_ = orig
					return gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(orig.P_foo))
				}(), func() gopurs_runtime.Value {
					orig := __callback_arg_2
					_ = orig
					return gopurs_runtime.RecordDict1("foo", gopurs_runtime.Int(orig.P_foo))
				}())
			}(gopurs_runtime.FunctionData[func(struct {
				P_foo int64
			}, struct {
				P_foo int64
			}) gopurs_runtime.Value](__callback_fn_0))
			_ = __t_tag_3
			if (uint32(__t_tag_3.IntVal) == 380165415) != (true) {
				__t4 = "Done"
				goto end_branch_4
			}
		}
		{
			x_0_loop = GRec_Main_4064043045{gopurs_runtime.IntSub(x_0.P_foo, int64(1))}
			continue looper
			__t4 = func() string { panic("unreachable") }()
		}
	end_branch_4:
		return __t4
	}
}

func Rebox_Main_4177771502_3308271157(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[int64])(unsafe.Pointer(in))
}
