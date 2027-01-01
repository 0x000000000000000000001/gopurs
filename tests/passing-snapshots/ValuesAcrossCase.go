package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	slices "slices"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_A gopurs_runtime.Value
var once_Main_A sync.Once

func Get_Main_A() gopurs_runtime.Value {
	once_Main_A.Do(func() {
		cache_Main_A = gopurs_runtime.Value{Type: 9, IntVal: 4219254943}
	})
	return cache_Main_A
}

var cache_Main_B gopurs_runtime.Value
var once_Main_B sync.Once

func Get_Main_B() gopurs_runtime.Value {
	once_Main_B.Do(func() {
		cache_Main_B = gopurs_runtime.Value{Type: 9, IntVal: 4250879068}
	})
	return cache_Main_B
}

var cache_Main_C gopurs_runtime.Value
var once_Main_C sync.Once

func Get_Main_C() gopurs_runtime.Value {
	once_Main_C.Do(func() {
		cache_Main_C = gopurs_runtime.Value{Type: 9, IntVal: 2167983901}
	})
	return cache_Main_C
}

//go:noinline
func Get_Main_Word() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer((&Constructor_Main_Word{1, value0.IntVal, value1.StrVal()}))}
		})
	})
}

var cache_Main_Queued gopurs_runtime.Value
var once_Main_Queued sync.Once

func Get_Main_Queued() gopurs_runtime.Value {
	once_Main_Queued.Do(func() {
		cache_Main_Queued = gopurs_runtime.Value{Type: 9, IntVal: 650597643}
	})
	return cache_Main_Queued
}

var cache_Main_Running gopurs_runtime.Value
var once_Main_Running sync.Once

func Get_Main_Running() gopurs_runtime.Value {
	once_Main_Running.Do(func() {
		cache_Main_Running = gopurs_runtime.Value{Type: 9, IntVal: 1757268217}
	})
	return cache_Main_Running
}

var cache_Main_Finished gopurs_runtime.Value
var once_Main_Finished sync.Once

func Get_Main_Finished() gopurs_runtime.Value {
	once_Main_Finished.Do(func() {
		cache_Main_Finished = gopurs_runtime.Value{Type: 9, IntVal: 100243212}
	})
	return cache_Main_Finished
}

func Get_Main_Failed() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 270449853, UnsafePtr: unsafe.Pointer((&Constructor_Main_Failed{1, value0.StrVal()}))}
	})
}

func Get_Main_Lit() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, value0.IntVal}))}
	})
}

func Get_Main_Str() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2744283915, UnsafePtr: unsafe.Pointer((&Constructor_Main_Str{1, value0.StrVal()}))}
	})
}

func Get_Main_Neg() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3928657266, UnsafePtr: unsafe.Pointer((&Constructor_Main_Neg{1, value0}))}
	})
}

//go:noinline
func Get_Main_Add() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2482880799, UnsafePtr: unsafe.Pointer((&Constructor_Main_Add{1, value0, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Pair() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair{1, value0, value1}))}
		})
	})
}

func Get_Main_word() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(s_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_fv := Call_Main_word(s_0_box.StrVal())
			switch _fv.V2 {
			case 2768108848:
				return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer(&Constructor_Main_Word{Rc: 1, V0: _fv.V0, V1: _fv.V1})}
			default:
				return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
			}
		}()
	})
}

func Get_Main_chooseWithFallback() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(token_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_fv := Call_Main_chooseWithFallback(func() struct {
				V0 int64
				V1 string
				V2 uint32
			} { _fv := token_0_box; switch _fv.IntVal {
			case 2768108848:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_Word)(_fv.UnsafePtr)
					return struct {
						V0 int64
						V1 string
						V2 uint32
					}{V0: _fc.V0, V1: _fc.V1, V2: uint32(2768108848)}
				}
			}; return struct {
				V0 int64
				V1 string
				V2 uint32
			}{V2: uint32(_fv.IntVal)} }(), s_1_box.StrVal())
			switch _fv.V2 {
			case 2768108848:
				return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer(&Constructor_Main_Word{Rc: 1, V0: _fv.V0, V1: _fv.V1})}
			default:
				return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
			}
		}()
	})
}

func Get_Main_expect() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expected_0_box gopurs_runtime.Value, found_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_expect(expected_0_box.StrVal(), found_1_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_errors() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expected_0_box gopurs_runtime.Value, found_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_errors(expected_0_box.StrVal(), found_1_box.StrVal()))
	})
}

