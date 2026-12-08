package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_2452553212 = struct {
	P_nested []GRec_Main_4130603904
}

type GRec_Main_3065610408 = struct {
	P_value int64
}

type GRec_Main_4059914238 = struct {
	P_a GRec_Main_3065610408
}

type GRec_Main_4130603904 = struct {
	P_x gopurs_runtime.Value
}

var cache_Main_cmap gopurs_runtime.Value
var once_Main_cmap sync.Once

func Get_Main_cmap() gopurs_runtime.Value {
	once_Main_cmap.Do(func() {
		cache_Main_cmap = gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Contravariant_Contravariant[gopurs_runtime.Value]](Get_Data_Predicate_contravariantPredicate()).V0
	})
	return cache_Main_cmap
}

func Get_Main_go__map() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

func Get_Main_lcmap() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(a2b_0_box gopurs_runtime.Value, b2c_1_box gopurs_runtime.Value, x_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_lcmap(a2b_0_box, b2c_1_box, x_2_box))
	})
}

func Get_Main_lmap() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(f_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Main_lmap(f_0_box, Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](v_1_box)))
			return gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0, V1: gopurs_runtime.Int(_v.V1)})}
		}()
	})
}

func Get_Main_map1() gopurs_runtime.Value {
	return Get_Data_Functor_arrayMap()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_eq() gopurs_runtime.Value {
	return Get_Data_Eq_eqIntImpl()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_intAdd()
}

func Get_Main_conj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolConj()
}

func Get_Main_not() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolNot()
}

func Get_Main_eq1() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

func Get_Main_identity() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Array(Call_Main_identity(gopurs_runtime.ArrayValues(x_0_box)))
	})
}

var cache_Main_eq2 gopurs_runtime.Value
var once_Main_eq2 sync.Once

func Get_Main_eq2() gopurs_runtime.Value {
	once_Main_eq2.Do(func() {
		cache_Main_eq2 = gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), "eq")
	})
	return cache_Main_eq2
}

var cache_Main_eq3 gopurs_runtime.Value
var once_Main_eq3 sync.Once

func Get_Main_eq3() gopurs_runtime.Value {
	once_Main_eq3.Do(func() {
		cache_Main_eq3 = gopurs_runtime.RecordGet(Call_Data_Eq_eqArray(gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), "eq")
	})
	return cache_Main_eq3
}

func Get_Main_eq4() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(ra_0_box gopurs_runtime.Value, rb_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq4(func() struct {
			P_b string
		} {
			orig := ra_0_box
			_ = orig
			clone := struct {
				P_b string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "b" {
					clone.P_b = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_b = gopurs_runtime.RecordGet(orig, "b").StrVal()
			return clone
		}(), func() struct {
			P_b string
		} {
			orig := rb_1_box
			_ = orig
			clone := struct {
				P_b string
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "b" {
					clone.P_b = recordProjection_data.V0.StrVal()
					return clone
				}
			}
			clone.P_b = gopurs_runtime.RecordGet(orig, "b").StrVal()
			return clone
		}()))
	})
}

var cache_Main_Test0 gopurs_runtime.Value
var once_Main_Test0 sync.Once

func Get_Main_Test0() gopurs_runtime.Value {
	once_Main_Test0.Do(func() {
		cache_Main_Test0 = gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
	})
	return cache_Main_Test0
}

//go:noinline
func Get_Main_Test1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0, value1}))}
		})
	})
}

//go:noinline
func Get_Main_Test1__413754347() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test1__413754347(func(boxedFn gopurs_runtime.Value) func(int64) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(int64) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 int64) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Int(fnArg0)).IntVal) != (0)
			}
		}(__eta_norm_1_0_box), __eta_norm_0_1_box.IntVal)
	})
}

//go:noinline
func Get_Main_Test2() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1}))}
		})
	})
}

func Get_Main_Test2__119649216() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_unused_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test2__119649216(__eta_norm_1_0_box.IntVal, __eta_norm_0_unused_1_box)
	})
}

//go:noinline
func Get_Main_Test3() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, value0.IntVal, value1, value2, value3}))}
				})
			})
		})
	})
}

func Get_Main_Test3__1021096369() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(__eta_norm_3_0_box gopurs_runtime.Value, __eta_norm_2_1_box gopurs_runtime.Value, __eta_norm_1_2_box gopurs_runtime.Value, __eta_norm_0_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test3__1021096369(__eta_norm_3_0_box.IntVal, __eta_norm_2_1_box, __eta_norm_1_2_box, __eta_norm_0_3_box)
	})
}

//go:noinline
func Get_Main_Test4() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(value0), Rebox_Main_138441832_3415943795(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](value1))}))}
		})
	})
}

