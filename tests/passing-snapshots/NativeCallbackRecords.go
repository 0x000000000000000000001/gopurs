package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1228385150 = struct {
	P_position GRec_Main_3162655302
	P_value    int64
}

type GRec_Main_3162655302 = struct {
	P_column int64
	P_line   int64
}

var cache_Main__dollar_cse_2 gopurs_runtime.Value
var once_Main__dollar_cse_2 sync.Once

func Get_Main__dollar_cse_2() gopurs_runtime.Value {
	once_Main__dollar_cse_2.Do(func() {
		cache_Main__dollar_cse_2 = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_2
}

var cache_Main__dollar_cse_22 gopurs_runtime.Value
var once_Main__dollar_cse_22 sync.Once

func Get_Main__dollar_cse_22() gopurs_runtime.Value {
	once_Main__dollar_cse_22.Do(func() {
		cache_Main__dollar_cse_22 = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main__dollar_cse_22
}

func Call_Main__dollar_dict_0___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	if _dollar_x_0.Type == 9 && _dollar_y_1.Type == 9 && _dollar_x_0.IntVal == _dollar_y_1.IntVal && _dollar_x_0.UnsafePtr == _dollar_y_1.UnsafePtr {
		return true
	}
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 930809136 && _dollar_x_0.UnsafePtr == nil {
			return (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 930809136 && _dollar_y_1.UnsafePtr == nil)
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 930809136 && _dollar_x_0.UnsafePtr != nil) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 930809136 && _dollar_y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0.IntVal)))
	}
}

var cache_Main__dollar_dict_0 gopurs_runtime.Value
var once_Main__dollar_dict_0 sync.Once

func Get_Main__dollar_dict_0() gopurs_runtime.Value {
	once_Main__dollar_dict_0.Do(func() {
		cache_Main__dollar_dict_0 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_0___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_0
}

var cache_Main__dollar_dict_1 gopurs_runtime.Value
var once_Main__dollar_dict_1 sync.Once

func Get_Main__dollar_dict_1() gopurs_runtime.Value {
	once_Main__dollar_dict_1.Do(func() {
		cache_Main__dollar_dict_1 = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(_dollar_clause0_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if _dollar_clause0_0.Type == 9 && _dollar_clause0_0.IntVal == 930809136 && _dollar_clause0_0.UnsafePtr == nil {
					__t0 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})})))}
	})
	return cache_Main__dollar_dict_1
}

var cache_Main__dollar_dict_2 gopurs_runtime.Value
var once_Main__dollar_dict_2 sync.Once

func Get_Main__dollar_dict_2() gopurs_runtime.Value {
	once_Main__dollar_dict_2.Do(func() {
		cache_Main__dollar_dict_2 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		})}))}
	})
	return cache_Main__dollar_dict_2
}

var cache_Main__dollar_dict_4 gopurs_runtime.Value
var once_Main__dollar_dict_4 sync.Once

func Get_Main__dollar_dict_4() gopurs_runtime.Value {
	once_Main__dollar_dict_4.Do(func() {
		cache_Main__dollar_dict_4 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		})}))}
	})
	return cache_Main__dollar_dict_4
}

var cache_Main__dollar_dict_5 gopurs_runtime.Value
var once_Main__dollar_dict_5 sync.Once

func Get_Main__dollar_dict_5() gopurs_runtime.Value {
	once_Main__dollar_dict_5.Do(func() {
		cache_Main__dollar_dict_5 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		})}))}
	})
	return cache_Main__dollar_dict_5
}

var cache_Main__dollar_dict_7 gopurs_runtime.Value
var once_Main__dollar_dict_7 sync.Once

func Get_Main__dollar_dict_7() gopurs_runtime.Value {
	once_Main__dollar_dict_7.Do(func() {
		cache_Main__dollar_dict_7 = gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer((&Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(_dollar_proxy_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		})}))}
	})
	return cache_Main__dollar_dict_7
}

func Call_Main__dollar_dict_11___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
}

