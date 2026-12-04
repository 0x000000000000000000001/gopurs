package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_161955699 = struct {
	P_tail int64
}

type GRec_Main_2478088174 = struct {
	P_actual   GRec_Main_161955699
	P_expected GRec_Main_161955699
}

type GRec_Main_29701614 = struct {
	P_actual   gopurs_runtime.Value
	P_expected gopurs_runtime.Value
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

type GRec_Main_617181510 = struct {
	P_head int64
	P_tail int64
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
}

var cache_Main_cIsSymbol gopurs_runtime.Value
var once_Main_cIsSymbol sync.Once

func Get_Main_cIsSymbol() gopurs_runtime.Value {
	once_Main_cIsSymbol.Do(func() {
		cache_Main_cIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		}))
	})
	return cache_Main_cIsSymbol
}

var cache_Main_bIsSymbol gopurs_runtime.Value
var once_Main_bIsSymbol sync.Once

func Get_Main_bIsSymbol() gopurs_runtime.Value {
	once_Main_bIsSymbol.Do(func() {
		cache_Main_bIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		}))
	})
	return cache_Main_bIsSymbol
}

var cache_Main_aIsSymbol gopurs_runtime.Value
var once_Main_aIsSymbol sync.Once

func Get_Main_aIsSymbol() gopurs_runtime.Value {
	once_Main_aIsSymbol.Do(func() {
		cache_Main_aIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		}))
	})
	return cache_Main_aIsSymbol
}

var cache_Main_headIsSymbol gopurs_runtime.Value
var once_Main_headIsSymbol sync.Once

func Get_Main_headIsSymbol() gopurs_runtime.Value {
	once_Main_headIsSymbol.Do(func() {
		cache_Main_headIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("head", 4)
		}))
	})
	return cache_Main_headIsSymbol
}

var cache_Main_showArray gopurs_runtime.Value
var once_Main_showArray sync.Once

func Get_Main_showArray() gopurs_runtime.Value {
	once_Main_showArray.Do(func() {
		cache_Main_showArray = Call_Data_Show_showArray(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showArray
}

var cache_Main_eqEither1 gopurs_runtime.Value
var once_Main_eqEither1 sync.Once

func Get_Main_eqEither1() gopurs_runtime.Value {
	once_Main_eqEither1.Do(func() {
		cache_Main_eqEither1 = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_bIsSymbol(), Call_Data_Maybe_eqMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.Value{}, Get_Main_aIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})))
	})
	return cache_Main_eqEither1
}

var cache_Main_showEither1 gopurs_runtime.Value
var once_Main_showEither1 sync.Once

func Get_Main_showEither1() gopurs_runtime.Value {
	once_Main_showEither1.Do(func() {
		cache_Main_showEither1 = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_bIsSymbol(), Call_Data_Maybe_showMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))
	})
	return cache_Main_showEither1
}

var cache_Main_outerIsSymbol gopurs_runtime.Value
var once_Main_outerIsSymbol sync.Once

func Get_Main_outerIsSymbol() gopurs_runtime.Value {
	once_Main_outerIsSymbol.Do(func() {
		cache_Main_outerIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("outer", 5)
		}))
	})
	return cache_Main_outerIsSymbol
}

var cache_Main_requiredIsSymbol gopurs_runtime.Value
var once_Main_requiredIsSymbol sync.Once

func Get_Main_requiredIsSymbol() gopurs_runtime.Value {
	once_Main_requiredIsSymbol.Do(func() {
		cache_Main_requiredIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("required", 8)
		}))
	})
	return cache_Main_requiredIsSymbol
}

var cache_Main_eqEither2 gopurs_runtime.Value
var once_Main_eqEither2 sync.Once

func Get_Main_eqEither2() gopurs_runtime.Value {
	once_Main_eqEither2.Do(func() {
		cache_Main_eqEither2 = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_outerIsSymbol(), Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})))))
	})
	return cache_Main_eqEither2
}