func Get_Main_Test4__712350935() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test4__712350935(gopurs_runtime.ArrayValues(__eta_norm_1_0_box), Rebox_Main_138441832_3363075976(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](__eta_norm_0_1_box)))
	})
}

func Get_Main_Test5() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() struct {
			P_nested []struct {
				P_x gopurs_runtime.Value
			}
		} {
			orig := value0
			_ = orig
			clone := struct {
				P_nested []struct {
					P_x gopurs_runtime.Value
				}
			}{}
			clone.P_nested = func() []struct {
				P_x gopurs_runtime.Value
			} {
				_ua_src := gopurs_runtime.RecordGet(orig, "nested")
				_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
				_ = _ua_arr
				_ua_out := make([]struct {
					P_x gopurs_runtime.Value
				}, len(_ua_arr))
				if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord1 && _ua_arr[0].UnsafePtr != nil {
					_keys0 := (*gopurs_runtime.RecordData1)(_ua_arr[0].UnsafePtr).RecordKeys1
					if _keys0 != nil && _keys0.K0 == "x" {
						for _ua_i, _ua_v := range _ua_arr {
							if _ua_v.Type == gopurs_runtime.TypeRecord1 && _ua_v.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData1)(_ua_v.UnsafePtr)
								if _d.RecordKeys1 == _keys0 {
									_ua_out[_ua_i] = struct {
										P_x gopurs_runtime.Value
									}{_d.V0}
									continue
								}
							}
							_ua_out[_ua_i] = func() struct {
								P_x gopurs_runtime.Value
							} {
								orig := _ua_v
								_ = orig
								clone := struct {
									P_x gopurs_runtime.Value
								}{}
								if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
									recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
									if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
										clone.P_x = recordProjection_data.V0
										return clone
									}
								}
								clone.P_x = gopurs_runtime.RecordGet(orig, "x")
								return clone
							}()
						}
						return _ua_out
					}
				}

				for _ua_i, _ua_v := range _ua_arr {
					_ua_out[_ua_i] = func() struct {
						P_x gopurs_runtime.Value
					} {
						orig := _ua_v
						_ = orig
						clone := struct {
							P_x gopurs_runtime.Value
						}{}
						if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
							recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
							if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
								clone.P_x = recordProjection_data.V0
								return clone
							}
						}
						clone.P_x = gopurs_runtime.RecordGet(orig, "x")
						return clone
					}()
				}
				return _ua_out
			}()
			return clone
		}()}))}
	})
}

func Get_Main_Test5__3610793529() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_Test5__3610793529(func() struct {
			P_nested []struct {
				P_x gopurs_runtime.Value
			}
		} {
			orig := __eta_norm_0_0_box
			_ = orig
			clone := struct {
				P_nested []struct {
					P_x gopurs_runtime.Value
				}
			}{}
			clone.P_nested = func() []struct {
				P_x gopurs_runtime.Value
			} {
				_ua_src := gopurs_runtime.RecordGet(orig, "nested")
				_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
				_ = _ua_arr
				_ua_out := make([]struct {
					P_x gopurs_runtime.Value
				}, len(_ua_arr))
				if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord1 && _ua_arr[0].UnsafePtr != nil {
					_keys0 := (*gopurs_runtime.RecordData1)(_ua_arr[0].UnsafePtr).RecordKeys1
					if _keys0 != nil && _keys0.K0 == "x" {
						for _ua_i, _ua_v := range _ua_arr {
							if _ua_v.Type == gopurs_runtime.TypeRecord1 && _ua_v.UnsafePtr != nil {
								_d := (*gopurs_runtime.RecordData1)(_ua_v.UnsafePtr)
								if _d.RecordKeys1 == _keys0 {
									_ua_out[_ua_i] = struct {
										P_x gopurs_runtime.Value
									}{_d.V0}
									continue
								}
							}
							_ua_out[_ua_i] = func() struct {
								P_x gopurs_runtime.Value
							} {
								orig := _ua_v
								_ = orig
								clone := struct {
									P_x gopurs_runtime.Value
								}{}
								if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
									recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
									if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
										clone.P_x = recordProjection_data.V0
										return clone
									}
								}
								clone.P_x = gopurs_runtime.RecordGet(orig, "x")
								return clone
							}()
						}
						return _ua_out
					}
				}

				for _ua_i, _ua_v := range _ua_arr {
					_ua_out[_ua_i] = func() struct {
						P_x gopurs_runtime.Value
					} {
						orig := _ua_v
						_ = orig
						clone := struct {
							P_x gopurs_runtime.Value
						}{}
						if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
							recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
							if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
								clone.P_x = recordProjection_data.V0
								return clone
							}
						}
						clone.P_x = gopurs_runtime.RecordGet(orig, "x")
						return clone
					}()
				}
				return _ua_out
			}()
			return clone
		}())
	})
}