var cache_Main__dollar_dict_11 gopurs_runtime.Value
var once_Main__dollar_dict_11 sync.Once

func Get_Main__dollar_dict_11() gopurs_runtime.Value {
	once_Main__dollar_dict_11.Do(func() {
		cache_Main__dollar_dict_11 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_dict_11___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_dict_11
}

func Call_Main__dollar_cse_35___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 930809136 && _dollar_x_0.UnsafePtr == nil {
			return (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 930809136 && _dollar_y_1.UnsafePtr == nil)
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 930809136 && _dollar_x_0.UnsafePtr != nil) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 930809136 && _dollar_y_1.UnsafePtr != nil) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_x_0.UnsafePtr).V0, "value").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_y_1.UnsafePtr).V0, "value").IntVal))))
	}
}

var cache_Main__dollar_cse_35 gopurs_runtime.Value
var once_Main__dollar_cse_35 sync.Once

func Get_Main__dollar_cse_35() gopurs_runtime.Value {
	once_Main__dollar_cse_35.Do(func() {
		cache_Main__dollar_cse_35 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_35___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_35
}

var cache_Main__dollar_dict_18 gopurs_runtime.Value
var once_Main__dollar_dict_18 sync.Once

func Get_Main__dollar_dict_18() gopurs_runtime.Value {
	once_Main__dollar_dict_18.Do(func() {
		cache_Main__dollar_dict_18 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Get_Main___cached_dict_0())
	})
	return cache_Main__dollar_dict_18
}

var cache_Main__dollar_cse_36 gopurs_runtime.Value
var once_Main__dollar_cse_36 sync.Once

func Get_Main__dollar_cse_36() gopurs_runtime.Value {
	once_Main__dollar_cse_36.Do(func() {
		cache_Main__dollar_cse_36 = func() gopurs_runtime.Value {
			var __local_var_0_0 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_1())
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_823900094_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]{1, gopurs_runtime.Func(func(_dollar_clause0_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 930809136 && _dollar_clause0_1.UnsafePtr != nil {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_0_0.V0, (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_dollar_clause0_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if _dollar_clause0_1.Type == 9 && _dollar_clause0_1.IntVal == 930809136 && _dollar_clause0_1.UnsafePtr == nil {
						__t1 = gopurs_runtime.StrWithCodeUnits("Nothing", 7)
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			})})))}
		}()
	})
	return cache_Main__dollar_cse_36
}

