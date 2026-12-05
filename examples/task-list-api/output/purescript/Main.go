package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2174585445 = struct {
	P_body   string
	P_method string
	P_path   string
}

type GRec_Main_2982039422 = struct {
	P_body   string
	P_status int64
}

type GRec_Main_3259803923 = struct {
	P_status string
}

type GRec_Main_3274860764 = struct {
	P_completed bool
	P_id        string
	P_title     string
}

type GRec_Main_406147039 = struct {
	P_error string
}

func Get_Main_gEncodeJsonCons() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Main_gEncodeJsonCons)
}

func Get_Main_gEncodeJsonCons1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_gEncodeJsonCons1)
}

var cache_Main_encodeRecord gopurs_runtime.Value
var once_Main_encodeRecord sync.Once

func Get_Main_encodeRecord() gopurs_runtime.Value {
	once_Main_encodeRecord.Do(func() {
		cache_Main_encodeRecord = gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Main_1714085053_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_406147039]{1, gopurs_runtime.Func(func(rec_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("error", 5), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_0, "error"))), Get_Foreign_Object_empty()))
		})})))}
	})
	return cache_Main_encodeRecord
}

var cache_Main_bindExceptT gopurs_runtime.Value
var once_Main_bindExceptT sync.Once

func Get_Main_bindExceptT() gopurs_runtime.Value {
	once_Main_bindExceptT.Do(func() {
		cache_Main_bindExceptT = gopurs_runtime.Value{Type: 9, IntVal: 4032919565, UnsafePtr: unsafe.Pointer((&Constructor_Control_Bind_Bind[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main___cached_dict_0()
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return Get_Main___cached_dict_0()
		}), gopurs_runtime.Func2(func(v_0 gopurs_runtime.Value, k_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if v_0.Type == 9 && v_0.IntVal == 3711209382 {
					__t0 = v_0
					goto end_branch_0
				}
			}
			{
				if v_0.Type == 9 && v_0.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Apply(k_1, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0)
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_bindExceptT
}

var cache_Main_functorExceptT gopurs_runtime.Value
var once_Main_functorExceptT sync.Once

func Get_Main_functorExceptT() gopurs_runtime.Value {
	once_Main_functorExceptT.Do(func() {
		cache_Main_functorExceptT = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer((&Constructor_Data_Functor_Functor[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if m_1.Type == 9 && m_1.IntVal == 3711209382 {
					__t0 = m_1
					goto end_branch_0
				}
			}
			{
				if m_1.Type == 9 && m_1.IntVal == 2465973597 {
					__t0 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(f_0, (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0)})}
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_functorExceptT
}

var cache_Main_applicativeExceptT gopurs_runtime.Value
var once_Main_applicativeExceptT sync.Once

func Get_Main_applicativeExceptT() gopurs_runtime.Value {
	once_Main_applicativeExceptT.Do(func() {
		cache_Main_applicativeExceptT = gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer((&Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Main___cached_dict_0()
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return Get_Main___cached_dict_0()
		}), gopurs_runtime.Func(func(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: x_0})}
		})}))}
	})
	return cache_Main_applicativeExceptT
}

func Get_Main_throwError() gopurs_runtime.Value {
	return Get_Effect_Aff__throwError()
}

var cache_Main_showNonEmptyList gopurs_runtime.Value
var once_Main_showNonEmptyList sync.Once

func Get_Main_showNonEmptyList() gopurs_runtime.Value {
	once_Main_showNonEmptyList.Do(func() {
		cache_Main_showNonEmptyList = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Main_4061813263_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 string
			{
				var __t_tag_2 gopurs_runtime.Value = (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V1
				_ = __t_tag_2
				if __t_tag_2.Type == 9 && __t_tag_2.IntVal == 1358893437 && __t_tag_2.UnsafePtr == nil {
					__t3 = "Nil"
					goto end_branch_3
				}
			}
			__t3 = Call_Main___gopurs_cold_branch_0(v_0)
		end_branch_3:
			return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(NonEmptyList (NonEmpty ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Foreign_showForeignError()).V0, (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0).StrVal(), " ", __t3), "))"))
		})})))}
	})
	return cache_Main_showNonEmptyList
}

func Get_Main_pure() gopurs_runtime.Value {
	return Get_Effect_Aff__pure()
}

var cache_Main_titleIsSymbol gopurs_runtime.Value
var once_Main_titleIsSymbol sync.Once

func Get_Main_titleIsSymbol() gopurs_runtime.Value {
	once_Main_titleIsSymbol.Do(func() {
		cache_Main_titleIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("title", 5)
		}))
	})
	return cache_Main_titleIsSymbol
}

var cache_Main_completedIsSymbol gopurs_runtime.Value
var once_Main_completedIsSymbol sync.Once

func Get_Main_completedIsSymbol() gopurs_runtime.Value {
	once_Main_completedIsSymbol.Do(func() {
		cache_Main_completedIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("completed", 9)
		}))
	})
	return cache_Main_completedIsSymbol
}

func Get_Main_encodeRecord1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_encodeRecord1)
}

var cache_Main_encodeRecord2 gopurs_runtime.Value
var once_Main_encodeRecord2 sync.Once

func Get_Main_encodeRecord2() gopurs_runtime.Value {
	once_Main_encodeRecord2.Do(func() {
		cache_Main_encodeRecord2 = gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Main_2665385182_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_3274860764]{1, gopurs_runtime.Func(func(rec_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("completed", 9), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.RecordGet(rec_0, "completed"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("id", 2), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_0, "id"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("title", 5), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_0, "title"))), Get_Foreign_Object_empty()))))
		})})))}
	})
	return cache_Main_encodeRecord2
}

var cache_Main_encodeRecord3 gopurs_runtime.Value
var once_Main_encodeRecord3 sync.Once

func Get_Main_encodeRecord3() gopurs_runtime.Value {
	once_Main_encodeRecord3.Do(func() {
		cache_Main_encodeRecord3 = gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Main_3689939537_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_3259803923]{1, gopurs_runtime.Func(func(rec_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("status", 6), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_0, "status"))), Get_Foreign_Object_empty()))
		})})))}
	})
	return cache_Main_encodeRecord3
}

var cache_Main_encodeJsonArray gopurs_runtime.Value
var once_Main_encodeJsonArray sync.Once

