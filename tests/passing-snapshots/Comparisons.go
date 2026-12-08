package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_268117838 = struct {
	P_actual   uint32
	P_expected uint32
}

type GRec_Main_4106090606 = struct {
	P_actual   bool
	P_expected bool
}

var cache_Main_bind gopurs_runtime.Value
var once_Main_bind sync.Once

func Get_Main_bind() gopurs_runtime.Value {
	once_Main_bind.Do(func() {
		cache_Main_bind = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind
}

func Get_Main_bind__1788120295() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__1788120295)
}

func Get_Main_bind__2469963527() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind__2469963527)
}

var cache_Main_bind1 gopurs_runtime.Value
var once_Main_bind1 sync.Once

func Get_Main_bind1() gopurs_runtime.Value {
	once_Main_bind1.Do(func() {
		cache_Main_bind1 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind1
}

func Get_Main_bind1__821774631() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind1__821774631)
}

func Get_Main_bind1__4289363431() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind1__4289363431)
}

var cache_Main_discard gopurs_runtime.Value
var once_Main_discard sync.Once

func Get_Main_discard() gopurs_runtime.Value {
	once_Main_discard.Do(func() {
		cache_Main_discard = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_discard
}

func Get_Main_assertEqual() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__3905098594()
}

func Get_Main_assertEqual1() gopurs_runtime.Value {
	return Get_Test_Assert_assertEqual__2127306453()
}

func Get_Main_eq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_eq(uint32(v_0_box.IntVal), uint32(v1_1_box.IntVal)))
	})
}

func Get_Main_notEq() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_notEq(uint32(x_0_box.IntVal), uint32(y_1_box.IntVal)))
	})
}

var cache_Main_bind2 gopurs_runtime.Value
var once_Main_bind2 sync.Once

func Get_Main_bind2() gopurs_runtime.Value {
	once_Main_bind2.Do(func() {
		cache_Main_bind2 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind2
}

func Get_Main_bind2__2258466975() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind2__2258466975)
}

func Get_Main_bind2__2543256409() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind2__2543256409)
}

func Get_Main_bind2__338413108() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind2__338413108)
}

func Get_Main_bind2__3957543208() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind2__3957543208)
}

var cache_Main_bind3 gopurs_runtime.Value
var once_Main_bind3 sync.Once

func Get_Main_bind3() gopurs_runtime.Value {
	once_Main_bind3.Do(func() {
		cache_Main_bind3 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind3
}

func Get_Main_bind3__2277462855() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind3__2277462855)
}

func Get_Main_bind3__3461675911() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind3__3461675911)
}

var cache_Main_bind4 gopurs_runtime.Value
var once_Main_bind4 sync.Once

func Get_Main_bind4() gopurs_runtime.Value {
	once_Main_bind4.Do(func() {
		cache_Main_bind4 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind4
}

func Get_Main_bind4__260355079() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind4__260355079)
}

func Get_Main_bind4__3109318503() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind4__3109318503)
}

var cache_Main_bind5 gopurs_runtime.Value
var once_Main_bind5 sync.Once

func Get_Main_bind5() gopurs_runtime.Value {
	once_Main_bind5.Do(func() {
		cache_Main_bind5 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind5
}

func Get_Main_bind5__2285493863() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind5__2285493863)
}

func Get_Main_bind5__1587590631() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind5__1587590631)
}

var cache_Main_bind6 gopurs_runtime.Value
var once_Main_bind6 sync.Once

func Get_Main_bind6() gopurs_runtime.Value {
	once_Main_bind6.Do(func() {
		cache_Main_bind6 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind6
}

func Get_Main_bind6__3948489191() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind6__3948489191)
}

func Get_Main_bind6__2060028711() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind6__2060028711)
}

var cache_Main_bind7 gopurs_runtime.Value
var once_Main_bind7 sync.Once

func Get_Main_bind7() gopurs_runtime.Value {
	once_Main_bind7.Do(func() {
		cache_Main_bind7 = gopurs_runtime.CoerceToStruct[Constructor_Control_Bind_Bind[gopurs_runtime.Value]](Get_Effect_bindEffect()).V1
	})
	return cache_Main_bind7
}

func Get_Main_bind7__2841583975() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind7__2841583975)
}

func Get_Main_bind7__676318343() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Main_bind7__676318343)
}

