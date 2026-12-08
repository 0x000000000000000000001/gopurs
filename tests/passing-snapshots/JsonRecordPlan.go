package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_161955699 = struct {
	P_tail int64
}

type GRec_Main_29701614 = struct {
	P_actual   gopurs_runtime.Value
	P_expected gopurs_runtime.Value
}

type GRec_Main_617181510 = struct {
	P_head int64
	P_tail int64
}

type GRec_Main_885756974 = struct {
	P_actual   []int64
	P_expected []int64
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatArray()
}

var cache_Main_pure gopurs_runtime.Value
var once_Main_pure sync.Once

func Get_Main_pure() gopurs_runtime.Value {
	once_Main_pure.Do(func() {
		cache_Main_pure = gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1
	})
	return cache_Main_pure
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.RecordGet(Get_Data_Either_bindEither(), "bind")
	})
	return cache_Main_bind
}

var cache_Main_decodeJson gopurs_runtime.Value
var once_Main_decodeJson sync.Once

func Get_Main_decodeJson() gopurs_runtime.Value {
	once_Main_decodeJson.Do(func() {
		cache_Main_decodeJson = Rebox_Main_1277236813_1405234230(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt())).V0
	})
	return cache_Main_decodeJson
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.IntVal, a2_1_box.IntVal))
	})
}

var cache_Main_cIsSymbol gopurs_runtime.Value
var once_Main_cIsSymbol sync.Once

func Get_Main_cIsSymbol() gopurs_runtime.Value {
	once_Main_cIsSymbol.Do(func() {
		cache_Main_cIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("c", 1)
		}))
	})
	return cache_Main_cIsSymbol
}

var cache_Main_bIsSymbol gopurs_runtime.Value
var once_Main_bIsSymbol sync.Once

func Get_Main_bIsSymbol() gopurs_runtime.Value {
	once_Main_bIsSymbol.Do(func() {
		cache_Main_bIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("b", 1)
		}))
	})
	return cache_Main_bIsSymbol
}

var cache_Main_aIsSymbol gopurs_runtime.Value
var once_Main_aIsSymbol sync.Once

func Get_Main_aIsSymbol() gopurs_runtime.Value {
	once_Main_aIsSymbol.Do(func() {
		cache_Main_aIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("a", 1)
		}))
	})
	return cache_Main_aIsSymbol
}

var cache_Main_gDecodeJsonCons gopurs_runtime.Value
var once_Main_gDecodeJsonCons sync.Once

func Get_Main_gDecodeJsonCons() gopurs_runtime.Value {
	once_Main_gDecodeJsonCons.Do(func() {
		cache_Main_gDecodeJsonCons = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0())
	})
	return cache_Main_gDecodeJsonCons
}

var cache_Main_headIsSymbol gopurs_runtime.Value
var once_Main_headIsSymbol sync.Once

func Get_Main_headIsSymbol() gopurs_runtime.Value {
	once_Main_headIsSymbol.Do(func() {
		cache_Main_headIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("head", 4)
		}))
	})
	return cache_Main_headIsSymbol
}

var cache_Main_discard1 gopurs_runtime.Value
var once_Main_discard1 sync.Once

func Get_Main_discard1() gopurs_runtime.Value {
	once_Main_discard1.Do(func() {
		cache_Main_discard1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard1
}

func Get_Main_eqEither() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_eqEither)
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

func Get_Main_showEither() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_showEither)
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
		cache_Main_showRecordFieldsCons = gopurs_runtime.Apply(Get_Data_Show_showRecordFieldsCons(), Get_Main_aIsSymbol())
	})
	return cache_Main_showRecordFieldsCons
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__946142709()
}

func Get_Main_negate() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Float(Call_Main_negate(a_0_box.FloatVal()))
	})
}

func Get_Main_negate1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(a_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_negate1(a_0_box.IntVal))
	})
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__164603117()
}