func Get_Main_encodeJsonArray() gopurs_runtime.Value {
	once_Main_encodeJsonArray.Do(func() {
		cache_Main_encodeJsonArray = func() gopurs_runtime.Value {
			__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), Call_Data_Argonaut_Encode_Class_encodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](func() gopurs_runtime.Value {
				orig := struct {
					P_encodeJson gopurs_runtime.Value
				}{gopurs_runtime.Func(func(rec_0 gopurs_runtime.Value) gopurs_runtime.Value {
					return Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("completed", 9), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.RecordGet(rec_0, "completed"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("id", 2), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_0, "id"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("title", 5), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_0, "title"))), Get_Foreign_Object_empty()))))
				})}
				_ = orig
				return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_encodeJson)
			}())))
			return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(Rebox_Main_2587460280_2831479053((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]GRec_Main_3274860764]{1, gopurs_runtime.Func(func(x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Apply(__local_var_0_0, x_1))
			})})))}
		}()
	})
	return cache_Main_encodeJsonArray
}

var cache_Main_decodeRecord gopurs_runtime.Value
var once_Main_decodeRecord sync.Once

func Get_Main_decodeRecord() gopurs_runtime.Value {
	once_Main_decodeRecord.Do(func() {
		cache_Main_decodeRecord = gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_1()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_titleIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})
	})
	return cache_Main_decodeRecord
}

var cache_Main_decodeRecord1 gopurs_runtime.Value
var once_Main_decodeRecord1 sync.Once

func Get_Main_decodeRecord1() gopurs_runtime.Value {
	once_Main_decodeRecord1.Do(func() {
		cache_Main_decodeRecord1 = gopurs_runtime.Apply(Call_Data_Argonaut_Decode_Class_decodeRecord(gopurs_runtime.Apply4(Call_Data_Argonaut_Decode_Class_gDecodeJsonCons(Get_Main___cached_dict_2()), gopurs_runtime.Value{Type: 9, IntVal: 2727814238, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_GDecodeJson[gopurs_runtime.Value, gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_gDecodeJsonNil()))}, Get_Main_completedIsSymbol(), gopurs_runtime.Value{}, gopurs_runtime.Value{})), gopurs_runtime.Value{})
	})
	return cache_Main_decodeRecord1
}

func Get_Main_liftEffect() gopurs_runtime.Value {
	return Get_Effect_Aff__liftEffect()
}

var cache_Main_void gopurs_runtime.Value
var once_Main_void sync.Once

func Get_Main_void() gopurs_runtime.Value {
	once_Main_void.Do(func() {
		cache_Main_void = gopurs_runtime.Apply(Get_Effect_Aff__map(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Get_Data_Unit_unit()
		}))
	})
	return cache_Main_void
}

func Get_Main_liftEffect1() gopurs_runtime.Value {
	return Get_Effect_Aff__liftEffect()
}

func Get_Main_validId() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_validId(value_0_box.StrVal()))
	})
}

var cache_Main_selectTasks gopurs_runtime.Value = gopurs_runtime.StrWithCodeUnits("SELECT CAST(id AS TEXT), title, completed FROM tasks", 52)

func Get_Main_selectTasks() gopurs_runtime.Value {
	return cache_Main_selectTasks
}

func Get_Main_json() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictEncodeJson_0_box gopurs_runtime.Value, status_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_json(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](dictEncodeJson_0_box), status_1_box.IntVal, value_2_box))
	})
}

func Get_Main_json__1331405843() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(status_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_json__1331405843(status_0_box.IntVal, func() []struct {
			P_completed bool
			P_id        string
			P_title     string
		} {
			arr := gopurs_runtime.ArrayValues(value_1_box)
			unboxed := make([]struct {
				P_completed bool
				P_id        string
				P_title     string
			}, len(arr))
			if len(arr) > 0 && arr[0].Type == gopurs_runtime.TypeRecord3 && arr[0].UnsafePtr != nil {
				_keys0 := (*gopurs_runtime.RecordData3)(arr[0].UnsafePtr).RecordKeys3
				if _keys0 != nil && _keys0.K0 == "completed" && _keys0.K1 == "id" && _keys0.K2 == "title" {
					for i, v := range arr {
						if v.Type == gopurs_runtime.TypeRecord3 && v.UnsafePtr != nil {
							_d := (*gopurs_runtime.RecordData3)(v.UnsafePtr)
							if _d.RecordKeys3 == _keys0 {
								unboxed[i] = struct {
									P_completed bool
									P_id        string
									P_title     string
								}{(_d.V0.IntVal) != (0), _d.V1.StrVal(), _d.V2.StrVal()}
								continue
							}
						}
						unboxed[i] = UnboxRec_Main_3274860764(v)
					}
					return unboxed
				}
			}
			for i, v := range arr {
				unboxed[i] = UnboxRec_Main_3274860764(v)
			}
			return unboxed
		}()))
	})
}

func Get_Main_json__1392555085() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(status_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_json__1392555085(status_0_box.IntVal, func() struct {
			P_error string
		} {
			orig := value_1_box
			_ = orig
			clone := struct {
				P_error string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "error" {
					clone.P_error = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_error = gopurs_runtime.RecordGet(orig, "error").StrVal()
			return clone
		}()))
	})
}

func Get_Main_json__224715117() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(status_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_json__224715117(status_0_box.IntVal, UnboxRec_Main_3274860764(value_1_box)))
	})
}

func Get_Main_json__3405380063() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(status_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_json__3405380063(status_0_box.IntVal, UnboxRec_Main_3274860764(value_1_box)))
	})
}

func Get_Main_json__3496265470() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(status_0_box gopurs_runtime.Value, value_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_json__3496265470(status_0_box.IntVal, func() struct {
			P_status string
		} {
			orig := value_1_box
			_ = orig
			clone := struct {
				P_status string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "status" {
					clone.P_status = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_status = gopurs_runtime.RecordGet(orig, "status").StrVal()
			return clone
		}()))
	})
}

func Get_Main_failure() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(status_0_box gopurs_runtime.Value, text_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_2982039422(Call_Main_failure(status_0_box.IntVal, text_1_box.StrVal()))
	})
}

func Get_Main_decodeTask() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_decodeTask(gopurs_runtime.ArrayValues(v_0_box))
	})
}

func Get_Main_getTask() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(database_0_box gopurs_runtime.Value, id_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_getTask(database_0_box, id_1_box.StrVal())
	})
}

func Get_Main_tasks() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_tasks)
}