func Get_Main_validateJob() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_validateJob(name_0_box.StrVal(), func() struct {
				V0 string
				V1 uint32
			} { _fv := status_1_box; switch _fv.IntVal {
			case 270449853:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_Failed)(_fv.UnsafePtr)
					return struct {
						V0 string
						V1 uint32
					}{V0: _fc.V0, V1: uint32(270449853)}
				}
			}; return struct {
				V0 string
				V1 uint32
			}{V1: uint32(_fv.IntVal)} }())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_validateJobNamed() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_validateJobNamed(name_0_box.StrVal(), func() struct {
				V0 string
				V1 uint32
			} { _fv := status_1_box; switch _fv.IntVal {
			case 270449853:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_Failed)(_fv.UnsafePtr)
					return struct {
						V0 string
						V1 uint32
					}{V0: _fc.V0, V1: uint32(270449853)}
				}
			}; return struct {
				V0 string
				V1 uint32
			}{V1: uint32(_fv.IntVal)} }())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V1})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_collectJobErrors() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.StringArray(Call_Main_collectJobErrors(name_0_box.StrVal(), func() struct {
			V0 string
			V1 uint32
		} { _fv := status_1_box; switch _fv.IntVal {
		case 270449853:
			if _fv.UnsafePtr != nil {
				_fc := (*Constructor_Main_Failed)(_fv.UnsafePtr)
				return struct {
					V0 string
					V1 uint32
				}{V0: _fc.V0, V1: uint32(270449853)}
			}
		}; return struct {
			V0 string
			V1 uint32
		}{V1: uint32(_fv.IntVal)} }()))
	})
}

func Get_Main_expectNum() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(n_0_box gopurs_runtime.Value, tag_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_expectNum(n_0_box.FloatVal(), tag_1_box.StrVal())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Float(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_chooseAcrossBoxedSwitch() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(expr_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_fv := Call_Main_chooseAcrossBoxedSwitch(expr_0_box, s_1_box.StrVal())
			switch _fv.V2 {
			case 2768108848:
				return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer(&Constructor_Main_Word{Rc: 1, V0: _fv.V0, V1: _fv.V1})}
			default:
				return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
			}
		}()
	})
}

func Get_Main_validateNestedAndBraces() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(name_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value, expr_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_validateNestedAndBraces(name_0_box.StrVal(), func() struct {
				V0 string
				V1 uint32
			} { _fv := status_1_box; switch _fv.IntVal {
			case 270449853:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_Failed)(_fv.UnsafePtr)
					return struct {
						V0 string
						V1 uint32
					}{V0: _fc.V0, V1: uint32(270449853)}
				}
			}; return struct {
				V0 string
				V1 uint32
			}{V1: uint32(_fv.IntVal)} }(), expr_2_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Float(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Str(_v.V0)})}
		}()
	})
}