var cache_Main_decodeJson1 gopurs_runtime.Value
var once_Main_decodeJson1 sync.Once

func Get_Main_decodeJson1() gopurs_runtime.Value {
	once_Main_decodeJson1.Do(func() {
		cache_Main_decodeJson1 = gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson")
	})
	return cache_Main_decodeJson1
}

var cache_Main_outerIsSymbol gopurs_runtime.Value
var once_Main_outerIsSymbol sync.Once

func Get_Main_outerIsSymbol() gopurs_runtime.Value {
	once_Main_outerIsSymbol.Do(func() {
		cache_Main_outerIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("outer", 5)
		}))
	})
	return cache_Main_outerIsSymbol
}

var cache_Main_requiredIsSymbol gopurs_runtime.Value
var once_Main_requiredIsSymbol sync.Once

func Get_Main_requiredIsSymbol() gopurs_runtime.Value {
	once_Main_requiredIsSymbol.Do(func() {
		cache_Main_requiredIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("required", 8)
		}))
	})
	return cache_Main_requiredIsSymbol
}

func Get_Main_assertEqual2() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__299288354()
}

var cache_Main_decodeJson2 gopurs_runtime.Value
var once_Main_decodeJson2 sync.Once

func Get_Main_decodeJson2() gopurs_runtime.Value {
	once_Main_decodeJson2.Do(func() {
		cache_Main_decodeJson2 = gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_outerIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson")
	})
	return cache_Main_decodeJson2
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

var cache_Main_tailIsSymbol gopurs_runtime.Value
var once_Main_tailIsSymbol sync.Once

func Get_Main_tailIsSymbol() gopurs_runtime.Value {
	once_Main_tailIsSymbol.Do(func() {
		cache_Main_tailIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("tail", 4)
		}))
	})
	return cache_Main_tailIsSymbol
}

var cache_Main_eqRowCons1 gopurs_runtime.Value
var once_Main_eqRowCons1 sync.Once

func Get_Main_eqRowCons1() gopurs_runtime.Value {
	once_Main_eqRowCons1.Do(func() {
		cache_Main_eqRowCons1 = func() gopurs_runtime.Value {
			orig := struct {
				P_eqRecord gopurs_runtime.Value
			}{gopurs_runtime.Func3(func(v_0 gopurs_runtime.Value, ra_1 gopurs_runtime.Value, rb_2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Bool((gopurs_runtime.RecordGet(ra_1, "tail").IntVal) == (gopurs_runtime.RecordGet(rb_2, "tail").IntVal))
			})}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_eqRecord)
		}()
	})
	return cache_Main_eqRowCons1
}

var cache_Main_showRecordFieldsConsNil gopurs_runtime.Value
var once_Main_showRecordFieldsConsNil sync.Once

func Get_Main_showRecordFieldsConsNil() gopurs_runtime.Value {
	once_Main_showRecordFieldsConsNil.Do(func() {
		cache_Main_showRecordFieldsConsNil = Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))})
	})
	return cache_Main_showRecordFieldsConsNil
}

func Get_Main_assertEqual3() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2769519257()
}

func Get_Main_assertEqual4() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__1453704384()
}

func Get_Main_assertEqual5() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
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

var cache_Main_sharedTail gopurs_runtime.Value
var once_Main_sharedTail sync.Once

func Get_Main_sharedTail() gopurs_runtime.Value {
	once_Main_sharedTail.Do(func() {
		cache_Main_sharedTail = func() gopurs_runtime.Value {
			orig := struct {
				P_tail int64
			}{int64(41)}
			_ = orig
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_tail))
		}()
	})
	return cache_Main_sharedTail
}

var cache_Main_object gopurs_runtime.Value
var once_Main_object sync.Once

func Get_Main_object() gopurs_runtime.Value {
	once_Main_object.Do(func() {
		cache_Main_object = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Foreign_Object_fromFoldable(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))
			return gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return Data_Argonaut_Core_FromObject_nativeWorker(gopurs_runtime.Apply(__local_var_0_0, x_1))
			})
		}()
	})
	return cache_Main_object
}