func Get_Main_profunctorTest() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Main_profunctorTest)
}

var cache_Main_adapt gopurs_runtime.Value
var once_Main_adapt sync.Once

func Get_Main_adapt() gopurs_runtime.Value {
	once_Main_adapt.Do(func() {
		cache_Main_adapt = func() gopurs_runtime.Value {
			map2_0_0 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func2(func(b2c_0 gopurs_runtime.Value, x_1 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(b2c_0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_1, "value").IntVal))
			}))
			_ = map2_0_0
			return gopurs_runtime.Func(func(m_1 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t5 gopurs_runtime.Value
				if m_1.Type == 9 {
					switch m_1.IntVal {
					case 2074462008:
						__t5 = gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
						goto end_branch_5
					case 3720114489:
						__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_2, "value").IntVal))
						}), gopurs_runtime.Str(Data_Show_ShowIntImpl((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V1.IntVal))}))}
						goto end_branch_5
					case 2375191994:
						__t5 = m_1
						goto end_branch_5
					case 227416251:
						__t5 = gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V1, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_2, "value").IntVal)).IntVal))
						}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V2, gopurs_runtime.Int(gopurs_runtime.RecordGet(x_2, "value").IntVal))
						}), gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V3, x_2).IntVal))
						})}))}
						goto end_branch_5
					case 3712677948:
						__t5 = gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map2_0_0, gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.Str(Data_Show_ShowIntImpl(((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V1).V0.IntVal)), ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V1).V1})}))}
						goto end_branch_5
					case 1063363133:
						arrayIntrinsic_arg_3 := func(v1_2 GRec_Main_4130603904) GRec_Main_4130603904 {
							__fcap_1 := v1_2.P_x
							return func() GRec_Main_4130603904 {
								clone := v1_2
								clone.P_x = gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
									__local_var_4_2 := gopurs_runtime.Apply(__fcap_1, gopurs_runtime.RecordUpdate1(x_3, "a", gopurs_runtime.Int(gopurs_runtime.RecordGet(gopurs_runtime.RecordGet(x_3, "a"), "value").IntVal)))
									return gopurs_runtime.RecordUpdate1(__local_var_4_2, "b", gopurs_runtime.Str(Data_Show_ShowIntImpl(gopurs_runtime.RecordGet(__local_var_4_2, "b").IntVal)))
								})
								return clone
							}()
						}
						_ = arrayIntrinsic_arg_3
						arrayIntrinsic_arg_4 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0.P_nested
						_ = arrayIntrinsic_arg_4
						__t5 = gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2452553212 {
							clone := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_1.UnsafePtr).V0
							clone.P_nested = func() []GRec_Main_4130603904 {
								_ua_src := gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
									arr := func() []struct {
										P_x gopurs_runtime.Value
									} {
										arr_val_arrayMap5 := arrayIntrinsic_arg_4
										_ = arr_val_arrayMap5
										arr_go_arrayMap5 := arr_val_arrayMap5
										_ = arr_go_arrayMap5
										res_go_arrayMap5 := make([]struct {
											P_x gopurs_runtime.Value
										}, len(arr_go_arrayMap5))
										for i_arrayMap5, v_arrayMap5 := range arr_go_arrayMap5 {
											res_go_arrayMap5[i_arrayMap5] = arrayIntrinsic_arg_3(v_arrayMap5)
										}
										return res_go_arrayMap5
									}()
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = func() gopurs_runtime.Value {
											orig := v
											_ = orig
											return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_x)
										}()
									}
									return gopurs_runtime.Array(boxed)
								}()))
								_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
								_ = _ua_arr
								_ua_out := make([]struct {
									P_x gopurs_runtime.Value
								}, len(_ua_arr))
								if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord1 && _ua_arr[0].UnsafePtr != nil {
									_keys0 := (*gopurs_runtime.RecordData1)(_ua_arr[0].UnsafePtr).RecordKeys1
									if _keys0 != nil && _keys0.K0 == "x" {
										for _ua_i, _ua_v := range _ua_arr {
											if _ua_v.Type == gopurs_runtime.TypeRecord1 && _ua_v.UnsafePtr != nil {
												_d := (*gopurs_runtime.RecordData1)(_ua_v.UnsafePtr)
												if _d.RecordKeys1 == _keys0 {
													_ua_out[_ua_i] = struct {
														P_x gopurs_runtime.Value
													}{_d.V0}
													continue
												}
											}
											_ua_out[_ua_i] = func() struct {
												P_x gopurs_runtime.Value
											} {
												orig := _ua_v
												_ = orig
												clone := struct {
													P_x gopurs_runtime.Value
												}{}
												if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
													recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
													if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
														clone.P_x = recordProjection_data.V0
														return clone
													}
												}
												clone.P_x = gopurs_runtime.RecordGet(orig, "x")
												return clone
											}()
										}
										return _ua_out
									}
								}

								for _ua_i, _ua_v := range _ua_arr {
									_ua_out[_ua_i] = func() struct {
										P_x gopurs_runtime.Value
									} {
										orig := _ua_v
										_ = orig
										clone := struct {
											P_x gopurs_runtime.Value
										}{}
										if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
											recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
											if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
												clone.P_x = recordProjection_data.V0
												return clone
											}
										}
										clone.P_x = gopurs_runtime.RecordGet(orig, "x")
										return clone
									}()
								}
								return _ua_out
							}()
							return clone
						}()}))}
						goto end_branch_5
					}
				}
				{
					__t5 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			end_branch_5:
				return __t5
			})
		}()
	})
	return cache_Main_adapt
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref__new(), gopurs_runtime.Int(int64(7)))
		__local_var_1_2 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		n_1_1 := gopurs_runtime.Apply2(Get_Effect_Ref_read(), __local_var_1_2, gopurs_runtime.Value{})
		_ = n_1_1
		var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)})
		_ = __t_tag_4
		_dollar___unused_2_3 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("dimap - empty constructor", 25), gopurs_runtime.Bool((__t_tag_4.Type == 9 && __t_tag_4.IntVal == 2074462008)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		v_3_6 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v1_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((v1_3.IntVal) == (n_1_1.IntVal))
		}), gopurs_runtime.Int(gopurs_runtime.IntAdd(n_1_1.IntVal, int64(1)))}))})
		_ = v_3_6
		var __t_and_12 bool = false
		if v_3_6.Type == 9 && v_3_6.IntVal == 3720114489 {
			__callback_fn_7 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V0
			_ = __callback_fn_7
			__callback_arg_8 := GRec_Main_3065610408{n_1_1.IntVal}
			_ = __callback_arg_8
			var __t_and_11 bool = false
			if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
				if __native_callback_ok {
					return __native_callback(__callback_arg_8)
				}
				return gopurs_runtime.Apply(__callback_fn_7, func() gopurs_runtime.Value {
					orig := __callback_arg_8
					_ = orig
					return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
				}())
			}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_7)).IntVal) != (0) {
				__callback_fn_9 := (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V0
				__callback_arg_10 := GRec_Main_3065610408{int64(0)}
				__t_and_11 = (((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_10)
					}
					return gopurs_runtime.Apply(__callback_fn_9, func() gopurs_runtime.Value {
						orig := __callback_arg_10
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_9)).IntVal) != (0)) != (true)) && (((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_3_6.UnsafePtr).V1.StrVal()) == ("8"))
			}
			__t_and_12 = __t_and_11
		}
		_dollar___unused_3_5 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("dimap - predicate and result", 28), gopurs_runtime.Bool(__t_and_12), gopurs_runtime.Value{})
		_ = _dollar___unused_3_5
		v_4_14 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.Func(func(x_4 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_4
		})}))})
		_ = v_4_14
		var __t_and_21 bool = false
		if v_4_14.Type == 9 && v_4_14.IntVal == 2375191994 {
			var __t_and_20 bool = false
			if ((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_14.UnsafePtr).V0) == (int64(42)) {
				arrayEq_arg_15 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_14.UnsafePtr).V1, gopurs_runtime.IntArray([]int64{n_1_1.IntVal}))
				_ = arrayEq_arg_15
				arrayEq_arg_16 := []int64{n_1_1.IntVal}
				_ = arrayEq_arg_16
				var __t_and_19 bool = false
				if func() bool {
					arrayEq_leftValue := arrayEq_arg_15
					arrayEq_rightValue := arrayEq_arg_16
					return gopurs_runtime.EqualIntArrayWithValue(arrayEq_rightValue, arrayEq_leftValue)
					return true
				}() {
					arrayEq_arg_17 := gopurs_runtime.Apply((*Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_4_14.UnsafePtr).V1, gopurs_runtime.StringArray([]string{"x"}))
					_ = arrayEq_arg_17
					arrayEq_arg_18 := []string{"x"}
					_ = arrayEq_arg_18
					__t_and_19 = func() bool {
						arrayEq_leftValue := arrayEq_arg_17
						arrayEq_rightValue := arrayEq_arg_18
						arrayEq_left_19 := gopurs_runtime.ArrayValues(arrayEq_leftValue)
						_ = arrayEq_left_19
						arrayEq_right_19 := arrayEq_rightValue
						_ = arrayEq_right_19
						if (len(arrayEq_left_19)) != (len(arrayEq_right_19)) {
							return false
						}
						for arrayEq_index_19 := range arrayEq_left_19 {
							if ((arrayEq_left_19)[arrayEq_index_19].StrVal()) != ((arrayEq_right_19)[arrayEq_index_19]) {
								return false
							}
						}
						return true
					}()
				}
				__t_and_20 = __t_and_19
			}
			__t_and_21 = __t_and_20
		}
		_dollar___unused_4_13 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("dimap - quantified argument stays unchanged", 43), gopurs_runtime.Bool(__t_and_21), gopurs_runtime.Value{})
		_ = _dollar___unused_4_13
		v_5_23 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, int64(42), gopurs_runtime.IntAddFunc(int64(1)), gopurs_runtime.IntAddFunc(int64(2)), gopurs_runtime.IntAddFunc(int64(3))}))})
		_ = v_5_23
		var __t_and_30 bool = false
		if v_5_23.Type == 9 && v_5_23.IntVal == 227416251 {
			var __t_and_29 bool = false
			if ((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_23.UnsafePtr).V0) == (int64(42)) {
				__callback_fn_24 := (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_23.UnsafePtr).V1
				_ = __callback_fn_24
				__callback_arg_25 := GRec_Main_3065610408{n_1_1.IntVal}
				_ = __callback_arg_25
				var __t_and_28 bool = false
				if (func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_25)
					}
					return gopurs_runtime.Apply(__callback_fn_24, func() gopurs_runtime.Value {
						orig := __callback_arg_25
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_24)).StrVal()) == ("8") {
					__callback_fn_26 := (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_23.UnsafePtr).V2
					__callback_arg_27 := GRec_Main_3065610408{n_1_1.IntVal}
					__t_and_28 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
						if __native_callback_ok {
							return __native_callback(__callback_arg_27)
						}
						return gopurs_runtime.Apply(__callback_fn_26, func() gopurs_runtime.Value {
							orig := __callback_arg_27
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
						}())
					}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_26)).IntVal) == (int64(9))) && ((gopurs_runtime.Apply((*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_5_23.UnsafePtr).V3, gopurs_runtime.Int(int64(4))).StrVal()) == ("7"))
				}
				__t_and_29 = __t_and_28
			}
			__t_and_30 = __t_and_29
		}
		_dollar___unused_5_22 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("dimap - both, left-only and right-only arguments", 48), gopurs_runtime.Bool(__t_and_30), gopurs_runtime.Value{})
		_ = _dollar___unused_5_22
		v_6_32 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Array1(gopurs_runtime.IntAddFunc(int64(1)))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, n_1_1, int64(42)})}))})
		_ = v_6_32
		var __t_and_36 bool = false
		if v_6_32.Type == 9 && v_6_32.IntVal == 3712677948 {
			var __t_and_35 bool = false
			if (int64(len((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_32.UnsafePtr).V0))) == (int64(1)) {
				__callback_fn_33 := gopurs_runtime.ArrayAccess(gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_32.UnsafePtr).V0), 0)
				__callback_arg_34 := GRec_Main_3065610408{n_1_1.IntVal}
				__t_and_35 = ((func(__native_callback func(GRec_Main_3065610408) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_34)
					}
					return gopurs_runtime.Apply(__callback_fn_33, func() gopurs_runtime.Value {
						orig := __callback_arg_34
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_3065610408) gopurs_runtime.Value](__callback_fn_33)).IntVal) == (int64(8))) && (((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_32.UnsafePtr).V1).V0.StrVal()) == ("7")) && ((((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_6_32.UnsafePtr).V1).V1) == (int64(42))))
			}
			__t_and_36 = __t_and_35
		}
		_dollar___unused_6_31 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("dimap - function and first tuple argument", 41), gopurs_runtime.Bool(__t_and_36), gopurs_runtime.Value{})
		_ = _dollar___unused_6_31
		v_7_38 := gopurs_runtime.Apply(Get_Main_adapt(), gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, GRec_Main_2452553212{[]struct {
			P_x gopurs_runtime.Value
		}{struct {
			P_x gopurs_runtime.Value
		}{gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(r_7 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(gopurs_runtime.IntAdd(gopurs_runtime.RecordGet(r_7, "a").IntVal, int64(1))))
		}), func(r_7 struct {
			P_a int64
		}) gopurs_runtime.Value {
			return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, gopurs_runtime.Int(gopurs_runtime.IntAdd(r_7.P_a, int64(1))))
		})}}}}))})
		_ = v_7_38
		var __t_and_42 bool = false
		if v_7_38.Type == 9 && v_7_38.IntVal == 1063363133 {
			var __t_and_41 bool = false
			if (int64(len((*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_38.UnsafePtr).V0.P_nested))) == (int64(1)) {
				__callback_fn_39 := gopurs_runtime.RecordGet(gopurs_runtime.ArrayAccess(func() gopurs_runtime.Value {
					arr := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(v_7_38.UnsafePtr).V0.P_nested
					boxed := make([]gopurs_runtime.Value, len(arr))
					for i, v := range arr {
						boxed[i] = func() gopurs_runtime.Value {
							orig := v
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_x)
						}()
					}
					return gopurs_runtime.Array(boxed)
				}(), 0), "x")
				__callback_arg_40 := GRec_Main_4059914238{GRec_Main_3065610408{n_1_1.IntVal}}
				__t_and_41 = (gopurs_runtime.RecordGet(func(__native_callback func(GRec_Main_4059914238) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
					if __native_callback_ok {
						return __native_callback(__callback_arg_40)
					}
					return gopurs_runtime.Apply(__callback_fn_39, func() gopurs_runtime.Value {
						orig := __callback_arg_40
						_ = orig
						return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, func() gopurs_runtime.Value {
							orig := orig.P_a
							_ = orig
							return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Int(orig.P_value))
						}())
					}())
				}(gopurs_runtime.FunctionData[func(GRec_Main_4059914238) gopurs_runtime.Value](__callback_fn_39)), "b").StrVal()) == ("8")
			}
			__t_and_42 = __t_and_41
		}
		_dollar___unused_7_37 := gopurs_runtime.Apply3(Get_Test_Assert_assertImpl(), gopurs_runtime.StrWithCodeUnits("dimap - nested records", 22), gopurs_runtime.Bool(__t_and_42), gopurs_runtime.Value{})
		_ = _dollar___unused_7_37
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