func Get_Main_route() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(database_0_box gopurs_runtime.Value, request_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_route(database_0_box, UnboxRec_Main_2174585445(request_1_box))
	})
}

var cache_Main_main gopurs_runtime.Value
var once_Main_main sync.Once

func Get_Main_main() gopurs_runtime.Value {
	once_Main_main.Do(func() {
		cache_Main_main = func() gopurs_runtime.Value {
			__local_var_0_0 := Call_Effect_Aff_runAff__2939864241(gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t1 gopurs_runtime.Value
				{
					if v_0.Type == 9 && v_0.IntVal == 3711209382 {
						__t1 = Call_Control_Apply_applySecond__459791479(gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Get_Effect_Exception_message(), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v_0.UnsafePtr).V0))), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.UncurriedApp(Get_Node_Process_exitImpl(), gopurs_runtime.Int(int64(1)))
						}))
						goto end_branch_1
					}
				}
				{
					if v_0.Type == 9 && v_0.IntVal == 2465973597 {
						__t1 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
							return Get_Data_Unit_unit()
						})
						goto end_branch_1
					}
				}
				{
					__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_1:
				return __t1
			}), gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				__local_var_0_2 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Func(func(v2_0 gopurs_runtime.Value) gopurs_runtime.Value {
						var __t3 gopurs_runtime.Value
						{
							if v2_0.Type == 9 && v2_0.IntVal == 930809136 && v2_0.UnsafePtr == nil {
								__t3 = gopurs_runtime.StrWithCodeUnits("127.0.0.1:8080", 14)
								goto end_branch_3
							}
						}
						{
							if v2_0.Type == 9 && v2_0.IntVal == 930809136 && v2_0.UnsafePtr != nil {
								__t3 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_0.UnsafePtr).V0
								goto end_branch_3
							}
						}
						{
							__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
						}
					end_branch_3:
						return __t3
					})
				}
				f_prime__1_4 := __local_var_0_2(gopurs_runtime.Value{})
				a_prime__2_6 := gopurs_runtime.Apply(Get_Node_Process_unsafeGetEnv(), gopurs_runtime.Value{})
				_ = a_prime__2_6
				a_prime__2_5 := func() gopurs_runtime.Value {
					_v := func(_m gopurs_runtime.Value, _k string) struct {
						V0 gopurs_runtime.Value
						V1 bool
					} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
						V0 gopurs_runtime.Value
						V1 bool
					}{_v, _ok} }(a_prime__2_6, "TASK_LIST_ADDRESS")
					if _v.V1 {
						return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
					}
					return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
				}()
				return gopurs_runtime.Apply(f_prime__1_4, a_prime__2_5)
			})), gopurs_runtime.Func(func(address_0 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_1_7 := func(_ gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Func(func(v2_1 gopurs_runtime.Value) gopurs_runtime.Value {
							var __t8 gopurs_runtime.Value
							{
								if v2_1.Type == 9 && v2_1.IntVal == 930809136 && v2_1.UnsafePtr == nil {
									__t8 = gopurs_runtime.StrWithCodeUnits("tasks.db", 8)
									goto end_branch_8
								}
							}
							{
								if v2_1.Type == 9 && v2_1.IntVal == 930809136 && v2_1.UnsafePtr != nil {
									__t8 = (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(v2_1.UnsafePtr).V0
									goto end_branch_8
								}
							}
							{
								__t8 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
							}
						end_branch_8:
							return __t8
						})
					}
					f_prime__2_9 := __local_var_1_7(gopurs_runtime.Value{})
					a_prime__3_11 := gopurs_runtime.Apply(Get_Node_Process_unsafeGetEnv(), gopurs_runtime.Value{})
					_ = a_prime__3_11
					a_prime__3_10 := func() gopurs_runtime.Value {
						_v := func(_m gopurs_runtime.Value, _k string) struct {
							V0 gopurs_runtime.Value
							V1 bool
						} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
							V0 gopurs_runtime.Value
							V1 bool
						}{_v, _ok} }(a_prime__3_11, "TASK_LIST_DATABASE")
						if _v.V1 {
							return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
						}
						return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
					}()
					return gopurs_runtime.Apply(f_prime__2_9, a_prime__3_10)
				})), gopurs_runtime.Func(func(path_1 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_bracket__939099628(Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Database_SQLite3_openImpl(), path_1)), Get_Database_SQLite3_go__close(), gopurs_runtime.Func(func(database_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), gopurs_runtime.Apply2(Get_Effect_Aff__map(), gopurs_runtime.Func(func(v_3 gopurs_runtime.Value) gopurs_runtime.Value {
							return Get_Data_Unit_unit()
						}), Call_Effect_Aff_Compat_fromEffectFnAff__560502078(gopurs_runtime.Apply3(Get_Database_SQLite3_executeImpl(), database_2, gopurs_runtime.StrWithCodeUnits("CREATE TABLE IF NOT EXISTS tasks (id INTEGER PRIMARY KEY AUTOINCREMENT, title TEXT NOT NULL, completed INTEGER NOT NULL DEFAULT 0 CHECK (completed IN (0, 1)))", 158), gopurs_runtime.Array(nil)))), gopurs_runtime.Func(func(_dollar___unused_3 gopurs_runtime.Value) gopurs_runtime.Value {
							return Call_Example_HTTP_serve(address_0.StrVal(), gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(request_4 gopurs_runtime.Value, reply_5 gopurs_runtime.Value) gopurs_runtime.Value {
								__local_var_6_12 := Call_Effect_Aff_runAff__2603932529(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
									var __t19 gopurs_runtime.Value
									{
										if v1_6.Type == 9 && v1_6.IntVal == 2465973597 {
											__callback_fn_13 := reply_5
											__callback_arg_14 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_6.UnsafePtr).V0
											__t19 = gopurs_runtime.Apply(__callback_fn_13, __callback_arg_14)
											goto end_branch_19
										}
									}
									{
										if v1_6.Type == 9 && v1_6.IntVal == 3711209382 {
											__t19 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												__local_var_7_15 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Get_Effect_Exception_message(), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_6.UnsafePtr).V0)))
												__local_var_8_16 := gopurs_runtime.Apply(__local_var_7_15, gopurs_runtime.Value{})
												_ = __local_var_8_16
												__callback_fn_17 := reply_5
												__callback_arg_18 := Call_Main_json__1392555085(int64(500), GRec_Main_406147039{"Internal server error"})
												return gopurs_runtime.Apply(func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
													if __native_callback_ok {
														return __native_callback(__callback_arg_18)
													}
													return gopurs_runtime.Apply(__callback_fn_17, BoxRec_Main_2982039422(__callback_arg_18))
												}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_17)), gopurs_runtime.Value{})
											})
											goto end_branch_19
										}
									}
									{
										__t19 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
									}
								end_branch_19:
									return __t19
								}), Call_Main_route(database_2, UnboxRec_Main_2174585445(request_4)))
								return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									a_prime__7_20 := gopurs_runtime.Apply(__local_var_6_12, gopurs_runtime.Value{})
									_ = a_prime__7_20
									return Get_Data_Unit_unit()
								})
							}), func(request_4 GRec_Main_2174585445, reply_5 gopurs_runtime.Value) gopurs_runtime.Value {
								__local_var_6_21 := Call_Effect_Aff_runAff__2603932529(gopurs_runtime.Func(func(v1_6 gopurs_runtime.Value) gopurs_runtime.Value {
									var __t28 gopurs_runtime.Value
									{
										if v1_6.Type == 9 && v1_6.IntVal == 2465973597 {
											__callback_fn_22 := reply_5
											__callback_arg_23 := (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_6.UnsafePtr).V0
											__t28 = gopurs_runtime.Apply(__callback_fn_22, __callback_arg_23)
											goto end_branch_28
										}
									}
									{
										if v1_6.Type == 9 && v1_6.IntVal == 3711209382 {
											__t28 = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
												__local_var_7_24 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(Get_Effect_Exception_message(), (*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_6.UnsafePtr).V0)))
												__local_var_8_25 := gopurs_runtime.Apply(__local_var_7_24, gopurs_runtime.Value{})
												_ = __local_var_8_25
												__callback_fn_26 := reply_5
												__callback_arg_27 := Call_Main_json__1392555085(int64(500), GRec_Main_406147039{"Internal server error"})
												return gopurs_runtime.Apply(func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
													if __native_callback_ok {
														return __native_callback(__callback_arg_27)
													}
													return gopurs_runtime.Apply(__callback_fn_26, BoxRec_Main_2982039422(__callback_arg_27))
												}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_26)), gopurs_runtime.Value{})
											})
											goto end_branch_28
										}
									}
									{
										__t28 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
									}
								end_branch_28:
									return __t28
								}), Call_Main_route(database_2, request_4))
								return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
									a_prime__7_29 := gopurs_runtime.Apply(__local_var_6_21, gopurs_runtime.Value{})
									_ = a_prime__7_29
									return Get_Data_Unit_unit()
								})
							}))
						}))
					})), gopurs_runtime.Func(func(_dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(Get_Effect_Aff__liftEffect(), gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("STOPPED", 7)))
					}))
				}))
			})))
			return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
				a_prime__1_30 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
				_ = a_prime__1_30
				return Get_Data_Unit_unit()
			})
		}()
	})
	return cache_Main_main
}