func Get_Main_siblingCaseArms() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(status_0_box gopurs_runtime.Value, a_1_box gopurs_runtime.Value, b_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_fv := Call_Main_siblingCaseArms(func() struct {
				V0 string
				V1 uint32
			} { _fv := status_0_box; switch _fv.IntVal {
			case 270449853:
				if _fv.UnsafePtr != nil {
					_fc := (*Constructor_Main_Failed)(_fv.UnsafePtr)
					return struct {
						V0 string
						V1 uint32
					}{V0: _fc.V0, V1: uint32(270449853)}
				}
			}; return struct {
				V0 string
				V1 uint32
			}{V1: uint32(_fv.IntVal)} }(), a_1_box.StrVal(), b_2_box.StrVal())
			switch _fv.V2 {
			case 2768108848:
				return gopurs_runtime.Value{Type: 9, IntVal: 2768108848, UnsafePtr: unsafe.Pointer(&Constructor_Main_Word{Rc: 1, V0: _fv.V0, V1: _fv.V1})}
			default:
				return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
			}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		var __local_var_0_1__mr_0 int64
		var __local_var_0_1__mr_1 string
		var __local_var_0_1__mr_2 uint32
		__local_var_0_1__mr_0, __local_var_0_1__mr_1, __local_var_0_1__mr_2 = Call_Main_chooseWithFallback___gopurs_mret(struct {
			V0 int64
			V1 string
			V2 uint32
		}{int64(1), "old", uint32(2768108848)}, "new")
		_unused4_1_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_0_1__mr_2) == (uint32(2768108848))) && (((__local_var_0_1__mr_0) == (int64(0))) && ((__local_var_0_1__mr_1) == ("new")))), gopurs_runtime.Value{})
		_ = _unused4_1_2
		var __t_tag_4 struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		} = Call_Main_validateJob("report", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)})
		_ = __t_tag_4
		_unused11_2_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(__t_tag_4.V2), gopurs_runtime.Value{})
		_ = _unused11_2_3
		var __local_var_3_6__mr_0 string
		var __local_var_3_6__mr_2 bool
		__local_var_3_6__mr_0, _, __local_var_3_6__mr_2 = Call_Main_validateJob___gopurs_mret("wrong-name", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)})
		_unused18_3_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_3_6__mr_2)) && ((__local_var_3_6__mr_0) == ("Expected report, found wrong-name"))), gopurs_runtime.Value{})
		_ = _unused18_3_5
		var __local_var_4_8__mr_0 string
		var __local_var_4_8__mr_2 bool
		__local_var_4_8__mr_0, _, __local_var_4_8__mr_2 = Call_Main_validateJob___gopurs_mret("report", struct {
			V0 string
			V1 uint32
		}{"", uint32(1757268217)})
		_unused25_4_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_4_8__mr_2)) && ((__local_var_4_8__mr_0) == ("Expected finished, found running"))), gopurs_runtime.Value{})
		_ = _unused25_4_7
		var __t_tag_10 struct {
			V0 string
			V1 gopurs_runtime.Value
			V2 bool
		} = Call_Main_validateJobNamed("report", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)})
		_ = __t_tag_10
		_unused32_5_9 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(__t_tag_10.V2), gopurs_runtime.Value{})
		_ = _unused32_5_9
		var __local_var_6_12__mr_0 string
		var __local_var_6_12__mr_2 bool
		__local_var_6_12__mr_0, _, __local_var_6_12__mr_2 = Call_Main_validateJobNamed___gopurs_mret("wrong-name", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)})
		_unused39_6_11 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_6_12__mr_2)) && ((__local_var_6_12__mr_0) == ("Expected report, found wrong-name"))), gopurs_runtime.Value{})
		_ = _unused39_6_11
		var __local_var_7_14__mr_0 string
		var __local_var_7_14__mr_2 bool
		__local_var_7_14__mr_0, _, __local_var_7_14__mr_2 = Call_Main_validateJobNamed___gopurs_mret("report", struct {
			V0 string
			V1 uint32
		}{"", uint32(1757268217)})
		_unused46_7_13 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_7_14__mr_2)) && ((__local_var_7_14__mr_0) == ("Expected finished, found running"))), gopurs_runtime.Value{})
		_ = _unused46_7_13
		arrayEq_arg_16 := Call_Main_collectJobErrors("report", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)})
		_ = arrayEq_arg_16
		arrayEq_arg_17 := []string{}
		_ = arrayEq_arg_17
		_unused52_8_15 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_16
			arrayEq_rightValue := arrayEq_arg_17
			arrayEq_left_18 := arrayEq_leftValue
			_ = arrayEq_left_18
			arrayEq_right_18 := arrayEq_rightValue
			_ = arrayEq_right_18
			return slices.Equal(arrayEq_left_18, arrayEq_right_18)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused52_8_15
		arrayEq_arg_19 := Call_Main_collectJobErrors("wrong-name", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)})
		_ = arrayEq_arg_19
		arrayEq_arg_20 := []string{"Expected report, found wrong-name"}
		_ = arrayEq_arg_20
		_unused58_9_18 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_19
			arrayEq_rightValue := arrayEq_arg_20
			arrayEq_left_21 := arrayEq_leftValue
			_ = arrayEq_left_21
			arrayEq_right_21 := arrayEq_rightValue
			_ = arrayEq_right_21
			return slices.Equal(arrayEq_left_21, arrayEq_right_21)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused58_9_18
		arrayEq_arg_22 := Call_Main_collectJobErrors("wrong-name", struct {
			V0 string
			V1 uint32
		}{"", uint32(1757268217)})
		_ = arrayEq_arg_22
		arrayEq_arg_23 := []string{"Expected report, found wrong-name", "Expected finished, found running"}
		_ = arrayEq_arg_23
		_unused64_10_21 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(func() bool {
			arrayEq_leftValue := arrayEq_arg_22
			arrayEq_rightValue := arrayEq_arg_23
			arrayEq_left_24 := arrayEq_leftValue
			_ = arrayEq_left_24
			arrayEq_right_24 := arrayEq_rightValue
			_ = arrayEq_right_24
			return slices.Equal(arrayEq_left_24, arrayEq_right_24)
			return true
		}()), gopurs_runtime.Value{})
		_ = _unused64_10_21
		var __local_var_11_25__mr_0 int64
		var __local_var_11_25__mr_1 string
		var __local_var_11_25__mr_2 uint32
		__local_var_11_25__mr_0, __local_var_11_25__mr_1, __local_var_11_25__mr_2 = Call_Main_chooseAcrossBoxedSwitch___gopurs_mret(gopurs_runtime.Value{Type: 9, IntVal: 2482880799, UnsafePtr: unsafe.Pointer((&Constructor_Main_Add{1, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(1)}))}, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(2)}))}}))}, "boxed")
		_unused69_11_24 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_11_25__mr_2) == (uint32(2768108848))) && (((__local_var_11_25__mr_0) == (int64(0))) && ((__local_var_11_25__mr_1) == ("boxed")))), gopurs_runtime.Value{})
		_ = _unused69_11_24
		var __local_var_12_27__mr_0 int64
		var __local_var_12_27__mr_1 string
		var __local_var_12_27__mr_2 uint32
		__local_var_12_27__mr_0, __local_var_12_27__mr_1, __local_var_12_27__mr_2 = Call_Main_chooseAcrossBoxedSwitch___gopurs_mret(gopurs_runtime.Value{Type: 9, IntVal: 893478516, UnsafePtr: unsafe.Pointer((&Constructor_Main_Pair{1, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(1)}))}, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(2)}))}}))}, "pair-fallback")
		_unused74_12_26 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_12_27__mr_2) == (uint32(2768108848))) && (((__local_var_12_27__mr_0) == (int64(0))) && ((__local_var_12_27__mr_1) == ("pair-fallback")))), gopurs_runtime.Value{})
		_ = _unused74_12_26
		var __local_var_13_29__mr_1 float64
		var __local_var_13_29__mr_2 bool
		_, __local_var_13_29__mr_1, __local_var_13_29__mr_2 = Call_Main_validateNestedAndBraces___gopurs_mret("ok", struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)}, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(1)}))})
		var __t30 bool
		{
			if !(__local_var_13_29__mr_2) {
				__t30 = false
				goto end_branch_30
			}
		}
		{
			__t30 = (__local_var_13_29__mr_2) && ((__local_var_13_29__mr_1) == (13.0))
		}
	end_branch_30:
		_unused81_13_28 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(__t30), gopurs_runtime.Value{})
		_ = _unused81_13_28
		var __local_var_14_32__mr_0 string
		var __local_var_14_32__mr_2 bool
		__local_var_14_32__mr_0, _, __local_var_14_32__mr_2 = Call_Main_validateNestedAndBraces___gopurs_mret("ok", struct {
			V0 string
			V1 uint32
		}{"", uint32(1757268217)}, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(1)}))})
		_unused88_14_31 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_14_32__mr_2)) && ((__local_var_14_32__mr_0) == ("tag:}"))), gopurs_runtime.Value{})
		_ = _unused88_14_31
		var __local_var_15_34__mr_0 string
		var __local_var_15_34__mr_2 bool
		__local_var_15_34__mr_0, _, __local_var_15_34__mr_2 = Call_Main_validateNestedAndBraces___gopurs_mret("nope", struct {
			V0 string
			V1 uint32
		}{"", uint32(650597643)}, gopurs_runtime.Value{Type: 9, IntVal: 3166555375, UnsafePtr: unsafe.Pointer((&Constructor_Main_Lit{1, int64(1)}))})
		_unused95_15_33 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_15_34__mr_2)) && ((__local_var_15_34__mr_0) == ("bad:nope|{"))), gopurs_runtime.Value{})
		_ = _unused95_15_33
		var __local_var_16_36__mr_0 string
		var __local_var_16_36__mr_2 bool
		__local_var_16_36__mr_0, _, __local_var_16_36__mr_2 = Call_Main_validateNestedAndBraces___gopurs_mret("nope", struct {
			V0 string
			V1 uint32
		}{"f", uint32(270449853)}, gopurs_runtime.Value{Type: 9, IntVal: 2744283915, UnsafePtr: unsafe.Pointer((&Constructor_Main_Str{1, "}"}))})
		_unused102_16_35 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((!(__local_var_16_36__mr_2)) && ((__local_var_16_36__mr_0) == ("bad:nope|}"))), gopurs_runtime.Value{})
		_ = _unused102_16_35
		var __local_var_17_38__mr_0 int64
		var __local_var_17_38__mr_1 string
		var __local_var_17_38__mr_2 uint32
		__local_var_17_38__mr_0, __local_var_17_38__mr_1, __local_var_17_38__mr_2 = Call_Main_siblingCaseArms___gopurs_mret(struct {
			V0 string
			V1 uint32
		}{"", uint32(650597643)}, "q", "r")
		_unused107_17_37 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_17_38__mr_2) == (uint32(2768108848))) && (((__local_var_17_38__mr_0) == (int64(0))) && ((__local_var_17_38__mr_1) == ("q")))), gopurs_runtime.Value{})
		_ = _unused107_17_37
		var __local_var_18_40__mr_0 int64
		var __local_var_18_40__mr_1 string
		var __local_var_18_40__mr_2 uint32
		__local_var_18_40__mr_0, __local_var_18_40__mr_1, __local_var_18_40__mr_2 = Call_Main_siblingCaseArms___gopurs_mret(struct {
			V0 string
			V1 uint32
		}{"", uint32(1757268217)}, "q", "r")
		_unused112_18_39 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_18_40__mr_2) == (uint32(2768108848))) && (((__local_var_18_40__mr_0) == (int64(0))) && ((__local_var_18_40__mr_1) == ("r")))), gopurs_runtime.Value{})
		_ = _unused112_18_39
		var __local_var_19_42__mr_0 int64
		var __local_var_19_42__mr_1 string
		var __local_var_19_42__mr_2 uint32
		__local_var_19_42__mr_0, __local_var_19_42__mr_1, __local_var_19_42__mr_2 = Call_Main_siblingCaseArms___gopurs_mret(struct {
			V0 string
			V1 uint32
		}{"", uint32(100243212)}, "q", "r")
		_unused117_19_41 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_19_42__mr_2) == (uint32(2768108848))) && (((__local_var_19_42__mr_0) == (int64(0))) && ((__local_var_19_42__mr_1) == ("q:r")))), gopurs_runtime.Value{})
		_ = _unused117_19_41
		var __local_var_20_43__mr_0 int64
		var __local_var_20_43__mr_1 string
		var __local_var_20_43__mr_2 uint32
		__local_var_20_43__mr_0, __local_var_20_43__mr_1, __local_var_20_43__mr_2 = Call_Main_siblingCaseArms___gopurs_mret(struct {
			V0 string
			V1 uint32
		}{"boom", uint32(270449853)}, "q", "r")
		return gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(((__local_var_20_43__mr_2) == (uint32(2768108848))) && (((__local_var_20_43__mr_0) == (int64(0))) && ((__local_var_20_43__mr_1) == ("boom")))), gopurs_runtime.Value{})
	})
}