type Constructor_Main_Test0[T_f any, T_a any, T_b any] struct {
	Rc uint32
}

type Constructor_Main_Test1[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 T_b
}

type Constructor_Main_Test2[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Main_Test3[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

type Constructor_Main_Test4[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 []gopurs_runtime.Value
	V1 *Constructor_Data_Tuple_Tuple[T_b, int64]
}

type Constructor_Main_Test5[T_f any, T_a any, T_b any] struct {
	Rc uint32
	V0 GRec_Main_2452553212
}

func Call_Main_lcmap(a2b_0 gopurs_runtime.Value, b2c_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) int64 {
	return gopurs_runtime.Apply(b2c_1, gopurs_runtime.Apply(a2b_0, x_2)).IntVal
}

func Call_Main_lmap(f_0 gopurs_runtime.Value, v_1 *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]) struct {
	V0 gopurs_runtime.Value
	V1 int64
} {
	return struct {
		V0 gopurs_runtime.Value
		V1 int64
	}{gopurs_runtime.Apply(f_0, (v_1).V0), (v_1).V1}
}

func Call_Main_identity(x_0 []gopurs_runtime.Value) []gopurs_runtime.Value {
	return x_0
}

func Call_Main_eq4(ra_0 struct {
	P_b string
}, rb_1 struct {
	P_b string
}) bool {
	return (ra_0.P_b) == (rb_1.P_b)
}

func Call_Main_Test1__413754347(__eta_norm_1_0 func(int64) bool, __eta_norm_0_1 int64) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func(nativeFn func(int64) bool) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(nativeFn(boxFnArg0.IntVal))
		}), nativeFn)
	}(__eta_norm_1_0), gopurs_runtime.Int(__eta_norm_0_1)}))}
}