func Call_Main_eqProbe___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	return (x_0.IntVal) == (y_1.IntVal)
}

var cache_Main_eqProbe gopurs_runtime.Value
var once_Main_eqProbe sync.Once

func Get_Main_eqProbe() gopurs_runtime.Value {
	once_Main_eqProbe.Do(func() {
		cache_Main_eqProbe = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqProbe___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqProbe
}

func Get_Main_assertEqual6() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__897413699()
}

var cache_Main_calls gopurs_runtime.Value
var once_Main_calls sync.Once

func Get_Main_calls() gopurs_runtime.Value {
	once_Main_calls.Do(func() {
		cache_Main_calls = gopurs_runtime.Apply(Get_Effect_Unsafe_unsafePerformEffect(), gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.IntArray([]int64{})))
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
			var __t5 gopurs_runtime.Value
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382 {
					__local_var_2_1 := (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0
					__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: __local_var_2_1}))}
					goto end_branch_5
				}
			}
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597 {
					__local_var_2_2 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0
					observed_5_3 := Call_Main_observe(__local_var_2_2.IntVal)
					_ = observed_5_3
					var __t4 gopurs_runtime.Value
					{
						if (observed_5_3) < (int64(0)) {
							__t4 = gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}
							goto end_branch_4
						}
					}
					{
						__t4 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(observed_5_3)}))}
					}
				end_branch_4:
					__t5 = __t4
					goto end_branch_5
				}
			}
			{
				__t5 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_5:
			return __t5
		})})))}
	})
	return cache_Main_decodeProbe
}

var cache_Main_gDecodeJsonCons1 gopurs_runtime.Value
var once_Main_gDecodeJsonCons1 sync.Once

func Get_Main_gDecodeJsonCons1() gopurs_runtime.Value {
	once_Main_gDecodeJsonCons1.Do(func() {
		cache_Main_gDecodeJsonCons1 = Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2())
	})
	return cache_Main_gDecodeJsonCons1
}

var cache_Main_decodeTracked gopurs_runtime.Value
var once_Main_decodeTracked sync.Once

func Get_Main_decodeTracked() gopurs_runtime.Value {
	once_Main_decodeTracked.Do(func() {
		cache_Main_decodeTracked = Call_Data_Argonaut_Decode_Class_decodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_cIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})))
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
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_tail))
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
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_tail))
					}()})}
				}
				return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
			}()
		})}))}
	})
	return cache_Main_customTailDecoder
}

var cache_Main_gDecodeJson gopurs_runtime.Value
var once_Main_gDecodeJson sync.Once

