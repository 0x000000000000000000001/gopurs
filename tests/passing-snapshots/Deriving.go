package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3692914181 = struct {
	P_left struct {
		V0 int64
		V1 string
		V2 uint32
	}
	P_right struct {
		V0 int64
		V1 string
		V2 uint32
	}
}

func Get_Main_X() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1409933510, UnsafePtr: unsafe.Pointer((&Constructor_Main_X{1, value0.IntVal}))}
	})
}

func Get_Main_Y() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1682951303, UnsafePtr: unsafe.Pointer((&Constructor_Main_Y{1, value0.StrVal()}))}
	})
}

func Get_Main_Z() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return BoxRec_Main_3692914181(Call_Main_Z(UnboxRec_Main_3692914181(x_0_box)))
	})
}

func Call_Main_eqX___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	if _dollar_x_0.Type == 9 && _dollar_y_1.Type == 9 && _dollar_x_0.IntVal == _dollar_y_1.IntVal && _dollar_x_0.UnsafePtr == _dollar_y_1.UnsafePtr {
		return true
	}
	{
		if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1409933510 {
			return (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1409933510) && (((*Constructor_Main_X)(_dollar_x_0.UnsafePtr).V0) == ((*Constructor_Main_X)(_dollar_y_1.UnsafePtr).V0))
		}
	}
	{
		return (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1682951303) && ((_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1682951303) && (((*Constructor_Main_Y)(_dollar_x_0.UnsafePtr).V0) == ((*Constructor_Main_Y)(_dollar_y_1.UnsafePtr).V0)))
	}
}

var cache_Main_eqX gopurs_runtime.Value
var once_Main_eqX sync.Once

func Get_Main_eqX() gopurs_runtime.Value {
	once_Main_eqX.Do(func() {
		cache_Main_eqX = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqX___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqX
}

func Call_Main__dollar_cse_9___eq(ra_0 gopurs_runtime.Value, rb_1 gopurs_runtime.Value) bool {
	var __t5 bool
	{
		var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.RecordGet(ra_0, "left")
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 1409933510 {
			var __t_tag_1 gopurs_runtime.Value = gopurs_runtime.RecordGet(rb_1, "left")
			_ = __t_tag_1
			__t5 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 1409933510) && (((*Constructor_Main_X)(gopurs_runtime.RecordGet(ra_0, "left").UnsafePtr).V0) == ((*Constructor_Main_X)(gopurs_runtime.RecordGet(rb_1, "left").UnsafePtr).V0))
			goto end_branch_5
		}
	}
	{
		var __t_tag_2 gopurs_runtime.Value = gopurs_runtime.RecordGet(ra_0, "left")
		_ = __t_tag_2
		var __t_and_4 bool = false
		if __t_tag_2.Type == 9 && __t_tag_2.IntVal == 1682951303 {
			var __t_tag_3 gopurs_runtime.Value = gopurs_runtime.RecordGet(rb_1, "left")
			_ = __t_tag_3
			__t_and_4 = (__t_tag_3.Type == 9 && __t_tag_3.IntVal == 1682951303) && (((*Constructor_Main_Y)(gopurs_runtime.RecordGet(ra_0, "left").UnsafePtr).V0) == ((*Constructor_Main_Y)(gopurs_runtime.RecordGet(rb_1, "left").UnsafePtr).V0))
		}
		__t5 = __t_and_4
	}
end_branch_5:
	var __t_and_12 bool = false
	if __t5 {
		var __t11 bool
		{
			var __t_tag_6 gopurs_runtime.Value = gopurs_runtime.RecordGet(ra_0, "right")
			_ = __t_tag_6
			if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 1409933510 {
				var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.RecordGet(rb_1, "right")
				_ = __t_tag_7
				__t11 = (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 1409933510) && (((*Constructor_Main_X)(gopurs_runtime.RecordGet(ra_0, "right").UnsafePtr).V0) == ((*Constructor_Main_X)(gopurs_runtime.RecordGet(rb_1, "right").UnsafePtr).V0))
				goto end_branch_11
			}
		}
		{
			var __t_tag_8 gopurs_runtime.Value = gopurs_runtime.RecordGet(ra_0, "right")
			_ = __t_tag_8
			var __t_and_10 bool = false
			if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 1682951303 {
				var __t_tag_9 gopurs_runtime.Value = gopurs_runtime.RecordGet(rb_1, "right")
				_ = __t_tag_9
				__t_and_10 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 1682951303) && (((*Constructor_Main_Y)(gopurs_runtime.RecordGet(ra_0, "right").UnsafePtr).V0) == ((*Constructor_Main_Y)(gopurs_runtime.RecordGet(rb_1, "right").UnsafePtr).V0))
			}
			__t11 = __t_and_10
		}
	end_branch_11:
		__t_and_12 = __t11
	}
	return __t_and_12
}

