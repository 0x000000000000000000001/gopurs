package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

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
	return gopurs_runtime.Func3(func(dictApplicative_0_box gopurs_runtime.Value, f_1_box gopurs_runtime.Value, a_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Applicative_liftA1(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0_box), f_1_box, a_2_box)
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

func Call_Control_Applicative_Applicative_dollar_Dict(x_0 struct {
	P_Apply0 gopurs_runtime.Value
	P_pure   gopurs_runtime.Value
}) *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](BoxRec_Control_Applicative_2130533032(x_0))
}

func Call_Control_Applicative_pure(dict_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Control_Applicative_liftA1(dictApplicative_0 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value], f_1 gopurs_runtime.Value, a_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(gopurs_runtime.RecordGet(gopurs_runtime.Apply(dictApplicative_0.V0, gopurs_runtime.Value{}), "apply"), gopurs_runtime.Apply(dictApplicative_0.V1, f_1), a_2)
}

func UnboxRec_Control_Applicative_2130533032(orig gopurs_runtime.Value) struct {
	P_Apply0 gopurs_runtime.Value
	P_pure   gopurs_runtime.Value
} {
	_ = orig
	clone := struct {
		P_Apply0 gopurs_runtime.Value
		P_pure   gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord2 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData2)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys2 != nil && recordProjection_data.RecordKeys2.K0 == "Apply0" && recordProjection_data.RecordKeys2.K1 == "pure" {
			clone.P_Apply0 = recordProjection_data.V0
			clone.P_pure = recordProjection_data.V1
			return clone
		}
	}
	clone.P_Apply0 = gopurs_runtime.RecordGet(orig, "Apply0")
	clone.P_pure = gopurs_runtime.RecordGet(orig, "pure")
	return clone
}

func BoxRec_Control_Applicative_2130533032(orig struct {
	P_Apply0 gopurs_runtime.Value
	P_pure   gopurs_runtime.Value
}) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, orig.P_Apply0, orig.P_pure)
}

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0 = gopurs_runtime.InternRecordKeys2("Apply0", "pure")
