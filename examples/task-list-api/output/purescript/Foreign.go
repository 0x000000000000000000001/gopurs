package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Foreign_pure() gopurs_runtime.Value {
	return Get_Data_Either_Right()
}

func Get_Foreign_ForeignError() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2355653293, UnsafePtr: unsafe.Pointer((&Constructor_Foreign_ForeignError{1, value0.StrVal()}))}
	})
}

//go:noinline
func Get_Foreign_TypeMismatch() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 2536121783, UnsafePtr: unsafe.Pointer((&Constructor_Foreign_TypeMismatch{1, value0.StrVal(), value1.StrVal()}))}
		})
	})
}

//go:noinline
func Get_Foreign_ErrorAtIndex() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4093101208, UnsafePtr: unsafe.Pointer((&Constructor_Foreign_ErrorAtIndex{1, value0.IntVal, value1}))}
		})
	})
}

//go:noinline
func Get_Foreign_ErrorAtProperty() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 3832113409, UnsafePtr: unsafe.Pointer((&Constructor_Foreign_ErrorAtProperty{1, value0.StrVal(), value1}))}
		})
	})
}

func Get_Foreign_unsafeToForeign() gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}

func Get_Foreign_unsafeToForeign__3031330712() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_unsafeToForeign__3031330712(__eta_norm_0_0_box.IntVal)
	})
}

func Get_Foreign_unsafeToForeign__3847756350() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_unsafeToForeign__3847756350(__eta_norm_0_0_box.StrVal())
	})
}

func Get_Foreign_unsafeFromForeign() gopurs_runtime.Value {
	return Get_Unsafe_Coerce_unsafeCoerce()
}

var cache_Foreign_showForeignError gopurs_runtime.Value
var once_Foreign_showForeignError sync.Once

func Get_Foreign_showForeignError() gopurs_runtime.Value {
	once_Foreign_showForeignError.Do(func() {
		cache_Foreign_showForeignError = gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer((&Constructor_Data_Show_Show[gopurs_runtime.Value]{1, gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			if v_0.Type == 9 {
				switch v_0.IntVal {
				case 2355653293:
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString3("(ForeignError ", Data_Show_ShowStringImpl((*Constructor_Foreign_ForeignError)(v_0.UnsafePtr).V0), ")"))
					goto end_branch_0
				case 4093101208:
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(ErrorAtIndex ", Data_Show_ShowIntImpl((*Constructor_Foreign_ErrorAtIndex)(v_0.UnsafePtr).V0), " ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Foreign_showForeignError()).V0, (*Constructor_Foreign_ErrorAtIndex)(v_0.UnsafePtr).V1).StrVal()), ")"))
					goto end_branch_0
				case 3832113409:
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(ErrorAtProperty ", Data_Show_ShowStringImpl((*Constructor_Foreign_ErrorAtProperty)(v_0.UnsafePtr).V0), " ", gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Foreign_showForeignError()).V0, (*Constructor_Foreign_ErrorAtProperty)(v_0.UnsafePtr).V1).StrVal()), ")"))
					goto end_branch_0
				case 2536121783:
					__t0 = gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(TypeMismatch ", Data_Show_ShowStringImpl((*Constructor_Foreign_TypeMismatch)(v_0.UnsafePtr).V0), " ", Data_Show_ShowStringImpl((*Constructor_Foreign_TypeMismatch)(v_0.UnsafePtr).V1)), ")"))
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
	return cache_Foreign_showForeignError
}

func Get_Foreign_fail() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictMonad_0_box gopurs_runtime.Value, x_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_fail(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box), x_1_box)
	})
}

func Get_Foreign_unsafeReadTagged() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictMonad_0_box gopurs_runtime.Value, tag_1_box gopurs_runtime.Value, value_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_unsafeReadTagged(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box), tag_1_box.StrVal(), value_2_box)
	})
}

func Get_Foreign_readNumber() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_readNumber(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
	})
}

