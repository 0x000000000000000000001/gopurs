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

func Call_Main_eqX___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	if x_0.Type == 9 && y_1.Type == 9 && x_0.IntVal == y_1.IntVal && x_0.UnsafePtr == y_1.UnsafePtr {
		return true
	}
	{
		if x_0.Type == 9 && x_0.IntVal == 1409933510 {
			return (y_1.Type == 9 && y_1.IntVal == 1409933510) && (((*Constructor_Main_X)(x_0.UnsafePtr).V0) == ((*Constructor_Main_X)(y_1.UnsafePtr).V0))
		}
	}
	{
		return (x_0.Type == 9 && x_0.IntVal == 1682951303) && ((y_1.Type == 9 && y_1.IntVal == 1682951303) && (((*Constructor_Main_Y)(x_0.UnsafePtr).V0) == ((*Constructor_Main_Y)(y_1.UnsafePtr).V0)))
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

func Call_Main_eqZ___eq(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) bool {
	var __t5 bool
	{
		var __t_tag_3 gopurs_runtime.Value = gopurs_runtime.RecordGet(x_0, "left")
		_ = __t_tag_3
		if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 1409933510 {
			var __t_tag_4 gopurs_runtime.Value = gopurs_runtime.RecordGet(y_1, "left")
			_ = __t_tag_4
			__t5 = (__t_tag_4.Type == 9 && __t_tag_4.IntVal == 1409933510) && (((*Constructor_Main_X)(gopurs_runtime.RecordGet(x_0, "left").UnsafePtr).V0) == ((*Constructor_Main_X)(gopurs_runtime.RecordGet(y_1, "left").UnsafePtr).V0))
			goto end_branch_5
		}
	}
	{
		var __t_tag_0 gopurs_runtime.Value = gopurs_runtime.RecordGet(x_0, "left")
		_ = __t_tag_0
		var __t_and_2 bool = false
		if __t_tag_0.Type == 9 && __t_tag_0.IntVal == 1682951303 {
			var __t_tag_1 gopurs_runtime.Value = gopurs_runtime.RecordGet(y_1, "left")
			_ = __t_tag_1
			__t_and_2 = (__t_tag_1.Type == 9 && __t_tag_1.IntVal == 1682951303) && (((*Constructor_Main_Y)(gopurs_runtime.RecordGet(x_0, "left").UnsafePtr).V0) == ((*Constructor_Main_Y)(gopurs_runtime.RecordGet(y_1, "left").UnsafePtr).V0))
		}
		__t5 = __t_and_2
	}
end_branch_5:
	var __t_and_12 bool = false
	if __t5 {
		var __t11 bool
		{
			var __t_tag_9 gopurs_runtime.Value = gopurs_runtime.RecordGet(x_0, "right")
			_ = __t_tag_9
			if __t_tag_9.Type == 9 && __t_tag_9.IntVal == 1409933510 {
				var __t_tag_10 gopurs_runtime.Value = gopurs_runtime.RecordGet(y_1, "right")
				_ = __t_tag_10
				__t11 = (__t_tag_10.Type == 9 && __t_tag_10.IntVal == 1409933510) && (((*Constructor_Main_X)(gopurs_runtime.RecordGet(x_0, "right").UnsafePtr).V0) == ((*Constructor_Main_X)(gopurs_runtime.RecordGet(y_1, "right").UnsafePtr).V0))
				goto end_branch_11
			}
		}
		{
			var __t_tag_6 gopurs_runtime.Value = gopurs_runtime.RecordGet(x_0, "right")
			_ = __t_tag_6
			var __t_and_8 bool = false
			if __t_tag_6.Type == 9 && __t_tag_6.IntVal == 1682951303 {
				var __t_tag_7 gopurs_runtime.Value = gopurs_runtime.RecordGet(y_1, "right")
				_ = __t_tag_7
				__t_and_8 = (__t_tag_7.Type == 9 && __t_tag_7.IntVal == 1682951303) && (((*Constructor_Main_Y)(gopurs_runtime.RecordGet(x_0, "right").UnsafePtr).V0) == ((*Constructor_Main_Y)(gopurs_runtime.RecordGet(y_1, "right").UnsafePtr).V0))
			}
			__t11 = __t_and_8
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

var cache_Main_ordX gopurs_runtime.Value
var once_Main_ordX sync.Once

func Get_Main_ordX() gopurs_runtime.Value {
	once_Main_ordX.Do(func() {
		cache_Main_ordX = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer(Rebox_Main_87831955_4177771502((&Constructor_Data_Ord_Ord[struct {
			V0 int64
			V1 string
			V2 uint32
		}]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Main_eqX()))}
		}), gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t3 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 1409933510 {
					var __t1 gopurs_runtime.Value
					{
						if y_1.Type == 9 && y_1.IntVal == 1409933510 {
							__t1 = gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_0 int64, ordCmp_y_0 int64) uint32 {
								if (ordCmp_x_0) < (ordCmp_y_0) {
									return uint32(1527465420)
								}
								if (ordCmp_x_0) == (ordCmp_y_0) {
									return uint32(902936544)
								}
								return uint32(380165415)
							}((*Constructor_Main_X)(x_0.UnsafePtr).V0, (*Constructor_Main_X)(y_1.UnsafePtr).V0)), UnsafePtr: nil}
							goto end_branch_1
						}
					}
					{
						__t1 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(1527465420)), UnsafePtr: nil}
					}
				end_branch_1:
					__t3 = __t1
					goto end_branch_3
				}
			}
			{
				if y_1.Type == 9 && y_1.IntVal == 1409933510 {
					__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(uint32(380165415)), UnsafePtr: nil}
					goto end_branch_3
				}
			}
			{
				if (x_0.Type == 9 && x_0.IntVal == 1682951303) && (y_1.Type == 9 && y_1.IntVal == 1682951303) {
					__t3 = gopurs_runtime.Value{Type: 9, IntVal: int64(func(ordCmp_x_2 string, ordCmp_y_2 string) uint32 {
						if (ordCmp_x_2) < (ordCmp_y_2) {
							return uint32(1527465420)
						}
						if (ordCmp_x_2) == (ordCmp_y_2) {
							return uint32(902936544)
						}
						return uint32(380165415)
					}((*Constructor_Main_Y)(x_0.UnsafePtr).V0, (*Constructor_Main_Y)(y_1.UnsafePtr).V0)), UnsafePtr: nil}
					goto end_branch_3
				}
			}
			{
				__t3 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
			}
		end_branch_3:
			return __t3
		})})))}
	})
	return cache_Main_ordX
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
		_dollar___unused_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_7_7
		_dollar___unused_8_8 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = _dollar___unused_8_8
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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