func Get_Main_eq1() gopurs_runtime.Value {
	return Get_Data_Eq_eqNumberImpl()
}

func Get_Main_greaterThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_greaterThan(a1_0_box.FloatVal(), a2_1_box.FloatVal()))
	})
}

func Get_Main_lessThan() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_lessThan(a1_0_box.StrVal(), a2_1_box.StrVal()))
	})
}

func Get_Main_eq2() gopurs_runtime.Value {
	return Get_Data_Eq_eqStringImpl()
}

func Get_Main_greaterThan1() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(a1_0_box gopurs_runtime.Value, a2_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Main_greaterThan1(a1_0_box.StrVal(), a2_1_box.StrVal()))
	})
}

func Get_Main_checkOrdering() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(dictOrd_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](dictOrd_0_box))
	})
}

func Get_Main_checkOrdering__386024884() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__386024884(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering__3950109044() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(__eta0_0_box gopurs_runtime.Value, __eta1_1_box gopurs_runtime.Value, __eta2_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Main_checkOrdering__3950109044(__eta0_0_box.StrVal(), __eta1_1_box.StrVal(), uint32(__eta2_2_box.IntVal))
	})
}

func Get_Main_checkOrdering1() gopurs_runtime.Value {
	return Get_Main_checkOrdering__386024884()
}

func Get_Main_checkOrdering2() gopurs_runtime.Value {
	return Get_Main_checkOrdering__3950109044()
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_dollar___unused_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _dollar___unused_1_1
		_dollar___unused_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_2_2
		_dollar___unused_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_3_3
		_dollar___unused_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_4_4
		_dollar___unused_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_5_5
		_dollar___unused_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_6_6
		_dollar___unused_7_7 := Exec_Main_checkOrdering__386024884("a", "b", uint32(1527465420))
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := Exec_Main_checkOrdering__386024884("é", "é", uint32(902936544))
		_ = _dollar___unused_8_8
		_dollar___unused_9_9 := Exec_Main_checkOrdering__386024884("Ā", "ÿ", uint32(380165415))
		_ = _dollar___unused_9_9
		_dollar___unused_10_10 := Exec_Main_checkOrdering__386024884("ÿ", "Ā", uint32(1527465420))
		_ = _dollar___unused_10_10
		_dollar___unused_11_11 := Exec_Main_checkOrdering__3950109044("a", "b", uint32(1527465420))
		_ = _dollar___unused_11_11
		_dollar___unused_12_12 := Exec_Main_checkOrdering__3950109044("é", "é", uint32(902936544))
		_ = _dollar___unused_12_12
		_dollar___unused_13_13 := Exec_Main_checkOrdering__3950109044("éa", "é", uint32(380165415))
		_ = _dollar___unused_13_13
		_dollar___unused_14_14 := Exec_Main_checkOrdering__3950109044("é", "éa", uint32(1527465420))
		_ = _dollar___unused_14_14
		_dollar___unused_15_15 := Exec_Main_checkOrdering__3950109044("😀", "😁", uint32(1527465420))
		_ = _dollar___unused_15_15
		_dollar___unused_16_16 := Exec_Main_checkOrdering__3950109044("😁", "😀", uint32(380165415))
		_ = _dollar___unused_16_16
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
	})
}