var cache_Main_showEither2 gopurs_runtime.Value
var once_Main_showEither2 sync.Once

func Get_Main_showEither2() gopurs_runtime.Value {
	once_Main_showEither2.Do(func() {
		cache_Main_showEither2 = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_outerIsSymbol(), Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_requiredIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))))
	})
	return cache_Main_showEither2
}

var cache_Main_tailIsSymbol gopurs_runtime.Value
var once_Main_tailIsSymbol sync.Once

func Get_Main_tailIsSymbol() gopurs_runtime.Value {
	once_Main_tailIsSymbol.Do(func() {
		cache_Main_tailIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("tail", 4)
		}))
	})
	return cache_Main_tailIsSymbol
}

var cache_Main_eqEither3 gopurs_runtime.Value
var once_Main_eqEither3 sync.Once

func Get_Main_eqEither3() gopurs_runtime.Value {
	once_Main_eqEither3.Do(func() {
		cache_Main_eqEither3 = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_headIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})))
	})
	return cache_Main_eqEither3
}

var cache_Main_showEither3 gopurs_runtime.Value
var once_Main_showEither3 sync.Once

func Get_Main_showEither3() gopurs_runtime.Value {
	once_Main_showEither3.Do(func() {
		cache_Main_showEither3 = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_headIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))
	})
	return cache_Main_showEither3
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}))
	})
	return cache_Main_eqRec1
}

func Get_Main_Probe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_Probe(x_0_box.IntVal))
	})
}

var cache_Main_showProbe gopurs_runtime.Value
var once_Main_showProbe sync.Once

func Get_Main_showProbe() gopurs_runtime.Value {
	once_Main_showProbe.Do(func() {
		cache_Main_showProbe = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}
	})
	return cache_Main_showProbe
}

var cache_Main_showEither4 gopurs_runtime.Value
var once_Main_showEither4 sync.Once

func Get_Main_showEither4() gopurs_runtime.Value {
	once_Main_showEither4.Do(func() {
		cache_Main_showEither4 = Call_Data_Either_showEither(gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()))}, Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_aIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_bIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))
	})
	return cache_Main_showEither4
}

var cache_Main_sharedTail gopurs_runtime.Value
var once_Main_sharedTail sync.Once

func Get_Main_sharedTail() gopurs_runtime.Value {
	once_Main_sharedTail.Do(func() {
		cache_Main_sharedTail = func() gopurs_runtime.Value {
			orig := struct {
				P_tail int64
			}{int64(41)}
			_ = orig
			return gopurs_runtime.RecordDict1("tail", gopurs_runtime.Int(orig.P_tail))
		}()
	})
	return cache_Main_sharedTail
}

func Get_Main_object() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_object(gopurs_runtime.UnboxReboxedStructPtrSlice(x_0_box, Rebox_Main_138441832_3103076375))
	})
}

var cache_Main_eqProbe gopurs_runtime.Value
var once_Main_eqProbe sync.Once

func Get_Main_eqProbe() gopurs_runtime.Value {
	once_Main_eqProbe.Do(func() {
		cache_Main_eqProbe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_1053099733_3790796878((&Constructor_Data_Eq_Eq[int64]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((x_0.IntVal) == (y_1.IntVal))
		})})))}
	})
	return cache_Main_eqProbe
}

var cache_Main_eqEither4 gopurs_runtime.Value
var once_Main_eqEither4 sync.Once

func Get_Main_eqEither4() gopurs_runtime.Value {
	once_Main_eqEither4.Do(func() {
		cache_Main_eqEither4 = Call_Data_Either_eqEither(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()))}, Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_cIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqProbe()))}), gopurs_runtime.Value{}, Get_Main_bIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqProbe()))}), gopurs_runtime.Value{}, Get_Main_aIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqProbe()))})))
	})
	return cache_Main_eqEither4
}

var cache_Main_calls gopurs_runtime.Value
var once_Main_calls sync.Once