var cache_Main___cached_dict_0 gopurs_runtime.Value
var once_Main___cached_dict_0 sync.Once

func Get_Main___cached_dict_0() gopurs_runtime.Value {
	once_Main___cached_dict_0.Do(func() {
		cache_Main___cached_dict_0 = Call_Control_Monad_Except_Trans_applyExceptT(gopurs_runtime.Value{Type: 9, IntVal: 778916621, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity()))})
	})
	return cache_Main___cached_dict_0
}

var cache_Main___cached_dict_1 gopurs_runtime.Value
var once_Main___cached_dict_1 sync.Once

func Get_Main___cached_dict_1() gopurs_runtime.Value {
	once_Main___cached_dict_1.Do(func() {
		cache_Main___cached_dict_1 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonString()))})
	})
	return cache_Main___cached_dict_1
}

var cache_Main___cached_dict_2 gopurs_runtime.Value
var once_Main___cached_dict_2 sync.Once

func Get_Main___cached_dict_2() gopurs_runtime.Value {
	once_Main___cached_dict_2.Do(func() {
		cache_Main___cached_dict_2 = Call_Data_Argonaut_Decode_Class_decodeFieldId(gopurs_runtime.Value{Type: 9, IntVal: 1358001017, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]](Get_Data_Argonaut_Decode_Class_decodeJsonBoolean()))})
	})
	return cache_Main___cached_dict_2
}

func Call_Main_gEncodeJsonCons(dictGEncodeJson_0 gopurs_runtime.Value, dictIsSymbol_1 gopurs_runtime.Value, _dollar___unused_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1109317022, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(row_3 gopurs_runtime.Value, v_4 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictIsSymbol_1, "reflectSymbol"), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Apply2(Get_Record_Unsafe_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictIsSymbol_1, "reflectSymbol"), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})), row_3))), gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictGEncodeJson_0, "gEncodeJson"), row_3, gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil}))
	})}))}
}

func Call_Main_gEncodeJsonCons1(dictIsSymbol_0 gopurs_runtime.Value, _dollar___unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1109317022, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_GEncodeJson[gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(row_2 gopurs_runtime.Value, v_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictIsSymbol_0, "reflectSymbol"), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Apply2(Get_Record_Unsafe_unsafeGet(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictIsSymbol_0, "reflectSymbol"), gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(513803634)), UnsafePtr: nil})), row_2))), Get_Foreign_Object_empty())
	})}))}
}

//go:noinline
func Call_Main___gopurs_cold_branch_0(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Foreign_showForeignError()).V0
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Main_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)")
}

func Call_Main_encodeRecord1(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer((&Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(rec_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("completed", 9), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.RecordGet(rec_1, "completed"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("id", 2), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_1, "id"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("title", 5), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_1, "title"))), Get_Foreign_Object_empty()))))
	})}))}
}