func Get_Foreign_readInt() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_readInt(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
	})
}

func Get_Foreign_readString() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictMonad_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_readString(gopurs_runtime.CoerceToStruct[Constructor_Control_Monad_Monad[gopurs_runtime.Value]](dictMonad_0_box))
	})
}

type Constructor_Foreign_ForeignError struct {
	Rc uint32
	V0 string
}

type Constructor_Foreign_TypeMismatch struct {
	Rc uint32
	V0 string
	V1 string
}

type Constructor_Foreign_ErrorAtIndex struct {
	Rc uint32
	V0 int64
	V1 gopurs_runtime.Value
}

type Constructor_Foreign_ErrorAtProperty struct {
	Rc uint32
	V0 string
	V1 gopurs_runtime.Value
}

func Call_Foreign_unsafeToForeign__3031330712(__eta_norm_0_0 int64) gopurs_runtime.Value {
	return gopurs_runtime.Int(__eta_norm_0_0)
}

func Call_Foreign_unsafeToForeign__3847756350(__eta_norm_0_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Str(__eta_norm_0_0)
}

func Call_Foreign_fail(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value], x_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(Get_Data_List_NonEmpty_singleton(), x_1)})})
}

func Call_Foreign_unsafeReadTagged(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value], tag_1 string, value_2 gopurs_runtime.Value) gopurs_runtime.Value {
	var __t0 gopurs_runtime.Value
	{
		if (gopurs_runtime.Apply(Get_Foreign_tagOf(), value_2).StrVal()) == (tag_1) {
			__t0 = gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V0, gopurs_runtime.Value{}), "pure"), gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: value_2})})
			goto end_branch_0
		}
	}
	{
		__t0 = Call_Foreign_fail(dictMonad_0, gopurs_runtime.Value{Type: 9, IntVal: 2536121783, UnsafePtr: unsafe.Pointer((&Constructor_Foreign_TypeMismatch{1, tag_1, gopurs_runtime.Apply(Get_Foreign_tagOf(), value_2).StrVal()}))})
	}
end_branch_0:
	return __t0
}

func Call_Foreign_readNumber(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})
	return gopurs_runtime.Func(func(value_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_0, "map"), gopurs_runtime.Func(func(m_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if m_3.Type == 9 && m_3.IntVal == 3711209382 {
					__t1 = m_3
					goto end_branch_1
				}
			}
			{
				if m_3.Type == 9 && m_3.IntVal == 2465973597 {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(Get_Foreign_unsafeReadNumber(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)})}
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		}), Call_Foreign_unsafeReadTagged(dictMonad_0, "Number", value_2))
	})
}

func Call_Foreign_readInt(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	go__map_1_0 := Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})))
	return gopurs_runtime.Func(func(value_2 gopurs_runtime.Value) gopurs_runtime.Value {
		error_3_1 := struct {
			V0 gopurs_runtime.Value
			V1 int64
			V2 bool
		}{gopurs_runtime.Apply(Call_Data_NonEmpty_singleton(gopurs_runtime.CoerceToStruct[Constructor_Control_Plus_Plus[gopurs_runtime.Value]](Get_Data_List_Types_plusList())), gopurs_runtime.Value{Type: 9, IntVal: 2536121783, UnsafePtr: unsafe.Pointer((&Constructor_Foreign_TypeMismatch{1, "Int", gopurs_runtime.Apply(Get_Foreign_tagOf(), value_2).StrVal()}))}), int64(0), false}
		_ = error_3_1
		return gopurs_runtime.Apply2(go__map_1_0, gopurs_runtime.Func(func(v2_4 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t4 gopurs_runtime.Value
			{
				if v2_4.Type == 9 && v2_4.IntVal == 3711209382 {
					__t4 = func() gopurs_runtime.Value {
						_v := error_3_1
						if _v.V2 {
							return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(_v.V1)})}
						}
						return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
					}()
					goto end_branch_4
				}
			}
			{
				if v2_4.Type == 9 && v2_4.IntVal == 2465973597 {
					__local_var_5_2 := gopurs_runtime.Apply(Get_Data_Int_fromNumber(), gopurs_runtime.Float((*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(v2_4.UnsafePtr).V0.FloatVal()))
					_ = __local_var_5_2
					var __t3 gopurs_runtime.Value
					{
						if __local_var_5_2.Type == 9 && __local_var_5_2.IntVal == 930809136 && __local_var_5_2.UnsafePtr == nil {
							__t3 = func() gopurs_runtime.Value {
								_v := error_3_1
								if _v.V2 {
									return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Int(_v.V1)})}
								}
								return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
							}()
							goto end_branch_3
						}
					}
					{
						if __local_var_5_2.Type == 9 && __local_var_5_2.IntVal == 930809136 && __local_var_5_2.UnsafePtr != nil {
							__t3 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: (*Constructor_Data_Maybe_Just[gopurs_runtime.Value])(__local_var_5_2.UnsafePtr).V0})}
							goto end_branch_3
						}
					}
					{
						__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_3:
					__t4 = __t3
					goto end_branch_4
				}
			}
			{
				__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_4:
			return __t4
		}), gopurs_runtime.Apply(Call_Foreign_readNumber(dictMonad_0), value_2))
	})
}