func Get_Main_calls() gopurs_runtime.Value {
	once_Main_calls.Do(func() {
		cache_Main_calls = gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.IntArray([]int64{})))
	})
	return cache_Main_calls
}

func Get_Main_observe() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_observe(value_0_box.IntVal))
	})
}

var cache_Main_decodeProbe gopurs_runtime.Value
var once_Main_decodeProbe sync.Once

func Get_Main_decodeProbe() gopurs_runtime.Value {
	once_Main_decodeProbe.Do(func() {
		cache_Main_decodeProbe = gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(Rebox_Main_1405234230_1277236813((&Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64]{1, gopurs_runtime.Func(func(json_0 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_1_0 := gopurs_runtime.Apply(Rebox_Main_1277236813_1405234230(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt())).V0, json_0)
			_ = __local_var_1_0
			var __t3 gopurs_runtime.Value
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382 {
					__local_var_2_1 := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0
					_ = __local_var_2_1
					__t3 = gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: __local_var_2_1})}
					})
					goto end_branch_3
				}
			}
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597 {
					__local_var_2_2 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0
					__t3 = gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(f_3, __local_var_2_2)
					})
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return gopurs_runtime.Apply(__t3, gopurs_runtime.Func(func(value_2 gopurs_runtime.Value) gopurs_runtime.Value {
				observed_3_4 := Call_Main_observe(value_2.IntVal)
				_ = observed_3_4
				var __t5 gopurs_runtime.Value
				{
					if (observed_3_4) < (int64(0)) {
						__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}})}
						goto end_branch_5
					}
				}
				{
					__t5 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(observed_3_4)})}
				}
			end_branch_5:
				return __t5
			}))
		})})))}
	})
	return cache_Main_decodeProbe
}

var cache_Main_decodeTracked gopurs_runtime.Value
var once_Main_decodeTracked sync.Once

func Get_Main_decodeTracked() gopurs_runtime.Value {
	once_Main_decodeTracked.Do(func() {
		cache_Main_decodeTracked = Call_Data_Argonaut_Decode_Class_decodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_cIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})))
	})
	return cache_Main_decodeTracked
}

func Get_Main_tailResult() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_tailResult(v_0_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
					orig := _v.V1
					_ = orig
					return gopurs_runtime.RecordDict1("tail", gopurs_runtime.Int(orig.P_tail))
				}()})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

var cache_Main_customTailDecoder gopurs_runtime.Value
var once_Main_customTailDecoder sync.Once

func Get_Main_customTailDecoder() gopurs_runtime.Value {
	once_Main_customTailDecoder.Do(func() {
		cache_Main_customTailDecoder = gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(value_0 gopurs_runtime.Value, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				_v := Call_Main_tailResult(gopurs_runtime.Value{})
				if _v.V2 {
					return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: func() gopurs_runtime.Value {
						orig := _v.V1
						_ = orig
						return gopurs_runtime.RecordDict1("tail", gopurs_runtime.Int(orig.P_tail))
					}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
		})}))}
	})
	return cache_Main_customTailDecoder
}