var cache_Main__dollar_cse_9 gopurs_runtime.Value
var once_Main__dollar_cse_9 sync.Once

func Get_Main__dollar_cse_9() gopurs_runtime.Value {
	once_Main__dollar_cse_9.Do(func() {
		cache_Main__dollar_cse_9 = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main__dollar_cse_9___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main__dollar_cse_9
}

var cache_Main_ordX gopurs_runtime.Value
var once_Main_ordX sync.Once

func Get_Main_ordX() gopurs_runtime.Value {
	once_Main_ordX.Do(func() {
		cache_Main_ordX = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Main_87831955_4177771502((&Constructor_Data_Ord_Ord[struct {
			V0 int64
			V1 string
			V2 uint32
		}]{1, gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))}
		}), gopurs_runtime.Func2(func(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t7 gopurs_runtime.Value
			{
				if _dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1409933510 {
					var __t3 gopurs_runtime.Value
					{
						if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1409933510 {
							__local_var_2_0 := func(ordCmp_x_1 int64, ordCmp_y_1 int64) uint32 {
								if (ordCmp_x_1) < (ordCmp_y_1) {
									return uint32(1527465420)
								}
								if (ordCmp_x_1) == (ordCmp_y_1) {
									return uint32(902936544)
								}
								return uint32(380165415)
							}((*Constructor_Main_X)(_dollar_x_0.UnsafePtr).V0, (*Constructor_Main_X)(_dollar_y_1.UnsafePtr).V0)
							_ = __local_var_2_0
							var __t2 gopurs_runtime.Value
							{
								if __local_var_2_0 == 902936544 {
									__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
									goto end_branch_2
								}
							}
							{
								__t2 = gopurs_runtime.Value{Type: 9, IntVal: int64(__local_var_2_0), UnsafePtr: nil}
							}
						end_branch_2:
							__t3 = __t2
							goto end_branch_3
						}
					}
					{
						__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}
					}
				end_branch_3:
					__t7 = __t3
					goto end_branch_7
				}
			}
			{
				if _dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1409933510 {
					__t7 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_7
				}
			}
			{
				if (_dollar_x_0.Type == 9 && _dollar_x_0.IntVal == 1682951303) && (_dollar_y_1.Type == 9 && _dollar_y_1.IntVal == 1682951303) {
					__local_var_2_4 := func(ordCmp_x_5 string, ordCmp_y_5 string) uint32 {
						if (ordCmp_x_5) < (ordCmp_y_5) {
							return uint32(1527465420)
						}
						if (ordCmp_x_5) == (ordCmp_y_5) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}((*Constructor_Main_Y)(_dollar_x_0.UnsafePtr).V0, (*Constructor_Main_Y)(_dollar_y_1.UnsafePtr).V0)
					_ = __local_var_2_4
					var __t6 gopurs_runtime.Value
					{
						if __local_var_2_4 == 902936544 {
							__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(902936544)), UnsafePtr: nil}
							goto end_branch_6
						}
					}
					{
						__t6 = gopurs_runtime.Value{Type: 9, IntVal: int64(__local_var_2_4), UnsafePtr: nil}
					}
				end_branch_6:
					__t7 = __t6
					goto end_branch_7
				}
			}
			{
				__t7 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_7:
			return __t7
		})})))}
	})
	return cache_Main_ordX
}

