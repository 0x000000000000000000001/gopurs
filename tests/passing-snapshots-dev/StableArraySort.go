package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
)

type GRec_Main_2573906630 = struct {
	P_bound    int64
	P_depth    int64
	P_options  GRec_Main_855218678
	P_tcoIdent bool
}

type GRec_Main_679682570 = struct {
	P_key  int64
	P_name string
}

type GRec_Main_855218678 = struct {
	P_isTail bool
}

var cache_Main_sortEntries gopurs_runtime.Value
var once_Main_sortEntries sync.Once

func Get_Main_sortEntries() gopurs_runtime.Value {
	once_Main_sortEntries.Do(func() {
		cache_Main_sortEntries = gopurs_runtime.Apply(Get_Data_Array_sortBy(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 int64, ordCmp_y_0 int64) uint32 {
				if (ordCmp_x_0) < (ordCmp_y_0) {
					return uint32(1527465420)
				}
				if (ordCmp_x_0) == (ordCmp_y_0) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(gopurs_runtime.RecordGet(x_0, "key").IntVal, gopurs_runtime.RecordGet(y_1, "key").IntVal)), UnsafePtr: nil}
		}), func(x_0 GRec_Main_679682570, y_1 GRec_Main_679682570) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_1 int64, ordCmp_y_1 int64) uint32 {
				if (ordCmp_x_1) < (ordCmp_y_1) {
					return uint32(1527465420)
				}
				if (ordCmp_x_1) == (ordCmp_y_1) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(x_0.P_key, y_1.P_key)), UnsafePtr: nil}
		}))
	})
	return cache_Main_sortEntries
}

var cache_Main_defaultContext gopurs_runtime.Value
var once_Main_defaultContext sync.Once

func Get_Main_defaultContext() gopurs_runtime.Value {
	once_Main_defaultContext.Do(func() {
		cache_Main_defaultContext = BoxRec_Main_2573906630(GRec_Main_2573906630{int64(0), int64(0), GRec_Main_855218678{false}, false})
	})
	return cache_Main_defaultContext
}

func Get_Main_updateContext() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2573906630(Call_Main_updateContext(value_0_box.IntVal))
	})
}

func Get_Main_check() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, condition_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_check(name_0_box.StrVal(), (condition_1_box.IntVal) != (0))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t7 string
		{
			arrayIntrinsic_arg_1 := func(v_0 GRec_Main_679682570) string {
				return v_0.P_name
			}
			_ = arrayIntrinsic_arg_1
			arrayIntrinsic_arg_4 := func() []struct {
				P_key  int64
				P_name string
			} {
				arr := gopurs_runtime.ArrayValues(gopurs_runtime.Array(Call_Data_Array_sortBy(gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_2 int64, ordCmp_y_2 int64) uint32 {
						if (ordCmp_x_2) < (ordCmp_y_2) {
							return uint32(1527465420)
						}
						if (ordCmp_x_2) == (ordCmp_y_2) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}(gopurs_runtime.RecordGet(x_0, "key").IntVal, gopurs_runtime.RecordGet(y_1, "key").IntVal)), UnsafePtr: nil}
				}), func(x_0 struct {
					P_key  int64
					P_name string
				}, y_1 struct {
					P_key  int64
					P_name string
				}) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_3 int64, ordCmp_y_3 int64) uint32 {
						if (ordCmp_x_3) < (ordCmp_y_3) {
							return uint32(1527465420)
						}
						if (ordCmp_x_3) == (ordCmp_y_3) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}(x_0.P_key, y_1.P_key)), UnsafePtr: nil}
				}), gopurs_runtime.ArrayValues(gopurs_runtime.MapBoxSlice([]struct {
					P_key  int64
					P_name string
				}{struct {
					P_key  int64
					P_name string
				}{int64(2), "new"}, struct {
					P_key  int64
					P_name string
				}{int64(2), "old"}, struct {
					P_key  int64
					P_name string
				}{int64(1), "first"}}, BoxRec_Main_679682570)))))
				unboxed := make([]struct {
					P_key  int64
					P_name string
				}, len(arr))
				if len(arr) > 0 && arr[0].Type == gopurs_runtime.TypeRecord2 && arr[0].UnsafePtr != nil {
					_keys0 := (*gopurs_runtime.RecordData2)(arr[0].UnsafePtr).RecordKeys2
					if _keys0 != nil && _keys0.K0 == "key" && _keys0.K1 == "name" {
						for i, v := range arr {
							if v.Type == gopurs_runtime.TypeRecord2 && v.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData2)(v.UnsafePtr)
								if _d.RecordKeys2 == _keys0 {
									unboxed[i] = struct {
										P_key  int64
										P_name string
									}{_d.V0.IntVal, _d.V1.StrVal()}
									continue
								}
							}
							unboxed[i] = UnboxRec_Main_679682570(v)
						}
						return unboxed
					}
				}
				for i, v := range arr {
					unboxed[i] = UnboxRec_Main_679682570(v)
				}
				return unboxed
			}()
			_ = arrayIntrinsic_arg_4
			arrayEq_arg_5 := gopurs_runtime.UnboxStringArray(gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap4 := arrayIntrinsic_arg_4
				_ = arr_val_arrayMap4
				arr_go_arrayMap4 := arr_val_arrayMap4
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = arrayIntrinsic_arg_1(v_arrayMap4)
				}
				return res_go_arrayMap4
			}()))
			_ = arrayEq_arg_5
			arrayEq_arg_6 := []string{"first", "new", "old"}
			_ = arrayEq_arg_6
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_5
				arrayEq_rightValue := arrayEq_arg_6
				arrayEq_left_7 := arrayEq_leftValue
				_ = arrayEq_left_7
				arrayEq_right_7 := arrayEq_rightValue
				_ = arrayEq_right_7
				return slices.Equal(arrayEq_left_7, arrayEq_right_7)
				return true
			}() {
				__t7 = "stable duplicate keys"
				goto end_branch_7
			}
		}
		{
			__t7 = "Fail: stable duplicate keys"
		}
	end_branch_7:
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t7))
		_dollar___unused_1_8 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_8
		var __t14 string
		{
			arrayIntrinsic_arg_10 := func(v_2 GRec_Main_679682570) string {
				return v_2.P_name
			}
			_ = arrayIntrinsic_arg_10
			arrayIntrinsic_arg_11 := []struct {
				P_key  int64
				P_name string
			}{struct {
				P_key  int64
				P_name string
			}{int64(2), "new"}, struct {
				P_key  int64
				P_name string
			}{int64(2), "old"}, struct {
				P_key  int64
				P_name string
			}{int64(1), "first"}}
			_ = arrayIntrinsic_arg_11
			arrayEq_arg_12 := gopurs_runtime.UnboxStringArray(gopurs_runtime.StringArray(func() []string {
				arr_val_arrayMap6 := arrayIntrinsic_arg_11
				_ = arr_val_arrayMap6
				arr_go_arrayMap6 := arr_val_arrayMap6
				_ = arr_go_arrayMap6
				res_go_arrayMap6 := make([]string, len(arr_go_arrayMap6))
				for i_arrayMap6, v_arrayMap6 := range arr_go_arrayMap6 {
					res_go_arrayMap6[i_arrayMap6] = arrayIntrinsic_arg_10(v_arrayMap6)
				}
				return res_go_arrayMap6
			}()))
			_ = arrayEq_arg_12
			arrayEq_arg_13 := []string{"new", "old", "first"}
			_ = arrayEq_arg_13
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_12
				arrayEq_rightValue := arrayEq_arg_13
				arrayEq_left_14 := arrayEq_leftValue
				_ = arrayEq_left_14
				arrayEq_right_14 := arrayEq_rightValue
				_ = arrayEq_right_14
				return slices.Equal(arrayEq_left_14, arrayEq_right_14)
				return true
			}() {
				__t14 = "persistent input"
				goto end_branch_14
			}
		}
		{
			__t14 = "Fail: persistent input"
		}
	end_branch_14:
		_dollar___unused_2_9 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(__t14), gopurs_runtime.Value{})
		_ = _dollar___unused_2_9
		_dollar___unused_3_15 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("constant record updates", 23), gopurs_runtime.Value{})
		_ = _dollar___unused_3_15
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_updateContext(value_0 int64) GRec_Main_2573906630 {
	return func() GRec_Main_2573906630 {
		clone := UnboxRec_Main_2573906630(Get_Main_defaultContext())
		clone.P_tcoIdent = true
		clone.P_options = GRec_Main_855218678{true}
		clone.P_bound = value_0
		return clone
	}()
}

