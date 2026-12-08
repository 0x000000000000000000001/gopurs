package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

func Get_Main_disj() gopurs_runtime.Value {
	return Get_Data_HeytingAlgebra_boolDisj()
}

func Get_Main_lessThanOrEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThanOrEq(a1_0_box.FloatVal(), a2_1_box.FloatVal()))
	})
}

func Get_Main_sub() gopurs_runtime.Value {
	return Get_Data_Ring_numSub()
}

func Get_Main_add() gopurs_runtime.Value {
	return Get_Data_Semiring_numAdd()
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_show() gopurs_runtime.Value {
	return Get_Data_Show_showNumberImpl()
}

var cache_Main_show1 gopurs_runtime.Value
var once_Main_show1 sync.Once

func Get_Main_show1() gopurs_runtime.Value {
	once_Main_show1.Do(func() {
		cache_Main_show1 = gopurs_runtime.Apply(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl())
	})
	return cache_Main_show1
}

var cache_Main_logShow gopurs_runtime.Value
var once_Main_logShow sync.Once

func Get_Main_logShow() gopurs_runtime.Value {
	once_Main_logShow.Do(func() {
		cache_Main_logShow = gopurs_runtime.Apply(Get_Effect_Console_logShow(), gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()))})
	})
	return cache_Main_logShow
}

func Get_Main_g() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_g)
}

func Get_Main_f() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_f)
}

//go:noinline
func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Data_Function_Uncurried_runFn0(), gopurs_runtime.Apply(Get_Data_Function_Uncurried_mkFn0(), gopurs_runtime.Func(func(v_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.0)))
		})))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowNumberImpl(0.0)), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.NormalizeStringValue(gopurs_runtime.Apply2(Get_Data_Show_showArrayImpl(), Get_Data_Show_showNumberImpl(), gopurs_runtime.FloatArray([]float64{0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0}))), gopurs_runtime.Value{})
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := gopurs_runtime.Apply(Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showNumber()), gopurs_runtime.Float(gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(0.0), gopurs_runtime.Float(0.0)).FloatVal())), gopurs_runtime.Value{})
		_ = _dollar___unused_12_12
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Call_Main_lessThanOrEq(a1_0 float64, a2_1 float64) bool {
	return (a1_0) <= (a2_1)
}

func Call_Main___scc_g(__scc_state int64, __scc_p0_loop gopurs_runtime.Value, __scc_p1_loop gopurs_runtime.Value) gopurs_runtime.Value {
__scc_loop_g:
	for {
		if false {
			continue __scc_loop_g
		}
		switch __scc_state {
		case 0:
			var a_0 gopurs_runtime.Value = __scc_p0_loop
			_ = a_0
			var b_1 gopurs_runtime.Value = __scc_p1_loop
			_ = b_1
			{
				if ((a_0.FloatVal()) <= (0.0)) || ((b_1.FloatVal()) <= (0.0)) {
					return b_1
				}
			}
			{
				__scc_state = int64(1)
				__scc_p0_loop = gopurs_runtime.Float((a_0.FloatVal()) - (0.0))
				__scc_p1_loop = gopurs_runtime.Float((b_1.FloatVal()) - (0.0))
				continue __scc_loop_g
			}
		case 1:
			var a_0 gopurs_runtime.Value = __scc_p0_loop
			_ = a_0
			var b_1 gopurs_runtime.Value = __scc_p1_loop
			_ = b_1
			return gopurs_runtime.Float((gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(a_0.FloatVal()), gopurs_runtime.Float(b_1.FloatVal())).FloatVal()) + (gopurs_runtime.UncurriedApp2(Get_Main_g(), gopurs_runtime.Float(b_1.FloatVal()), gopurs_runtime.Float(a_0.FloatVal())).FloatVal()))
		default:
			panic("unreachable mutual-rec state")
		}
	}
}

func Call_Main_g(a_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main___scc_g(int64(0), a_0, b_1)
}

func Call_Main_f(a_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Main___scc_g(int64(1), a_0, b_1)
}

func Rebox_Main_1386611502_3263178038(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[float64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[float64])(unsafe.Pointer(in))
}