func Get_Main_consume() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__186119419() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__186119419(func(boxedFn gopurs_runtime.Value) func(struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}) struct {
				V0 int64
				V1 bool
			} {
				if _native, _ok := gopurs_runtime.FunctionData[func(struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}) struct {
					V0 int64
					V1 bool
				}](boxedFn); _ok {
					return _native
				}
				return func(fnArg0 struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}) struct {
					V0 int64
					V1 bool
				} {
					return func() struct {
						V0 int64
						V1 bool
					} { _v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_1228385150(fnArg0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
						return struct {
							V0 int64
							V1 bool
						}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
					}; return struct {
						V0 int64
						V1 bool
					}{V0: int64(0), V1: false} }()
				}
			}(callback_0_box), UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__3591009769() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__3591009769(func(boxedFn gopurs_runtime.Value) func(struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}) struct {
				V0 struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}
				V1 bool
			} {
				if _native, _ok := gopurs_runtime.FunctionData[func(struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}) struct {
					V0 struct {
						P_position struct {
							P_column int64
							P_line   int64
						}
						P_value int64
					}
					V1 bool
				}](boxedFn); _ok {
					return _native
				}
				return func(fnArg0 struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}) struct {
					V0 struct {
						P_position struct {
							P_column int64
							P_line   int64
						}
						P_value int64
					}
					V1 bool
				} {
					return func() struct {
						V0 struct {
							P_position struct {
								P_column int64
								P_line   int64
							}
							P_value int64
						}
						V1 bool
					} {
						_v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_1228385150(fnArg0))
						if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
							return struct {
								V0 struct {
									P_position struct {
										P_column int64
										P_line   int64
									}
									P_value int64
								}
								V1 bool
							}{V0: UnboxRec_Main_1228385150((*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0), V1: true}
						}
						return struct {
							V0 struct {
								P_position struct {
									P_column int64
									P_line   int64
								}
								P_value int64
							}
							V1 bool
						}{V0: struct {
							P_position struct {
								P_column int64
								P_line   int64
							}
							P_value int64
						}{}, V1: false}
					}()
				}
			}(callback_0_box), UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: BoxRec_Main_1228385150(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__3961633801() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__3961633801(callback_0_box, UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: func(nativeFn func(int64) int64) gopurs_runtime.Value {
					return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
					}), nativeFn)
				}(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_consume__775892937() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(callback_0_box gopurs_runtime.Value, input_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_consume__775892937(func(boxedFn gopurs_runtime.Value) func(struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}) struct {
				V0 int64
				V1 bool
			} {
				if _native, _ok := gopurs_runtime.FunctionData[func(struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}) struct {
					V0 int64
					V1 bool
				}](boxedFn); _ok {
					return _native
				}
				return func(fnArg0 struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}) struct {
					V0 int64
					V1 bool
				} {
					return func() struct {
						V0 int64
						V1 bool
					} { _v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_1228385150(fnArg0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
						return struct {
							V0 int64
							V1 bool
						}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
					}; return struct {
						V0 int64
						V1 bool
					}{V0: int64(0), V1: false} }()
				}
			}(callback_0_box), UnboxRec_Main_1228385150(input_1_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Main_choose() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(flag_0_box gopurs_runtime.Value, left_1_box gopurs_runtime.Value, right_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1228385150(Call_Main_choose((flag_0_box.IntVal) != (0), UnboxRec_Main_1228385150(left_1_box), UnboxRec_Main_1228385150(right_2_box)))
	})
}

