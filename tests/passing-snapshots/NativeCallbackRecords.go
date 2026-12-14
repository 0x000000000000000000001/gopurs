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
		inputRef_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_1228385150(GRec_Main_1228385150{GRec_Main_3162655302{int64(2), int64(3)}, int64(7)}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(inputRef_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		input_1_1 := refRd_val_2
		callbackRef_2_3 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_2 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if (gopurs_runtime.RecordGet(token_2, "value").IntVal) > (int64(0)) {
					__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(token_2, "value").IntVal, gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_2, "position"), "column").IntVal))}))}
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_4:
			return __t4
		}), func(token_2 GRec_Main_1228385150) gopurs_runtime.Value {
			var __t5 gopurs_runtime.Value
			{
				if (token_2.P_value) > (int64(0)) {
					__t5 = gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.Int(gopurs_runtime.IntAdd(token_2.P_value, token_2.P_position.P_column))}))}
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Value{Type: 9, IntVal: 930809136}
			}
		end_branch_5:
			return __t5
		}))
		refRd_st_7 := gopurs_runtime.AsEffectRef(callbackRef_2_3)
		refRd_st_7.Mu.Lock()
		refRd_val_7 := refRd_st_7.Val
		refRd_st_7.Mu.Unlock()
		callback_3_6 := refRd_val_7
		__local_var_4_8 := Call_Main_consume__775892937(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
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
		}{V0: int64(0), V1: false} }() } }(callback_3_6), UnboxRec_Main_1228385150(input_1_1))
		_ = __local_var_4_8
		var __t10 bool
		{
			if !(__local_var_4_8.V1) {
				__t10 = false
				goto end_branch_10
			}
		}
		{
			__t10 = (__local_var_4_8.V1) && ((__local_var_4_8.V0) == (int64(9)))
		}
	end_branch_10:
		result_5_9 := __t10
		_ = result_5_9
		var __t12 string
		if __local_var_4_8.V1 {
			__t12 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_4_8.V0), ")")
		} else {
			__t12 = "Nothing"
		}
		message_6_11 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(9)), ")\x0aActual:   ", __t12)
		__local_var_7_13 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_6_11))
		_ = __local_var_7_13
		var __t16 gopurs_runtime.Value
		if (result_5_9) != (true) {
			__t16 = gopurs_runtime.Apply(__local_var_7_13, gopurs_runtime.Value{})
		} else {
			__t16 = Get_Data_Unit_unit()
		}
		_dollar___unused_8_15 := __t16
		_ = _dollar___unused_8_15
		_dollar___unused_8_14 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_6_11), gopurs_runtime.Bool(result_5_9), gopurs_runtime.Value{})
		_ = _dollar___unused_8_14
		__local_var_9_17 := Call_Main_consume__775892937(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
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
		}{V0: int64(0), V1: false} }() } }(callback_3_6), UnboxRec_Main_1228385150(gopurs_runtime.RecordUpdate1(input_1_1, "value", gopurs_runtime.Int(int64(0)))))
		_ = __local_var_9_17
		var __t22 bool
		{
			if !(__local_var_9_17.V1) {
				var __t_tag_21 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_21
				__t22 = !(__t_tag_21.V1)
				goto end_branch_22
			}
		}
		{
			var __t_and_20 bool = false
			if __local_var_9_17.V1 {
				var __t_tag_19 struct {
					V0 int64
					V1 bool
				} = struct {
					V0 int64
					V1 bool
				}{int64(0), false}
				_ = __t_tag_19
				__t_and_20 = (__t_tag_19.V1) && ((__local_var_9_17.V0) == (struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal))
			}
			__t22 = __t_and_20
		}
	end_branch_22:
		result_10_18 := __t22
		_ = result_10_18
		var __t26 string
		{
			var __t_tag_24 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_24
			if __t_tag_24.V1 {
				__t26 = gopurs_runtime.ConcatString3("Expected: (Just ", Data_Show_ShowIntImpl(struct {
					V0 gopurs_runtime.Value
					V1 bool
				}{gopurs_runtime.Value{}, false}.V0.IntVal), ")\x0aActual:   ")
				goto end_branch_26
			}
		}
		{
			var __t_tag_25 struct {
				V0 int64
				V1 bool
			} = struct {
				V0 int64
				V1 bool
			}{int64(0), false}
			_ = __t_tag_25
			if !(__t_tag_25.V1) {
				__t26 = "Expected: Nothing\x0aActual:   "
				goto end_branch_26
			}
		}
		{
			__t26 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").StrVal()
		}
	end_branch_26:
		var __t27 string
		if __local_var_9_17.V1 {
			__t27 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl(__local_var_9_17.V0), ")")
		} else {
			__t27 = "Nothing"
		}
		message_11_23 := gopurs_runtime.ConcatString(__t26, __t27)
		__local_var_12_28 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_11_23))
		_ = __local_var_12_28
		var __t31 gopurs_runtime.Value
		if (result_10_18) != (true) {
			__t31 = gopurs_runtime.Apply(__local_var_12_28, gopurs_runtime.Value{})
		} else {
			__t31 = Get_Data_Unit_unit()
		}
		_dollar___unused_13_30 := __t31
		_ = _dollar___unused_13_30
		_dollar___unused_13_29 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_11_23), gopurs_runtime.Bool(result_10_18), gopurs_runtime.Value{})
		_ = _dollar___unused_13_29
		identityRef_14_32 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_14 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, token_14}))}
		}), func(token_14 GRec_Main_1228385150) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, BoxRec_Main_1228385150(token_14)}))}
		}))
		refRd_st_34 := gopurs_runtime.AsEffectRef(identityRef_14_32)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		identity_15_33 := refRd_val_34
		__local_var_16_35 := Call_Main_consume__3591009769(func(boxedFn gopurs_runtime.Value) func(GRec_Main_1228385150) struct {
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
		}() } }(identity_15_33), UnboxRec_Main_1228385150(input_1_1))
		_ = __local_var_16_35
		var __t37 bool
		{
			if !(__local_var_16_35.V1) {
				__t37 = false
				goto end_branch_37
			}
		}
		{
			__t37 = (__local_var_16_35.V1) && ((((__local_var_16_35.V0.P_position.P_column) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_1_1, "position"), "column").IntVal)) && ((__local_var_16_35.V0.P_position.P_line) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_1_1, "position"), "line").IntVal))) && ((__local_var_16_35.V0.P_value) == (gopurs_runtime.RecordGet(input_1_1, "value").IntVal)))
		}
	end_branch_37:
		result_17_36 := __t37
		_ = result_17_36
		__local_var_18_38 := Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))))
		_ = __local_var_18_38
		var __t40 string
		if __local_var_16_35.V1 {
			__t40 = gopurs_runtime.ConcatString3("(Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(__local_var_18_38, "show"), BoxRec_Main_1228385150(__local_var_16_35.V0)).StrVal(), ")")
		} else {
			__t40 = "Nothing"
		}
		message_19_39 := gopurs_runtime.ConcatString4("Expected: (Just ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show"), input_1_1).StrVal(), ")\x0aActual:   ", __t40)
		__local_var_20_41 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_19_39))
		_ = __local_var_20_41
		var __t44 gopurs_runtime.Value
		if (result_17_36) != (true) {
			__t44 = gopurs_runtime.Apply(__local_var_20_41, gopurs_runtime.Value{})
		} else {
			__t44 = Get_Data_Unit_unit()
		}
		_dollar___unused_21_43 := __t44
		_ = _dollar___unused_21_43
		_dollar___unused_21_42 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_19_39), gopurs_runtime.Bool(result_17_36), gopurs_runtime.Value{})
		_ = _dollar___unused_21_42
		namedRef_22_45 := gopurs_runtime.NewEffectRef(Get_Main_namedCallback())
		refRd_st_47 := gopurs_runtime.AsEffectRef(namedRef_22_45)
		refRd_st_47.Mu.Lock()
		refRd_val_47 := refRd_st_47.Val
		refRd_st_47.Mu.Unlock()
		named_23_46 := refRd_val_47
		partialRef_24_48 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(Get_Main_consume__186119419(), named_23_46))
		refRd_st_50 := gopurs_runtime.AsEffectRef(partialRef_24_48)
		refRd_st_50.Mu.Lock()
		refRd_val_50 := refRd_st_50.Val
		refRd_st_50.Mu.Unlock()
		partial_25_49 := refRd_val_50
		__callback_fn_52 := partial_25_49
		__callback_arg_53 := input_1_1
		__local_var_26_51 := gopurs_runtime.Apply(__callback_fn_52, __callback_arg_53)
		_ = __local_var_26_51
		var __t55 bool
		{
			if __local_var_26_51.Type == 9 && __local_var_26_51.IntVal == 930809136 && __local_var_26_51.UnsafePtr == nil {
				__t55 = false
				goto end_branch_55
			}
		}
		{
			__t55 = (__local_var_26_51.Type == 9 && __local_var_26_51.IntVal == 930809136 && __local_var_26_51.UnsafePtr != nil) && (((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_51.UnsafePtr).V0.IntVal) == (int64(10)))
		}
	end_branch_55:
		result_27_54 := __t55
		_ = result_27_54
		var __t57 string
		{
			if __local_var_26_51.Type == 9 && __local_var_26_51.IntVal == 930809136 && __local_var_26_51.UnsafePtr != nil {
				__t57 = gopurs_runtime.ConcatString3("(Just ", Data_Show_ShowIntImpl((*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_26_51.UnsafePtr).V0.IntVal), ")")
				goto end_branch_57
			}
		}
		{
			if __local_var_26_51.Type == 9 && __local_var_26_51.IntVal == 930809136 && __local_var_26_51.UnsafePtr == nil {
				__t57 = "Nothing"
				goto end_branch_57
			}
		}
		{
			__t57 = gopurs_runtime.Fail[string]("Failed pattern match")
		}
	end_branch_57:
		message_28_56 := gopurs_runtime.ConcatString4("Expected: (Just ", Data_Show_ShowIntImpl(int64(10)), ")\x0aActual:   ", __t57)
		__local_var_29_58 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_28_56))
		_ = __local_var_29_58
		var __t61 gopurs_runtime.Value
		if (result_27_54) != (true) {
			__t61 = gopurs_runtime.Apply(__local_var_29_58, gopurs_runtime.Value{})
		} else {
			__t61 = Get_Data_Unit_unit()
		}
		_dollar___unused_30_60 := __t61
		_ = _dollar___unused_30_60
		_dollar___unused_30_59 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_28_56), gopurs_runtime.Bool(result_27_54), gopurs_runtime.Value{})
		_ = _dollar___unused_30_59
		factoryRef_31_62 := gopurs_runtime.NewEffectRef(gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(token_31 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_32 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(int64(((int32(gopurs_runtime.RecordGet(token_31, "value").IntVal)) + (int32(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_31, "position"), "line").IntVal))) + (int32(offset_32.IntVal))))
			}), func(offset_32 int64) int64 {
				return int64(((int32(gopurs_runtime.RecordGet(token_31, "value").IntVal)) + (int32(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(token_31, "position"), "line").IntVal))) + (int32(offset_32)))
			})}))}
		}), func(token_31 GRec_Main_1228385150) gopurs_runtime.Value {
			__fcap_63 := token_31.P_position
			__fcap_64 := token_31.P_value
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer((&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(offset_32 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Int(int64(((int32(__fcap_64)) + (int32(__fcap_63.P_line))) + (int32(offset_32.IntVal))))
			}), func(offset_32 int64) int64 {
				return int64(((int32(__fcap_64)) + (int32(__fcap_63.P_line))) + (int32(offset_32)))
			})}))}
		}))
		refRd_st_66 := gopurs_runtime.AsEffectRef(factoryRef_31_62)
		refRd_st_66.Mu.Lock()
		refRd_val_66 := refRd_st_66.Val
		refRd_st_66.Mu.Unlock()
		factory_32_65 := refRd_val_66
		v_33_67 := Call_Main_consume__3961633801(factory_32_65, UnboxRec_Main_1228385150(input_1_1))
		_ = v_33_67
		var __t86 gopurs_runtime.Value
		if !(v_33_67.V1) {
			_dollar___unused_34_69 := gopurs_runtime.Apply2(Get_Effect_Console_error(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Value{})
			_ = _dollar___unused_34_69
			__t86 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("Expected: true\x0aActual:   false", 30), gopurs_runtime.Bool(false), gopurs_runtime.Value{})
		} else {
			closureRef_34_70 := gopurs_runtime.NewEffectRef(func(nativeFn func(int64) int64) gopurs_runtime.Value {
				return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Int(nativeFn(boxFnArg0.IntVal))
				}), nativeFn)
			}(v_33_67.V0))
			refRd_st_72 := gopurs_runtime.AsEffectRef(closureRef_34_70)
			refRd_st_72.Mu.Lock()
			refRd_val_72 := refRd_st_72.Val
			refRd_st_72.Mu.Unlock()
			saved_35_71 := refRd_val_72
			__local_var_36_73 := gopurs_runtime.Apply(saved_35_71, gopurs_runtime.Int(int64(4))).IntVal
			result_37_74 := (__local_var_36_73) == (int64(14))
			_ = result_37_74
			message_38_75 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(14)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_36_73))
			__local_var_39_76 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_38_75))
			_ = __local_var_39_76
			var __t79 gopurs_runtime.Value
			if (result_37_74) != (true) {
				__t79 = gopurs_runtime.Apply(__local_var_39_76, gopurs_runtime.Value{})
			} else {
				__t79 = Get_Data_Unit_unit()
			}
			_dollar___unused_40_78 := __t79
			_ = _dollar___unused_40_78
			_dollar___unused_40_77 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_38_75), gopurs_runtime.Bool(result_37_74), gopurs_runtime.Value{})
			_ = _dollar___unused_40_77
			__local_var_41_80 := gopurs_runtime.Apply(saved_35_71, gopurs_runtime.Int(int64(5))).IntVal
			result_42_81 := (__local_var_41_80) == (int64(15))
			_ = result_42_81
			message_43_82 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(15)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_41_80))
			__local_var_44_83 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_43_82))
			_ = __local_var_44_83
			var __t85 gopurs_runtime.Value
			if (result_42_81) != (true) {
				__t85 = gopurs_runtime.Apply(__local_var_44_83, gopurs_runtime.Value{})
			} else {
				__t85 = Get_Data_Unit_unit()
			}
			_dollar___unused_45_84 := __t85
			_ = _dollar___unused_45_84
			__t86 = gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_43_82), gopurs_runtime.Bool(result_42_81), gopurs_runtime.Value{})
		}
		_dollar___unused_34_68 := __t86
		_ = _dollar___unused_34_68
		flagRef_35_87 := gopurs_runtime.NewEffectRef(gopurs_runtime.Bool(true))
		refRd_st_89 := gopurs_runtime.AsEffectRef(flagRef_35_87)
		refRd_st_89.Mu.Lock()
		refRd_val_89 := refRd_st_89.Val
		refRd_st_89.Mu.Unlock()
		flag_36_88 := refRd_val_89
		other_37_90 := gopurs_runtime.RecordUpdate1(input_1_1, "value", gopurs_runtime.Int(int64(12)))
		__local_var_38_91 := Call_Main_choose((flag_36_88.IntVal) != (0), UnboxRec_Main_1228385150(input_1_1), UnboxRec_Main_1228385150(other_37_90))
		result_39_92 := (((__local_var_38_91.P_position.P_column) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_1_1, "position"), "column").IntVal)) && ((__local_var_38_91.P_position.P_line) == (gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(input_1_1, "position"), "line").IntVal))) && ((__local_var_38_91.P_value) == (gopurs_runtime.RecordGet(input_1_1, "value").IntVal))
		_ = result_39_92
		__callback_fn_94 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_95 := input_1_1
		__callback_fn_96 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_97 := __local_var_38_91
		message_40_93 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_94, __callback_arg_95).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_97)
			}
			return gopurs_runtime.Apply(__callback_fn_96, BoxRec_Main_1228385150(__callback_arg_97))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_96)).StrVal())
		__local_var_41_98 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_40_93))
		_ = __local_var_41_98
		var __t101 gopurs_runtime.Value
		if (result_39_92) != (true) {
			__t101 = gopurs_runtime.Apply(__local_var_41_98, gopurs_runtime.Value{})
		} else {
			__t101 = Get_Data_Unit_unit()
		}
		_dollar___unused_42_100 := __t101
		_ = _dollar___unused_42_100
		_dollar___unused_42_99 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_40_93), gopurs_runtime.Bool(result_39_92), gopurs_runtime.Value{})
		_ = _dollar___unused_42_99
		__local_var_43_102 := Call_Main_choose(((flag_36_88.IntVal) != (0)) != (true), UnboxRec_Main_1228385150(input_1_1), UnboxRec_Main_1228385150(other_37_90))
		result_44_103 := (((__local_var_43_102.P_position.P_column) == (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}(other_37_90), "column").IntVal)) && ((__local_var_43_102.P_position.P_line) == (gopurs_runtime.RecordGet(func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _v, _ := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "position")
		}(other_37_90), "line").IntVal))) && ((__local_var_43_102.P_value) == (func(_rec gopurs_runtime.Value) gopurs_runtime.Value {
			if (_rec.Type == gopurs_runtime.TypeRecord2 || _rec.Type == gopurs_runtime.TypeRecord2Int32) && _rec.UnsafePtr != nil {
				_k, _, _v := gopurs_runtime.RecordFields2(_rec)
				if (_k) == (Get___gopurs_record_keys_Main_0()) {
					return _v
				}
			}
			return gopurs_runtime.RecordGet(_rec, "value")
		}(other_37_90).IntVal))
		_ = result_44_103
		__callback_fn_105 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_106 := other_37_90
		__callback_fn_107 := gopurs_runtime.RecordGet(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_positionIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_valueIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_columnIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_lineIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), "show")
		__callback_arg_108 := __local_var_43_102
		message_45_104 := gopurs_runtime.ConcatString4("Expected: ", gopurs_runtime.Apply(__callback_fn_105, __callback_arg_106).StrVal(), "\x0aActual:   ", func(__native_callback func(GRec_Main_1228385150) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_108)
			}
			return gopurs_runtime.Apply(__callback_fn_107, BoxRec_Main_1228385150(__callback_arg_108))
		}(gopurs_runtime.FunctionData[func(GRec_Main_1228385150) gopurs_runtime.Value](__callback_fn_107)).StrVal())
		__local_var_46_109 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_45_104))
		_ = __local_var_46_109
		var __t112 gopurs_runtime.Value
		if (result_44_103) != (true) {
			__t112 = gopurs_runtime.Apply(__local_var_46_109, gopurs_runtime.Value{})
		} else {
			__t112 = Get_Data_Unit_unit()
		}
		_dollar___unused_47_111 := __t112
		_ = _dollar___unused_47_111
		_dollar___unused_47_110 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.Str(message_45_104), gopurs_runtime.Bool(result_44_103), gopurs_runtime.Value{})
		_ = _dollar___unused_47_110
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