func Exec_Main_bind__1788120295(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind__1788120295(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind__2469963527(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind__2469963527(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind1__821774631(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind1__821774631(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind1__4289363431(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind1__4289363431(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Call_Main_eq(v_0 uint32, v1_1 uint32) bool {
	{
		if v_0 == 1527465420 {
			return (v1_1 == 1527465420)
		}
	}
	{
		if v_0 == 380165415 {
			return (v1_1 == 380165415)
		}
	}
	{
		return (v_0 == 902936544) && (v1_1 == 902936544)
	}
}

func Call_Main_notEq(x_0 uint32, y_1 uint32) bool {
	{
		if x_0 == 1527465420 {
			return (y_1 == 1527465420) != (true)
		}
	}
	{
		if x_0 == 380165415 {
			return (y_1 == 380165415) != (true)
		}
	}
	{
		return ((x_0 == 902936544) && (y_1 == 902936544)) != (true)
	}
}

func Exec_Main_bind2__2258466975(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1)
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind2__2258466975(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1)
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind2__2543256409(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1)
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind2__2543256409(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1)
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind2__338413108(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())).V1)
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind2__338413108(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())).V1)
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind2__3957543208(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())).V1)
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind2__3957543208(__eta_norm_1_unused_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())).V1)
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind3__2277462855(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind3__2277462855(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind3__3461675911(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind3__3461675911(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind4__260355079(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind4__260355079(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind4__3109318503(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind4__3109318503(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind5__2285493863(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind5__2285493863(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind5__1587590631(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind5__1587590631(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind6__3948489191(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind6__3948489191(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind6__2060028711(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind6__2060028711(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind7__2841583975(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind7__2841583975(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Exec_Main_bind7__676318343(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
	return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
}

func Call_Main_bind7__676318343(__eta_norm_1_0 gopurs_runtime.Value, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(__eta_norm_1_0, gopurs_runtime.Value{})
		return gopurs_runtime.Apply2(__eta_norm_0_1, __local_var_2_0, gopurs_runtime.Value{})
	})
}

func Call_Main_greaterThan(a1_0 float64, a2_1 float64) bool {
	return (a1_0) > (a2_1)
}

func Call_Main_lessThan(a1_0 string, a2_1 string) bool {
	return (a1_0) < (a2_1)
}

func Call_Main_greaterThan1(a1_0 string, a2_1 string) bool {
	return (a1_0) > (a2_1)
}

func Call_Main_checkOrdering(dictOrd_0 *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) gopurs_runtime.Value {
	compare_1_0 := dictOrd_0.V1
	_ = compare_1_0
	var Eq0_2_1 *Constructor_Data_Eq_Eq[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](gopurs_runtime.Apply(dictOrd_0.V0, gopurs_runtime.Value{}))
	_ = Eq0_2_1
	return gopurs_runtime.Func3(func(left_3 gopurs_runtime.Value, right_4 gopurs_runtime.Value, expected_5 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
			leftRef_7_2 := gopurs_runtime.NewEffectRef(left_3)
			rightRef_8_3 := gopurs_runtime.NewEffectRef(right_4)
			refRd_st_5 := gopurs_runtime.AsEffectRef(leftRef_7_2)
			refRd_st_5.Mu.Lock()
			refRd_val_5 := refRd_st_5.Val
			refRd_st_5.Mu.Unlock()
			x_9_4 := refRd_val_5
			_ = x_9_4
			refRd_st_7 := gopurs_runtime.AsEffectRef(rightRef_8_3)
			refRd_st_7.Mu.Lock()
			refRd_val_7 := refRd_st_7.Val
			refRd_st_7.Mu.Unlock()
			y_10_6 := refRd_val_7
			_ = y_10_6
			_dollar___unused_11_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(compare_1_0, x_9_4, y_10_6).IntVal), uint32(expected_5.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_11_8
			var __t_tag_10 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_10
			var __t_tag_11 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_11
			_dollar___unused_12_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(uint32(__t_tag_10.IntVal) == 1527465420), (uint32(__t_tag_11) == 1527465420)}), gopurs_runtime.Value{})
			_ = _dollar___unused_12_9
			var __t_tag_13 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_13
			var __t_tag_14 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_14
			var __t_or_16 bool = true
			if !(uint32(__t_tag_14) == 1527465420) {
				var __t_tag_15 uint32 = uint32(expected_5.IntVal)
				_ = __t_tag_15
				__t_or_16 = (uint32(__t_tag_15) == 380165415) != (true)
			}
			_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(uint32(__t_tag_13.IntVal) == 380165415) != (true), __t_or_16}), gopurs_runtime.Value{})
			_ = _dollar___unused_13_12
			var __t_tag_18 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_18
			_dollar___unused_14_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply2(Eq0_2_1.V0, x_9_4, y_10_6).IntVal) != (0), (uint32(__t_tag_18) == 902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_14_17
			var __t_tag_20 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_20
			var __t_or_24 bool = true
			if !(uint32(__t_tag_20) == 1527465420) {
				var __t_tag_21 uint32 = uint32(expected_5.IntVal)
				_ = __t_tag_21
				var __t_or_23 bool = true
				if !(uint32(__t_tag_21) == 380165415) {
					var __t_tag_22 uint32 = uint32(expected_5.IntVal)
					_ = __t_tag_22
					__t_or_23 = (uint32(__t_tag_22) == 902936544) != (true)
				}
				__t_or_24 = __t_or_23
			}
			_dollar___unused_15_19 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{((gopurs_runtime.Apply2(Eq0_2_1.V0, x_9_4, y_10_6).IntVal) != (0)) != (true), __t_or_24}), gopurs_runtime.Value{})
			_ = _dollar___unused_15_19
			var __t_tag_26 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_26
			var __t_tag_27 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_27
			_dollar___unused_16_25 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(uint32(__t_tag_26.IntVal) == 1527465420) != (true), (uint32(__t_tag_27) == 1527465420) != (true)}), gopurs_runtime.Value{})
			_ = _dollar___unused_16_25
			var __t_tag_29 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, y_10_6)
			_ = __t_tag_29
			var __t_tag_30 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_30
			_dollar___unused_17_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(uint32(__t_tag_29.IntVal) == 380165415), (uint32(__t_tag_30) == 380165415)}), gopurs_runtime.Value{})
			_ = _dollar___unused_17_28
			comparatorRef_18_31 := gopurs_runtime.NewEffectRef(compare_1_0)
			refRd_st_33 := gopurs_runtime.AsEffectRef(comparatorRef_18_31)
			refRd_st_33.Mu.Lock()
			refRd_val_33 := refRd_st_33.Val
			refRd_st_33.Mu.Unlock()
			comparator_19_32 := refRd_val_33
			_dollar___unused_20_34 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(comparator_19_32, x_9_4, y_10_6).IntVal), uint32(expected_5.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_20_34
			partialRef_21_35 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(comparator_19_32, x_9_4))
			refRd_st_37 := gopurs_runtime.AsEffectRef(partialRef_21_35)
			refRd_st_37.Mu.Lock()
			refRd_val_37 := refRd_st_37.Val
			refRd_st_37.Mu.Unlock()
			partial_22_36 := refRd_val_37
			_ = partial_22_36
			_dollar___unused_23_38 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_22_36, y_10_6).IntVal), uint32(expected_5.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_23_38
			_dollar___unused_24_39 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_22_36, x_9_4).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
			_ = _dollar___unused_24_39
			_dollar___unused_25_40 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(partial_22_36, y_10_6).IntVal), uint32(expected_5.IntVal)}), gopurs_runtime.Value{})
			_ = _dollar___unused_25_40
			lessThanRef_26_41 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_26 gopurs_runtime.Value) gopurs_runtime.Value {
				var __t_tag_42 gopurs_runtime.Value = gopurs_runtime.Apply2(dictOrd_0.V1, x_9_4, a2_26)
				_ = __t_tag_42
				return gopurs_runtime.Bool((uint32(__t_tag_42.IntVal) == 1527465420))
			}))
			refRd_st_44 := gopurs_runtime.AsEffectRef(lessThanRef_26_41)
			refRd_st_44.Mu.Lock()
			refRd_val_44 := refRd_st_44.Val
			refRd_st_44.Mu.Unlock()
			lessThan2_27_43 := refRd_val_44
			_ = lessThan2_27_43
			var __t_tag_46 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_46
			_dollar___unused_28_45 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan2_27_43, y_10_6).IntVal) != (0), (uint32(__t_tag_46) == 1527465420)}), gopurs_runtime.Value{})
			_ = _dollar___unused_28_45
			_dollar___unused_29_47 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan2_27_43, x_9_4).IntVal) != (0), false}), gopurs_runtime.Value{})
			_ = _dollar___unused_29_47
			var __t_tag_48 uint32 = uint32(expected_5.IntVal)
			_ = __t_tag_48
			return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(lessThan2_27_43, y_10_6).IntVal) != (0), (uint32(__t_tag_48) == 1527465420)}), gopurs_runtime.Value{})
		})
	})
}