func Get_Main_namedCallback() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(input_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_namedCallback(UnboxRec_Main_1228385150(input_0_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Int(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inputRef_1_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_1228385150(GRec_Main_1228385150{GRec_Main_3162655302{int64(2), int64(3)}, int64(7)}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_2_1 := refRd_val_2
		__native_fn_5 := func(token_3 GRec_Main_1228385150) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if (token_3.P_value) > (int64(0)) {
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(token_3.P_value, token_3.P_position.P_column))}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_4:
			return __t4
		}
		callbackRef_3_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_5(UnboxRec_Main_1228385150(token_3))
		}), __native_fn_5))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_3_3)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_4_6 := refRd_val_7
		__local_var_5_8 := Call_Main_consume__775892937(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
			V0 int64
			V1 bool
		} { if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_value int64
		}) struct {
			V0 int64
			V1 bool
		}](boxedFn); _ok {
			return _native
		}; return func(fnArg0 GRec_Main_1228385150) struct {
			V0 int64
			V1 bool
		} { return func() struct {
			V0 int64
			V1 bool
		} { _v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_1228385150(fnArg0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
			return struct {
				V0 int64
				V1 bool
			}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
		}; return struct {
			V0 int64
			V1 bool
		}{V0: int64(0), V1: false} }() } }(callback_4_6), UnboxRec_Main_1228385150(input_2_1))
		_ = __local_var_5_8
		var __t10 string
		if __local_var_5_8.V1 {
			__t10 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_5_8.V0), ")")
		} else {
			__t10 = "Nothing"
		}
		message_6_9 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(9)), ")\x0aActual:   ", __t10)
		_ = message_6_9
		var __t12 bool
		{
			if !(__local_var_5_8.V1) {
				__t12 = false
				goto end_branch_12
			}
		}
		{
			__t12 = (__local_var_5_8.V1) && ((__local_var_5_8.V0) == (int64(9)))
		}
	end_branch_12:
		result_7_11 := __t12
		_ = result_7_11
		__local_var_8_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_9))
		_ = __local_var_8_13
		var __t16 gopurs_runtime.Value
		if (result_7_11) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_8_13, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_unused21_9_15 := __t16
		_ = _unused21_9_15
		__ffi_effect_arg_18 := message_6_9
		__ffi_effect_arg_19 := result_7_11
		_unused36_9_14 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
		_ = _unused36_9_14
		__local_var_10_20 := Call_Main_consume__775892937(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
			V0 int64
			V1 bool
		} { if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_value int64
		}) struct {
			V0 int64
			V1 bool
		}](boxedFn); _ok {
			return _native
		}; return func(fnArg0 GRec_Main_1228385150) struct {
			V0 int64
			V1 bool
		} { return func() struct {
			V0 int64
			V1 bool
		} { _v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_1228385150(fnArg0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
			return struct {
				V0 int64
				V1 bool
			}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0.IntVal, V1: true}
		}; return struct {
			V0 int64
			V1 bool
		}{V0: int64(0), V1: false} }() } }(callback_4_6), UnboxRec_Main_1228385150(gopurs_runtime.RecordUpdate1(input_2_1, "value", gopurs_runtime.Int(int64(0)))))
		_ = __local_var_10_20
		var __t22 string
		if __local_var_10_20.V1 {
			__t22 = gopurs_runtime.ConcatString3("Expected: Nothing\x0aActual:   (Just ", Data_Show_ShowIntImpl(__local_var_10_20.V0), ")")
		} else {
			__t22 = "Expected: Nothing\x0aActual:   Nothing"
		}
		message_11_21 := __t22
		result_12_23 := !(__local_var_10_20.V1)
		_ = result_12_23
		__local_var_13_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_21))
		_ = __local_var_13_24
		var __t27 gopurs_runtime.Value
		if (result_12_23) != (true) {
			__t27 = gopurs_runtime.Apply(__local_var_13_24, gopurs_runtime.Value{})
		} else {
			__t27 = Get_Data_Unit_unit()
		}
		_unused21_14_26 := __t27
		_ = _unused21_14_26
		__ffi_effect_arg_29 := message_11_21
		__ffi_effect_arg_30 := result_12_23
		_unused45_14_25 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_29, __ffi_effect_arg_30)
		_ = _unused45_14_25
		identityRef_15_31 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, token_15}))}
		}), func(token_15 GRec_Main_1228385150) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, BoxRec_Main_1228385150(token_15)}))}
		}))
		refRd_st_33 := gopurs_runtime.AsEffectRef(identityRef_15_31)
		refRd_st_33.Mu.Lock()
		refRd_val_33 := refRd_st_33.Val
		refRd_st_33.Mu.Unlock()
		identity_16_32 := refRd_val_33
		__local_var_17_34 := Call_Main_consume__3591009769(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
			V0 GRec_Main_1228385150
			V1 bool
		} { if _native, _ok := gopurs_runtime.FunctionData[func(struct {
			P_position struct {
				P_column int64
				P_line   int64
			}
			P_value int64
		}) struct {
			V0 struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}
			V1 bool
		}](boxedFn); _ok {
			return _native
		}; return func(fnArg0 GRec_Main_1228385150) struct {
			V0 GRec_Main_1228385150
			V1 bool
		} { return func() struct {
			V0 struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}
			V1 bool
		} {
			_v := gopurs_runtime.Apply(boxedFn, BoxRec_Main_1228385150(fnArg0))
			if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
				return struct {
					V0 struct {
						P_position struct {
							P_column int64
							P_line   int64
						}
						P_value int64
					}
					V1 bool
				}{V0: UnboxRec_Main_1228385150((*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0), V1: true}
			}
			return struct {
				V0 struct {
					P_position struct {
						P_column int64
						P_line   int64
					}
					P_value int64
				}
				V1 bool
			}{V0: struct {
				P_position struct {
					P_column int64
					P_line   int64
				}
				P_value int64
			}{}, V1: false}
		}() } }(identity_16_32), UnboxRec_Main_1228385150(input_2_1))
		_ = __local_var_17_34
		var __local_var_18_35 *Constructor_Data_Show_Show[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_2())
		_ = __local_var_18_35
		var __t37 string
		if __local_var_17_34.V1 {
			__t37 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(__local_var_18_35.V0, BoxRec_Main_1228385150(__local_var_17_34.V0)).StrVal(), ")")
		} else {
			__t37 = "Nothing"
		}
		message_19_36 := gopurs_runtime.ConcatString4("Expected: (Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show"), input_2_1).StrVal(), ")\x0aActual:   ", __t37)
		_ = message_19_36
		var __t39 bool
		{
			if !(__local_var_17_34.V1) {
				__t39 = false
				goto end_branch_39
			}
		}
		{
			__t39 = (__local_var_17_34.V1) && ((((__local_var_17_34.V0.P_position.P_column) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "column").IntVal)) && ((__local_var_17_34.V0.P_position.P_line) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "line").IntVal))) && ((__local_var_17_34.V0.P_value) == (gopurs_runtime.RecordGet(input_2_1, "value").IntVal)))
		}
	end_branch_39:
		result_20_38 := __t39
		_ = result_20_38
		__local_var_21_40 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_36))
		_ = __local_var_21_40
		var __t43 gopurs_runtime.Value
		if (result_20_38) != (true) {
			__t43 = gopurs_runtime.Apply(__local_var_21_40, gopurs_runtime.Value{})
		} else {
			__t43 = Get_Data_Unit_unit()
		}
		_unused21_22_42 := __t43
		_ = _unused21_22_42
		__ffi_effect_arg_45 := message_19_36
		__ffi_effect_arg_46 := result_20_38
		_unused62_22_41 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_45, __ffi_effect_arg_46)
		_ = _unused62_22_41
		namedRef_23_47 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_49 := gopurs_runtime.AsEffectRef(namedRef_23_47)
		refRd_st_49.Mu.Lock()
		refRd_val_49 := refRd_st_49.Val
		refRd_st_49.Mu.Unlock()
		named_24_48 := refRd_val_49
		partialRef_25_50 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_consume__186119419(), named_24_48))
		refRd_st_52 := gopurs_runtime.AsEffectRef(partialRef_25_50)
		refRd_st_52.Mu.Lock()
		refRd_val_52 := refRd_st_52.Val
		refRd_st_52.Mu.Unlock()
		partial_26_51 := refRd_val_52
		__callback_fn_54 := partial_26_51
		__callback_arg_55 := input_2_1
		__local_var_27_53 := gopurs_runtime.Apply(__callback_fn_54, __callback_arg_55)
		_ = __local_var_27_53
		var __t57 string
		{
			if __local_var_27_53.Type == 9 && __local_var_27_53.IntVal == 930809136 && __local_var_27_53.UnsafePtr != nil {
				__t57 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_53.UnsafePtr).V0.IntVal), ")")
				goto end_branch_57
			}
		}
		{
			if __local_var_27_53.Type == 9 && __local_var_27_53.IntVal == 930809136 && __local_var_27_53.UnsafePtr == nil {
				__t57 = "Nothing"
				goto end_branch_57
			}
		}
		{
			__t57 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_57:
		message_28_56 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(10)), ")\x0aActual:   ", __t57)
		_ = message_28_56
		var __t59 bool
		{
			if __local_var_27_53.Type == 9 && __local_var_27_53.IntVal == 930809136 && __local_var_27_53.UnsafePtr == nil {
				__t59 = false
				goto end_branch_59
			}
		}
		{
			__t59 = (__local_var_27_53.Type == 9 && __local_var_27_53.IntVal == 930809136 && __local_var_27_53.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_53.UnsafePtr).V0.IntVal) == (int64(10)))
		}
	end_branch_59:
		result_29_58 := __t59
		_ = result_29_58
		__local_var_30_60 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_56))
		_ = __local_var_30_60
		var __t63 gopurs_runtime.Value
		if (result_29_58) != (true) {
			__t63 = gopurs_runtime.Apply(__local_var_30_60, gopurs_runtime.Value{})
		} else {
			__t63 = Get_Data_Unit_unit()
		}
		_unused21_31_62 := __t63
		_ = _unused21_31_62
		__ffi_effect_arg_65 := message_28_56
		__ffi_effect_arg_66 := result_29_58
		_unused85_31_61 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_65, __ffi_effect_arg_66)
		_ = _unused85_31_61
		__native_fn_71 := func(token_32 GRec_Main_1228385150) gopurs_runtime.Value {
			__fcap_68 := token_32.P_position
			__fcap_69 := token_32.P_value
			__native_fn_70 := func(offset_33 int64) int64 {
				return int64(((int32(__fcap_69)) + (int32(__fcap_68.P_line))) + (int32(offset_33)))
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_70(offset_33.IntVal))
			}), __native_fn_70)}))}
		}
		factoryRef_32_67 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_32 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_71(UnboxRec_Main_1228385150(token_32))
		}), __native_fn_71))
		refRd_st_73 := gopurs_runtime.AsEffectRef(factoryRef_32_67)
		refRd_st_73.Mu.Lock()
		refRd_val_73 := refRd_st_73.Val
		refRd_st_73.Mu.Unlock()
		factory_33_72 := refRd_val_73
		__local_var_34_74 := Call_Main_consume__3961633801(factory_33_72, UnboxRec_Main_1228385150(input_2_1))
		_ = __local_var_34_74
		var __t103 gopurs_runtime.Value
		if !(__local_var_34_74.V1) {
			__ffi_effect_arg_77 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_77)
			__ffi_effect_arg_79 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_80 := false
			__t103 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_79, __ffi_effect_arg_80)
		} else {
			closureRef_35_81 := gopurs_runtime.NewEffectRef(func(nativeFn func(int64) int64) gopurs_runtime.Value {
				return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
				}), nativeFn)
			}(__local_var_34_74.V0))
			refRd_st_83 := gopurs_runtime.AsEffectRef(closureRef_35_81)
			refRd_st_83.Mu.Lock()
			refRd_val_83 := refRd_st_83.Val
			refRd_st_83.Mu.Unlock()
			saved_36_82 := refRd_val_83
			__local_var_37_84 := gopurs_runtime.Apply(saved_36_82, gopurs_runtime.Int(int64(4))).IntVal
			message_38_85 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(14)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_84))
			result_39_86 := (__local_var_37_84) == (int64(14))
			_ = result_39_86
			__local_var_40_87 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_85))
			_ = __local_var_40_87
			var __t90 gopurs_runtime.Value
			if (result_39_86) != (true) {
				__t90 = gopurs_runtime.Apply(__local_var_40_87, gopurs_runtime.Value{})
			} else {
				__t90 = Get_Data_Unit_unit()
			}
			_unused21_41_89 := __t90
			_ = _unused21_41_89
			__ffi_effect_arg_92 := message_38_85
			__ffi_effect_arg_93 := result_39_86
			_unused126_41_88 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_92, __ffi_effect_arg_93)
			_ = _unused126_41_88
			__local_var_42_94 := gopurs_runtime.Apply(saved_36_82, gopurs_runtime.Int(int64(5))).IntVal
			message_43_95 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_42_94))
			result_44_96 := (__local_var_42_94) == (int64(15))
			_ = result_44_96
			__local_var_45_97 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_95))
			_ = __local_var_45_97
			var __t99 gopurs_runtime.Value
			if (result_44_96) != (true) {
				__t99 = gopurs_runtime.Apply(__local_var_45_97, gopurs_runtime.Value{})
			} else {
				__t99 = Get_Data_Unit_unit()
			}
			_unused21_46_98 := __t99
			_ = _unused21_46_98
			__ffi_effect_arg_101 := message_43_95
			__ffi_effect_arg_102 := result_44_96
			__t103 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_101, __ffi_effect_arg_102)
		}
		_unused128_35_75 := __t103
		_ = _unused128_35_75
		flagRef_36_104 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_106 := gopurs_runtime.AsEffectRef(flagRef_36_104)
		refRd_st_106.Mu.Lock()
		refRd_val_106 := refRd_st_106.Val
		refRd_st_106.Mu.Unlock()
		flag_37_105 := refRd_val_106
		other_38_107 := gopurs_runtime.RecordUpdate1(input_2_1, "value", gopurs_runtime.Int(int64(12)))
		__local_var_39_108 := Call_Main_choose((flag_37_105.IntVal) != (0), UnboxRec_Main_1228385150(input_2_1), UnboxRec_Main_1228385150(other_38_107))
		__callback_fn_110 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_111 := input_2_1
		__callback_fn_112 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_113 := __local_var_39_108
		message_40_109 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_110, __callback_arg_111).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_113)
			}
			return gopurs_runtime.Apply(__callback_fn_112, BoxRec_Main_1228385150(__callback_arg_113))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_112)).StrVal())
		result_41_114 := (((__local_var_39_108.P_position.P_column) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "column").IntVal)) && ((__local_var_39_108.P_position.P_line) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "line").IntVal))) && ((__local_var_39_108.P_value) == (gopurs_runtime.RecordGet(input_2_1, "value").IntVal))
		_ = result_41_114
		__local_var_42_115 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_109))
		_ = __local_var_42_115
		var __t118 gopurs_runtime.Value
		if (result_41_114) != (true) {
			__t118 = gopurs_runtime.Apply(__local_var_42_115, gopurs_runtime.Value{})
		} else {
			__t118 = Get_Data_Unit_unit()
		}
		_unused21_43_117 := __t118
		_ = _unused21_43_117
		__ffi_effect_arg_120 := message_40_109
		__ffi_effect_arg_121 := result_41_114
		_unused144_43_116 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_120, __ffi_effect_arg_121)
		_ = _unused144_43_116
		__local_var_44_122 := Call_Main_choose(((flag_37_105.IntVal) != (0)) != (true), UnboxRec_Main_1228385150(input_2_1), UnboxRec_Main_1228385150(other_38_107))
		__callback_fn_124 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_125 := other_38_107
		__callback_fn_126 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_127 := __local_var_44_122
		message_45_123 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_124, __callback_arg_125).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_127)
			}
			return gopurs_runtime.Apply(__callback_fn_126, BoxRec_Main_1228385150(__callback_arg_127))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_126)).StrVal())
		result_46_128 := (((__local_var_44_122.P_position.P_column) == (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}(other_38_107), "column").IntVal)) && ((__local_var_44_122.P_position.P_line) == (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}(other_38_107), "line").IntVal))) && ((__local_var_44_122.P_value) == (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(other_38_107).IntVal))
		_ = result_46_128
		__local_var_47_129 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_123))
		_ = __local_var_47_129
		var __t132 gopurs_runtime.Value
		if (result_46_128) != (true) {
			__t132 = gopurs_runtime.Apply(__local_var_47_129, gopurs_runtime.Value{})
		} else {
			__t132 = Get_Data_Unit_unit()
		}
		_unused21_48_131 := __t132
		_ = _unused21_48_131
		__ffi_effect_arg_134 := message_45_123
		__ffi_effect_arg_135 := result_46_128
		_unused150_48_130 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_134, __ffi_effect_arg_135)
		_ = _unused150_48_130
		__ffi_effect_arg_137 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_137)
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_4()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_2()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_7()))}, Call_Data_Show_showRecordFieldsConsNil(gopurs_runtime.Value{Type: 9, IntVal: 2134024384, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Symbol_IsSymbol[gopurs_runtime.Value]](Get_Main__dollar_dict_5()))}, gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main___cached_dict_2
}