func Call_Main_Test2__119649216(__eta_norm_1_0 int64, __eta_norm_0_unused_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2375191994, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test2[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_1_0, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_2
	})}))}
}

func Call_Main_Test3__1021096369(__eta_norm_3_0 int64, __eta_norm_2_1 gopurs_runtime.Value, __eta_norm_1_2 gopurs_runtime.Value, __eta_norm_0_3 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_3_0, __eta_norm_2_1, __eta_norm_1_2, __eta_norm_0_3}))}
}

func Call_Main_Test4__712350935(__eta_norm_1_0 []gopurs_runtime.Value, __eta_norm_0_1 *Constructor_Data_Tuple_Tuple[int64, int64]) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_1_0, Rebox_Main_3363075976_3415943795(__eta_norm_0_1)}))}
}

func Call_Main_Test5__3610793529(__eta_norm_0_0 GRec_Main_2452553212) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, __eta_norm_0_0}))}
}

func Call_Main_profunctorTest(dictProfunctor_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Value{Type: 9, IntVal: 2367018778, UnsafePtr: unsafe.Pointer((&Constructor_Data_Profunctor_Profunctor[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(f_1 gopurs_runtime.Value) gopurs_runtime.Value {
		dimap2_2_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictProfunctor_0, "dimap"), f_1)
		lcmap2_3_1 := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictProfunctor_0, "dimap"), f_1, gopurs_runtime.Func(func(x_3 gopurs_runtime.Value) gopurs_runtime.Value {
			return x_3
		}))
		_ = lcmap2_3_1
		map2_4_2 := gopurs_runtime.Apply(Get_Data_Functor_arrayMap(), gopurs_runtime.Func2(func(b2c_4 gopurs_runtime.Value, x_5 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(b2c_4, gopurs_runtime.Apply(f_1, x_5))
		}))
		_ = map2_4_2
		return gopurs_runtime.Func(func(g_5 gopurs_runtime.Value) gopurs_runtime.Value {
			dimap3_6_3 := gopurs_runtime.Apply(dimap2_2_0, g_5)
			_ = dimap3_6_3
			rmap1_7_4 := gopurs_runtime.Apply2(gopurs_runtime.RecordGet(dictProfunctor_0, "dimap"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(x_7 gopurs_runtime.Value) gopurs_runtime.Value {
				return x_7
			}), func(x_7 int64) int64 {
				return x_7
			}), g_5)
			_ = rmap1_7_4
			return gopurs_runtime.Func(func(m_8 gopurs_runtime.Value) gopurs_runtime.Value {
				if m_8.Type == 9 {
					switch m_8.IntVal {
					case 2074462008:
						return gopurs_runtime.Value{Type: 9, IntVal: 2074462008, UnsafePtr: unsafe.Pointer(nil)}
					case 3720114489:
						return gopurs_runtime.Value{Type: 9, IntVal: 3720114489, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.Func(func(x_9 gopurs_runtime.Value) gopurs_runtime.Value {
							return gopurs_runtime.Apply((*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V0, gopurs_runtime.Apply(f_1, x_9))
						}), gopurs_runtime.Apply(g_5, (*Constructor_Main_Test1[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V1)}))}
					case 2375191994:
						return m_8
					case 227416251:
						return gopurs_runtime.Value{Type: 9, IntVal: 227416251, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V0, gopurs_runtime.Apply(dimap3_6_3, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V1), gopurs_runtime.Apply(lcmap2_3_1, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V2), gopurs_runtime.Apply(rmap1_7_4, (*Constructor_Main_Test3[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V3)}))}
					case 3712677948:
						return gopurs_runtime.Value{Type: 9, IntVal: 3712677948, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, gopurs_runtime.ArrayValues(gopurs_runtime.Apply(map2_4_2, gopurs_runtime.Array((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V0))), (&Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{1, gopurs_runtime.Apply(g_5, ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V1).V0), ((*Constructor_Main_Test4[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V1).V1})}))}
					case 1063363133:
						arrayIntrinsic_arg_5 := func(v1_9 GRec_Main_4130603904) GRec_Main_4130603904 {
							return func() GRec_Main_4130603904 {
								clone := v1_9
								clone.P_x = gopurs_runtime.Apply3(gopurs_runtime.RecordGet(dictProfunctor_0, "dimap"), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v2_10 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.RecordUpdate1(v2_10, "a", gopurs_runtime.Apply(f_1, gopurs_runtime.RecordGet(v2_10, "a")))
								}), func(v2_10 struct {
									P_a gopurs_runtime.Value
								}) gopurs_runtime.Value {
									return func() gopurs_runtime.Value {
										orig := func() struct {
											P_a gopurs_runtime.Value
										} {
											clone := v2_10
											clone.P_a = gopurs_runtime.Apply(f_1, v2_10.P_a)
											return clone
										}()
										_ = orig
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_3, orig.P_a)
									}()
								}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(v2_10 gopurs_runtime.Value) gopurs_runtime.Value {
									return gopurs_runtime.RecordUpdate1(v2_10, "b", gopurs_runtime.Apply(g_5, gopurs_runtime.RecordGet(v2_10, "b")))
								}), func(v2_10 struct {
									P_b gopurs_runtime.Value
								}) gopurs_runtime.Value {
									return func() gopurs_runtime.Value {
										orig := func() struct {
											P_b gopurs_runtime.Value
										} {
											clone := v2_10
											clone.P_b = gopurs_runtime.Apply(g_5, v2_10.P_b)
											return clone
										}()
										_ = orig
										return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_2, orig.P_b)
									}()
								}), v1_9.P_x)
								return clone
							}()
						}
						_ = arrayIntrinsic_arg_5
						arrayIntrinsic_arg_6 := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V0.P_nested
						_ = arrayIntrinsic_arg_6
						return gopurs_runtime.Value{Type: 9, IntVal: 1063363133, UnsafePtr: unsafe.Pointer((&Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value]{1, func() GRec_Main_2452553212 {
							clone := (*Constructor_Main_Test5[gopurs_runtime.Value, gopurs_runtime.Value, gopurs_runtime.Value])(m_8.UnsafePtr).V0
							clone.P_nested = func() []GRec_Main_4130603904 {
								_ua_src := gopurs_runtime.Array(gopurs_runtime.ArrayValues(func() gopurs_runtime.Value {
									arr := func() []struct {
										P_x gopurs_runtime.Value
									} {
										arr_val_arrayMap12 := arrayIntrinsic_arg_6
										_ = arr_val_arrayMap12
										arr_go_arrayMap12 := arr_val_arrayMap12
										_ = arr_go_arrayMap12
										res_go_arrayMap12 := make([]struct {
											P_x gopurs_runtime.Value
										}, len(arr_go_arrayMap12))
										for i_arrayMap12, v_arrayMap12 := range arr_go_arrayMap12 {
											res_go_arrayMap12[i_arrayMap12] = arrayIntrinsic_arg_5(v_arrayMap12)
										}
										return res_go_arrayMap12
									}()
									boxed := make([]gopurs_runtime.Value, len(arr))
									for i, v := range arr {
										boxed[i] = func() gopurs_runtime.Value {
											orig := v
											_ = orig
											return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, orig.P_x)
										}()
									}
									return gopurs_runtime.Array(boxed)
								}()))
								_ua_arr := gopurs_runtime.ArrayValues(_ua_src)
								_ = _ua_arr
								_ua_out := make([]struct {
									P_x gopurs_runtime.Value
								}, len(_ua_arr))
								if len(_ua_arr) > 0 && _ua_arr[0].Type == gopurs_runtime.TypeRecord1 && _ua_arr[0].UnsafePtr != nil {
									_keys0 := (*gopurs_runtime.RecordData1)(_ua_arr[0].UnsafePtr).RecordKeys1
									if _keys0 != nil && _keys0.K0 == "x" {
										for _ua_i, _ua_v := range _ua_arr {
											if _ua_v.Type == gopurs_runtime.TypeRecord1 && _ua_v.UnsafePtr != nil {
												_d := (*gopurs_runtime.RecordData1)(_ua_v.UnsafePtr)
												if _d.RecordKeys1 == _keys0 {
													_ua_out[_ua_i] = struct {
														P_x gopurs_runtime.Value
													}{_d.V0}
													continue
												}
											}
											_ua_out[_ua_i] = func() struct {
												P_x gopurs_runtime.Value
											} {
												orig := _ua_v
												_ = orig
												clone := struct {
													P_x gopurs_runtime.Value
												}{}
												if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
													recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
													if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
														clone.P_x = recordProjection_data.V0
														return clone
													}
												}
												clone.P_x = gopurs_runtime.RecordGet(orig, "x")
												return clone
											}()
										}
										return _ua_out
									}
								}

								for _ua_i, _ua_v := range _ua_arr {
									_ua_out[_ua_i] = func() struct {
										P_x gopurs_runtime.Value
									} {
										orig := _ua_v
										_ = orig
										clone := struct {
											P_x gopurs_runtime.Value
										}{}
										if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
											recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
											if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "x" {
												clone.P_x = recordProjection_data.V0
												return clone
											}
										}
										clone.P_x = gopurs_runtime.RecordGet(orig, "x")
										return clone
									}()
								}
								return _ua_out
							}()
							return clone
						}()}))}
					}
				}
				{
					return gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
				}
			})
		})
	})}))}
}

func Rebox_Main_138441832_3363075976(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[int64, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[int64, int64]{}
	out.V0 = in.V0.IntVal
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_138441832_3415943795(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{}
	out.V0 = in.V0
	out.V1 = in.V1.IntVal
	return out
}

func Rebox_Main_3363075976_3415943795(in *Constructor_Data_Tuple_Tuple[int64, int64]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, int64]{}
	out.V0 = gopurs_runtime.Int(in.V0)
	out.V1 = in.V1
	return out
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_1140313009(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[string])(unsafe.Pointer(in))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("x")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("value")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys1("b")

var GopursRecordKeys_4d61696e_3 = gopurs_runtime.InternRecordKeys1("a")