func Get_Main_gDecodeJson() gopurs_runtime.Value {
	once_Main_gDecodeJson.Do(func() {
		cache_Main_gDecodeJson = gopurs_runtime.RecordGet(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, Get_Main_headIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), "gDecodeJson")
	})
	return cache_Main_gDecodeJson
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
		_dollar___unused_2_2 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__897413699(GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))})}, 2339352186, Rebox_Main_3103076375_138441832))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_3, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(3)))}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		refRd_st_5 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		actual_3_4 := refRd_val_5
		_dollar___unused_3_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_3_4), []int64{int64(1), int64(2), int64(3)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		refWr_st_7 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_7.Mu.Lock()
		refWr_st_7.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_7.Mu.Unlock()
		_dollar___unused_5_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__897413699(GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-2.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(-3.0))})}, 2339352186, Rebox_Main_3103076375_138441832))), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 2887704423, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_TypeMismatch{1, "negative probe"}))}}))}}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_8
		refRd_st_11 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_11.Mu.Lock()
		refRd_val_11 := refRd_st_11.Val
		refRd_st_11.Mu.Unlock()
		actual_6_10 := refRd_val_11
		_dollar___unused_6_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_6_10), []int64{int64(1), int64(-2)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_6_9
		refWr_st_13 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_13.Mu.Lock()
		refWr_st_13.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_13.Mu.Unlock()
		_dollar___unused_8_14 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__897413699(GRec_Main_29701614{gopurs_runtime.Apply(Get_Main_decodeTracked(), gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "c", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(3.0))})}, 2339352186, Rebox_Main_3103076375_138441832))), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "b", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_14
		refRd_st_17 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_17.Mu.Lock()
		refRd_val_17 := refRd_st_17.Val
		refRd_st_17.Mu.Unlock()
		actual_9_16 := refRd_val_17
		_dollar___unused_9_15 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_9_16), []int64{int64(1)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_15
		_dollar___unused_10_18 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__164603117(GRec_Main_29701614{gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson"), gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))})}, 2339352186, Rebox_Main_3103076375_138441832))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_18
		_dollar___unused_11_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__164603117(GRec_Main_29701614{gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_bIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), Get_Main_aIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson"), gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "a", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(7.0))}), (&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "b", Get_Data_Argonaut_Core_jsonNull()})}, 2339352186, Rebox_Main_3103076375_138441832))), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_4, gopurs_runtime.Int(int64(7)), gopurs_runtime.Value{Type: 9, IntVal: 930809136})}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_19
		_dollar___unused_12_20 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__299288354(GRec_Main_29701614{gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_requiredIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}))), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_outerIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{}), "decodeJson"), gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{(&Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{1, "outer", gopurs_runtime.Apply(Get_Main_object(), gopurs_runtime.BoxReboxedStructPtrSlice([]*Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]{}, 2339352186, Rebox_Main_3103076375_138441832))})}, 2339352186, Rebox_Main_3103076375_138441832))), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "outer", gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "required", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_20
		refWr_st_22 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_22.Mu.Lock()
		refWr_st_22.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_22.Mu.Unlock()
		first_14_23 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(1.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		second_15_24 := gopurs_runtime.NewEffectRef(func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Call_Foreign_Object_singleton__2505508685("head", Data_Argonaut_Core_FromNumber_nativeWorker(gopurs_runtime.Float(2.0))))
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}())
		refRd_st_27 := gopurs_runtime.AsEffectRef(first_14_23)
		refRd_st_27.Mu.Lock()
		refRd_val_27 := refRd_st_27.Val
		refRd_st_27.Mu.Unlock()
		actual_16_26 := refRd_val_27
		_dollar___unused_16_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__2769519257(GRec_Main_29701614{actual_16_26, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(int64(1)), gopurs_runtime.Int(int64(41)))}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_16_25
		refRd_st_30 := gopurs_runtime.AsEffectRef(second_15_24)
		refRd_st_30.Mu.Lock()
		refRd_val_30 := refRd_st_30.Val
		refRd_st_30.Mu.Unlock()
		actual_17_29 := refRd_val_30
		_dollar___unused_17_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__2769519257(GRec_Main_29701614{actual_17_29, gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(int64(2)), gopurs_runtime.Int(int64(41)))}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_28
		_dollar___unused_18_31 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___704796054(Rebox_Main_1386611502_398318450(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Main___cached_dict_3())), "", struct {
			P_actual   GRec_Main_161955699
			P_expected GRec_Main_161955699
		}{func() struct {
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
		_ = _dollar___unused_18_31
		__callback_fn_33 := Get_Record_Unsafe_unsafeHas()
		__callback_arg_34 := "head"
		__callback_arg_35 := func() struct {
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
		_dollar___unused_19_32 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", struct {
			P_actual   bool
			P_expected bool
		}{(func(__native_callback func(string, GRec_Main_161955699) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_34, __callback_arg_35)
			}
			return gopurs_runtime.Apply2(__callback_fn_33, gopurs_runtime.Str(__callback_arg_34), func() gopurs_runtime.Value {
				orig := __callback_arg_35
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(orig.P_tail))
			}())
		}(gopurs_runtime.FunctionData[func(string, GRec_Main_161955699) gopurs_runtime.Value](__callback_fn_33)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_19_32
		refRd_st_38 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_38.Mu.Lock()
		refRd_val_38 := refRd_st_38.Val
		refRd_st_38.Mu.Unlock()
		actual_20_37 := refRd_val_38
		_dollar___unused_20_36 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_20_37), []int64{int64(100), int64(100)}}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_36
		refWr_st_40 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refWr_st_40.Mu.Lock()
		refWr_st_40.Val = gopurs_runtime.IntArray([]int64{})
		refWr_st_40.Mu.Unlock()
		_dollar___unused_22_41 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__2769519257(GRec_Main_29701614{func() gopurs_runtime.Value {
			_v := Call_Main_decodeCustom(Get_Foreign_Object_empty())
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_617181510(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}(), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer((&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Value{Type: 9, IntVal: 1896025177, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Decode_Error_AtKey{1, "head", gopurs_runtime.Value{Type: 9, IntVal: 3199441748, UnsafePtr: unsafe.Pointer(nil)}}))}}))}}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_41
		refRd_st_44 := gopurs_runtime.AsEffectRef(Get_Main_calls())
		refRd_st_44.Mu.Lock()
		refRd_val_44 := refRd_st_44.Val
		refRd_st_44.Mu.Unlock()
		actual_23_43 := refRd_val_44
		_dollar___unused_23_42 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___3119790530((&Constructor_Data_Show_Show[[]int64]{1, gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showIntImpl())}), "", GRec_Main_885756974{gopurs_runtime.UnboxIntArray(actual_23_43), []int64{}}), gopurs_runtime.Value{})
		_ = _dollar___unused_23_42
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Argonaut_Decode_Class_decodeFieldMaybe(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonInt()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Main_decodeProbe()))})
	})
	return cache_Main___cached_dict_2
}