func Call_Main_eqZ___eq(_dollar_x_0 gopurs_runtime.Value, _dollar_y_1 gopurs_runtime.Value) bool {
	var __t5 bool
	{
		var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_x_0, "left")
		_ = __t_tag_0
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 1409933510 {
			var __t_tag_1 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_y_1, "left")
			_ = __t_tag_1
			__t5 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 1409933510) && (((*Constructor_Main_X)(gopurs_runtime.RecordGet(_dollar_x_0, "left").UnsafePtr).V0) == ((*Constructor_Main_X)(gopurs_runtime.RecordGet(_dollar_y_1, "left").UnsafePtr).V0))
			goto end_branch_5
		}
	}
	{
		var __t_tag_2 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_x_0, "left")
		_ = __t_tag_2
		var __t_and_4 bool = false
		if __t_tag_2.Type == 9 && __t_tag_2.IntVal == 1682951303 {
			var __t_tag_3 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_y_1, "left")
			_ = __t_tag_3
			__t_and_4 = (__t_tag_3.Type == 9 && __t_tag_3.IntVal == 1682951303) && (((*Constructor_Main_Y)(gopurs_runtime.RecordGet(_dollar_x_0, "left").UnsafePtr).V0) == ((*Constructor_Main_Y)(gopurs_runtime.RecordGet(_dollar_y_1, "left").UnsafePtr).V0))
		}
		__t5 = __t_and_4
	}
end_branch_5:
	var __t_and_12 bool = false
	if __t5 {
		var __t11 bool
		{
			var __t_tag_6 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_x_0, "right")
			_ = __t_tag_6
			if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 1409933510 {
				var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_y_1, "right")
				_ = __t_tag_7
				__t11 = (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 1409933510) && (((*Constructor_Main_X)(gopurs_runtime.RecordGet(_dollar_x_0, "right").UnsafePtr).V0) == ((*Constructor_Main_X)(gopurs_runtime.RecordGet(_dollar_y_1, "right").UnsafePtr).V0))
				goto end_branch_11
			}
		}
		{
			var __t_tag_8 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_x_0, "right")
			_ = __t_tag_8
			var __t_and_10 bool = false
			if __t_tag_8.Type == 9 && __t_tag_8.IntVal == 1682951303 {
				var __t_tag_9 gopurs_runtime.Value = gopurs_runtime.RecordGet(_dollar_y_1, "right")
				_ = __t_tag_9
				__t_and_10 = (__t_tag_9.Type == 9 && __t_tag_9.IntVal == 1682951303) && (((*Constructor_Main_Y)(gopurs_runtime.RecordGet(_dollar_x_0, "right").UnsafePtr).V0) == ((*Constructor_Main_Y)(gopurs_runtime.RecordGet(_dollar_y_1, "right").UnsafePtr).V0))
			}
			__t11 = __t_and_10
		}
	end_branch_11:
		__t_and_12 = __t11
	}
	return __t_and_12
}

var cache_Main_eqZ gopurs_runtime.Value
var once_Main_eqZ sync.Once

func Get_Main_eqZ() gopurs_runtime.Value {
	once_Main_eqZ.Do(func() {
		cache_Main_eqZ = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(_eq_x gopurs_runtime.Value, _eq_y gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(Call_Main_eqZ___eq(_eq_x, _eq_y))
		})}))}
	})
	return cache_Main_eqZ
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		_unused8_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = _unused8_1_1
		_unused15_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused15_2_2
		_unused22_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused22_3_3
		_unused29_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused29_4_4
		_unused36_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused36_5_5
		_unused43_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused43_6_6
		_unused50_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused50_7_7
		_unused57_8_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _unused57_8_8
		__ffi_effect_arg_10 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_10)
	})
}

type Constructor_Main_X struct {
	Rc uint32
	V0 int64
}

type Constructor_Main_Y struct {
	Rc uint32
	V0 string
}

func Call_Main_Z(x_0 GRec_Main_3692914181) GRec_Main_3692914181 {
	return x_0
}

