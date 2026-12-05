package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Applicative_2130533032 = struct {
	P_Apply0 gopurs_runtime.Value
	P_pure   gopurs_runtime.Value
}

func Get_Control_Applicative_Applicative_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(Call_Control_Applicative_Applicative_dollar_Dict(UnboxRec_Control_Applicative_2130533032(x_0_box)))}
	})
}

func Get_Control_Applicative_pure() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Applicative_pure(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Control_Applicative_liftA1() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictApplicative_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box))
	})
}

type Constructor_Control_Applicative_Applicative[T_f any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0043006f006e00740072006f006c005f004100700070006c0069006300610074006900760065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0043006f006e00740072006f006c005f004100700070006c0069006300610074006900760065005f004100700070006c0069006300610074006900760065
func init() {
	gopurs_runtime.RegisterValueDict(1459134221, "Constructor_Control_Applicative_Applicative", "Apply0", "pure")
}

func Call_Control_Applicative_Applicative_dollar_Dict(x_0 GRec_Control_Applicative_2130533032) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](BoxRec_Control_Applicative_2130533032(x_0))
}

func Call_Control_Applicative_pure(dict_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Applicative_liftA1(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	var Apply0_1_0 *Constructor_Control_Apply_Apply[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](gopurs_runtime.Apply(dictApplicative_0.V0, gopurs_runtime.Value{}))
	_ = Apply0_1_0
	return gopurs_runtime.Func2(func(f_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Apply0_1_0.V1, gopurs_runtime.Apply(dictApplicative_0.V1, f_2), a_3)
	})
}

func UnboxRec_Control_Applicative_2130533032(orig gopurs_runtime.Value) GRec_Control_Applicative_2130533032 {
	_ = orig
	clone := struct {
		P_Apply0 gopurs_runtime.Value
		P_pure   gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "Apply0" && recordProjection_keys.K1 == "pure" {
			clone.P_Apply0 = recordProjection_value0
			clone.P_pure = recordProjection_value1
			return clone
		}
	}
	clone.P_Apply0 = gopurs_runtime.RecordGet(orig, "Apply0")
	clone.P_pure = gopurs_runtime.RecordGet(orig, "pure")
	return clone
}

func BoxRec_Control_Applicative_2130533032(orig GRec_Control_Applicative_2130533032) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, orig.P_Apply0, orig.P_pure)
}

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0 = gopurs_runtime.InternRecordKeys2("Apply0", "pure")