func Exec_Main_checkOrdering__386024884(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	__local_var_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	__local_var_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	__local_var_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	__local_var_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(__local_var_6_2.StrVal(), __local_var_7_4.StrVal()), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) < (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) <= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) != (true))}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal()), (__eta2_2 == 902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{((__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal())) != (true), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) || ((__eta2_2 == 902936544) != (true)))}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) >= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) != (true)}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) > (__local_var_7_4.StrVal()), (__eta2_2 == 380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	__local_var_15_14 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())).V1)
	refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	__local_var_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2), gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	__local_var_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(__local_var_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	__local_var_19_19 := refRd_val_20
	_ = __local_var_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	__local_var_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((__local_var_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(__local_var_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	__local_var_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__386024884(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
		__local_var_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		__local_var_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_2.StrVal(), __local_var_7_4.StrVal()), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) < (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) <= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) != (true))}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal()), (__eta2_2 == 902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{((__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal())) != (true), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) || ((__eta2_2 == 902936544) != (true)))}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) >= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) != (true)}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) > (__local_var_7_4.StrVal()), (__eta2_2 == 380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		__local_var_15_14 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordChar())).V1)
		refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		__local_var_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2), gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		__local_var_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(__local_var_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		__local_var_19_19 := refRd_val_20
		_ = __local_var_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		__local_var_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((__local_var_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(__local_var_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		__local_var_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
	})
}

func Exec_Main_checkOrdering__3950109044(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	__local_var_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
	__local_var_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
	refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_4_0)
	refRd_st_3.Mu.Lock()
	refRd_val_3 := refRd_st_3.Val
	refRd_st_3.Mu.Unlock()
	__local_var_6_2 := refRd_val_3
	refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_5_1)
	refRd_st_5.Mu.Lock()
	refRd_val_5 := refRd_st_5.Val
	refRd_st_5.Mu.Unlock()
	__local_var_7_4 := refRd_val_5
	_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
		if (ordCmp_x_7) < (ordCmp_y_7) {
			return uint32(1527465420)
		}
		if (ordCmp_x_7) == (ordCmp_y_7) {
			return uint32(902936544)
		}
		return uint32(380165415)
	}(__local_var_6_2.StrVal(), __local_var_7_4.StrVal()), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_8_6
	_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) < (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_9_8
	_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) <= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) != (true))}), gopurs_runtime.Value{})
	_ = _dollar___unused_10_9
	_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal()), (__eta2_2 == 902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_11_10
	_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{((__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal())) != (true), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) || ((__eta2_2 == 902936544) != (true)))}), gopurs_runtime.Value{})
	_ = _dollar___unused_12_11
	_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) >= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) != (true)}), gopurs_runtime.Value{})
	_ = _dollar___unused_13_12
	_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) > (__local_var_7_4.StrVal()), (__eta2_2 == 380165415)}), gopurs_runtime.Value{})
	_ = _dollar___unused_14_13
	__local_var_15_14 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1)
	refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_15_14)
	refRd_st_16.Mu.Lock()
	refRd_val_16 := refRd_st_16.Val
	refRd_st_16.Mu.Unlock()
	__local_var_16_15 := refRd_val_16
	_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2), gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_17_17
	__local_var_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2)))
	refRd_st_20 := gopurs_runtime.AsEffectRef(__local_var_18_18)
	refRd_st_20.Mu.Lock()
	refRd_val_20 := refRd_st_20.Val
	refRd_st_20.Mu.Unlock()
	__local_var_19_19 := refRd_val_20
	_ = __local_var_19_19
	_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_20_21
	_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
	_ = _dollar___unused_21_22
	_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
	_ = _dollar___unused_22_23
	__local_var_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool((__local_var_6_2.StrVal()) < (a2_23.StrVal()))
	}))
	refRd_st_26 := gopurs_runtime.AsEffectRef(__local_var_23_24)
	refRd_st_26.Mu.Lock()
	refRd_val_26 := refRd_st_26.Val
	refRd_st_26.Mu.Unlock()
	__local_var_24_25 := refRd_val_26
	_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
	_ = _dollar___unused_25_27
	_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
	_ = _dollar___unused_26_28
	return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
}