func Get_Main_decodeCustom() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(value_0_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refWr_st_1 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_1.Mu.Lock()
		refWr_st_1.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_1.Mu.Unlock()
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither4())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_3 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}
			objFromArr_dst_3 := gopurs_runtime.NewObjectTable(len(objFromArr_src_3), true)
			for _, objFromArr_item_3 := range objFromArr_src_3 {
				objFromArr_dst_3.Set(objFromArr_item_3.V0, objFromArr_item_3.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_3)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict3("a", "b", "c", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)))})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		refRd_st_6 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_6.Mu.Lock()
		refRd_val_6 := refRd_st_6.Val
		refRd_st_6.Mu.Unlock()
		actual_3_5 := refRd_val_6
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_3_5), []int64{int64(1), int64(2), int64(3)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		refWr_st_8 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_8.Mu.Lock()
		refWr_st_8.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_8.Mu.Unlock()
		_dollar___unused_5_9 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither4())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_10 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-2.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-3.0))})}
			objFromArr_dst_10 := gopurs_runtime.NewObjectTable(len(objFromArr_src_10), true)
			for _, objFromArr_item_10 := range objFromArr_src_10 {
				objFromArr_dst_10.Set(objFromArr_item_10.V0, objFromArr_item_10.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_10)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_9
		refRd_st_13 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_13.Mu.Lock()
		refRd_val_13 := refRd_st_13.Val
		refRd_st_13.Mu.Unlock()
		actual_6_12 := refRd_val_13
		_dollar___unused_6_11 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_6_12), []int64{int64(1), int64(-2)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_11
		refWr_st_15 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_15.Mu.Lock()
		refWr_st_15.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_15.Mu.Unlock()
		_dollar___unused_8_16 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither4()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither4())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_17 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}
			objFromArr_dst_17 := gopurs_runtime.NewObjectTable(len(objFromArr_src_17), true)
			for _, objFromArr_item_17 := range objFromArr_src_17 {
				objFromArr_dst_17.Set(objFromArr_item_17.V0, objFromArr_item_17.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_17)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_16
		refRd_st_20 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		actual_9_19 := refRd_val_20
		_dollar___unused_9_18 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_9_19), []int64{int64(1)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_18
		_dollar___unused_10_21 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither1())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_22 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}
			objFromArr_dst_22 := gopurs_runtime.NewObjectTable(len(objFromArr_src_22), true)
			for _, objFromArr_item_22 := range objFromArr_src_22 {
				objFromArr_dst_22.Set(objFromArr_item_22.V0, objFromArr_item_22.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_22)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("a", "b", gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_21
		_dollar___unused_11_23 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither1())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_24 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}
			objFromArr_dst_24 := gopurs_runtime.NewObjectTable(len(objFromArr_src_24), true)
			for _, objFromArr_item_24 := range objFromArr_src_24 {
				objFromArr_dst_24.Set(objFromArr_item_24.V0, objFromArr_item_24.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_24)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("a", "b", gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_23
		_dollar___unused_12_25 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither2()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither2())), BoxRec_Main_29701614(GRec_Main_29701614{gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_outerIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
			objFromArr_src_27 := []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
				objFromArr_src_26 := gopurs_runtime.ArrayValues(gopurs_runtime.Array(nil))
				objFromArr_dst_26 := gopurs_runtime.NewObjectTable(len(objFromArr_src_26), true)
				for _, objFromArr_item_26 := range objFromArr_src_26 {
					objFromArr_tup_26 := (*Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value])(objFromArr_item_26.UnsafePtr)
					_ = objFromArr_tup_26
					objFromArr_dst_26.Set(objFromArr_tup_26.V0.StrVal(), objFromArr_tup_26.V1)
				}
				return gopurs_runtime.ObjectTableVal(objFromArr_dst_26)
			}())})}
			objFromArr_dst_27 := gopurs_runtime.NewObjectTable(len(objFromArr_src_27), true)
			for _, objFromArr_item_27 := range objFromArr_src_27 {
				objFromArr_dst_27.Set(objFromArr_item_27.V0, objFromArr_item_27.V1)
			}
			return gopurs_runtime.ObjectTableVal(objFromArr_dst_27)
		}())), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_25
		refWr_st_29 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_29.Mu.Lock()
		refWr_st_29.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_29.Mu.Unlock()
		first_14_30 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		second_15_31 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		refRd_st_34 := gopurs_runtime.AsEffectRef(first_14_30)
		refRd_st_34.Mu.Lock()
		refRd_val_34 := refRd_st_34.Val
		refRd_st_34.Mu.Unlock()
		actual_16_33 := refRd_val_34
		_dollar___unused_16_32 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither3()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither3())), BoxRec_Main_29701614(GRec_Main_29701614{actual_16_33, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("head", "tail", gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(41)))})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_32
		refRd_st_37 := gopurs_runtime.AsEffectRef(second_15_31)
		refRd_st_37.Mu.Lock()
		refRd_val_37 := refRd_st_37.Val
		refRd_st_37.Mu.Unlock()
		actual_17_36 := refRd_val_37
		_dollar___unused_17_35 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither3()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither3())), BoxRec_Main_29701614(GRec_Main_29701614{actual_17_36, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordDict2("head", "tail", gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(41)))})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_35
		_dollar___unused_18_38 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})))), BoxRec_Main_2478088174(GRec_Main_2478088174{func() struct {
			P_tail int64
		} {
			orig := Get_Main_sharedTail()
			_ = orig
			clone := struct {
				P_tail int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "tail" {
					clone.P_tail = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
			return clone
		}(), GRec_Main_161955699{int64(41)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_18_38
		__callback_fn_40 := Get_Record_Unsafe_unsafeHas()
		__callback_arg_41 := "head"
		__callback_arg_42 := func() struct {
			P_tail int64
		} {
			orig := Get_Main_sharedTail()
			_ = orig
			clone := struct {
				P_tail int64
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "tail" {
					clone.P_tail = recordProjection_data.V0.IntVal
					return clone
				}
			}
			clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
			return clone
		}()
		_dollar___unused_19_39 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), BoxRec_Main_4106090606(GRec_Main_4106090606{(func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_41, __callback_arg_42)
			}
			return gopurs_runtime.Apply2(__callback_fn_40, gopurs_runtime.Str(__callback_arg_41), func() gopurs_runtime.Value {
				orig := __callback_arg_42
				_ = orig
				return gopurs_runtime.RecordDict1("tail", gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_40)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_39
		refRd_st_45 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_45.Mu.Lock()
		refRd_val_45 := refRd_st_45.Val
		refRd_st_45.Mu.Unlock()
		actual_20_44 := refRd_val_45
		_dollar___unused_20_43 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_20_44), []int64{int64(100), int64(100)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_43
		refWr_st_47 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_47.Mu.Lock()
		refWr_st_47.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_47.Mu.Unlock()
		_dollar___unused_22_48 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqEither3()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showEither3())), BoxRec_Main_29701614(GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Get_Foreign_Object_empty())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}})}}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_48
		refRd_st_51 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_51.Mu.Lock()
		refRd_val_51 := refRd_st_51.Val
		refRd_st_51.Mu.Unlock()
		actual_23_50 := refRd_val_51
		_dollar___unused_23_49 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))})), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main_showArray())), BoxRec_Main_885756974(GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_23_50), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_49
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_Probe(x_0 int64) int64 {
	return x_0
}