func Call_Main_validId(value_0 string) bool {
	return (((value_0) == ("")) != (true)) && (((gopurs_runtime.StringLengthCU(value_0)) <= (int64(19))) && ((gopurs_runtime.UncurriedApp2(Get_Data_Array_allImpl(), gopurs_runtime.Func(func(char_1 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t_tag_1 uint32 = func(ordCmp_x_0 string, ordCmp_y_0 string) uint32 {
			if (ordCmp_x_0) < (ordCmp_y_0) {
				return uint32(1527465420)
			}
			if (ordCmp_x_0) == (ordCmp_y_0) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(char_1.StrVal(), "0")
		_ = __t_tag_1
		var __t_and_4 bool = false
		if (uint32(__t_tag_1) == 1527465420) != (true) {
			var __t_tag_3 uint32 = func(ordCmp_x_2 string, ordCmp_y_2 string) uint32 {
				if (ordCmp_x_2) < (ordCmp_y_2) {
					return uint32(1527465420)
				}
				if (ordCmp_x_2) == (ordCmp_y_2) {
					return uint32(902936544)
				}
				return uint32(380165415)
			}(char_1.StrVal(), "9")
			_ = __t_tag_3
			__t_and_4 = (uint32(__t_tag_3) == 380165415) != (true)
		}
		return gopurs_runtime.Bool(__t_and_4)
	}), gopurs_runtime.StringArray(Data_String_CodeUnits_ToCharArray(value_0))).IntVal) != (0)))
}

func Call_Main_json(dictEncodeJson_0 *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value], status_1 int64, value_2 gopurs_runtime.Value) GRec_Main_2982039422 {
	return GRec_Main_2982039422{Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Call_Data_Argonaut_Encode_Class_encodeJson(dictEncodeJson_0), value_2)), status_1}
}

func Call_Main_json__1331405843(status_0 int64, value_1 []GRec_Main_3274860764) GRec_Main_2982039422 {
	arrayIntrinsic_arg_0 := Call_Data_Argonaut_Encode_Class_encodeJson(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := struct {
			P_encodeJson gopurs_runtime.Value
		}{gopurs_runtime.Func(func(rec_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("completed", 9), Data_Argonaut_Core_FromBoolean_nativeWorker(gopurs_runtime.RecordGet(rec_2, "completed"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("id", 2), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_2, "id"))), Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("title", 5), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.RecordGet(rec_2, "title"))), Get_Foreign_Object_empty()))))
		})}
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, orig.P_encodeJson)
	}()))
	_ = arrayIntrinsic_arg_0
	arrayIntrinsic_arg_1 := value_1
	_ = arrayIntrinsic_arg_1
	return GRec_Main_2982039422{Data_Argonaut_Core_Stringify(Data_Argonaut_Core_FromArray_nativeWorker(gopurs_runtime.Array(func() []gopurs_runtime.Value {
		arr_val_arrayMap3 := arrayIntrinsic_arg_1
		_ = arr_val_arrayMap3
		arrayIntrinsic_callback_2 := arrayIntrinsic_arg_0
		arr_go_arrayMap3 := arr_val_arrayMap3
		_ = arr_go_arrayMap3
		res_go_arrayMap3 := make([]gopurs_runtime.Value, len(arr_go_arrayMap3))
		for i_arrayMap3, v_arrayMap3 := range arr_go_arrayMap3 {
			res_go_arrayMap3[i_arrayMap3] = gopurs_runtime.Apply(arrayIntrinsic_callback_2, BoxRec_Main_3274860764(v_arrayMap3))
		}
		return res_go_arrayMap3
	}()))), status_0}
}

func Call_Main_json__1392555085(status_0 int64, value_1 GRec_Main_406147039) GRec_Main_2982039422 {
	return GRec_Main_2982039422{Data_Argonaut_Core_Stringify(Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("error", 5), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(value_1.P_error))), Get_Foreign_Object_empty()))), status_0}
}

func Call_Main_json__224715117(status_0 int64, value_1 GRec_Main_3274860764) GRec_Main_2982039422 {
	return GRec_Main_2982039422{Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Main_2831479053_2665385182(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord2())).V0, BoxRec_Main_3274860764(value_1))), status_0}
}

func Call_Main_json__3405380063(status_0 int64, value_1 GRec_Main_3274860764) GRec_Main_2982039422 {
	return GRec_Main_2982039422{Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Main_2831479053_2665385182(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord2())).V0, BoxRec_Main_3274860764(value_1))), status_0}
}

func Call_Main_json__3496265470(status_0 int64, value_1 GRec_Main_3259803923) GRec_Main_2982039422 {
	return GRec_Main_2982039422{Data_Argonaut_Core_Stringify(Data_Argonaut_Core_FromObject_nativeWorker(Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.StrWithCodeUnits("status", 6), Data_Argonaut_Core_FromString_nativeWorker(gopurs_runtime.Str(value_1.P_status))), Get_Foreign_Object_empty()))), status_0}
}

func Call_Main_failure(status_0 int64, text_1 string) GRec_Main_2982039422 {
	return Call_Main_json__1392555085(status_0, GRec_Main_406147039{text_1})
}

//go:noinline
func Call_Main___gopurs_cold_branch_1(cold_arg_0 gopurs_runtime.Value) string {
	listMap_0_fn := gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Foreign_showForeignError()).V0
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Main_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_0.UnsafePtr).V0.UnsafePtr).V1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)")
}