type Constructor_Main_A struct {
	Rc uint32
}

type Constructor_Main_B struct {
	Rc uint32
}

type Constructor_Main_C struct {
	Rc uint32
}

type Constructor_Main_Word struct {
	Rc uint32
	V0 int64
	V1 string
}

type Constructor_Main_Queued struct {
	Rc uint32
}

type Constructor_Main_Running struct {
	Rc uint32
}

type Constructor_Main_Finished struct {
	Rc uint32
}

type Constructor_Main_Failed struct {
	Rc uint32
	V0 string
}

type Constructor_Main_Lit struct {
	Rc uint32
	V0 int64
}

type Constructor_Main_Str struct {
	Rc uint32
	V0 string
}

type Constructor_Main_Neg struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

type Constructor_Main_Add struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

type Constructor_Main_Pair struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

func Call_Main_word___gopurs_mret(s_0 string) (int64, string, uint32) {
	__mr_v_0 := int64(0)
	_ = __mr_v_0
	__mr_v_1 := uint32(2768108848)
	_ = __mr_v_1
	return __mr_v_0, s_0, __mr_v_1
}

func Call_Main_word(s_0 string) struct {
	V0 int64
	V1 string
	V2 uint32
} {
	var __mr_w_0 int64
	var __mr_w_1 string
	var __mr_w_2 uint32
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_word___gopurs_mret(s_0)
	return struct {
		V0 int64
		V1 string
		V2 uint32
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_chooseWithFallback___gopurs_mret(token_0 struct {
	V0 int64
	V1 string
	V2 uint32
}, s_1 string) (int64, string, uint32) {
	var fallback_2_0__mr_0 int64
	var fallback_2_0__mr_1 string
	var fallback_2_0__mr_2 uint32
	fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2 = Call_Main_word___gopurs_mret(s_1)
	switch uint32(token_0.V2) {
	case 4219254943:
		__mr_v_0 := uint32(4219254943)
		_ = __mr_v_0
		return int64(0), "", __mr_v_0
	case 4250879068:
		__mr_v_1 := uint32(4250879068)
		_ = __mr_v_1
		return int64(0), "", __mr_v_1
	case 2167983901:
		__mr_v_2 := uint32(2167983901)
		_ = __mr_v_2
		return int64(0), "", __mr_v_2
	}
	{
		return fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2
	}
}

func Call_Main_chooseWithFallback(token_0 struct {
	V0 int64
	V1 string
	V2 uint32
}, s_1 string) struct {
	V0 int64
	V1 string
	V2 uint32
} {
	var __mr_w_0 int64
	var __mr_w_1 string
	var __mr_w_2 uint32
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_chooseWithFallback___gopurs_mret(token_0, s_1)
	return struct {
		V0 int64
		V1 string
		V2 uint32
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_expect___gopurs_mret(expected_0 string, found_1 string) (string, gopurs_runtime.Value, bool) {
	{
		if (expected_0) == (found_1) {
			__mr_v_0 := Get_Data_Unit_unit()
			_ = __mr_v_0
			return "", __mr_v_0, true
		}
	}
	{
		__mr_v_1 := gopurs_runtime.ConcatString4("Expected ", expected_0, ", found ", found_1)
		_ = __mr_v_1
		__mr_v_2 := gopurs_runtime.Value{}
		_ = __mr_v_2
		return __mr_v_1, __mr_v_2, false
	}
}

func Call_Main_expect(expected_0 string, found_1 string) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	var __mr_w_0 string
	var __mr_w_1 gopurs_runtime.Value
	var __mr_w_2 bool
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_expect___gopurs_mret(expected_0, found_1)
	return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_errors(expected_0 string, found_1 string) []string {
	{
		if (expected_0) == (found_1) {
			return []string{}
		}
	}
	{
		return []string{gopurs_runtime.ConcatString4("Expected ", expected_0, ", found ", found_1)}
	}
}

func Call_Main_validateJob___gopurs_mret(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}) (string, gopurs_runtime.Value, bool) {
	var __local_var_2_0__mr_0 string
	var __local_var_2_0__mr_1 gopurs_runtime.Value
	var __local_var_2_0__mr_2 bool
	__local_var_2_0__mr_0, __local_var_2_0__mr_1, __local_var_2_0__mr_2 = Call_Main_expect___gopurs_mret("report", name_0)
	var __t2 string
	switch uint32(status_1.V1) {
	case 650597643:
		__t2 = "queued"
		goto end_branch_2
	case 1757268217:
		__t2 = "running"
		goto end_branch_2
	case 100243212:
		__t2 = "finished"
		goto end_branch_2
	case 270449853:
		__t2 = status_1.V0
		goto end_branch_2
	}
	{
		__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_2:
	var __local_var_3_1__mr_0 string
	var __local_var_3_1__mr_1 gopurs_runtime.Value
	var __local_var_3_1__mr_2 bool
	__local_var_3_1__mr_0, __local_var_3_1__mr_1, __local_var_3_1__mr_2 = Call_Main_expect___gopurs_mret("finished", __t2)
	if !(__local_var_2_0__mr_2) {
		return __local_var_2_0__mr_0, __local_var_2_0__mr_1, __local_var_2_0__mr_2
	} else {
		if !(__local_var_3_1__mr_2) {
			return __local_var_3_1__mr_0, __local_var_3_1__mr_1, __local_var_3_1__mr_2
		} else {
			return __local_var_3_1__mr_0, __local_var_3_1__mr_1, __local_var_3_1__mr_2
		}
	}
}

func Call_Main_validateJob(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	var __mr_w_0 string
	var __mr_w_1 gopurs_runtime.Value
	var __mr_w_2 bool
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_validateJob___gopurs_mret(name_0, status_1)
	return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_validateJobNamed___gopurs_mret(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}) (string, gopurs_runtime.Value, bool) {
	var __local_var_2_0__mr_0 string
	var __local_var_2_0__mr_1 gopurs_runtime.Value
	var __local_var_2_0__mr_2 bool
	__local_var_2_0__mr_0, __local_var_2_0__mr_1, __local_var_2_0__mr_2 = Call_Main_expect___gopurs_mret("report", name_0)
	var __t2 string
	switch uint32(status_1.V1) {
	case 650597643:
		__t2 = "queued"
		goto end_branch_2
	case 1757268217:
		__t2 = "running"
		goto end_branch_2
	case 100243212:
		__t2 = "finished"
		goto end_branch_2
	case 270449853:
		__t2 = status_1.V0
		goto end_branch_2
	}
	{
		__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_2:
	var __local_var_3_1__mr_0 string
	var __local_var_3_1__mr_1 gopurs_runtime.Value
	var __local_var_3_1__mr_2 bool
	__local_var_3_1__mr_0, __local_var_3_1__mr_1, __local_var_3_1__mr_2 = Call_Main_expect___gopurs_mret("finished", __t2)
	if !(__local_var_2_0__mr_2) {
		return __local_var_2_0__mr_0, __local_var_2_0__mr_1, __local_var_2_0__mr_2
	} else {
		if !(__local_var_3_1__mr_2) {
			return __local_var_3_1__mr_0, __local_var_3_1__mr_1, __local_var_3_1__mr_2
		} else {
			return __local_var_3_1__mr_0, __local_var_3_1__mr_1, __local_var_3_1__mr_2
		}
	}
}

func Call_Main_validateJobNamed(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}) struct {
	V0 string
	V1 gopurs_runtime.Value
	V2 bool
} {
	var __mr_w_0 string
	var __mr_w_1 gopurs_runtime.Value
	var __mr_w_2 bool
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_validateJobNamed___gopurs_mret(name_0, status_1)
	return struct {
		V0 string
		V1 gopurs_runtime.Value
		V2 bool
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_collectJobErrors(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}) []string {
	concatArr_arg_0 := Call_Main_errors("report", name_0)
	_ = concatArr_arg_0
	var __t1 string
	switch uint32(status_1.V1) {
	case 650597643:
		__t1 = "queued"
		goto end_branch_1
	case 1757268217:
		__t1 = "running"
		goto end_branch_1
	case 100243212:
		__t1 = "finished"
		goto end_branch_1
	case 270449853:
		__t1 = status_1.V0
		goto end_branch_1
	}
	{
		__t1 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_1:
	concatArr_arg_2 := Call_Main_errors("finished", __t1)
	return func() []string {
		concatNat_l_3 := concatArr_arg_0
		concatNat_r_3 := concatArr_arg_2
		if len(concatNat_l_3) == 0 {
			return concatNat_r_3
		}
		if len(concatNat_r_3) == 0 {
			return concatNat_l_3
		}
		concatNat_out_3 := make([]string, len(concatNat_l_3)+len(concatNat_r_3))
		copy(concatNat_out_3, concatNat_l_3)
		copy(concatNat_out_3[len(concatNat_l_3):], concatNat_r_3)
		return concatNat_out_3
	}()
}

func Call_Main_expectNum___gopurs_mret(n_0 float64, tag_1 string) (string, float64, bool) {
	{
		if (tag_1) == ("ok") {
			return "", n_0, true
		}
	}
	{
		__mr_v_0 := gopurs_runtime.ConcatString("bad:", tag_1)
		_ = __mr_v_0
		return __mr_v_0, float64(0), false
	}
}

func Call_Main_expectNum(n_0 float64, tag_1 string) struct {
	V0 string
	V1 float64
	V2 bool
} {
	var __mr_w_0 string
	var __mr_w_1 float64
	var __mr_w_2 bool
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_expectNum___gopurs_mret(n_0, tag_1)
	return struct {
		V0 string
		V1 float64
		V2 bool
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_chooseAcrossBoxedSwitch___gopurs_mret(expr_0 gopurs_runtime.Value, s_1 string) (int64, string, uint32) {
	var fallback_2_0__mr_0 int64
	var fallback_2_0__mr_1 string
	var fallback_2_0__mr_2 uint32
	fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2 = Call_Main_word___gopurs_mret(s_1)
	if expr_0.Type == 9 {
		switch expr_0.IntVal {
		case 3166555375:
			{
				if ((*Constructor_Main_Lit)(expr_0.UnsafePtr).V0) == (int64(0)) {
					__mr_v_0 := uint32(4219254943)
					_ = __mr_v_0
					return int64(0), "", __mr_v_0
				}
			}
			{
				return fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2
			}
		case 2744283915:
			{
				if ((*Constructor_Main_Str)(expr_0.UnsafePtr).V0) == ("b") {
					__mr_v_1 := uint32(4250879068)
					_ = __mr_v_1
					return int64(0), "", __mr_v_1
				}
			}
			{
				return fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2
			}
		case 3928657266:
			__mr_v_2 := uint32(2167983901)
			_ = __mr_v_2
			return int64(0), "", __mr_v_2
		case 2482880799:
			return fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2
		}
	}
	{
		return fallback_2_0__mr_0, fallback_2_0__mr_1, fallback_2_0__mr_2
	}
}

func Call_Main_chooseAcrossBoxedSwitch(expr_0 gopurs_runtime.Value, s_1 string) struct {
	V0 int64
	V1 string
	V2 uint32
} {
	var __mr_w_0 int64
	var __mr_w_1 string
	var __mr_w_2 uint32
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_chooseAcrossBoxedSwitch___gopurs_mret(expr_0, s_1)
	return struct {
		V0 int64
		V1 string
		V2 uint32
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_validateNestedAndBraces___gopurs_mret(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}, expr_2 gopurs_runtime.Value) (string, float64, bool) {
	var first_3_0__mr_0 string
	var first_3_0__mr_1 float64
	var first_3_0__mr_2 bool
	first_3_0__mr_0, first_3_0__mr_1, first_3_0__mr_2 = Call_Main_expectNum___gopurs_mret(12.5, name_0)
	var __t3 string
	switch uint32(status_1.V1) {
	case 650597643:
		__t3 = "{"
		goto end_branch_3
	case 1757268217:
		__t3 = "}"
		goto end_branch_3
	case 100243212:
		__t3 = "} }"
		goto end_branch_3
	case 270449853:
		var __t2 string
		if expr_2.Type == 9 {
			switch expr_2.IntVal {
			case 3166555375:
				__t2 = "lit"
				goto end_branch_2
			case 2744283915:
				__t2 = (*Constructor_Main_Str)(expr_2.UnsafePtr).V0
				goto end_branch_2
			case 3928657266:
				__t2 = "neg"
				goto end_branch_2
			case 2482880799:
				__t2 = "add"
				goto end_branch_2
			case 893478516:
				__t2 = "pair"
				goto end_branch_2
			}
		}
		{
			__t2 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_2:
		__t3 = __t2
		goto end_branch_3
	}
	{
		__t3 = gopurs_runtime.Fail[string]("Failed pattern match")
	}
end_branch_3:
	braceTag_4_1 := __t3
	if !(first_3_0__mr_2) {
		__mr_v_0 := gopurs_runtime.ConcatString3(first_3_0__mr_0, "|", braceTag_4_1)
		_ = __mr_v_0
		return __mr_v_0, float64(0), false
	} else {
		{
			if (braceTag_4_1) == ("} }") {
				__mr_v_1 := (first_3_0__mr_1) + (0.5)
				_ = __mr_v_1
				return "", __mr_v_1, true
			}
		}
		{
			__mr_v_2 := gopurs_runtime.ConcatString("tag:", braceTag_4_1)
			_ = __mr_v_2
			return __mr_v_2, float64(0), false
		}
	}
}

func Call_Main_validateNestedAndBraces(name_0 string, status_1 struct {
	V0 string
	V1 uint32
}, expr_2 gopurs_runtime.Value) struct {
	V0 string
	V1 float64
	V2 bool
} {
	var __mr_w_0 string
	var __mr_w_1 float64
	var __mr_w_2 bool
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_validateNestedAndBraces___gopurs_mret(name_0, status_1, expr_2)
	return struct {
		V0 string
		V1 float64
		V2 bool
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}

func Call_Main_siblingCaseArms___gopurs_mret(status_0 struct {
	V0 string
	V1 uint32
}, a_1 string, b_2 string) (int64, string, uint32) {
	switch uint32(status_0.V1) {
	case 650597643:
		return Call_Main_word___gopurs_mret(a_1)
	case 1757268217:
		return Call_Main_word___gopurs_mret(b_2)
	case 100243212:
		return Call_Main_word___gopurs_mret(gopurs_runtime.ConcatString3(a_1, ":", b_2))
	case 270449853:
		return Call_Main_word___gopurs_mret(status_0.V0)
	}
	{
		{
			__mr_slot_0 := gopurs_runtime.Fail[struct {
				V0 int64
				V1 string
				V2 uint32
			}]("Failed pattern match")
			__mr_v_1 := __mr_slot_0.V0
			_ = __mr_v_1
			__mr_v_2 := __mr_slot_0.V1
			_ = __mr_v_2
			__mr_v_3 := __mr_slot_0.V2
			_ = __mr_v_3
			return __mr_v_1, __mr_v_2, __mr_v_3
		}
	}
}

func Call_Main_siblingCaseArms(status_0 struct {
	V0 string
	V1 uint32
}, a_1 string, b_2 string) struct {
	V0 int64
	V1 string
	V2 uint32
} {
	var __mr_w_0 int64
	var __mr_w_1 string
	var __mr_w_2 uint32
	__mr_w_0, __mr_w_1, __mr_w_2 = Call_Main_siblingCaseArms___gopurs_mret(status_0, a_1, b_2)
	return struct {
		V0 int64
		V1 string
		V2 uint32
	}{__mr_w_0, __mr_w_1, __mr_w_2}
}
