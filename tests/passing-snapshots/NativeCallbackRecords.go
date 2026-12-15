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

func Call_Main_eqMaybe___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	if x_0.Type == 9 && y_1.Type == 9 && x_0.IntVal == y_1.IntVal && x_0.UnsafePtr == y_1.UnsafePtr {
		return true
	}
	{
		if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
			return (y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil)
		}
	}
	{
		return (x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0.IntVal) == ((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0.IntVal)))
	}
}

var cache_Main_eqMaybe gopurs_runtime.Value
var once_Main_eqMaybe sync.Once

func Get_Main_eqMaybe() gopurs_runtime.Value {
	once_Main_eqMaybe.Do(func() {
		cache_Main_eqMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqMaybe___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqMaybe
}

var cache_Main_showMaybe gopurs_runtime.Value
var once_Main_showMaybe sync.Once

func Get_Main_showMaybe() gopurs_runtime.Value {
	once_Main_showMaybe.Do(func() {
		cache_Main_showMaybe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_2818770644_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[int64]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr != nil {
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_0.UnsafePtr).V0.IntVal), ")"))
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 930809136 && v_0.UnsafePtr == nil {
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
	return cache_Main_showMaybe
}

var cache_Main_eqRec gopurs_runtime.Value
var once_Main_eqRec sync.Once

func Get_Main_eqRec() gopurs_runtime.Value {
	once_Main_eqRec.Do(func() {
		cache_Main_eqRec = gopurs_runtime.Apply(Get_Data_Eq_eqRec(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRec
}

var cache_Main_eqRowCons gopurs_runtime.Value
var once_Main_eqRowCons sync.Once

func Get_Main_eqRowCons() gopurs_runtime.Value {
	once_Main_eqRowCons.Do(func() {
		cache_Main_eqRowCons = gopurs_runtime.Apply2(Get_Data_Eq_eqRowCons(), Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{})
	})
	return cache_Main_eqRowCons
}

var cache_Main_valueIsSymbol gopurs_runtime.Value
var once_Main_valueIsSymbol sync.Once

func Get_Main_valueIsSymbol() gopurs_runtime.Value {
	once_Main_valueIsSymbol.Do(func() {
		cache_Main_valueIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("value", 5)
		}))
	})
	return cache_Main_valueIsSymbol
}

var cache_Main_positionIsSymbol gopurs_runtime.Value
var once_Main_positionIsSymbol sync.Once

func Get_Main_positionIsSymbol() gopurs_runtime.Value {
	once_Main_positionIsSymbol.Do(func() {
		cache_Main_positionIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("position", 8)
		}))
	})
	return cache_Main_positionIsSymbol
}

var cache_Main_lineIsSymbol gopurs_runtime.Value
var once_Main_lineIsSymbol sync.Once

func Get_Main_lineIsSymbol() gopurs_runtime.Value {
	once_Main_lineIsSymbol.Do(func() {
		cache_Main_lineIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("line", 4)
		}))
	})
	return cache_Main_lineIsSymbol
}

var cache_Main_columnIsSymbol gopurs_runtime.Value
var once_Main_columnIsSymbol sync.Once

func Get_Main_columnIsSymbol() gopurs_runtime.Value {
	once_Main_columnIsSymbol.Do(func() {
		cache_Main_columnIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("column", 6)
		}))
	})
	return cache_Main_columnIsSymbol
}

var cache_Main_eqRowCons1 gopurs_runtime.Value
var once_Main_eqRowCons1 sync.Once

func Get_Main_eqRowCons1() gopurs_runtime.Value {
	once_Main_eqRowCons1.Do(func() {
		cache_Main_eqRowCons1 = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_1, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_2, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet(ra_1, "value").IntVal) == (gopurs_runtime.RecordGet(rb_2, "value").IntVal)))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons1
}

func Call_Main_eqMaybe1___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	{
		if x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr == nil {
			return (y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr == nil)
		}
	}
	{
		return (x_0.Type == 9 && x_0.IntVal == 930809136 && x_0.UnsafePtr != nil) && ((y_1.Type == 9 && y_1.IntVal == 930809136 && y_1.UnsafePtr != nil) && ((((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(x_0.UnsafePtr).V0, "value").IntVal) == (gopurs_runtime.RecordGet((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(y_1.UnsafePtr).V0, "value").IntVal))))
	}
}

var cache_Main_eqMaybe1 gopurs_runtime.Value
var once_Main_eqMaybe1 sync.Once