var cache___gopurs_record_keys_Main_0 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("left", "right")

func Get___gopurs_record_keys_Main_0() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_0
}

func Rebox_Main_3790796878_3346062259(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[struct {
	V0 int64
	V1 string
	V2 uint32
}] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[struct {
		V0 int64
		V1 string
		V2 uint32
	}])(unsafe.Pointer(in))
}

func Rebox_Main_87831955_4177771502(in *Constructor_Data_Ord_Ord[struct {
	V0 int64
	V1 string
	V2 uint32
}]) *Constructor_Data_Ord_Ord[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Ord_Ord[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_3692914181(orig gopurs_runtime.Value) GRec_Main_3692914181 {
	_ = orig
	clone := struct {
		P_left struct {
			V0 int64
			V1 string
			V2 uint32
		}
		P_right struct {
			V0 int64
			V1 string
			V2 uint32
		}
	}{}
	clone.P_left = func() struct {
		V0 int64
		V1 string
		V2 uint32
	} { _fv := gopurs_runtime.RecordGet(orig, "left"); switch _fv.IntVal {
	case 1409933510:
		if _fv.UnsafePtr != nil {
			_fc := (*Constructor_Main_X)(_fv.UnsafePtr)
			return struct {
				V0 int64
				V1 string
				V2 uint32
			}{V0: _fc.V0, V2: uint32(1409933510)}
		}
	case 1682951303:
		if _fv.UnsafePtr != nil {
			_fc := (*Constructor_Main_Y)(_fv.UnsafePtr)
			return struct {
				V0 int64
				V1 string
				V2 uint32
			}{V1: _fc.V0, V2: uint32(1682951303)}
		}
	}; return struct {
		V0 int64
		V1 string
		V2 uint32
	}{V2: uint32(_fv.IntVal)} }()
	clone.P_right = func() struct {
		V0 int64
		V1 string
		V2 uint32
	} { _fv := gopurs_runtime.RecordGet(orig, "right"); switch _fv.IntVal {
	case 1409933510:
		if _fv.UnsafePtr != nil {
			_fc := (*Constructor_Main_X)(_fv.UnsafePtr)
			return struct {
				V0 int64
				V1 string
				V2 uint32
			}{V0: _fc.V0, V2: uint32(1409933510)}
		}
	case 1682951303:
		if _fv.UnsafePtr != nil {
			_fc := (*Constructor_Main_Y)(_fv.UnsafePtr)
			return struct {
				V0 int64
				V1 string
				V2 uint32
			}{V1: _fc.V0, V2: uint32(1682951303)}
		}
	}; return struct {
		V0 int64
		V1 string
		V2 uint32
	}{V2: uint32(_fv.IntVal)} }()
	return clone
}

func BoxRec_Main_3692914181(orig GRec_Main_3692914181) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, func() gopurs_runtime.Value {
		_fv := orig.P_left
		switch _fv.V2 {
		case 1409933510:
			return gopurs_runtime.Value{Type: 9, IntVal: 1409933510, UnsafePtr: unsafe.Pointer(&Constructor_Main_X{Rc: 1, V0: _fv.V0})}
		case 1682951303:
			return gopurs_runtime.Value{Type: 9, IntVal: 1682951303, UnsafePtr: unsafe.Pointer(&Constructor_Main_Y{Rc: 1, V0: _fv.V1})}
		default:
			return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
		}
	}(), func() gopurs_runtime.Value {
		_fv := orig.P_right
		switch _fv.V2 {
		case 1409933510:
			return gopurs_runtime.Value{Type: 9, IntVal: 1409933510, UnsafePtr: unsafe.Pointer(&Constructor_Main_X{Rc: 1, V0: _fv.V0})}
		case 1682951303:
			return gopurs_runtime.Value{Type: 9, IntVal: 1682951303, UnsafePtr: unsafe.Pointer(&Constructor_Main_Y{Rc: 1, V0: _fv.V1})}
		default:
			return gopurs_runtime.Value{Type: 9, IntVal: int64(_fv.V2)}
		}
	}())
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
