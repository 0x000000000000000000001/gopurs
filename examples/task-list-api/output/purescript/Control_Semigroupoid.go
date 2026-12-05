package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Control_Semigroupoid_3274860764 = struct {
	P_completed bool
	P_id        string
	P_title     string
}

func Get_Control_Semigroupoid_Semigroupoid_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 350442445, UnsafePtr: unsafe.Pointer(Call_Control_Semigroupoid_Semigroupoid_dollar_Dict(func() struct {
			P_compose gopurs_runtime.Value
		} {
			orig := x_0_box
			_ = orig
			clone := struct {
				P_compose gopurs_runtime.Value
			}{}
			if orig.Type == gopurs_runtime.TypeRecord1 && orig.UnsafePtr != nil {
				recordProjection_data := (*gopurs_runtime.RecordData1)(orig.UnsafePtr)
				if recordProjection_data.RecordKeys1 != nil && recordProjection_data.RecordKeys1.K0 == "compose" {
					clone.P_compose = recordProjection_data.V0
					return clone
				}
			}
			clone.P_compose = gopurs_runtime.RecordGet(orig, "compose")
			return clone
		}()))}
	})
}

var cache_Control_Semigroupoid_semigroupoidFn gopurs_runtime.Value
var once_Control_Semigroupoid_semigroupoidFn sync.Once

func Get_Control_Semigroupoid_semigroupoidFn() gopurs_runtime.Value {
	once_Control_Semigroupoid_semigroupoidFn.Do(func() {
		cache_Control_Semigroupoid_semigroupoidFn = gopurs_runtime.Value{Type: 9, IntVal: 350442445, UnsafePtr: unsafe.Pointer((&Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]{1, gopurs_runtime.Func3(func(f_0 gopurs_runtime.Value, g_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(f_0, gopurs_runtime.Apply(g_1, x_2))
		})}))}
	})
	return cache_Control_Semigroupoid_semigroupoidFn
}

func Get_Control_Semigroupoid_compose() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Semigroupoid_compose(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Semigroupoid_compose__1578359809() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__1578359809)
}

func Get_Control_Semigroupoid_compose__1084262850() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__1084262850)
}

func Get_Control_Semigroupoid_compose__2472072002() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2472072002)
}

func Get_Control_Semigroupoid_compose__2473888545() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2473888545)
}

func Get_Control_Semigroupoid_compose__2920693720() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2920693720)
}

func Get_Control_Semigroupoid_compose__2990151384() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2990151384)
}

func Get_Control_Semigroupoid_compose__3715450552() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__3715450552)
}

func Get_Control_Semigroupoid_compose__2907274104() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2907274104)
}

func Get_Control_Semigroupoid_compose__447393272() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__447393272)
}

func Get_Control_Semigroupoid_compose__985198819() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__985198819)
}

func Get_Control_Semigroupoid_compose__1233112543() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__1233112543)
}

func Get_Control_Semigroupoid_compose__3265561324() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__3265561324)
}

func Get_Control_Semigroupoid_compose__1297099389() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__1297099389)
}

func Get_Control_Semigroupoid_compose__3089340516() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__3089340516)
}

func Get_Control_Semigroupoid_compose__2640382690() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2640382690)
}

func Get_Control_Semigroupoid_compose__204472163() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__204472163)
}

func Get_Control_Semigroupoid_compose__4153383075() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__4153383075)
}

func Get_Control_Semigroupoid_compose__931517511() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__931517511)
}

func Get_Control_Semigroupoid_compose__2621543011() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2621543011)
}

func Get_Control_Semigroupoid_compose__2289854243() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_compose__2289854243)
}

func Get_Control_Semigroupoid_composeFlipped() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(dictSemigroupoid_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, g_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Semigroupoid_composeFlipped(gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](dictSemigroupoid_0_box), f_1_box, g_2_box)
	})
}

func Get_Control_Semigroupoid_composeFlipped__1766102851() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_composeFlipped__1766102851)
}

func Get_Control_Semigroupoid_composeFlipped__4155903151() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_composeFlipped__4155903151)
}

func Get_Control_Semigroupoid_composeFlipped__853069053() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_composeFlipped__853069053)
}

func Get_Control_Semigroupoid_composeFlipped__2185825308() gopurs_runtime.Value {
	return gopurs_runtime.Func3(Call_Control_Semigroupoid_composeFlipped__2185825308)
}

type Constructor_Control_Semigroupoid_Semigroupoid[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f00530065006d006900670072006f00750070006f00690064:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f00530065006d006900670072006f00750070006f00690064005f00530065006d006900670072006f00750070006f00690064
func init() {
	gopurs_runtime.RegisterValueDict(350442445, "Constructor_Control_Semigroupoid_Semigroupoid", "compose")
}

func Call_Control_Semigroupoid_Semigroupoid_dollar_Dict(x_0 struct {
	P_compose gopurs_runtime.Value
}) *Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]](func() gopurs_runtime.Value {
		orig := x_0
		_ = orig
		return gopurs_runtime.RecordShape1(GopursRecordKeys_436f6e74726f6c5f53656d6967726f75706f6964_0, orig.P_compose)
	}())
}

func Call_Control_Semigroupoid_compose(dict_0 *Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Control_Semigroupoid_compose__1578359809(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Get_Data_Newtype_unwrap(), gopurs_runtime.Value{}, gopurs_runtime.Apply(Get_Control_Monad_Except_Trans_runExceptT(), __eta_norm_0_2))
}

func Call_Control_Semigroupoid_compose__1084262850(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff_liftEffect(), gopurs_runtime.Apply(__eta_norm_0_1, x_2))
}

