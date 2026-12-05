package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Data_HeytingAlgebra_3773386160 = struct {
	P_conj    gopurs_runtime.Value
	P_disj    gopurs_runtime.Value
	P_ff      gopurs_runtime.Value
	P_implies gopurs_runtime.Value
	P_not     gopurs_runtime.Value
	P_tt      gopurs_runtime.Value
}

type GRec_Data_HeytingAlgebra_832605488 = struct {
	P_conj    gopurs_runtime.Value
	P_disj    gopurs_runtime.Value
	P_ff      bool
	P_implies gopurs_runtime.Value
	P_not     gopurs_runtime.Value
	P_tt      bool
}

func Get_Data_HeytingAlgebra_HeytingAlgebra_dollar_Dict() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 926771738, UnsafePtr: unsafe.Pointer(Call_Data_HeytingAlgebra_HeytingAlgebra_dollar_Dict(UnboxRec_Data_HeytingAlgebra_3773386160(x_0_box)))}
	})
}

func Get_Data_HeytingAlgebra_HeytingAlgebra_dollar_Dict__3906829208() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 926771738, UnsafePtr: unsafe.Pointer(Rebox_Data_HeytingAlgebra_3591112874_2663347022(Call_Data_HeytingAlgebra_HeytingAlgebra_dollar_Dict__3906829208(UnboxRec_Data_HeytingAlgebra_832605488(x_0_box))))}
	})
}

func Get_Data_HeytingAlgebra_not() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_HeytingAlgebra_not(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_HeytingAlgebra_not__1295224862() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply(Rebox_Data_HeytingAlgebra_2663347022_3591112874(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](Get_Data_HeytingAlgebra_heytingAlgebraBoolean())).V4, __eta_norm_0_0)
	})
}

func Get_Data_HeytingAlgebra_disj__1913684247() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Apply2(Rebox_Data_HeytingAlgebra_2663347022_3591112874(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](Get_Data_HeytingAlgebra_heytingAlgebraBoolean())).V1, __eta_norm_1_0, __eta_norm_0_1)
	})
}

var cache_Data_HeytingAlgebra_heytingAlgebraBoolean gopurs_runtime.Value
var once_Data_HeytingAlgebra_heytingAlgebraBoolean sync.Once

func Get_Data_HeytingAlgebra_heytingAlgebraBoolean() gopurs_runtime.Value {
	once_Data_HeytingAlgebra_heytingAlgebraBoolean.Do(func() {
		cache_Data_HeytingAlgebra_heytingAlgebraBoolean = gopurs_runtime.Value{Type: 9, IntVal: 926771738, UnsafePtr: unsafe.Pointer(Rebox_Data_HeytingAlgebra_3591112874_2663347022((&Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool]{1, Get_Data_HeytingAlgebra_boolConj(), Get_Data_HeytingAlgebra_boolDisj(), false, gopurs_runtime.Func2(func(a_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply2(Get_Data_HeytingAlgebra_disj__1913684247(), gopurs_runtime.Bool((gopurs_runtime.Apply(Get_Data_HeytingAlgebra_not__1295224862(), gopurs_runtime.Bool((a_0.IntVal) != (0))).IntVal) != (0)), gopurs_runtime.Bool((b_1.IntVal) != (0)))
		}), Get_Data_HeytingAlgebra_boolNot(), true})))}
	})
	return cache_Data_HeytingAlgebra_heytingAlgebraBoolean
}

func Get_Data_HeytingAlgebra_disj() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_HeytingAlgebra_disj(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_HeytingAlgebra_conj() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dict_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Data_HeytingAlgebra_conj(gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](dict_0_box))
	})
}

func Get_Data_HeytingAlgebra_conj__1913684247() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_HeytingAlgebra_conj__1913684247((__eta_norm_1_0_box.IntVal) != (0), (__eta_norm_0_1_box.IntVal) != (0)))
	})
}

type Constructor_Data_HeytingAlgebra_HeytingAlgebraRecord[T_rowlist any, T_row any, T_subrow any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 gopurs_runtime.Value
	V3 gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 gopurs_runtime.Value
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061005f00480065007900740069006e00670041006c00670065006200720061005200650063006f00720064
func init() {
	gopurs_runtime.RegisterValueDict(3558753879, "Constructor_Data_HeytingAlgebra_HeytingAlgebraRecord", "conjRecord", "disjRecord", "ffRecord", "impliesRecord", "notRecord", "ttRecord")
}

type Constructor_Data_HeytingAlgebra_HeytingAlgebra[T_a any] struct {
	Rc uint32
	V0 gopurs_runtime.Value
	V1 gopurs_runtime.Value
	V2 T_a
	V3 gopurs_runtime.Value
	V4 gopurs_runtime.Value
	V5 T_a
}

//gopurs:init-v1:00670065006e006500720061007400650064002f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061:00720065006700690073007400650072002f0043006f006e007300740072007500630074006f0072005f0044006100740061005f00480065007900740069006e00670041006c00670065006200720061005f00480065007900740069006e00670041006c00670065006200720061
func init() {
	gopurs_runtime.RegisterValueDict(926771738, "Constructor_Data_HeytingAlgebra_HeytingAlgebra", "conj", "disj", "ff", "implies", "not", "tt")
}

func Call_Data_HeytingAlgebra_HeytingAlgebra_dollar_Dict(x_0 GRec_Data_HeytingAlgebra_3773386160) *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]](BoxRec_Data_HeytingAlgebra_3773386160(x_0))
}