func Call_Main_consume(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { _v := func(__native_callback func(struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_1228385150(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}) gopurs_runtime.Value](__callback_fn_0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
		return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{V0: (*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: true}
	}; return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{V0: gopurs_runtime.Value{}, V1: false} }()
}

func Call_Main_consume__186119419(callback_0 func(GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
}, input_1 GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
} {
	return callback_0(input_1)
}

func Call_Main_consume__3591009769(callback_0 func(GRec_Main_1228385150) struct {
	V0 GRec_Main_1228385150
	V1 bool
}, input_1 GRec_Main_1228385150) struct {
	V0 GRec_Main_1228385150
	V1 bool
} {
	return callback_0(input_1)
}

func Call_Main_consume__3961633801(callback_0 gopurs_runtime.Value, input_1 GRec_Main_1228385150) struct {
	V0 func(int64) int64
	V1 bool
} {
	__callback_fn_0 := callback_0
	_ = __callback_fn_0
	__callback_arg_1 := input_1
	_ = __callback_arg_1
	return func() struct {
		V0 func(int64) int64
		V1 bool
	} { _v := func(__native_callback func(struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1)
		}
		return gopurs_runtime.Apply(__callback_fn_0, BoxRec_Main_1228385150(__callback_arg_1))
	}(gopurs_runtime.FunctionData[func(struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}) gopurs_runtime.Value](__callback_fn_0)); if _v.Type == 9 && _v.IntVal == 930809136 && _v.UnsafePtr != nil {
		return struct {
			V0 func(int64) int64
			V1 bool
		}{V0: func(boxedFn gopurs_runtime.Value) func(int64) int64 {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) int64](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) int64 {
				return gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal
			}
		}((*(*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(_v.UnsafePtr)).V0), V1: true}
	}; return struct {
		V0 func(int64) int64
		V1 bool
	}{V0: nil, V1: false} }()
}