func Get_Main_eqMaybe1() gopurs_runtime.Value {
	once_Main_eqMaybe1.Do(func() {
		cache_Main_eqMaybe1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqMaybe1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqMaybe1
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

var cache_Main_showRecordFieldsCons gopurs_runtime.Value
var once_Main_showRecordFieldsCons sync.Once

func Get_Main_showRecordFieldsCons() gopurs_runtime.Value {
	once_Main_showRecordFieldsCons.Do(func() {
		cache_Main_showRecordFieldsCons = Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_showMaybe1 gopurs_runtime.Value
var once_Main_showMaybe1 sync.Once

func Get_Main_showMaybe1() gopurs_runtime.Value {
	once_Main_showMaybe1.Do(func() {
		cache_Main_showMaybe1 = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
			_ = __local_var_0_0
			return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_823900094_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_Maybe_Just[GRec_Main_1228385150]]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr != nil {
						__t1 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_0_0, "show"), (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
						goto end_branch_1
					}
				}
				{
					if v_1.Type == 9 && v_1.IntVal == 930809136 && v_1.UnsafePtr == nil {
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
	return cache_Main_showMaybe1
}

func Call_Main_eqRec1___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	return (((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "column").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "column").IntVal)) && ((gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(ra_0, "position"), "line").IntVal) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(rb_1, "position"), "line").IntVal))) && ((gopurs_runtime.RecordGet(ra_0, "value").IntVal) == (gopurs_runtime.RecordGet(rb_1, "value").IntVal))
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqRec1___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqRec1
}

var cache_Main_showRecord1 gopurs_runtime.Value
var once_Main_showRecord1 sync.Once

func Get_Main_showRecord1() gopurs_runtime.Value {
	once_Main_showRecord1.Do(func() {
		cache_Main_showRecord1 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
	})
	return cache_Main_showRecord1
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
		var __t10 bool
		{
			if !(__local_var_5_8.V1) {
				__t10 = false
				goto end_branch_10
			}
		}
		{
			__t10 = (__local_var_5_8.V1) && ((__local_var_5_8.V0) == (int64(9)))
		}
	end_branch_10:
		result_6_9 := __t10
		_ = result_6_9
		var __t12 string
		if __local_var_5_8.V1 {
			__t12 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_5_8.V0), ")")
		} else {
			__t12 = "Nothing"
		}
		message_7_11 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(9)), ")\x0aActual:   ", __t12)
		__local_var_8_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_7_11))
		_ = __local_var_8_13
		var __t16 gopurs_runtime.Value
		if (result_6_9) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_8_13, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_dollar___unused_9_15 := __t16
		_ = _dollar___unused_9_15
		__ffi_effect_arg_18 := message_7_11
		__ffi_effect_arg_19 := result_6_9
		_dollar___unused_9_14 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_18, __ffi_effect_arg_19)
		_ = _dollar___unused_9_14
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
		var __t25 bool
		{
			if !(__local_var_10_20.V1) {
				var __t_tag_22 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_22
				__t25 = !(__t_tag_22.V1)
				goto end_branch_25
			}
		}
		{
			var __t_and_24 bool = false
			if __local_var_10_20.V1 {
				var __t_tag_23 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_23
				__t_and_24 = (__t_tag_23.V1) && ((__local_var_10_20.V0) == (struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal))
			}
			__t25 = __t_and_24
		}
	end_branch_25:
		result_11_21 := __t25
		_ = result_11_21
		var __t29 string
		{
			var __t_tag_27 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_27
			if __t_tag_27.V1 {
				__t29 = gopurs_runtime.ConcatString3("Expected: (Just ", Data_Show_ShowIntImpl(struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal), ")\x0aActual:   ")
				goto end_branch_29
			}
		}
		{
			var __t_tag_28 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_28
			if !(__t_tag_28.V1) {
				__t29 = "Expected: Nothing\x0aActual:   "
				goto end_branch_29
			}
		}
		{
			__t29 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_29:
		var __t30 string
		if __local_var_10_20.V1 {
			__t30 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_10_20.V0), ")")
		} else {
			__t30 = "Nothing"
		}
		message_12_26 := gopurs_runtime.ConcatString(__t29, __t30)
		__local_var_13_31 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_12_26))
		_ = __local_var_13_31
		var __t34 gopurs_runtime.Value
		if (result_11_21) != (true) {
			__t34 = gopurs_runtime.Apply(__local_var_13_31, gopurs_runtime.Value{})
		} else {
			__t34 = Get_Data_Unit_unit()
		}
		_dollar___unused_14_33 := __t34
		_ = _dollar___unused_14_33
		__ffi_effect_arg_36 := message_12_26
		__ffi_effect_arg_37 := result_11_21
		_dollar___unused_14_32 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_36, __ffi_effect_arg_37)
		_ = _dollar___unused_14_32
		identityRef_15_38 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_15 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, token_15}))}
		}), func(token_15 GRec_Main_1228385150) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, BoxRec_Main_1228385150(token_15)}))}
		}))
		refRd_st_40 := gopurs_runtime.AsEffectRef(identityRef_15_38)
		refRd_st_40.Mu.Lock()
		refRd_val_40 := refRd_st_40.Val
		refRd_st_40.Mu.Unlock()
		identity_16_39 := refRd_val_40
		__local_var_17_41 := Call_Main_consume__3591009769(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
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
		}() } }(identity_16_39), UnboxRec_Main_1228385150(input_2_1))
		_ = __local_var_17_41
		var __t43 bool
		{
			if !(__local_var_17_41.V1) {
				__t43 = false
				goto end_branch_43
			}
		}
		{
			__t43 = (__local_var_17_41.V1) && ((((__local_var_17_41.V0.P_position.P_column) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "column").IntVal)) && ((__local_var_17_41.V0.P_position.P_line) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "line").IntVal))) && ((__local_var_17_41.V0.P_value) == (gopurs_runtime.RecordGet(input_2_1, "value").IntVal)))
		}
	end_branch_43:
		result_18_42 := __t43
		_ = result_18_42
		__local_var_19_44 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
		_ = __local_var_19_44
		var __t46 string
		if __local_var_17_41.V1 {
			__t46 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_19_44, "show"), BoxRec_Main_1228385150(__local_var_17_41.V0)).StrVal(), ")")
		} else {
			__t46 = "Nothing"
		}
		message_20_45 := gopurs_runtime.ConcatString4("Expected: (Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show"), input_2_1).StrVal(), ")\x0aActual:   ", __t46)
		__local_var_21_47 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_20_45))
		_ = __local_var_21_47
		var __t50 gopurs_runtime.Value
		if (result_18_42) != (true) {
			__t50 = gopurs_runtime.Apply(__local_var_21_47, gopurs_runtime.Value{})
		} else {
			__t50 = Get_Data_Unit_unit()
		}
		_dollar___unused_22_49 := __t50
		_ = _dollar___unused_22_49
		__ffi_effect_arg_52 := message_20_45
		__ffi_effect_arg_53 := result_18_42
		_dollar___unused_22_48 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_52, __ffi_effect_arg_53)
		_ = _dollar___unused_22_48
		namedRef_23_54 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_56 := gopurs_runtime.AsEffectRef(namedRef_23_54)
		refRd_st_56.Mu.Lock()
		refRd_val_56 := refRd_st_56.Val
		refRd_st_56.Mu.Unlock()
		named_24_55 := refRd_val_56
		partialRef_25_57 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_consume__186119419(), named_24_55))
		refRd_st_59 := gopurs_runtime.AsEffectRef(partialRef_25_57)
		refRd_st_59.Mu.Lock()
		refRd_val_59 := refRd_st_59.Val
		refRd_st_59.Mu.Unlock()
		partial_26_58 := refRd_val_59
		__callback_fn_61 := partial_26_58
		__callback_arg_62 := input_2_1
		__local_var_27_60 := gopurs_runtime.Apply(__callback_fn_61, __callback_arg_62)
		_ = __local_var_27_60
		var __t64 bool
		{
			if __local_var_27_60.Type == 9 && __local_var_27_60.IntVal == 930809136 && __local_var_27_60.UnsafePtr == nil {
				__t64 = false
				goto end_branch_64
			}
		}
		{
			__t64 = (__local_var_27_60.Type == 9 && __local_var_27_60.IntVal == 930809136 && __local_var_27_60.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_60.UnsafePtr).V0.IntVal) == (int64(10)))
		}
	end_branch_64:
		result_28_63 := __t64
		_ = result_28_63
		var __t66 string
		{
			if __local_var_27_60.Type == 9 && __local_var_27_60.IntVal == 930809136 && __local_var_27_60.UnsafePtr != nil {
				__t66 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_27_60.UnsafePtr).V0.IntVal), ")")
				goto end_branch_66
			}
		}
		{
			if __local_var_27_60.Type == 9 && __local_var_27_60.IntVal == 930809136 && __local_var_27_60.UnsafePtr == nil {
				__t66 = "Nothing"
				goto end_branch_66
			}
		}
		{
			__t66 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_66:
		message_29_65 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(10)), ")\x0aActual:   ", __t66)
		__local_var_30_67 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_29_65))
		_ = __local_var_30_67
		var __t70 gopurs_runtime.Value
		if (result_28_63) != (true) {
			__t70 = gopurs_runtime.Apply(__local_var_30_67, gopurs_runtime.Value{})
		} else {
			__t70 = Get_Data_Unit_unit()
		}
		_dollar___unused_31_69 := __t70
		_ = _dollar___unused_31_69
		__ffi_effect_arg_72 := message_29_65
		__ffi_effect_arg_73 := result_28_63
		_dollar___unused_31_68 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_72, __ffi_effect_arg_73)
		_ = _dollar___unused_31_68
		__native_fn_78 := func(token_32 GRec_Main_1228385150) gopurs_runtime.Value {
			__fcap_75 := token_32.P_position
			__fcap_76 := token_32.P_value
			__native_fn_77 := func(offset_33 int64) int64 {
				return int64(((int32(__fcap_76)) + (int32(__fcap_75.P_line))) + (int32(offset_33)))
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_33 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(__native_fn_77(offset_33.IntVal))
			}), __native_fn_77)}))}
		}
		factoryRef_32_74 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_32 gopurs_runtime.Value) gopurs_runtime.Value {
			return __native_fn_78(UnboxRec_Main_1228385150(token_32))
		}), __native_fn_78))
		refRd_st_80 := gopurs_runtime.AsEffectRef(factoryRef_32_74)
		refRd_st_80.Mu.Lock()
		refRd_val_80 := refRd_st_80.Val
		refRd_st_80.Mu.Unlock()
		factory_33_79 := refRd_val_80
		v_34_81 := Call_Main_consume__3961633801(factory_33_79, UnboxRec_Main_1228385150(input_2_1))
		_ = v_34_81
		var __t110 gopurs_runtime.Value
		if !(v_34_81.V1) {
			__ffi_effect_arg_84 := "Expected: true\x0aActual:   false"
			_ = Effect_Console_Error_runEffectWorker(__ffi_effect_arg_84)
			__ffi_effect_arg_86 := "Expected: true\x0aActual:   false"
			__ffi_effect_arg_87 := false
			__t110 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_86, __ffi_effect_arg_87)
		} else {
			closureRef_35_88 := gopurs_runtime.NewEffectRef(func(nativeFn func(int64) int64) gopurs_runtime.Value {
				return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
				}), nativeFn)
			}(v_34_81.V0))
			refRd_st_90 := gopurs_runtime.AsEffectRef(closureRef_35_88)
			refRd_st_90.Mu.Lock()
			refRd_val_90 := refRd_st_90.Val
			refRd_st_90.Mu.Unlock()
			saved_36_89 := refRd_val_90
			__local_var_37_91 := gopurs_runtime.Apply(saved_36_89, gopurs_runtime.Int(int64(4))).IntVal
			result_38_92 := (__local_var_37_91) == (int64(14))
			_ = result_38_92
			message_39_93 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(14)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_37_91))
			__local_var_40_94 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_39_93))
			_ = __local_var_40_94
			var __t97 gopurs_runtime.Value
			if (result_38_92) != (true) {
				__t97 = gopurs_runtime.Apply(__local_var_40_94, gopurs_runtime.Value{})
			} else {
				__t97 = Get_Data_Unit_unit()
			}
			_dollar___unused_41_96 := __t97
			_ = _dollar___unused_41_96
			__ffi_effect_arg_99 := message_39_93
			__ffi_effect_arg_100 := result_38_92
			_dollar___unused_41_95 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_99, __ffi_effect_arg_100)
			_ = _dollar___unused_41_95
			__local_var_42_101 := gopurs_runtime.Apply(saved_36_89, gopurs_runtime.Int(int64(5))).IntVal
			result_43_102 := (__local_var_42_101) == (int64(15))
			_ = result_43_102
			message_44_103 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_42_101))
			__local_var_45_104 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_44_103))
			_ = __local_var_45_104
			var __t106 gopurs_runtime.Value
			if (result_43_102) != (true) {
				__t106 = gopurs_runtime.Apply(__local_var_45_104, gopurs_runtime.Value{})
			} else {
				__t106 = Get_Data_Unit_unit()
			}
			_dollar___unused_46_105 := __t106
			_ = _dollar___unused_46_105
			__ffi_effect_arg_108 := message_44_103
			__ffi_effect_arg_109 := result_43_102
			__t110 = Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_108, __ffi_effect_arg_109)
		}
		_dollar___unused_35_82 := __t110
		_ = _dollar___unused_35_82
		flagRef_36_111 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_113 := gopurs_runtime.AsEffectRef(flagRef_36_111)
		refRd_st_113.Mu.Lock()
		refRd_val_113 := refRd_st_113.Val
		refRd_st_113.Mu.Unlock()
		flag_37_112 := refRd_val_113
		other_38_114 := gopurs_runtime.RecordUpdate1(input_2_1, "value", gopurs_runtime.Int(int64(12)))
		__local_var_39_115 := Call_Main_choose((flag_37_112.IntVal) != (0), UnboxRec_Main_1228385150(input_2_1), UnboxRec_Main_1228385150(other_38_114))
		result_40_116 := (((__local_var_39_115.P_position.P_column) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "column").IntVal)) && ((__local_var_39_115.P_position.P_line) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_2_1, "position"), "line").IntVal))) && ((__local_var_39_115.P_value) == (gopurs_runtime.RecordGet(input_2_1, "value").IntVal))
		_ = result_40_116
		__callback_fn_118 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_119 := input_2_1
		__callback_fn_120 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_121 := __local_var_39_115
		message_41_117 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_118, __callback_arg_119).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_121)
			}
			return gopurs_runtime.Apply(__callback_fn_120, BoxRec_Main_1228385150(__callback_arg_121))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_120)).StrVal())
		__local_var_42_122 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_41_117))
		_ = __local_var_42_122
		var __t125 gopurs_runtime.Value
		if (result_40_116) != (true) {
			__t125 = gopurs_runtime.Apply(__local_var_42_122, gopurs_runtime.Value{})
		} else {
			__t125 = Get_Data_Unit_unit()
		}
		_dollar___unused_43_124 := __t125
		_ = _dollar___unused_43_124
		__ffi_effect_arg_127 := message_41_117
		__ffi_effect_arg_128 := result_40_116
		_dollar___unused_43_123 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_127, __ffi_effect_arg_128)
		_ = _dollar___unused_43_123
		__local_var_44_129 := Call_Main_choose(((flag_37_112.IntVal) != (0)) != (true), UnboxRec_Main_1228385150(input_2_1), UnboxRec_Main_1228385150(other_38_114))
		result_45_130 := (((__local_var_44_129.P_position.P_column) == (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}(other_38_114), "column").IntVal)) && ((__local_var_44_129.P_position.P_line) == (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}(other_38_114), "line").IntVal))) && ((__local_var_44_129.P_value) == (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(other_38_114).IntVal))
		_ = result_45_130
		__callback_fn_132 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_133 := other_38_114
		__callback_fn_134 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_135 := __local_var_44_129
		message_46_131 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_132, __callback_arg_133).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_135)
			}
			return gopurs_runtime.Apply(__callback_fn_134, BoxRec_Main_1228385150(__callback_arg_135))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_134)).StrVal())
		__local_var_47_136 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_46_131))
		_ = __local_var_47_136
		var __t139 gopurs_runtime.Value
		if (result_45_130) != (true) {
			__t139 = gopurs_runtime.Apply(__local_var_47_136, gopurs_runtime.Value{})
		} else {
			__t139 = Get_Data_Unit_unit()
		}
		_dollar___unused_48_138 := __t139
		_ = _dollar___unused_48_138
		__ffi_effect_arg_141 := message_46_131
		__ffi_effect_arg_142 := result_45_130
		_dollar___unused_48_137 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_141, __ffi_effect_arg_142)
		_ = _dollar___unused_48_137
		__ffi_effect_arg_144 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_144)
	})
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
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_2, BoxRec_Main_3162655302(orig.P_position), gopurs_runtime.Int(orig.P_value))
}

func BoxRec_Main_3162655302(orig GRec_Main_3162655302) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(orig.P_column), gopurs_runtime.Int(orig.P_line))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys2("position", "value")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("column", "line")