func Call_Data_HeytingAlgebra_HeytingAlgebra_dollar_Dict__3906829208(x_0 GRec_Data_HeytingAlgebra_832605488) *Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool] {
	return gopurs_runtime.CoerceToStruct[Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool]](BoxRec_Data_HeytingAlgebra_832605488(x_0))
}

func Call_Data_HeytingAlgebra_not(dict_0 *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V4
}

func Call_Data_HeytingAlgebra_disj(dict_0 *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V1
}

func Call_Data_HeytingAlgebra_conj(dict_0 *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]) gopurs_runtime.Value {
	return dict_0.V0
}

func Call_Data_HeytingAlgebra_conj__1913684247(__eta_norm_1_0 bool, __eta_norm_0_1 bool) bool {
	return (__eta_norm_1_0) && (__eta_norm_0_1)
}

func Rebox_Data_HeytingAlgebra_2663347022_3591112874(in *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]) *Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = (in.V2.IntVal) != (0)
	out.V3 = in.V3
	out.V4 = in.V4
	out.V5 = (in.V5.IntVal) != (0)
	return out
}

func Rebox_Data_HeytingAlgebra_3591112874_2663347022(in *Constructor_Data_HeytingAlgebra_HeytingAlgebra[bool]) *Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_HeytingAlgebra_HeytingAlgebra[gopurs_runtime.Value]{}
	out.V0 = in.V0
	out.V1 = in.V1
	out.V2 = gopurs_runtime.Bool(in.V2)
	out.V3 = in.V3
	out.V4 = in.V4
	out.V5 = gopurs_runtime.Bool(in.V5)
	return out
}

func UnboxRec_Data_HeytingAlgebra_3773386160(orig gopurs_runtime.Value) GRec_Data_HeytingAlgebra_3773386160 {
	_ = orig
	clone := struct {
		P_conj    gopurs_runtime.Value
		P_disj    gopurs_runtime.Value
		P_ff      gopurs_runtime.Value
		P_implies gopurs_runtime.Value
		P_not     gopurs_runtime.Value
		P_tt      gopurs_runtime.Value
	}{}
	clone.P_conj = gopurs_runtime.RecordGet(orig, "conj")
	clone.P_disj = gopurs_runtime.RecordGet(orig, "disj")
	clone.P_ff = gopurs_runtime.RecordGet(orig, "ff")
	clone.P_implies = gopurs_runtime.RecordGet(orig, "implies")
	clone.P_not = gopurs_runtime.RecordGet(orig, "not")
	clone.P_tt = gopurs_runtime.RecordGet(orig, "tt")
	return clone
}

func UnboxRec_Data_HeytingAlgebra_832605488(orig gopurs_runtime.Value) GRec_Data_HeytingAlgebra_832605488 {
	_ = orig
	clone := struct {
		P_conj    gopurs_runtime.Value
		P_disj    gopurs_runtime.Value
		P_ff      bool
		P_implies gopurs_runtime.Value
		P_not     gopurs_runtime.Value
		P_tt      bool
	}{}
	clone.P_conj = gopurs_runtime.RecordGet(orig, "conj")
	clone.P_disj = gopurs_runtime.RecordGet(orig, "disj")
	clone.P_ff = (gopurs_runtime.RecordGet(orig, "ff").IntVal) != (0)
	clone.P_implies = gopurs_runtime.RecordGet(orig, "implies")
	clone.P_not = gopurs_runtime.RecordGet(orig, "not")
	clone.P_tt = (gopurs_runtime.RecordGet(orig, "tt").IntVal) != (0)
	return clone
}

func BoxRec_Data_HeytingAlgebra_3773386160(orig GRec_Data_HeytingAlgebra_3773386160) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_446174615f48657974696e67416c6765627261_0, []gopurs_runtime.Value{orig.P_conj, orig.P_disj, orig.P_ff, orig.P_implies, orig.P_not, orig.P_tt})
}

func BoxRec_Data_HeytingAlgebra_832605488(orig GRec_Data_HeytingAlgebra_832605488) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDictWithShape(GopursRecordShape_446174615f48657974696e67416c6765627261_0, []gopurs_runtime.Value{orig.P_conj, orig.P_disj, gopurs_runtime.Bool(orig.P_ff), orig.P_implies, orig.P_not, gopurs_runtime.Bool(orig.P_tt)})
}

func Get_Data_HeytingAlgebra_boolConj() gopurs_runtime.Value {
	return _Gopurs_Data_HeytingAlgebra_BoolConj
}

func Get_Data_HeytingAlgebra_boolDisj() gopurs_runtime.Value {
	return _Gopurs_Data_HeytingAlgebra_BoolDisj
}

func Get_Data_HeytingAlgebra_boolNot() gopurs_runtime.Value {
	return _Gopurs_Data_HeytingAlgebra_BoolNot
}

var GopursRecordShape_446174615f48657974696e67416c6765627261_0 = gopurs_runtime.InternRecordShape("conj", "disj", "ff", "implies", "not", "tt")