func Call_Main_object(x_0 []*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) gopurs_runtime.Value {
	return Data_Argonaut_Core_FromObject_nativeWorker(func() gopurs_runtime.Value {
		objFromArr_src_0 := x_0
		objFromArr_dst_0 := gopurs_runtime.NewObjectTable(len(objFromArr_src_0), true)
		for _, objFromArr_item_0 := range objFromArr_src_0 {
			objFromArr_dst_0.Set(objFromArr_item_0.V0, objFromArr_item_0.V1)
		}
		return gopurs_runtime.ObjectTableVal(objFromArr_dst_0)
	}())
}

func Call_Main_observe(value_0 int64) int64 {
	return gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		refMod_ref_1 := Get_Main_calls()
		refMod_st_1 := gopurs_runtime.AsEffectRef(refMod_ref_1)
		refMod_st_1.Mu.Lock()
		refMod_cur_1 := refMod_st_1.Val
		refMod_st_1.Val = gopurs_runtime.Apply2(Get_Data_Semigroup_concatArray(), refMod_cur_1, gopurs_runtime.IntArray([]int64{value_0}))
		refMod_val_1 := gopurs_runtime.Value{}
		_ = refMod_val_1
		refMod_st_1.Mu.Unlock()
		return gopurs_runtime.Int(value_0)
	})).IntVal
}

