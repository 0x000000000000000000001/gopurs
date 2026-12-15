package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
	unsafe "unsafe"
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

var cache_Main_eqArray gopurs_runtime.Value
var once_Main_eqArray sync.Once

func Get_Main_eqArray() gopurs_runtime.Value {
	once_Main_eqArray.Do(func() {
		cache_Main_eqArray = Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})
	})
	return cache_Main_eqArray
}

var cache_Main_sortEntries gopurs_runtime.Value
var once_Main_sortEntries sync.Once

func Get_Main_sortEntries() gopurs_runtime.Value {
	once_Main_sortEntries.Do(func() {
		cache_Main_sortEntries = func() gopurs_runtime.Value {
			__native_fn_1 := func(x_0 GRec_Main_679682570, y_1 GRec_Main_679682570) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 int64, ordCmp_y_0 int64) uint32 {
					if (ordCmp_x_0) < (ordCmp_y_0) {
						return uint32(1527465420)
					}
					if (ordCmp_x_0) == (ordCmp_y_0) {
						return uint32(902936544)
					}
					return uint32(380165415)
				}(x_0.P_key, y_1.P_key)), UnsafePtr: nil}
			}
			return gopurs_runtime.Apply(Get_Data_Array_sortBy__485191994(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return __native_fn_1(UnboxRec_Main_679682570(x_0), UnboxRec_Main_679682570(y_1))
			}), __native_fn_1))
		}()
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
		var __t6 string
		{
			arrayIntrinsic_arg_1 := func(v_0 GRec_Main_679682570) string {
				return v_0.P_name
			}
			_ = arrayIntrinsic_arg_1
			arrayIntrinsic_arg_3 := func(_in []GRec_Main_679682570) []GRec_Main_679682570 {
				_src := _in
				_out := make([]struct {
					P_key  int64
					P_name string
				}, len(_src))
				copy(_out, _src)
				if len(_out) >= 2 {
					_ms_le := func(sortBy_a_2 GRec_Main_679682570, sortBy_b_2 GRec_Main_679682570) bool {
						_ = sortBy_a_2
						_ = sortBy_b_2
						return (sortBy_a_2.P_key) <= (sortBy_b_2.P_key)
					}
					_ = _ms_le
					_ms_n := len(_out)
					if _ms_n <= 24 {
						for _ms_i := 1; _ms_i < _ms_n; _ms_i++ {
							_ms_v := _out[_ms_i]
							_ms_j := _ms_i - 1
							for _ms_j >= 0 && !_ms_le(_out[_ms_j], _ms_v) {
								_out[_ms_j+1] = _out[_ms_j]
								_ms_j--
							}
							_out[_ms_j+1] = _ms_v
						}
					} else {
						_ms_buf := make([]struct {
							P_key  int64
							P_name string
						}, _ms_n)
						_ = _ms_buf
						for _ms_st := 0; _ms_st < _ms_n; _ms_st += 24 {
							_ms_en := _ms_st + 24
							if _ms_en > _ms_n {
								_ms_en = _ms_n
							}
							for _ms_i := _ms_st + 1; _ms_i < _ms_en; _ms_i++ {
								_ms_v := _out[_ms_i]
								_ms_j := _ms_i - 1
								for _ms_j >= _ms_st && !_ms_le(_out[_ms_j], _ms_v) {
									_out[_ms_j+1] = _out[_ms_j]
									_ms_j--
								}
								_out[_ms_j+1] = _ms_v
							}
						}
						_ms_src, _ms_dst := _out, _ms_buf
						for _ms_w := 24; _ms_w < _ms_n; _ms_w <<= 1 {
							for _ms_l := 0; _ms_l < _ms_n; _ms_l += _ms_w << 1 {
								_ms_m := _ms_l + _ms_w
								if _ms_m >= _ms_n {
									copy(_ms_dst[_ms_l:_ms_n], _ms_src[_ms_l:_ms_n])
									break
								}
								_ms_r := _ms_m + _ms_w
								if _ms_r > _ms_n {
									_ms_r = _ms_n
								}
								if _ms_le(_ms_src[_ms_m-1], _ms_src[_ms_m]) {
									copy(_ms_dst[_ms_l:_ms_r], _ms_src[_ms_l:_ms_r])
									continue
								}
								_ms_i, _ms_j, _ms_k := _ms_l, _ms_m, _ms_l
								for _ms_i < _ms_m && _ms_j < _ms_r {
									if _ms_le(_ms_src[_ms_i], _ms_src[_ms_j]) {
										_ms_dst[_ms_k] = _ms_src[_ms_i]
										_ms_i++
									} else {
										_ms_dst[_ms_k] = _ms_src[_ms_j]
										_ms_j++
									}
									_ms_k++
								}
								if _ms_i < _ms_m {
									copy(_ms_dst[_ms_k:_ms_r], _ms_src[_ms_i:_ms_m])
								} else if _ms_j < _ms_r {
									copy(_ms_dst[_ms_k:_ms_r], _ms_src[_ms_j:_ms_r])
								}
							}
							_ms_src, _ms_dst = _ms_dst, _ms_src
						}
						if &_ms_src[0] != &_out[0] {
							copy(_out, _ms_src)
						}
					}
				}
				return _out
			}([]struct {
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
			}{int64(1), "first"}})
			_ = arrayIntrinsic_arg_3
			arrayEq_arg_4 := func() []string {
				arr_val_arrayMap3 := arrayIntrinsic_arg_3
				_ = arr_val_arrayMap3
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]string, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					res_go_arrayMap3[i_arrayMap3] = arrayIntrinsic_arg_1(v_arrayMap3)
				}
				return res_go_arrayMap3
			}()
			_ = arrayEq_arg_4
			arrayEq_arg_5 := []string{"first", "new", "old"}
			_ = arrayEq_arg_5
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_4
				arrayEq_rightValue := arrayEq_arg_5
				arrayEq_left_6 := arrayEq_leftValue
				_ = arrayEq_left_6
				arrayEq_right_6 := arrayEq_rightValue
				_ = arrayEq_right_6
				return slices.Equal(arrayEq_left_6, arrayEq_right_6)
				return true
			}() {
				__t6 = "stable duplicate keys"
				goto end_branch_6
			}
		}
		{
			__t6 = "Fail: stable duplicate keys"
		}
	end_branch_6:
		__ffi_effect_arg_7 := __t6
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_7)
		var __t13 string
		{
			arrayIntrinsic_arg_9 := func(v_2 GRec_Main_679682570) string {
				return v_2.P_name
			}
			_ = arrayIntrinsic_arg_9
			arrayIntrinsic_arg_10 := []struct {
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
			_ = arrayIntrinsic_arg_10
			arrayEq_arg_11 := func() []string {
				arr_val_arrayMap4 := arrayIntrinsic_arg_10
				_ = arr_val_arrayMap4
				arr_go_arrayMap4 := arr_val_arrayMap4
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					res_go_arrayMap4[i_arrayMap4] = arrayIntrinsic_arg_9(v_arrayMap4)
				}
				return res_go_arrayMap4
			}()
			_ = arrayEq_arg_11
			arrayEq_arg_12 := []string{"new", "old", "first"}
			_ = arrayEq_arg_12
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_11
				arrayEq_rightValue := arrayEq_arg_12
				arrayEq_left_13 := arrayEq_leftValue
				_ = arrayEq_left_13
				arrayEq_right_13 := arrayEq_rightValue
				_ = arrayEq_right_13
				return slices.Equal(arrayEq_left_13, arrayEq_right_13)
				return true
			}() {
				__t13 = "persistent input"
				goto end_branch_13
			}
		}
		{
			__t13 = "Fail: persistent input"
		}
	end_branch_13:
		__ffi_effect_arg_14 := __t13
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := "constant record updates"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
		__ffi_effect_arg_18 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_18)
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

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("bound", "depth", "options", "tcoIdent")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("key", "name")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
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
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "key" && recordProjection_keys.K1 == "name") {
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
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_bound), gopurs_runtime.Int(orig.P_depth), func() gopurs_runtime.Value {
		orig := orig.P_options
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Bool(orig.P_isTail))
	}(), gopurs_runtime.Bool(orig.P_tcoIdent))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys4("bound", "depth", "options", "tcoIdent")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("isTail")
