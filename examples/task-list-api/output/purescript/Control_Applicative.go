package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

type GRec_Control_Applicative_2130533032 = struct {
	P_Apply0 gopurs_runtime.Value
	P_pure   gopurs_runtime.Value
}

type GRec_Control_Applicative_2779051240 = struct {
	P_isSuspended gopurs_runtime.Value
	P_join        gopurs_runtime.Value
	P_kill        gopurs_runtime.Value
	P_onComplete  gopurs_runtime.Value
	P_run         gopurs_runtime.Value
}

type GRec_Control_Applicative_3274860764 = struct {
	P_completed bool
	P_id        string
	P_title     string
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

func Get_Control_Applicative_pure__2013999577() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Applicative_pure__2013999577(UnboxRec_Control_Applicative_3274860764(__eta_norm_0_0_box))
	})
}

func Get_Control_Applicative_pure__3693820262() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Applicative_pure__3693820262)
}

func Get_Control_Applicative_pure__3722541095() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Applicative_pure__3722541095)
}

func Get_Control_Applicative_pure__3258610304() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Control_Applicative_pure__3258610304(UnboxRec_Control_Applicative_2779051240(__eta_norm_0_0_box))
	})
}

func Get_Control_Applicative_pure__2228130719() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Control_Applicative_pure__2228130719)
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

func Call_Control_Applicative_pure__2013999577(__eta_norm_0_0 GRec_Control_Applicative_3274860764) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, BoxRec_Control_Applicative_3274860764(__eta_norm_0_0))
}

func Call_Control_Applicative_pure__3693820262(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_Aff_applicativeAff()).V1, Get_Data_Unit_unit())
}

func Call_Control_Applicative_pure__3722541095(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, Get_Effect_Aff_nonCanceler())
}

func Call_Control_Applicative_pure__3258610304(__eta_norm_0_0 GRec_Control_Applicative_2779051240) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, BoxRec_Control_Applicative_2779051240(__eta_norm_0_0))
}

func Call_Control_Applicative_pure__2228130719(__eta_norm_0_unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](Get_Effect_applicativeEffect()).V1, Get_Data_Unit_unit())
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

func UnboxRec_Control_Applicative_2779051240(orig gopurs_runtime.Value) GRec_Control_Applicative_2779051240 {
	_ = orig
	clone := struct {
		P_isSuspended gopurs_runtime.Value
		P_join        gopurs_runtime.Value
		P_kill        gopurs_runtime.Value
		P_onComplete  gopurs_runtime.Value
		P_run         gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord5 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData5)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys5 != nil && recordProjection_data.RecordKeys5.K0 == "isSuspended" && recordProjection_data.RecordKeys5.K1 == "join" && recordProjection_data.RecordKeys5.K2 == "kill" && recordProjection_data.RecordKeys5.K3 == "onComplete" && recordProjection_data.RecordKeys5.K4 == "run" {
			clone.P_isSuspended = recordProjection_data.V0
			clone.P_join = recordProjection_data.V1
			clone.P_kill = recordProjection_data.V2
			clone.P_onComplete = recordProjection_data.V3
			clone.P_run = recordProjection_data.V4
			return clone
		}
	}
	clone.P_isSuspended = gopurs_runtime.RecordGet(orig, "isSuspended")
	clone.P_join = gopurs_runtime.RecordGet(orig, "join")
	clone.P_kill = gopurs_runtime.RecordGet(orig, "kill")
	clone.P_onComplete = gopurs_runtime.RecordGet(orig, "onComplete")
	clone.P_run = gopurs_runtime.RecordGet(orig, "run")
	return clone
}

func UnboxRec_Control_Applicative_3274860764(orig gopurs_runtime.Value) GRec_Control_Applicative_3274860764 {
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

func BoxRec_Control_Applicative_2130533032(orig GRec_Control_Applicative_2130533032) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0, orig.P_Apply0, orig.P_pure)
}

func BoxRec_Control_Applicative_2779051240(orig GRec_Control_Applicative_2779051240) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape5(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1, orig.P_isSuspended, orig.P_join, orig.P_kill, orig.P_onComplete, orig.P_run)
}

func BoxRec_Control_Applicative_3274860764(orig GRec_Control_Applicative_3274860764) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_2, gopurs_runtime.Bool(orig.P_completed), gopurs_runtime.Str(orig.P_id), gopurs_runtime.Str(orig.P_title))
}

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_0 = gopurs_runtime.InternRecordKeys2("Apply0", "pure")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_1 = gopurs_runtime.InternRecordKeys5("isSuspended", "join", "kill", "onComplete", "run")

var GopursRecordKeys_436f6e74726f6c5f4170706c69636174697665_2 = gopurs_runtime.InternRecordKeys3("completed", "id", "title")
