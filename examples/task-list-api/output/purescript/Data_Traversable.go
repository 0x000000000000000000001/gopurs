package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Data_Traversable_754101100 = struct {
	P_Foldable1 gopurs_runtime.Value
	P_Functor0  gopurs_runtime.Value
	P_sequence  gopurs_runtime.Value
	P_traverse  gopurs_runtime.Value
}

func Get_Data_Traversable_identity1() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_Traversable_identity1)
}

func Get_Data_Traversable_go__append() gopurs_runtime.Value {
	return Get_Data_Semigroup_concatArray()
}

func Get_Data_Traversable_Traversable_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer(Call_Data_Traversable_Traversable_dollar_Dict(UnboxRec_Data_Traversable_754101100(x_0_box)))}
	})
}

func Get_Data_Traversable_traverse() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Traversable_traverse(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_Traversable_sequenceDefault() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(dictTraversable_0_box gopurs_runtime.Value, dictApplicative_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](dictTraversable_0_box), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_1_box))
	})
}

var cache_Data_Traversable_traversableArray gopurs_runtime.Value
var once_Data_Traversable_traversableArray sync.Once

func Get_Data_Traversable_traversableArray() gopurs_runtime.Value {
	once_Data_Traversable_traversableArray.Do(func() {
		cache_Data_Traversable_traversableArray = gopurs_runtime.Value{Type: 9, IntVal: 3941073978, UnsafePtr: unsafe.Pointer((&Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_Foldable_foldableArray()))}
		}), gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_Functor_functorArray()))}
		}), gopurs_runtime.Func(func(dictApplicative_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return Call_Data_Traversable_sequenceDefault(gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](Get_Data_Traversable_traversableArray()), gopurs_runtime.CoerceToStruct[Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]](dictApplicative_0))
		}), gopurs_runtime.Func(func(dictApplicative_0 gopurs_runtime.Value) gopurs_runtime.Value {
			Apply0_1_0 := gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictApplicative_0, "Apply0"), gopurs_runtime.Value{})
			return gopurs_runtime.Apply4(Get_Data_Traversable_traverseArrayImpl(), Call_Control_Apply_apply(gopurs_runtime.CoerceToStruct[Constructor_Control_Apply_Apply[gopurs_runtime.Value]](Apply0_1_0)), Call_Data_Functor_go__map(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(Apply0_1_0, "Functor0"), gopurs_runtime.Value{}))), gopurs_runtime.RecordGet(dictApplicative_0, "pure"), Get_Data_Semigroup_concatArray())
		})}))}
	})
	return cache_Data_Traversable_traversableArray
}

type Constructor_Data_Traversable_Traversable[T_t any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f005400720061007600650072007300610062006c0065:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f005400720061007600650072007300610062006c0065005f005400720061007600650072007300610062006c0065
func init() {
	gopurs_runtime.RegisterValueDict(3941073978, "Constructor_Data_Traversable_Traversable", "Foldable1", "Functor0", "sequence", "traverse")
}

func Call_Data_Traversable_identity1(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return x_0
}

func Call_Data_Traversable_Traversable_dollar_Dict(x_0 GRec_Data_Traversable_754101100) *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]](BoxRec_Data_Traversable_754101100(x_0))
}

func Call_Data_Traversable_traverse(dict_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V3
}

func Call_Data_Traversable_sequenceDefault(dictTraversable_0 *Constructor_Data_Traversable_Traversable[gopurs_runtime.Value], dictApplicative_1 *Constructor_Control_Applicative_Applicative[gopurs_runtime.Value]) gopurs_runtime.Value {
	return gopurs_runtime.Apply2(dictTraversable_0.V3, gopurs_runtime.Value{Type: 9, IntVal: 1459134221, UnsafePtr: unsafe.Pointer(dictApplicative_1)}, gopurs_runtime.Func(func(x_2 gopurs_runtime.Value) gopurs_runtime.Value {
		return x_2
	}))
}

func UnboxRec_Data_Traversable_754101100(orig gopurs_runtime.Value) GRec_Data_Traversable_754101100 {
	_ = orig
	clone := struct {
		P_Foldable1 gopurs_runtime.Value
		P_Functor0  gopurs_runtime.Value
		P_sequence  gopurs_runtime.Value
		P_traverse  gopurs_runtime.Value
	}{}
	if orig.Type == gopurs_runtime.TypeRecord4 && orig.UnsafePtr != nil {
		recordProjection_data := (*gopurs_runtime.RecordData4)(orig.UnsafePtr)
		if recordProjection_data.RecordKeys4 != nil && recordProjection_data.RecordKeys4.K0 == "Foldable1" && recordProjection_data.RecordKeys4.K1 == "Functor0" && recordProjection_data.RecordKeys4.K2 == "sequence" && recordProjection_data.RecordKeys4.K3 == "traverse" {
			clone.P_Foldable1 = recordProjection_data.V0
			clone.P_Functor0 = recordProjection_data.V1
			clone.P_sequence = recordProjection_data.V2
			clone.P_traverse = recordProjection_data.V3
			return clone
		}
	}
	clone.P_Foldable1 = gopurs_runtime.RecordGet(orig, "Foldable1")
	clone.P_Functor0 = gopurs_runtime.RecordGet(orig, "Functor0")
	clone.P_sequence = gopurs_runtime.RecordGet(orig, "sequence")
	clone.P_traverse = gopurs_runtime.RecordGet(orig, "traverse")
	return clone
}

func BoxRec_Data_Traversable_754101100(orig GRec_Data_Traversable_754101100) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape4(GopursRecordKeys_446174615f5472617665727361626c65_0, orig.P_Foldable1, orig.P_Functor0, orig.P_sequence, orig.P_traverse)
}

func Get_Data_Traversable_traverseArrayImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Traversable_TraverseArrayImpl
}

var GopursRecordKeys_446174615f5472617665727361626c65_0 = gopurs_runtime.InternRecordKeys4("Foldable1", "Functor0", "sequence", "traverse")