func Call_Main_decodeTask(v_0 []gopurs_runtime.Value) gopurs_runtime.Value {
	var __t12 gopurs_runtime.Value
	{
		if (int64(len(v_0))) == (int64(3)) {
			__local_var_1_0 := gopurs_runtime.Apply(Call_Foreign_readString(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity())), gopurs_runtime.ArrayAccess(gopurs_runtime.Array(v_0), 0))
			_ = __local_var_1_0
			var __t6 gopurs_runtime.Value
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 3711209382 {
					__t6 = __local_var_1_0
					goto end_branch_6
				}
			}
			{
				if __local_var_1_0.Type == 9 && __local_var_1_0.IntVal == 2465973597 {
					__local_var_2_2 := gopurs_runtime.Apply(Call_Foreign_readString(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity())), gopurs_runtime.ArrayAccess(gopurs_runtime.Array(v_0), 1))
					_ = __local_var_2_2
					var __t5 gopurs_runtime.Value
					{
						if __local_var_2_2.Type == 9 && __local_var_2_2.IntVal == 3711209382 {
							__t5 = __local_var_2_2
							goto end_branch_5
						}
					}
					{
						if __local_var_2_2.Type == 9 && __local_var_2_2.IntVal == 2465973597 {
							__local_var_3_3 := gopurs_runtime.Apply(Call_Foreign_readInt(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](Get_Data_Identity_monadIdentity())), gopurs_runtime.ArrayAccess(gopurs_runtime.Array(v_0), 2))
							_ = __local_var_3_3
							var __t4 gopurs_runtime.Value
							{
								if __local_var_3_3.Type == 9 && __local_var_3_3.IntVal == 3711209382 {
									__t4 = __local_var_3_3
									goto end_branch_4
								}
							}
							{
								if __local_var_3_3.Type == 9 && __local_var_3_3.IntVal == 2465973597 {
									__t4 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Main_3274860764(struct {
										P_completed bool
										P_id        string
										P_title     string
									}{(((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_3_3.UnsafePtr).V0.IntVal) == (int64(0))) != (true), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_1_0.UnsafePtr).V0.StrVal(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(__local_var_2_2.UnsafePtr).V0.StrVal()})})}
									goto end_branch_4
								}
							}
							{
								__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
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
					__t6 = __t5
					goto end_branch_6
				}
			}
			{
				__t6 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_6:
			v1_2_1 := gopurs_runtime.Apply(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), __t6)
			_ = v1_2_1
			var __t11 gopurs_runtime.Value
			{
				if v1_2_1.Type == 9 && v1_2_1.IntVal == 3711209382 {
					var __t10 string
					{
						var __t_tag_9 gopurs_runtime.Value = (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_1.UnsafePtr).V0.UnsafePtr).V1
						_ = __t_tag_9
						if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1358893437 && __t_tag_9.UnsafePtr == nil {
							__t10 = "Nil"
							goto end_branch_10
						}
					}
					__t10 = Call_Main___gopurs_cold_branch_1(v1_2_1)
				end_branch_10:
					__t11 = gopurs_runtime.Apply(Get_Effect_Aff__throwError(), gopurs_runtime.Apply(Get_Effect_Exception_error(), gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("Unexpected SQLite row: (NonEmptyList (NonEmpty ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Foreign_showForeignError()).V0, (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])((*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_1.UnsafePtr).V0.UnsafePtr).V0).StrVal(), " ", __t10), "))"))))
					goto end_branch_11
				}
			}
			{
				if v1_2_1.Type == 9 && v1_2_1.IntVal == 2465973597 {
					__t11 = gopurs_runtime.Apply(Get_Effect_Aff__pure(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v1_2_1.UnsafePtr).V0)
					goto end_branch_11
				}
			}
			{
				__t11 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_11:
			__t12 = __t11
			goto end_branch_12
		}
	}
	{
		__t12 = gopurs_runtime.Apply(Get_Effect_Aff__throwError(), gopurs_runtime.Apply(Get_Effect_Exception_error(), gopurs_runtime.StrWithCodeUnits("Unexpected SQLite column count", 30)))
	}
end_branch_12:
	return __t12
}

func Call_Main_getTask(database_0 gopurs_runtime.Value, id_1 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_Compat_fromEffectFnAff__2546930558(gopurs_runtime.Apply3(Get_Database_SQLite3_queryImpl(), database_0, gopurs_runtime.StrWithCodeUnits("SELECT CAST(id AS TEXT), title, completed FROM tasks WHERE id = ?", 65), gopurs_runtime.Array1(gopurs_runtime.Str(id_1)))), gopurs_runtime.Func(func(result_2 gopurs_runtime.Value) gopurs_runtime.Value {
		arrayIndex_arg_1 := gopurs_runtime.RecordGet(result_2, "rows")
		arrayIndex_arg_2 := int64(0)
		v_3_0 := func() struct {
			V0 gopurs_runtime.Value
			V1 bool
		} { arrayIndex_value := arrayIndex_arg_1; if ((arrayIndex_arg_2) >= (0)) && ((arrayIndex_arg_2) < (int64(gopurs_runtime.ArrayLength(arrayIndex_value)))) {
			return struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{gopurs_runtime.Array(gopurs_runtime.ArrayValues(gopurs_runtime.ArrayAccess(arrayIndex_value, int(arrayIndex_arg_2)))), true}
		}; return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{gopurs_runtime.Value{}, false} }()
		_ = v_3_0
		var __t5 gopurs_runtime.Value
		{
			if !v_3_0.V1 {
				__callback_fn_3 := Get_Effect_Aff__pure()
				__callback_arg_4 := Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Task not found"})
				__t5 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_4)
					}
					return gopurs_runtime.Apply(__callback_fn_3, BoxRec_Main_2982039422(__callback_arg_4))
				}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_3))
				goto end_branch_5
			}
		}
		{
			if v_3_0.V1 {
				__t5 = gopurs_runtime.Apply2(Get_Effect_Aff__map(), gopurs_runtime.Apply(Get_Main_json__224715117(), gopurs_runtime.Int(int64(200))), Call_Main_decodeTask(gopurs_runtime.ArrayValues(v_3_0.V0)))
				goto end_branch_5
			}
		}
		{
			__t5 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
		}
	end_branch_5:
		return __t5
	}))
}

func Call_Main_tasks(database_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_Compat_fromEffectFnAff__2546930558(gopurs_runtime.Apply3(Get_Database_SQLite3_queryImpl(), database_0, gopurs_runtime.StrWithCodeUnits("SELECT CAST(id AS TEXT), title, completed FROM tasks ORDER BY id", 64), gopurs_runtime.Array(nil))), gopurs_runtime.Func(func(result_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply3(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()).V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()))}, Get_Main_decodeTask(), gopurs_runtime.RecordGet(result_1, "rows"))
	}))
}

