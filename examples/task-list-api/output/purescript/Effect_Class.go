package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Effect_Class_4098105447 = struct {
	P_Monad0     gopurs_runtime.Value
	P_liftEffect gopurs_runtime.Value
}

func Get_Effect_Class_MonadEffect_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 2217729261, UnsafePtr: unsafe.Pointer(Call_Effect_Class_MonadEffect_dollar_Dict(UnboxRec_Effect_Class_4098105447(x_0_box)))}
	})
}

func Get_Effect_Class_liftEffect() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Effect_Class_liftEffect(gopurs_runtime.CoerceToStruct[Constructor_Effect_Class_MonadEffect[gopurs_runtime.Value]](dict_0_box))
	})
}

type Constructor_Effect_Class_MonadEffect[T_m any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f004500660066006500630074005f0043006c006100730073:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f004500660066006500630074005f0043006c006100730073005f004d006f006e00610064004500660066006500630074
func init() {
	gopurs_runtime.RegisterValueDict(2217729261, "Constructor_Effect_Class_MonadEffect", "Monad0", "liftEffect")
}

func Call_Effect_Class_MonadEffect_dollar_Dict(x_0 GRec_Effect_Class_4098105447) *Constructor_Effect_Class_MonadEffect[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Effect_Class_MonadEffect[gopurs_runtime.Value]](BoxRec_Effect_Class_4098105447(x_0))
}

func Call_Effect_Class_liftEffect(dict_0 *Constructor_Effect_Class_MonadEffect[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func UnboxRec_Effect_Class_4098105447(orig gopurs_runtime.Value) GRec_Effect_Class_4098105447 {
	_ = orig
	clone := struct {
		P_Monad0     gopurs_runtime.Value
		P_liftEffect gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Monad0" && recordProjection_keys.K1 == "liftEffect" {
			clone.P_Monad0 = recordProjection_value0
			clone.P_liftEffect = recordProjection_value1
			return clone
		}
	}
	clone.P_Monad0 = gopurs_runtime.RecordGet(orig, "Monad0")
	clone.P_liftEffect = gopurs_runtime.RecordGet(orig, "liftEffect")
	return clone
}

func BoxRec_Effect_Class_4098105447(orig GRec_Effect_Class_4098105447) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4566666563745f436c617373_0, orig.P_Monad0, orig.P_liftEffect)
}

var GopursRecordKeys_4566666563745f436c617373_0 = gopurs_runtime.InternRecordKeys2("Monad0", "liftEffect")