func Call_Main_consume__775892937(callback_0 func(GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
}, input_1 GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
} {
	return callback_0(input_1)
}

func Call_Main_choose(flag_0 bool, left_1 GRec_Main_1228385150, right_2 GRec_Main_1228385150) GRec_Main_1228385150 {
	{
		if flag_0 {
			return left_1
		}
	}
	{
		return right_2
	}
}

func Call_Main_namedCallback(input_0 GRec_Main_1228385150) struct {
	V0 int64
	V1 bool
} {
	return struct {
		V0 int64
		V1 bool
	}{gopurs_runtime.IntAdd(input_0.P_value, input_0.P_position.P_line), true}
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("position", "value")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

var cache___gopurs_record_keys_Main_1 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("column", "line")

func Get___gopurs_record_keys_Main_1() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_1
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_2818770644_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_823900094_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_1228385150(orig gopurs_runtime.Value) GRec_Main_1228385150 {
	_ = orig
	clone := struct {
		P_position struct {
			P_column int64
			P_line   int64
		}
		P_value int64
	}{}
	clone.P_position = UnboxRec_Main_3162655302(gopurs_runtime.RecordGet(orig, "position"))
	clone.P_value = gopurs_runtime.RecordGet(orig, "value").IntVal
	return clone
}

func UnboxRec_Main_3162655302(orig gopurs_runtime.Value) GRec_Main_3162655302 {
	_ = orig
	clone := struct {
		P_column int64
		P_line   int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_1() || (recordProjection_keys != nil && recordProjection_keys.K0 == "column" && recordProjection_keys.K1 == "line") {
			clone.P_column = recordProjection_value0
			clone.P_line = recordProjection_value1
			return clone
		}
	}
	clone.P_column = gopurs_runtime.RecordGet(orig, "column").IntVal
	clone.P_line = gopurs_runtime.RecordGet(orig, "line").IntVal
	return clone
}

func BoxRec_Main_1228385150(orig GRec_Main_1228385150) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.Int(orig.P_value))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("position", "value")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys2("column", "line")