func Call_Foreign_readString(dictMonad_0 *Constructor_Control_Monad_Monad[gopurs_runtime.Value]) gopurs_runtime.Value {
	__local_var_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictMonad_0.V1, gopurs_runtime.Value{}), "Apply0"), gopurs_runtime.Value{}), "Functor0"), gopurs_runtime.Value{})
	return gopurs_runtime.Func(func(value_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(__local_var_1_0, "map"), gopurs_runtime.Func(func(m_3 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t1 gopurs_runtime.Value
			{
				if m_3.Type == 9 && m_3.IntVal == 3711209382 {
					__t1 = m_3
					goto end_branch_1
				}
			}
			{
				if m_3.Type == 9 && m_3.IntVal == 2465973597 {
					__t1 = gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: gopurs_runtime.Apply(Get_Foreign_unsafeReadString(), (*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(m_3.UnsafePtr).V0)})}
					goto end_branch_1
				}
			}
			{
				__t1 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_1:
			return __t1
		}), Call_Foreign_unsafeReadTagged(dictMonad_0, "String", value_2))
	})
}

func Rebox_Foreign_3706288089_2173899317(in *Constructor_Control_Plus_Plus[gopurs_runtime.Value]) *Constructor_Control_Plus_Plus[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Plus_Plus[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Get_Foreign_isArray() gopurs_runtime.Value {
	return _Gopurs_Foreign_IsArray
}

func Get_Foreign_isNull() gopurs_runtime.Value {
	return _Gopurs_Foreign_IsNull
}

func Get_Foreign_isUndefined() gopurs_runtime.Value {
	return _Gopurs_Foreign_IsUndefined
}

func Get_Foreign_tagOf() gopurs_runtime.Value {
	return _Gopurs_Foreign_TagOf
}

func Get_Foreign_typeOf() gopurs_runtime.Value {
	return _Gopurs_Foreign_TypeOf
}

func Get_Foreign_unboxForJSON() gopurs_runtime.Value {
	return _Gopurs_Foreign_UnboxForJSON
}

func Get_Foreign_unsafeReadArray() gopurs_runtime.Value {
	return _Gopurs_Foreign_UnsafeReadArray
}

func Get_Foreign_unsafeReadBoolean() gopurs_runtime.Value {
	return _Gopurs_Foreign_UnsafeReadBoolean
}

func Get_Foreign_unsafeReadNumber() gopurs_runtime.Value {
	return _Gopurs_Foreign_UnsafeReadNumber
}

func Get_Foreign_unsafeReadString() gopurs_runtime.Value {
	return _Gopurs_Foreign_UnsafeReadString
}