func Call_Main_route(database_0 gopurs_runtime.Value, request_1 GRec_Main_2174585445) gopurs_runtime.Value {
	v_2_0 := Data_String_Common_Split("/", request_1.P_path)
	_ = v_2_0
	var __t38 gopurs_runtime.Value
	{
		if (int64(len(v_2_0))) == (int64(2)) {
			var __t23 gopurs_runtime.Value
			{
				if (gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 0).StrVal()) == ("") {
					var __t22 gopurs_runtime.Value
					{
						if (request_1.P_method) == ("GET") {
							var __t11 gopurs_runtime.Value
							{
								if (gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 1).StrVal()) == ("health") {
									__callback_fn_9 := Get_Effect_Aff__pure()
									__callback_arg_10 := Call_Main_json__3496265470(int64(200), GRec_Main_3259803923{"ok"})
									__t11 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
										if __native_callback_ok {
											return __native_callback(__callback_arg_10)
										}
										return gopurs_runtime.Apply(__callback_fn_9, BoxRec_Main_2982039422(__callback_arg_10))
									}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_9))
									goto end_branch_11
								}
							}
							{
								if (gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 1).StrVal()) == ("tasks") {
									__t11 = gopurs_runtime.Apply2(Get_Effect_Aff__map(), gopurs_runtime.Apply(Get_Main_json__1331405843(), gopurs_runtime.Int(int64(200))), Call_Main_tasks(database_0))
									goto end_branch_11
								}
							}
							{
								__callback_fn_7 := Get_Effect_Aff__pure()
								__callback_arg_8 := Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Route not found"})
								__t11 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
									if __native_callback_ok {
										return __native_callback(__callback_arg_8)
									}
									return gopurs_runtime.Apply(__callback_fn_7, BoxRec_Main_2982039422(__callback_arg_8))
								}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_7))
							}
						end_branch_11:
							__t22 = __t11
							goto end_branch_22
						}
					}
					{
						if ((request_1.P_method) == ("POST")) && ((gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 1).StrVal()) == ("tasks")) {
							v2_3_12 := Call_Data_Argonaut_Decode_fromJsonString__3395120785(request_1.P_body)
							_ = v2_3_12
							var __t21 gopurs_runtime.Value
							{
								if !v2_3_12.V2 {
									__callback_fn_13 := Get_Effect_Aff__pure()
									__callback_arg_14 := Call_Main_json__1392555085(int64(400), GRec_Main_406147039{"Expected a JSON object with a string title"})
									__t21 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
										if __native_callback_ok {
											return __native_callback(__callback_arg_14)
										}
										return gopurs_runtime.Apply(__callback_fn_13, BoxRec_Main_2982039422(__callback_arg_14))
									}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_13))
									goto end_branch_21
								}
							}
							{
								if v2_3_12.V2 {
									title_4_15 := Data_String_Common_Trim(v2_3_12.V1.P_title)
									_ = title_4_15
									var __t20 gopurs_runtime.Value
									{
										if ((title_4_15) == ("")) || ((gopurs_runtime.StringLengthCU(title_4_15)) > (int64(200))) {
											__callback_fn_18 := Get_Effect_Aff__pure()
											__callback_arg_19 := Call_Main_json__1392555085(int64(400), GRec_Main_406147039{"Title must contain 1 to 200 UTF-16 code units"})
											__t20 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
												if __native_callback_ok {
													return __native_callback(__callback_arg_19)
												}
												return gopurs_runtime.Apply(__callback_fn_18, BoxRec_Main_2982039422(__callback_arg_19))
											}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_18))
											goto end_branch_20
										}
									}
									{
										__t20 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_Compat_fromEffectFnAff__560502078(gopurs_runtime.Apply3(Get_Database_SQLite3_executeImpl(), database_0, gopurs_runtime.StrWithCodeUnits("INSERT INTO tasks (title) VALUES (?)", 36), gopurs_runtime.Array1(gopurs_runtime.Str(title_4_15)))), gopurs_runtime.Func(func(result_5 gopurs_runtime.Value) gopurs_runtime.Value {
											__callback_fn_16 := Get_Effect_Aff__pure()
											__callback_arg_17 := GRec_Main_2982039422{Data_Argonaut_Core_Stringify(gopurs_runtime.Apply(Rebox_Main_2831479053_2665385182(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord2())).V0, gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(false), gopurs_runtime.RecordGet(result_5, "lastInsertRowId"), gopurs_runtime.Str(title_4_15)))), int64(201)}
											return func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
												if __native_callback_ok {
													return __native_callback(__callback_arg_17)
												}
												return gopurs_runtime.Apply(__callback_fn_16, BoxRec_Main_2982039422(__callback_arg_17))
											}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_16))
										}))
									}
								end_branch_20:
									__t21 = __t20
									goto end_branch_21
								}
							}
							{
								__t21 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
							}
						end_branch_21:
							__t22 = __t21
							goto end_branch_22
						}
					}
					{
						__callback_fn_5 := Get_Effect_Aff__pure()
						__callback_arg_6 := Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Route not found"})
						__t22 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
							if __native_callback_ok {
								return __native_callback(__callback_arg_6)
							}
							return gopurs_runtime.Apply(__callback_fn_5, BoxRec_Main_2982039422(__callback_arg_6))
						}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_5))
					}
				end_branch_22:
					__t23 = __t22
					goto end_branch_23
				}
			}
			{
				__callback_fn_3 := Get_Effect_Aff__pure()
				__callback_arg_4 := Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Route not found"})
				__t23 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_4)
					}
					return gopurs_runtime.Apply(__callback_fn_3, BoxRec_Main_2982039422(__callback_arg_4))
				}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_3))
			}
		end_branch_23:
			__t38 = __t23
			goto end_branch_38
		}
	}
	{
		if ((int64(len(v_2_0))) == (int64(3))) && (((gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 0).StrVal()) == ("")) && (((gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 1).StrVal()) == ("tasks")) && (Call_Main_validId(gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 2).StrVal())))) {
			var __t37 gopurs_runtime.Value
			{
				if (request_1.P_method) == ("GET") {
					__t37 = Call_Main_getTask(database_0, gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 2).StrVal())
					goto end_branch_37
				}
			}
			{
				if (request_1.P_method) == ("PATCH") {
					v2_3_26 := Call_Data_Argonaut_Decode_fromJsonString__1212469216(request_1.P_body)
					_ = v2_3_26
					var __t33 gopurs_runtime.Value
					{
						if !v2_3_26.V2 {
							__callback_fn_27 := Get_Effect_Aff__pure()
							__callback_arg_28 := Call_Main_json__1392555085(int64(400), GRec_Main_406147039{"Expected a JSON object with a boolean completed"})
							__t33 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
								if __native_callback_ok {
									return __native_callback(__callback_arg_28)
								}
								return gopurs_runtime.Apply(__callback_fn_27, BoxRec_Main_2982039422(__callback_arg_28))
							}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_27))
							goto end_branch_33
						}
					}
					{
						if v2_3_26.V2 {
							var __t29 int64
							{
								if v2_3_26.V1.P_completed {
									__t29 = int64(1)
									goto end_branch_29
								}
							}
							{
								__t29 = int64(0)
							}
						end_branch_29:
							__t33 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_Compat_fromEffectFnAff__560502078(gopurs_runtime.Apply3(Get_Database_SQLite3_executeImpl(), database_0, gopurs_runtime.StrWithCodeUnits("UPDATE tasks SET completed = ? WHERE id = ?", 43), gopurs_runtime.Array2(gopurs_runtime.Int(__t29), gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 2)))), gopurs_runtime.Func(func(result_4 gopurs_runtime.Value) gopurs_runtime.Value {
								var __t32 gopurs_runtime.Value
								{
									if (gopurs_runtime.RecordGet(result_4, "changes").IntVal) == (int64(0)) {
										__callback_fn_30 := Get_Effect_Aff__pure()
										__callback_arg_31 := Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Task not found"})
										__t32 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
											if __native_callback_ok {
												return __native_callback(__callback_arg_31)
											}
											return gopurs_runtime.Apply(__callback_fn_30, BoxRec_Main_2982039422(__callback_arg_31))
										}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_30))
										goto end_branch_32
									}
								}
								{
									__t32 = Call_Main_getTask(database_0, gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 2).StrVal())
								}
							end_branch_32:
								return __t32
							}))
							goto end_branch_33
						}
					}
					{
						__t33 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_33:
					__t37 = __t33
					goto end_branch_37
				}
			}
			{
				if (request_1.P_method) == ("DELETE") {
					__t37 = gopurs_runtime.Apply2(Get_Effect_Aff__bind(), Call_Effect_Aff_Compat_fromEffectFnAff__560502078(gopurs_runtime.Apply3(Get_Database_SQLite3_executeImpl(), database_0, gopurs_runtime.StrWithCodeUnits("DELETE FROM tasks WHERE id = ?", 30), gopurs_runtime.Array1(gopurs_runtime.ArrayAccess(gopurs_runtime.StringArray(v_2_0), 2)))), gopurs_runtime.Func(func(result_3 gopurs_runtime.Value) gopurs_runtime.Value {
						__callback_fn_34 := Get_Effect_Aff__pure()
						_ = __callback_fn_34
						var __t35 struct {
							P_body   string
							P_status int64
						}
						{
							if (gopurs_runtime.RecordGet(result_3, "changes").IntVal) == (int64(0)) {
								__t35 = Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Task not found"})
								goto end_branch_35
							}
						}
						{
							__t35 = GRec_Main_2982039422{"", int64(204)}
						}
					end_branch_35:
						__callback_arg_36 := __t35
						return func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
							if __native_callback_ok {
								return __native_callback(__callback_arg_36)
							}
							return gopurs_runtime.Apply(__callback_fn_34, BoxRec_Main_2982039422(__callback_arg_36))
						}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_34))
					}))
					goto end_branch_37
				}
			}
			{
				__callback_fn_24 := Get_Effect_Aff__pure()
				__callback_arg_25 := Call_Main_json__1392555085(int64(405), GRec_Main_406147039{"Method not allowed"})
				__t37 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_25)
					}
					return gopurs_runtime.Apply(__callback_fn_24, BoxRec_Main_2982039422(__callback_arg_25))
				}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_24))
			}
		end_branch_37:
			__t38 = __t37
			goto end_branch_38
		}
	}
	{
		__callback_fn_1 := Get_Effect_Aff__pure()
		__callback_arg_2 := Call_Main_json__1392555085(int64(404), GRec_Main_406147039{"Route not found"})
		__t38 = func(__native_callback func(GRec_Main_2982039422) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_2982039422(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_2982039422) gopurs_runtime.Value](__callback_fn_1))
	}