func Call_Main_check(name_0 string, condition_1 bool) gopurs_runtime.Value {
	var __t0 string
	{
		if condition_1 {
			__t0 = name_0
			goto end_branch_0
		}
	}
	{
		__t0 = gopurs_runtime.ConcatString("Fail: ", name_0)
	}
end_branch_0:
	return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(__t0))
}

func UnboxRec_Main_2573906630(orig gopurs_runtime.Value) GRec_Main_2573906630 {
	_ = orig
	clone := struct {
		P_bound   int64
		P_depth   int64
		P_options struct {
			P_isTail bool
		}
		P_tcoIdent bool
	}{}
	clone.P_bound = gopurs_runtime.RecordGet(orig, "bound").IntVal
	clone.P_depth = gopurs_runtime.RecordGet(orig, "depth").IntVal
	clone.P_options = func() struct {
		P_isTail bool
	} {
		orig := gopurs_runtime.RecordGet(orig, "options")
		_ = orig
		clone := struct {
			P_isTail bool
		}{}
		if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
			recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
			if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "isTail" {
				clone.P_isTail = (recordProjection_data.V0.IntVal) != (0)
				return clone
			}
		}
		clone.P_isTail = (gopurs_runtime.RecordGet(orig, "isTail").IntVal) != (0)
		return clone
	}()
	clone.P_tcoIdent = (gopurs_runtime.RecordGet(orig, "tcoIdent").IntVal) != (0)
	return clone
}

func UnboxRec_Main_679682570(orig gopurs_runtime.Value) GRec_Main_679682570 {
	_ = orig
	clone := struct {
		P_key  int64
		P_name string
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "key" && recordProjection_keys.K1 == "name" {
			clone.P_key = recordProjection_value0.IntVal
			clone.P_name = recordProjection_value1.StrVal()
			return clone
		}
	}
	clone.P_key = gopurs_runtime.RecordGet(orig, "key").IntVal
	clone.P_name = gopurs_runtime.RecordGet(orig, "name").StrVal()
	return clone
}

func BoxRec_Main_2573906630(orig GRec_Main_2573906630) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("bound", "depth", "options", "tcoIdent", gopurs_runtime.Int(orig.P_bound), gopurs_runtime.Int(orig.P_depth), func() gopurs_runtime.Value {
		orig := orig.P_options
		_ = orig
		return gopurs_runtime.RecordDict1("isTail", gopurs_runtime.Bool(orig.P_isTail))
	}(), gopurs_runtime.Bool(orig.P_tcoIdent))
}

func BoxRec_Main_679682570(orig GRec_Main_679682570) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("key", "name", gopurs_runtime.Int(orig.P_key), gopurs_runtime.Str(orig.P_name))
}