func Call_Control_Semigroupoid_compose__2472072002(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff_liftEffect(), gopurs_runtime.Apply(__eta_norm_0_1, x_2))
}

func Call_Control_Semigroupoid_compose__2473888545(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff_Compat_fromEffectFnAff(), gopurs_runtime.Apply(Get_Database_SQLite3_closeImpl(), x_2))
}

func Call_Control_Semigroupoid_compose__2920693720(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Left(), x_2))
}

func Call_Control_Semigroupoid_compose__2990151384(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Left(), x_2))
}

func Call_Control_Semigroupoid_compose__3715450552(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Left(), x_2))
}

func Call_Control_Semigroupoid_compose__2907274104(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Left(), x_2))
}

func Call_Control_Semigroupoid_compose__447393272(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Left(), x_2))
}

func Call_Control_Semigroupoid_compose__985198819(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Right(), x_2))
}

func Call_Control_Semigroupoid_compose__1233112543(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff_Compat_fromEffectFnAff(), gopurs_runtime.Apply(Get_Example_HTTP_stopImpl(), x_2))
}

func Call_Control_Semigroupoid_compose__3265561324(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff_Compat_fromEffectFnAff(), gopurs_runtime.Apply(Get_Example_HTTP_waitImpl(), x_2))
}

func Call_Control_Semigroupoid_compose__1297099389(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_List_NonEmpty_singleton(), x_2))
}

func Call_Control_Semigroupoid_compose__3089340516(__eta_norm_2_unused_0 gopurs_runtime.Value, __eta_norm_1_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Data_List_Types_NonEmptyList(), gopurs_runtime.Apply2(Get_Data_NonEmpty_singleton(), gopurs_runtime.Value{Type: 9, IntVal: 3709470893, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Plus_Plus[gopurs_runtime.Value]](Get_Data_List_Types_plusList()))}, __eta_norm_0_2))
}

func Call_Control_Semigroupoid_compose__2640382690(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Int_fromNumber(), x_2))
}

func Call_Control_Semigroupoid_compose__204472163(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Right(), x_2))
}

func Call_Control_Semigroupoid_compose__4153383075(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Right(), x_2))
}

func Call_Control_Semigroupoid_compose__931517511(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Argonaut_Parser_jsonParser(), x_2))
}

func Call_Control_Semigroupoid_compose__2621543011(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Effect_Aff_Compat_fromEffectFnAff(), gopurs_runtime.Apply(Get_Database_SQLite3_openImpl(), x_2))
}

func Call_Control_Semigroupoid_compose__2289854243(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_unused_1 gopurs_runtime.Value, x_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Apply(Get_Data_Either_Right(), x_2))
}

func Call_Control_Semigroupoid_composeFlipped(dictSemigroupoid_0 *Constructor_Control_Semigroupoid_Semigroupoid[gopurs_runtime.Value], f_1 gopurs_runtime.Value, g_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(Call_Control_Semigroupoid_compose(dictSemigroupoid_0), g_2, f_1)
}

func Call_Control_Semigroupoid_composeFlipped__1766102851(f_unused_0 gopurs_runtime.Value, g_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Data_Argonaut_Core_stringify(), gopurs_runtime.Apply2(Get_Data_Argonaut_Encode_Class_encodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeJsonArray()))}, __eta_norm_0_2))
}

func Call_Control_Semigroupoid_composeFlipped__4155903151(f_unused_0 gopurs_runtime.Value, g_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Data_Argonaut_Core_stringify(), gopurs_runtime.Apply2(Get_Data_Argonaut_Encode_Class_encodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord()))}, __eta_norm_0_2))
}

func Call_Control_Semigroupoid_composeFlipped__853069053(f_unused_0 gopurs_runtime.Value, g_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Data_Argonaut_Core_stringify(), gopurs_runtime.Apply2(Get_Data_Argonaut_Encode_Class_encodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord2()))}, __eta_norm_0_2))
}

func Call_Control_Semigroupoid_composeFlipped__2185825308(f_unused_0 gopurs_runtime.Value, g_unused_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Data_Argonaut_Core_stringify(), gopurs_runtime.Apply2(Get_Data_Argonaut_Encode_Class_encodeJson(), gopurs_runtime.Value{Type: 9, IntVal: 3228574649, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]](Get_Main_encodeRecord3()))}, __eta_norm_0_2))
}

func Rebox_Control_Semigroupoid_2831479053_1714085053(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
	P_error string
}] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_error string
	}])(unsafe.Pointer(in))
}

func Rebox_Control_Semigroupoid_2831479053_2587460280(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]GRec_Control_Semigroupoid_3274860764] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[[]struct {
		P_completed bool
		P_id        string
		P_title     string
	}])(unsafe.Pointer(in))
}

func Rebox_Control_Semigroupoid_2831479053_2665385182(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[GRec_Control_Semigroupoid_3274860764] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_completed bool
		P_id        string
		P_title     string
	}])(unsafe.Pointer(in))
}

func Rebox_Control_Semigroupoid_2831479053_3689939537(in *Constructor_Data_Argonaut_Encode_Class_EncodeJson[gopurs_runtime.Value]) *Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
	P_status string
}] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Argonaut_Encode_Class_EncodeJson[struct {
		P_status string
	}])(unsafe.Pointer(in))
}

func Rebox_Control_Semigroupoid_3706288089_2173899317(in *Constructor_Control_Plus_Plus[gopurs_runtime.Value]) *Constructor_Control_Plus_Plus[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Plus_Plus[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

var GopursRecordKeys_436f6e74726f6c5f53656d6967726f75706f6964_0 = gopurs_runtime.InternRecordKeys1("compose")