var cache_Main___cached_dict_3 gopurs_runtime.Value
var once_Main___cached_dict_3 sync.Once

func Get_Main___cached_dict_3() gopurs_runtime.Value {
	once_Main___cached_dict_3.Do(func() {
		cache_Main___cached_dict_3 = Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_tailIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}))
	})
	return cache_Main___cached_dict_3
}

func Call_Main_lessThan(a1_0 int64, a2_1 int64) bool {
	return (a1_0) < (a2_1)
}

func Call_Main_eqEither(dictEq1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_1 gopurs_runtime.Value, y_2 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if x_1.Type == 9 && x_1.IntVal == 3711209382 {
				var __t_and_16 bool = false
				if y_2.Type == 9 && y_2.IntVal == 3711209382 {
					var __t15 bool
					{
						var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_3
						if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 2887704423 {
							var __t_tag_4 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_4
							__t15 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2887704423) && (((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_TypeMismatch)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0))
							goto end_branch_15
						}
					}
					{
						var __t_tag_5 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_5
						if __t_tag_5.Type == 9 && __t_tag_5.IntVal == 2101242581 {
							var __t_tag_6 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_6
							var __t_and_8 bool = false
							if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 2101242581 {
								var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.UncurriedApp5(Get_Data_Argonaut_Core__compare(), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0, (*Constructor_Data_Argonaut_Decode_Error_UnexpectedValue)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)
								_ = __t_tag_7
								__t_and_8 = (uint32(__t_tag_7.IntVal) == 902936544)
							}
							__t15 = __t_and_8
							goto end_branch_15
						}
					}
					{
						var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_9
						if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1044667600 {
							var __t_tag_10 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_10
							__t15 = (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 1044667600) && ((((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtIndex)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_11 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_11
						if __t_tag_11.Type == 9 && __t_tag_11.IntVal == 1896025177 {
							var __t_tag_12 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_12
							__t15 = (__t_tag_12.Type == 9 && __t_tag_12.IntVal == 1896025177) && ((((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_AtKey)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_13 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_13
						if __t_tag_13.Type == 9 && __t_tag_13.IntVal == 2718035288 {
							var __t_tag_14 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_14
							__t15 = (__t_tag_14.Type == 9 && __t_tag_14.IntVal == 2718035288) && ((((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V0) == ((*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V0)) && ((gopurs_runtime.Apply2(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_eqJsonDecodeError()).V0, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0.UnsafePtr).V1, (*Constructor_Data_Argonaut_Decode_Error_Named)((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0.UnsafePtr).V1).IntVal) != (0)))
							goto end_branch_15
						}
					}
					{
						var __t_tag_0 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0
						_ = __t_tag_0
						var __t_and_2 bool = false
						if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 3199441748 {
							var __t_tag_1 gopurs_runtime.Value = (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0
							_ = __t_tag_1
							__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 3199441748)
						}
						__t15 = __t_and_2
					}
				end_branch_15:
					__t_and_16 = __t15
				}
				return gopurs_runtime.Bool(__t_and_16)
			}
		}
		{
			return gopurs_runtime.Bool((x_1.Type == 9 && x_1.IntVal == 2465973597) && ((y_2.Type == 9 && y_2.IntVal == 2465973597) && ((gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictEq1_0, "eq"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(x_1.UnsafePtr).V0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(y_2.UnsafePtr).V0).IntVal) != (0))))
		}
	})}))}
}

