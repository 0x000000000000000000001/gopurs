package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_3087288261 = struct {
	P_left  gopurs_runtime.Value
	P_right gopurs_runtime.Value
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
		return BoxRec_Main_3087288261(Call_Main_Z(UnboxRec_Main_3087288261(x_0_box)))
	})
}

var cache_Main_eqX gopurs_runtime.Value
var once_Main_eqX sync.Once

func Get_Main_eqX() gopurs_runtime.Value {
	once_Main_eqX.Do(func() {
		cache_Main_eqX = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer((&Constructor_Data_Eq_Eq[gopurs_runtime.Value]{1, gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
			var __t0 gopurs_runtime.Value
			{
				if x_0.Type == 9 && x_0.IntVal == 1409933510 {
					__t0 = gopurs_runtime.Bool((y_1.Type == 9 && y_1.IntVal == 1409933510) && (((*Constructor_Main_X)(x_0.UnsafePtr).V0) == ((*Constructor_Main_X)(y_1.UnsafePtr).V0)))
					goto end_branch_0
				}
			}
			{
				__t0 = gopurs_runtime.Bool((x_0.Type == 9 && x_0.IntVal == 1682951303) && ((y_1.Type == 9 && y_1.IntVal == 1682951303) && (((*Constructor_Main_Y)(x_0.UnsafePtr).V0) == ((*Constructor_Main_Y)(y_1.UnsafePtr).V0))))
			}
		end_branch_0:
			return __t0
		})}))}
	})
	return cache_Main_eqX
}

var cache_Main_eqZ gopurs_runtime.Value
var once_Main_eqZ sync.Once

func Get_Main_eqZ() gopurs_runtime.Value {
	once_Main_eqZ.Do(func() {
		cache_Main_eqZ = gopurs_runtime.Value{Type: 9, IntVal: 1012063514, UnsafePtr: unsafe.Pointer(Rebox_Main_490074628_3790796878((&Constructor_Data_Eq_Eq[GRec_Main_3087288261]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func2(func(x_0 gopurs_runtime.Value, y_1 gopurs_runtime.Value) gopurs_runtime.Value {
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
			return gopurs_runtime.Bool(__t_and_12)
		}), func(x_0 GRec_Main_3087288261, y_1 GRec_Main_3087288261) gopurs_runtime.Value {
			var __t18 bool
			{
				var __t_tag_16 gopurs_runtime.Value = x_0.P_left
				_ = __t_tag_16
				if __t_tag_16.Type == 9 && __t_tag_16.IntVal == 1409933510 {
					var __t_tag_17 gopurs_runtime.Value = y_1.P_left
					_ = __t_tag_17
					__t18 = (__t_tag_17.Type == 9 && __t_tag_17.IntVal == 1409933510) && (((*Constructor_Main_X)(x_0.P_left.UnsafePtr).V0) == ((*Constructor_Main_X)(y_1.P_left.UnsafePtr).V0))
					goto end_branch_18
				}
			}
			{
				var __t_tag_13 gopurs_runtime.Value = x_0.P_left
				_ = __t_tag_13
				var __t_and_15 bool = false
				if __t_tag_13.Type == 9 && __t_tag_13.IntVal == 1682951303 {
					var __t_tag_14 gopurs_runtime.Value = y_1.P_left
					_ = __t_tag_14
					__t_and_15 = (__t_tag_14.Type == 9 && __t_tag_14.IntVal == 1682951303) && (((*Constructor_Main_Y)(x_0.P_left.UnsafePtr).V0) == ((*Constructor_Main_Y)(y_1.P_left.UnsafePtr).V0))
				}
				__t18 = __t_and_15
			}
		end_branch_18:
			var __t_and_25 bool = false
			if __t18 {
				var __t24 bool
				{
					var __t_tag_22 gopurs_runtime.Value = x_0.P_right
					_ = __t_tag_22
					if __t_tag_22.Type == 9 && __t_tag_22.IntVal == 1409933510 {
						var __t_tag_23 gopurs_runtime.Value = y_1.P_right
						_ = __t_tag_23
						__t24 = (__t_tag_23.Type == 9 && __t_tag_23.IntVal == 1409933510) && (((*Constructor_Main_X)(x_0.P_right.UnsafePtr).V0) == ((*Constructor_Main_X)(y_1.P_right.UnsafePtr).V0))
						goto end_branch_24
					}
				}
				{
					var __t_tag_19 gopurs_runtime.Value = x_0.P_right
					_ = __t_tag_19
					var __t_and_21 bool = false
					if __t_tag_19.Type == 9 && __t_tag_19.IntVal == 1682951303 {
						var __t_tag_20 gopurs_runtime.Value = y_1.P_right
						_ = __t_tag_20
						__t_and_21 = (__t_tag_20.Type == 9 && __t_tag_20.IntVal == 1682951303) && (((*Constructor_Main_Y)(x_0.P_right.UnsafePtr).V0) == ((*Constructor_Main_Y)(y_1.P_right.UnsafePtr).V0))
					}
					__t24 = __t_and_21
				}
			end_branch_24:
				__t_and_25 = __t24
			}
			return gopurs_runtime.Bool(__t_and_25)
		})})))}
	})
	return cache_Main_eqZ
}