//go:noinline
func Call_Main_checkOrdering__3950109044(__eta0_0 string, __eta1_1 string, __eta2_2 uint32) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_4_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta0_0))
		__local_var_5_1 := gopurs_runtime.NewEffectRef(gopurs_runtime.Str(__eta1_1))
		refRd_st_3 := gopurs_runtime.AsEffectRef(__local_var_4_0)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		__local_var_6_2 := refRd_val_3
		refRd_st_5 := gopurs_runtime.AsEffectRef(__local_var_5_1)
		refRd_st_5.Mu.Lock()
		refRd_val_5 := refRd_st_5.Val
		refRd_st_5.Mu.Unlock()
		__local_var_7_4 := refRd_val_5
		_dollar___unused_8_6 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{func(ordCmp_x_7 string, ordCmp_y_7 string) uint32 {
			if (ordCmp_x_7) < (ordCmp_y_7) {
				return uint32(1527465420)
			}
			if (ordCmp_x_7) == (ordCmp_y_7) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}(__local_var_6_2.StrVal(), __local_var_7_4.StrVal()), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_8_6
		_dollar___unused_9_8 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) < (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_9_8
		_dollar___unused_10_9 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) <= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) != (true))}), gopurs_runtime.Value{})
		_ = _dollar___unused_10_9
		_dollar___unused_11_10 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal()), (__eta2_2 == 902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_11_10
		_dollar___unused_12_11 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{((__local_var_6_2.StrVal()) == (__local_var_7_4.StrVal())) != (true), (__eta2_2 == 1527465420) || ((__eta2_2 == 380165415) || ((__eta2_2 == 902936544) != (true)))}), gopurs_runtime.Value{})
		_ = _dollar___unused_12_11
		_dollar___unused_13_12 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) >= (__local_var_7_4.StrVal()), (__eta2_2 == 1527465420) != (true)}), gopurs_runtime.Value{})
		_ = _dollar___unused_13_12
		_dollar___unused_14_13 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(__local_var_6_2.StrVal()) > (__local_var_7_4.StrVal()), (__eta2_2 == 380165415)}), gopurs_runtime.Value{})
		_ = _dollar___unused_14_13
		__local_var_15_14 := gopurs_runtime.NewEffectRef(Rebox_Main_4177771502_2406510097(gopurs_runtime.CoerceToStruct[Constructor_Data_Ord_Ord[gopurs_runtime.Value]](Get_Data_Ord_ordString())).V1)
		refRd_st_16 := gopurs_runtime.AsEffectRef(__local_var_15_14)
		refRd_st_16.Mu.Lock()
		refRd_val_16 := refRd_st_16.Val
		refRd_st_16.Mu.Unlock()
		__local_var_16_15 := refRd_val_16
		_dollar___unused_17_17 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply2(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2), gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_17_17
		__local_var_18_18 := gopurs_runtime.NewEffectRef(gopurs_runtime.Apply(__local_var_16_15, gopurs_runtime.NormalizeStringValue(__local_var_6_2)))
		refRd_st_20 := gopurs_runtime.AsEffectRef(__local_var_18_18)
		refRd_st_20.Mu.Lock()
		refRd_val_20 := refRd_st_20.Val
		refRd_st_20.Mu.Unlock()
		__local_var_19_19 := refRd_val_20
		_ = __local_var_19_19
		_dollar___unused_20_21 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_20_21
		_dollar___unused_21_22 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal), uint32(902936544)}), gopurs_runtime.Value{})
		_ = _dollar___unused_21_22
		_dollar___unused_22_23 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1292515430(Rebox_Main_1386611502_1209612131(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Ordering_showOrdering())), "", GRec_Main_268117838{uint32(gopurs_runtime.Apply(__local_var_19_19, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal), __eta2_2}), gopurs_runtime.Value{})
		_ = _dollar___unused_22_23
		__local_var_23_24 := gopurs_runtime.NewEffectRef(gopurs_runtime.Func(func(a2_23 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool((__local_var_6_2.StrVal()) < (a2_23.StrVal()))
		}))
		refRd_st_26 := gopurs_runtime.AsEffectRef(__local_var_23_24)
		refRd_st_26.Mu.Lock()
		refRd_val_26 := refRd_st_26.Val
		refRd_st_26.Mu.Unlock()
		__local_var_24_25 := refRd_val_26
		_dollar___unused_25_27 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
		_ = _dollar___unused_25_27
		_dollar___unused_26_28 := gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_6_2)).IntVal) != (0), false}), gopurs_runtime.Value{})
		_ = _dollar___unused_26_28
		return gopurs_runtime.Apply(Call_Test_Assert_assertEqual_prime___1094418358(Rebox_Main_1386611502_2735895690(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showBoolean())), "", GRec_Main_4106090606{(gopurs_runtime.Apply(__local_var_24_25, gopurs_runtime.NormalizeStringValue(__local_var_7_4)).IntVal) != (0), (__eta2_2 == 1527465420)}), gopurs_runtime.Value{})
	})
}

func Rebox_Main_1386611502_1209612131(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[uint32] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[uint32])(unsafe.Pointer(in))
}

func Rebox_Main_1386611502_2735895690(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[bool] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[bool])(unsafe.Pointer(in))
}

func Rebox_Main_4177771502_2406510097(in *Constructor_Data_Ord_Ord[gopurs_runtime.Value]) *Constructor_Data_Ord_Ord[string] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[string])(unsafe.Pointer(in))
}