func Call_Main_showEither(dictShow1_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		{
			if v_1.Type == 9 && v_1.IntVal == 3711209382 {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Left ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Error_showJsonDecodeError()).V0, (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
			}
		}
		{
			if v_1.Type == 9 && v_1.IntVal == 2465973597 {
				return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(Right ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow1_0, "show"), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_1.UnsafePtr).V0).StrVal(), ")"))
			}
		}
		{
			return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	})}))}
}

func Call_Main_negate(a_0 float64) float64 {
	return -(a_0)
}

func Call_Main_negate1(a_0 int64) int64 {
	return gopurs_runtime.IntNegate(a_0)
}

func Call_Main_Probe(x_0 int64) int64 {
	return x_0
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
		_v := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_0()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Main_customTailDecoder()))}, Get_Main_headIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{}), "gDecodeJson"), value_0, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})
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

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("head", "tail")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_1277236813_1405234230(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64])(unsafe.Pointer(in))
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

func Rebox_Main_1386611502_398318450(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[GRec_Main_161955699] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[struct {
		P_tail int64
	}])(unsafe.Pointer(in))
}

func Rebox_Main_1405234230_1277236813(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[int64]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_3103076375_138441832(in *Constructor_Data_Tuple_Tuple[string, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	out.V1 = in.V1
	return out
}

func UnboxRec_Main_617181510(orig gopurs_runtime.Value) GRec_Main_617181510 {
	_ = orig
	clone := struct {
		P_head int64
		P_tail int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_0() || (recordProjection_keys != nil && recordProjection_keys.K0 == "head" && recordProjection_keys.K1 == "tail") {
			clone.P_head = recordProjection_value0
			clone.P_tail = recordProjection_value1
			return clone
		}
	}
	clone.P_head = gopurs_runtime.RecordGet(orig, "head").IntVal
	clone.P_tail = gopurs_runtime.RecordGet(orig, "tail").IntVal
	return clone
}

func BoxRec_Main_617181510(orig GRec_Main_617181510) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_5, gopurs_runtime.Int(orig.P_head), gopurs_runtime.Int(orig.P_tail))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("eqRecord")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("tail")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys3("a", "b", "c")

var GopursRecordKeys_4d61696e_4 = gopurs_runtime.InternRecordKeys2("a", "b")

var GopursRecordKeys_4d61696e_5 = gopurs_runtime.InternRecordKeys2("head", "tail")
