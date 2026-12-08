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

type GRec_Main_731142276 = struct {
	P_identifier string
}

func Get_Main_mapFlipped() gopurs_runtime.Value {
	return Get_Data_Functor_mapFlipped__1162279626()
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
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

var cache_Main_typeIsSymbol gopurs_runtime.Value
var once_Main_typeIsSymbol sync.Once

func Get_Main_typeIsSymbol() gopurs_runtime.Value {
	once_Main_typeIsSymbol.Do(func() {
		cache_Main_typeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("type", 4)
		}))
	})
	return cache_Main_typeIsSymbol
}

var cache_Main_limitIsSymbol gopurs_runtime.Value
var once_Main_limitIsSymbol sync.Once

func Get_Main_limitIsSymbol() gopurs_runtime.Value {
	once_Main_limitIsSymbol.Do(func() {
		cache_Main_limitIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("limit", 5)
		}))
	})
	return cache_Main_limitIsSymbol
}

var cache_Main_closeIsSymbol gopurs_runtime.Value
var once_Main_closeIsSymbol sync.Once

func Get_Main_closeIsSymbol() gopurs_runtime.Value {
	once_Main_closeIsSymbol.Do(func() {
		cache_Main_closeIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("close", 5)
		}))
	})
	return cache_Main_closeIsSymbol
}

var cache_Main_afterIsSymbol gopurs_runtime.Value
var once_Main_afterIsSymbol sync.Once

func Get_Main_afterIsSymbol() gopurs_runtime.Value {
	once_Main_afterIsSymbol.Do(func() {
		cache_Main_afterIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("after", 5)
		}))
	})
	return cache_Main_afterIsSymbol
}

var cache_Main_identifierIsSymbol gopurs_runtime.Value
var once_Main_identifierIsSymbol sync.Once

func Get_Main_identifierIsSymbol() gopurs_runtime.Value {
	once_Main_identifierIsSymbol.Do(func() {
		cache_Main_identifierIsSymbol = gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_0, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.StrWithCodeUnits("identifier", 10)
		}))
	})
	return cache_Main_identifierIsSymbol
}

var cache_Main_showRecord gopurs_runtime.Value
var once_Main_showRecord sync.Once

func Get_Main_showRecord() gopurs_runtime.Value {
	once_Main_showRecord.Do(func() {
		cache_Main_showRecord = gopurs_runtime.Apply2(Get_Data_Show_showRecord(), gopurs_runtime.Value{}, gopurs_runtime.Value{})
	})
	return cache_Main_showRecord
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__212113260()
}

func Get_Main_convert() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(options_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_1619665387(Call_Main_convert(UnboxRec_Main_199452991(options_0_box)))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		input_0_0 := gopurs_runtime.NewEffectRef(BoxRec_Main_199452991(GRec_Main_199452991{(&Constructor_Data_Maybe_Just[string]{1, "book-42"}), true, int64(10), "book"}))
		refRd_st_2 := gopurs_runtime.AsEffectRef(input_0_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		options_1_1 := refRd_val_2
		_dollar___unused_2_3 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual__212113260(struct {
			P_actual   GRec_Main_1619665387
			P_expected GRec_Main_1619665387
		}{Call_Main_convert(UnboxRec_Main_199452991(options_1_1)), GRec_Main_1619665387{(&Constructor_Data_Maybe_Just[GRec_Main_731142276]{1, GRec_Main_731142276{"book-42"}}), true, int64(10), "book"}}), gopurs_runtime.Value{})
		_ = _dollar___unused_2_3
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_convert(options_0 GRec_Main_199452991) GRec_Main_1619665387 {
	var __t1 struct {
		V0 struct {
			P_identifier string
		}
		V1 bool
	}
	{
		var __t_tag_0 *Constructor_Data_Maybe_Just[string] = options_0.P_after
		_ = __t_tag_0
		if __t_tag_0 != nil {
			__t1 = struct {
				V0 GRec_Main_731142276
				V1 bool
			}{GRec_Main_731142276{(options_0.P_after).V0}, true}
			goto end_branch_1
		}
	}
	{
		__t1 = struct {
			V0 GRec_Main_731142276
			V1 bool
		}{struct {
			P_identifier string
		}{}, false}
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
				}]{Rc: 1, V0: _v.V0}
			}
			return nil
		}()
		return clone
	}()
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys4 = gopurs_runtime.InternRecordKeys4("after", "close", "limit", "type")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys4 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_3094389156_742090555(in *Constructor_Data_Maybe_Just[gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[string]{}
	out.V0 = in.V0.StrVal()
	return out
}

func Rebox_Main_468922863_3094389156(in *Constructor_Data_Maybe_Just[GRec_Main_731142276]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = func() gopurs_runtime.Value {
		orig := in.V0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_4d61696e_1, gopurs_runtime.Str(orig.P_identifier))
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
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_2, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_468922863_3094389156(orig.P_after))}, gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

func BoxRec_Main_199452991(orig GRec_Main_199452991) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_4d61696e_2, gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Main_742090555_3094389156(orig.P_after))}, gopurs_runtime.Bool(orig.P_close), gopurs_runtime.Int(orig.P_limit), gopurs_runtime.Str(orig.P_type))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys1("reflectSymbol")

var GopursRecordKeys_4d61696e_1 = gopurs_runtime.InternRecordKeys1("identifier")

var GopursRecordKeys_4d61696e_2 = gopurs_runtime.InternRecordKeys4("after", "close", "limit", "type")