func Call_Main_tailResult(v_0 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Main_161955699
	V2 bool
} {
	var __t0 struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_tail int64
		}
		V2 bool
	}
	{
		if (Call_Main_observe(int64(100))) == (int64(100)) {
			__t0 = struct {
				V0 gopurs_runtime.Value
				V1 GRec_Main_161955699
				V2 bool
			}{gopurs_runtime.Value{}, func() struct {
				P_tail int64
			} {
				orig := Get_Main_sharedTail()
				_ = orig
				clone := struct {
					P_tail int64
				}{}
				if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
					recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
					if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "tail" {
						clone.P_tail = recordProjection_data.V0.IntVal
						return clone
					}
				}
				clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
				return clone
			}(), true}
			goto end_branch_0
		}
	}
	{
		__t0 = struct {
			V0 gopurs_runtime.Value
			V1 GRec_Main_161955699
			V2 bool
		}{gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}, struct {
			P_tail int64
		}{}, false}
	}
end_branch_0:
	return __t0
}

func Call_Main_decodeCustom(value_0 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Main_617181510
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_head int64
			P_tail int64
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply2(Call_Data_Argonaut_Decode_Class_gDecodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, Get_Main_headIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}))), value_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
		if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
			return struct {
				V0 gopurs_runtime.Value
				V1 struct {
					P_head int64
					P_tail int64
				}
				V2 bool
			}{V0: gopurs_runtime.Value{}, V1: UnboxRec_Main_617181510((*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0), V2: true}
		}
		return struct {
			V0 gopurs_runtime.Value
			V1 struct {
				P_head int64
				P_tail int64
			}
			V2 bool
		}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct {
			P_head int64
			P_tail int64
		}{}, V2: false}
	}()
}

func Rebox_Main_1053099733_3790796878(in *Constructor_Data_Eq_Eq[int64]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_1277236813_1405234230(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64])(unsafe.Pointer(in))
}

func Rebox_Main_138441832_3103076375(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}
	out.V0 = in.V0.StrVal()
	out.V1 = in.V1
	return out
}

func Rebox_Main_1386611502_1469227923(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[[]int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[[]int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1405234230_1277236813(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2051655826(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_161955699] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_tail int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func UnboxRec_Main_617181510(orig gopurs_runtime.Value) GRec_Main_617181510 {
	_ = orig
	clone := struct {
		P_head int64
		P_tail int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "head" && recordProjection_keys.K1 == "tail" {
			clone.P_head = recordProjection_value0
			clone.P_tail = recordProjection_value1
			return clone
		}
	}
	clone.P_head = gopurs_runtime.RecordGet(orig, "head").IntVal
	clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
	return clone
}

func BoxRec_Main_2478088174(orig GRec_Main_2478088174) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", func() gopurs_runtime.Value {
		orig := orig.P_actual
		_ = orig
		return gopurs_runtime.RecordDict1("tail", gopurs_runtime.Int(orig.P_tail))
	}(), func() gopurs_runtime.Value {
		orig := orig.P_expected
		_ = orig
		return gopurs_runtime.RecordDict1("tail", gopurs_runtime.Int(orig.P_tail))
	}())
}

func BoxRec_Main_29701614(orig GRec_Main_29701614) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", orig.P_actual, orig.P_expected)
}

func BoxRec_Main_4106090606(orig GRec_Main_4106090606) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Bool(orig.P_actual), gopurs_runtime.Bool(orig.P_expected))
}

func BoxRec_Main_617181510(orig GRec_Main_617181510) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("head", "tail", gopurs_runtime.Int(orig.P_head), gopurs_runtime.Int(orig.P_tail))
}

func BoxRec_Main_885756974(orig GRec_Main_885756974) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.IntArray(orig.P_actual), gopurs_runtime.IntArray(orig.P_expected))
}
