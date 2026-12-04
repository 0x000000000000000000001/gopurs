package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1619665387 = struct {
	P_after *Constructor_Data_Maybe_Just[GRec_Main_731142276]
	P_close bool
	P_limit int64
	P_type  string
}

type GRec_Main_199452991 = struct {
	P_after *Constructor_Data_Maybe_Just[string]
	P_close bool
	P_limit int64
	P_type  string
}

type GRec_Main_638945774 = struct {
	P_actual   GRec_Main_1619665387
	P_expected GRec_Main_1619665387
}

type GRec_Main_731142276 = struct {
	P_identifier string
}

var cache_Main_typeIsSymbol gopurs_runtime.Value
var once_Main_typeIsSymbol sync.Once

func Get_Main_typeIsSymbol() gopurs_runtime.Value {
	once_Main_typeIsSymbol.Do(func() {
		cache_Main_typeIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("type", 4)
		}))
	})
	return cache_Main_typeIsSymbol
}

var cache_Main_limitIsSymbol gopurs_runtime.Value
var once_Main_limitIsSymbol sync.Once

func Get_Main_limitIsSymbol() gopurs_runtime.Value {
	once_Main_limitIsSymbol.Do(func() {
		cache_Main_limitIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("limit", 5)
		}))
	})
	return cache_Main_limitIsSymbol
}

var cache_Main_closeIsSymbol gopurs_runtime.Value
var once_Main_closeIsSymbol sync.Once

func Get_Main_closeIsSymbol() gopurs_runtime.Value {
	once_Main_closeIsSymbol.Do(func() {
		cache_Main_closeIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("close", 5)
		}))
	})
	return cache_Main_closeIsSymbol
}

var cache_Main_afterIsSymbol gopurs_runtime.Value
var once_Main_afterIsSymbol sync.Once

func Get_Main_afterIsSymbol() gopurs_runtime.Value {
	once_Main_afterIsSymbol.Do(func() {
		cache_Main_afterIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		}))
	})
	return cache_Main_afterIsSymbol
}

var cache_Main_identifierIsSymbol gopurs_runtime.Value
var once_Main_identifierIsSymbol sync.Once

func Get_Main_identifierIsSymbol() gopurs_runtime.Value {
	once_Main_identifierIsSymbol.Do(func() {
		cache_Main_identifierIsSymbol = gopurs_runtime.RecordDict1("reflectSymbol", gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("identifier", 10)
		}))
	})
	return cache_Main_identifierIsSymbol
}

var cache_Main_eqRec1 gopurs_runtime.Value
var once_Main_eqRec1 sync.Once

func Get_Main_eqRec1() gopurs_runtime.Value {
	once_Main_eqRec1.Do(func() {
		cache_Main_eqRec1 = Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_typeIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))}), gopurs_runtime.Value{}, Get_Main_limitIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()))}), gopurs_runtime.Value{}, Get_Main_closeIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqBoolean()))}), gopurs_runtime.Value{}, Get_Main_afterIsSymbol(), Call_Data_Maybe_eqMaybe(Call_Data_Eq_eqRec(gopurs_runtime.Value{}, Call_Data_Eq_eqRowCons(Get_Data_Eq_eqRowNil(), gopurs_runtime.Value{}, Get_Main_identifierIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqString()))})))))
	})
	return cache_Main_eqRec1
}