end_branch_38:
	return __t38
}

func Rebox_Main_1277236813_3459698345(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[bool])(unsafe.Pointer(in))
}

func Rebox_Main_1277236813_48201874(in *Constructor_Data_Argonaut_Decode_Class_DecodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Decode_Class_DecodeJson[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Decode_Class_DecodeJson[string])(unsafe.Pointer(in))
}

func Rebox_Main_1714085053_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_406147039]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2587460280_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]GRec_Main_3274860764]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2665385182_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_3274860764]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_2831479053_2665385182(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_3274860764] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_completed bool
		P_id        string
		P_title     string
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3689939537_2831479053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Main_3259803923]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_4061813263_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Main_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = Rebox_Main_849153993_128126966(in.V1)
	return out
}

func UnboxRec_Main_2174585445(orig gopurs_runtime.Value) GRec_Main_2174585445 {
	_ = orig
	clone := struct {
		P_body   string
		P_method string
		P_path   string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "body" && recordProjection_data.RecordKeys3.K1 == "method" && recordProjection_data.RecordKeys3.K2 == "path" {
			clone.P_body = recordProjection_data.V0.StrVal()
			clone.P_method = recordProjection_data.V1.StrVal()
			clone.P_path = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_body = gopurs_runtime.RecordGet(orig, "body").StrVal()
	clone.P_method = gopurs_runtime.RecordGet(orig, "method").StrVal()
	clone.P_path = gopurs_runtime.RecordGet(orig, "path").StrVal()
	return clone
}

func UnboxRec_Main_3274860764(orig gopurs_runtime.Value) GRec_Main_3274860764 {
	_ = orig
	clone := struct {
		P_completed bool
		P_id        string
		P_title     string
	}{}
	if orig.Type == gopurs_runtime.TypeRecord3 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData3)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys3 != nil && recordProjection_data.RecordKeys3.K0 == "completed" && recordProjection_data.RecordKeys3.K1 == "id" && recordProjection_data.RecordKeys3.K2 == "title" {
			clone.P_completed = (recordProjection_data.V0.IntVal) != (0)
			clone.P_id = recordProjection_data.V1.StrVal()
			clone.P_title = recordProjection_data.V2.StrVal()
			return clone
		}
	}
	clone.P_completed = (gopurs_runtime.RecordGet(orig, "completed").IntVal) != (0)
	clone.P_id = gopurs_runtime.RecordGet(orig, "id").StrVal()
	clone.P_title = gopurs_runtime.RecordGet(orig, "title").StrVal()
	return clone
}

func BoxRec_Main_2982039422(orig GRec_Main_2982039422) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_3, gopurs_runtime.Str(orig.P_body), gopurs_runtime.Int(orig.P_status))
}

func BoxRec_Main_3274860764(orig GRec_Main_3274860764) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_4d61696e_2, gopurs_runtime.Bool(orig.P_completed), gopurs_runtime.Str(orig.P_id), gopurs_runtime.Str(orig.P_title))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("encodeJson")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys3("completed", "id", "title")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys2("body", "status")