var cache_Main_ordX gopurs_runtime.Value
var once_Main_ordX sync.Once

func Get_Main_ordX() gopurs_runtime.Value {
	once_Main_ordX.Do(func() {
		cache_Main_ordX = gopurs_runtime.Value{Type: 9, IntVal: 1435789946, UnsafePtr: unsafe.Pointer((&Constructor_Data_Ord_Ord[gopurs_runtime.Value]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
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
		})}))}
	})
	return cache_Main_ordX
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Test_Assert_assert(), gopurs_runtime.Bool(true))
		__local_var_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		_ = __local_var_1_1
		__local_var_2_2 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_2_2
		__local_var_3_3 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_3_3
		__local_var_4_4 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_4_4
		__local_var_5_5 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_5_5
		__local_var_6_6 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_6_6
		var __t_tag_9 uint32 = func(ordCmp_x_8 string, ordCmp_y_8 string) uint32 {
			if (ordCmp_x_8) < (ordCmp_y_8) {
				return uint32(1527465420)
			}
			if (ordCmp_x_8) == (ordCmp_y_8) {
				return uint32(902936544)
			}
			return uint32(380165415)
		}("Bar", "Baz")
		_ = __t_tag_9
		__local_var_7_7 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool((uint32(__t_tag_9) == 1527465420)), gopurs_runtime.Value{})
		_ = __local_var_7_7
		__local_var_8_10 := gopurs_runtime.Apply2(Get_Test_Assert_assert(), gopurs_runtime.Bool(true), gopurs_runtime.Value{})
		_ = __local_var_8_10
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

func Call_Main_Z(x_0 GRec_Main_3087288261) GRec_Main_3087288261 {
	return x_0
}

func Rebox_Main_490074628_3790796878(in *Constructor_Data_Eq_Eq[GRec_Main_3087288261]) *Constructor_Data_Eq_Eq[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func UnboxRec_Main_3087288261(orig gopurs_runtime.Value) GRec_Main_3087288261 {
	_ = orig
	clone := struct {
		P_left  gopurs_runtime.Value
		P_right gopurs_runtime.Value
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "left" && recordProjection_keys.K1 == "right" {
			clone.P_left = recordProjection_value0
			clone.P_right = recordProjection_value1
			return clone
		}
	}
	clone.P_left = gopurs_runtime.RecordGet(orig, "left")
	clone.P_right = gopurs_runtime.RecordGet(orig, "right")
	return clone
}

func BoxRec_Main_3087288261(orig GRec_Main_3087288261) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, orig.P_left, orig.P_right)
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("left", "right")