func Get_Main_convert() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(options_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1619665387(Call_Main_convert(UnboxRec_Main_199452991(options_0_box)))
	})
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__callback_fn_1 := Get_Effect_Ref_go__new()
		__callback_arg_2 := GRec_Main_199452991{(&Constructor_Data_Maybe_Just[string]{1, "book-42"}), true, int64(10), "book"}
		__local_var_0_0 := func(__native_callback func(GRec_Main_199452991) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
			if __native_callback_ok {
				return __native_callback(__callback_arg_2)
			}
			return gopurs_runtime.Apply(__callback_fn_1, BoxRec_Main_199452991(__callback_arg_2))
		}(gopurs_runtime.FunctionData[func(GRec_Main_199452991) gopurs_runtime.Value](__callback_fn_1))
		input_1_3 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_5 := gopurs_runtime.AsEffectRef(input_1_3)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		options_2_4 := refRd_val_5
		_dollar___unused_3_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqRec1()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsCons(Get_Main_afterIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_closeIsSymbol(), Call_Data_Show_showRecordFieldsCons(Get_Main_limitIsSymbol(), Call_Data_Show_showRecordFieldsConsNil(Get_Main_typeIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()))}), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean()))}), Call_Data_Maybe_showMaybe(Call_Data_Show_showRecord(gopurs_runtime.Value{}, gopurs_runtime.Value{}, Call_Data_Show_showRecordFieldsConsNil(Get_Main_identifierIsSymbol(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showString()))}))))))), BoxRec_Main_638945774(GRec_Main_638945774{Call_Main_convert(UnboxRec_Main_199452991(options_2_4)), GRec_Main_1619665387{(&Constructor_Data_Maybe_Just[GRec_Main_731142276]{1, GRec_Main_731142276{"book-42"}}), true, int64(10), "book"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_convert(options_0 GRec_Main_199452991) GRec_Main_1619665387 {
	var __t1 struct {
		V0 gopurs_runtime.Value
		V1 bool
	}
	{
		var __t_tag_0 *Constructor_Data_Maybe_Just[string] = options_0.P_after
		_ = __t_tag_0
		if __t_tag_0 != nil {
			__t1 = struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{gopurs_runtime.RecordDict1("identifier", gopurs_runtime.Str((options_0.P_after).V0)), true}
			goto end_branch_1
		}
	}
	{
		__t1 = struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{gopurs_runtime.Value{}, false}
	}
end_branch_1:
	return func() GRec_Main_1619665387 {
		originalRecord := options_0
		_ = originalRecord
		_ = originalRecord
		var clone struct {
			P_after *Constructor_Data_Maybe_Just[struct {
				P_identifier string
			}]
			P_close bool
			P_limit int64
			P_type  string
		}
		clone.P_close = originalRecord.P_close
		clone.P_limit = originalRecord.P_limit
		clone.P_type = originalRecord.P_type
		clone.P_after = func() *Constructor_Data_Maybe_Just[struct {
			P_identifier string
		}] {
			_v := __t1
			if _v.V1 {
				return &Constructor_Data_Maybe_Just[struct {
					P_identifier string
				}]{Rc: 1, V0: func() struct {
					P_identifier string
				} {
					orig := _v.V0
					_ = orig
					clone := struct {
						P_identifier string
					}{}
					if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
						recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
						if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "identifier" {
							clone.P_identifier = recordProjection_data.V0.StrVal()
							return clone
						}
					}
					clone.P_identifier = gopurs_runtime.RecordGet(orig, "identifier").StrVal()
					return clone
				}()}
			}
			return nil
		}()
		return clone
	}()
}

func Rebox_Main_1386611502_1514099793(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[string])(unsafe.Pointer(in))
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

func Rebox_Main_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[string]{}
	out.V0 = in.V0.StrVal()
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

func Rebox_Main_3790796878_2479988618(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[GRec_Main_1619665387] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		P_after *Constructor_Data_Maybe_Just[struct {
			P_identifier string
		}]
		P_close bool
		P_limit int64
		P_type  string
	}])(unsafe.Pointer(in))
}

func Rebox_Main_3790796878_2737952170(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[bool])(unsafe.Pointer(in))
}

func Rebox_Main_468922863_3094389156(in *Constructor_Data_Maybe_Just[GRec_Main_731142276]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = func() gopurs_runtime.Value {
		orig := in.V0
		_ = orig
		return gopurs_runtime.RecordDict1("identifier", gopurs_runtime.Str(orig.P_identifier))
	}()
	return out
}

func Rebox_Main_742090555_3094389156(in *Constructor_Data_Maybe_Just[string]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Str(in.V0)
	return out
}

func UnboxRec_Main_199452991(orig gopurs_runtime.Value) GRec_Main_199452991 {
	_ = orig
	clone := struct {
		P_after *Constructor_Data_Maybe_Just[string]
		P_close bool
		P_limit int64
		P_type  string
	}{}
	clone.P_after = Rebox_Main_3094389156_742090555(gopurs_runtime.CoerceToStruct[Constructor_Data_Maybe_Just[gopurs_runtime.Value]](gopurs_runtime.RecordGet(orig, "after")))
	clone.P_close = (gopurs_runtime.RecordGet(orig, "close").IntVal) != (0)
	clone.P_limit = gopurs_runtime.RecordGet(orig, "limit").IntVal
	clone.P_type = gopurs_runtime.RecordGet(orig, "type").StrVal()
	return clone
}

func BoxRec_Main_1619665387(orig GRec_Main_1619665387) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("after", "close", "limit", "type", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_468922863_3094389156(orig.P_after))}, gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

func BoxRec_Main_199452991(orig GRec_Main_199452991) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict4("after", "close", "limit", "type", gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_742090555_3094389156(orig.P_after))}, gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

func BoxRec_Main_638945774(orig GRec_Main_638945774) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", BoxRec_Main_1619665387(orig.P_actual), BoxRec_Main_1619665387(orig.P_expected))
}
