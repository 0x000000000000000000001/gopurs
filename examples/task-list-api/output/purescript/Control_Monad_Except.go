package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Control_Monad_Except_3274860764 = struct {
	P_completed bool
	P_id        string
	P_title     string
}

var cache_Control_Monad_Except_runExcept gopurs_runtime.Value
var once_Control_Monad_Except_runExcept sync.Once

func Get_Control_Monad_Except_runExcept() gopurs_runtime.Value {
	once_Control_Monad_Except_runExcept.Do(func() {
		cache_Control_Monad_Except_runExcept = Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{}))
	})
	return cache_Control_Monad_Except_runExcept
}

func Get_Control_Monad_Except_runExcept__1256907226() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Control_Monad_Except_runExcept__1256907226(__eta_norm_0_0_box)
			if _v.V2 {
				return gopurs_runtime.Value{Type: 9, IntVal: 2465973597, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value]{V0: BoxRec_Control_Monad_Except_3274860764(_v.V1)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 3711209382, UnsafePtr: unsafe.Pointer(&Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value]{V0: _v.V0})}
		}()
	})
}

func Call_Control_Monad_Except_runExcept__1256907226(__eta_norm_0_0 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 GRec_Control_Monad_Except_3274860764
	V2 bool
} {
	return func() struct {
		V0 gopurs_runtime.Value
		V1 struct {
			P_completed bool
			P_id        string
			P_title     string
		}
		V2 bool
	} {
		_v := gopurs_runtime.Apply(Call_Data_Newtype_unwrap(gopurs_runtime.CoerceToStruct[Constructor_Data_Newtype_Newtype[gopurs_runtime.Value, gopurs_runtime.Value]](gopurs_runtime.Value{})), __eta_norm_0_0)
		if _v.Type == 9 && _v.IntVal == 2465973597 && _v.UnsafePtr != nil {
			return struct {
				V0 gopurs_runtime.Value
				V1 struct {
					P_completed bool
					P_id        string
					P_title     string
				}
				V2 bool
			}{V0: gopurs_runtime.Value{}, V1: UnboxRec_Control_Monad_Except_3274860764((*(*Constructor_Data_Either_Right[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0), V2: true}
		}
		return struct {
			V0 gopurs_runtime.Value
			V1 struct {
				P_completed bool
				P_id        string
				P_title     string
			}
			V2 bool
		}{V0: (*(*Constructor_Data_Either_Left[gopurs_runtime.Value, gopurs_runtime.Value])(_v.UnsafePtr)).V0, V1: struct {
			P_completed bool
			P_id        string
			P_title     string
		}{}, V2: false}
	}()
}

func UnboxRec_Control_Monad_Except_3274860764(orig gopurs_runtime.Value) GRec_Control_Monad_Except_3274860764 {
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

func BoxRec_Control_Monad_Except_3274860764(orig GRec_Control_Monad_Except_3274860764) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_436f6e74726f6c5f4d6f6e61645f457863657074_0, gopurs_runtime.Bool(orig.P_completed), gopurs_runtime.Str(orig.P_id), gopurs_runtime.Str(orig.P_title))
}

var GopursRecordKeys_436f6e74726f6c5f4d6f6e61645f457863657074_0 = gopurs_runtime.InternRecordKeys3("completed", "id", "title")
