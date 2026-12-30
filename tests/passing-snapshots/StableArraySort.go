package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
)

type GRec_Main_679682570 = struct {
	P_key  int64
	P_name string
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __t5 string
		{
			arrayEq_arg_3 := func() []string {
				arr_val_arrayMap3 := func(_in []GRec_Main_679682570) []GRec_Main_679682570 {
					_src := _in
					_out := make([]struct {
						P_key  int64
						P_name string
					}, len(_src))
					copy(_out, _src)
					if len(_out) >= 2 {
						_ms_le := func(sortBy_a_1 GRec_Main_679682570, sortBy_b_1 GRec_Main_679682570) bool {
							_ = sortBy_a_1
							_ = sortBy_b_1
							return (sortBy_a_1.P_key) <= (sortBy_b_1.P_key)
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
				_ = arr_val_arrayMap3
				arr_go_arrayMap3 := arr_val_arrayMap3
				_ = arr_go_arrayMap3
				res_go_arrayMap3 := make([]string, len(arr_go_arrayMap3))
				for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
					_ = v_arrayMap3
					res_go_arrayMap3[i_arrayMap3] = v_arrayMap3.P_name
				}
				return res_go_arrayMap3
			}()
			_ = arrayEq_arg_3
			arrayEq_arg_4 := []string{"first", "new", "old"}
			_ = arrayEq_arg_4
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_3
				arrayEq_rightValue := arrayEq_arg_4
				arrayEq_left_5 := arrayEq_leftValue
				_ = arrayEq_left_5
				arrayEq_right_5 := arrayEq_rightValue
				_ = arrayEq_right_5
				return slices.Equal(arrayEq_left_5, arrayEq_right_5)
				return true
			}() {
				__t5 = "stable duplicate keys"
				goto end_branch_5
			}
		}
		{
			__t5 = "Fail: stable duplicate keys"
		}
	end_branch_5:
		__ffi_effect_arg_6 := __t5
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_6)
		var __t11 string
		{
			arrayEq_arg_9 := func() []string {
				arr_val_arrayMap4 := []struct {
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
				_ = arr_val_arrayMap4
				arr_go_arrayMap4 := arr_val_arrayMap4
				_ = arr_go_arrayMap4
				res_go_arrayMap4 := make([]string, len(arr_go_arrayMap4))
				for i_arrayMap4, v_arrayMap4 := range arr_go_arrayMap4 {
					_ = v_arrayMap4
					res_go_arrayMap4[i_arrayMap4] = v_arrayMap4.P_name
				}
				return res_go_arrayMap4
			}()
			_ = arrayEq_arg_9
			arrayEq_arg_10 := []string{"new", "old", "first"}
			_ = arrayEq_arg_10
			if func() bool {
				arrayEq_leftValue := arrayEq_arg_9
				arrayEq_rightValue := arrayEq_arg_10
				arrayEq_left_11 := arrayEq_leftValue
				_ = arrayEq_left_11
				arrayEq_right_11 := arrayEq_rightValue
				_ = arrayEq_right_11
				return slices.Equal(arrayEq_left_11, arrayEq_right_11)
				return true
			}() {
				__t11 = "persistent input"
				goto end_branch_11
			}
		}
		{
			__t11 = "Fail: persistent input"
		}
	end_branch_11:
		__ffi_effect_arg_12 := __t11
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_12)
		__ffi_effect_arg_14 := "constant record updates"
		_ = Effect_Console_Log_runEffectWorker(__ffi_effect_arg_14)
		__ffi_effect_arg_16 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_16)
	})
}
