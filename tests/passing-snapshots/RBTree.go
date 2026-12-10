package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Main_R gopurs_runtime.Value
var once_Main_R sync.Once

func Get_Main_R() gopurs_runtime.Value {
	once_Main_R.Do(func() {
		cache_Main_R = gopurs_runtime.Value{Type: 9, IntVal: int64(3558538316), UnsafePtr: nil}
	})
	return cache_Main_R
}

var cache_Main_B gopurs_runtime.Value
var once_Main_B sync.Once

func Get_Main_B() gopurs_runtime.Value {
	once_Main_B.Do(func() {
		cache_Main_B = gopurs_runtime.Value{Type: 9, IntVal: int64(4250879068), UnsafePtr: nil}
	})
	return cache_Main_B
}

var cache_Main_E gopurs_runtime.Value
var once_Main_E sync.Once

func Get_Main_E() gopurs_runtime.Value {
	once_Main_E.Do(func() {
		cache_Main_E = gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer((*Constructor_Main_T)(nil))}
	})
	return cache_Main_E
}

//go:noinline
func Get_Main_T() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Func(func(value2 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Func(func(value3 gopurs_runtime.Value) gopurs_runtime.Value {
					return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer((&Constructor_Main_T{1, uint32(value0.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_T](value1), value2.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](value3)}))}
				})
			})
		})
	})
}

func Get_Main_max() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_max(x_0_box.IntVal, y_1_box.IntVal))
	})
}

var cache_Main_describe gopurs_runtime.Value
var once_Main_describe sync.Once

func Get_Main_describe() gopurs_runtime.Value {
	once_Main_describe.Do(func() {
		cache_Main_describe = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Red-Black Tree (100k Worst-Case Insertions):", 44))
	})
	return cache_Main_describe
}

func Get_Main_depth() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(v_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_depth(gopurs_runtime.CoerceToStruct[Constructor_Main_T](v_0_box)))
	})
}

func Get_Main_balance() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value, v2_2_box gopurs_runtime.Value, v3_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_balance(uint32(v_0_box.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_T](v1_1_box), v2_2_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](v3_3_box)))}
	})
}

func Get_Main_insert() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_insert(x_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](s_1_box)))}
	})
}

func Get_Main_buildTree() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(v_0_box gopurs_runtime.Value, v1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_buildTree(v_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](v1_1_box)))}
	})
}

var cache_Main_act gopurs_runtime.Value
var once_Main_act sync.Once

func Get_Main_act() gopurs_runtime.Value {
	once_Main_act.Do(func() {
		cache_Main_act = Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(Call_Main_depth(Call_Main_buildTree(int64(100000), (*Constructor_Main_T)(nil)))))
	})
	return cache_Main_act
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_dollar___unused_0_0 := gopurs_runtime.Apply(Get_Main_describe(), gopurs_runtime.Value{})
		_ = _dollar___unused_0_0
		return gopurs_runtime.Apply(Get_Main_act(), gopurs_runtime.Value{})
	})
}

func Call_Main___gopurs_owned_balance_0_consume(__arg0 uint32, __arg1 *Constructor_Main_T, __arg2 int64, __arg3 *Constructor_Main_T, __donor *Constructor_Main_T) *Constructor_Main_T {
	if (__arg0) == (4250879068) {
		if (__arg1) != (nil) {
			if (__arg1.V0) == (3558538316) {
				if (__arg1.V1) != (nil) {
					if (__arg1.V1.V0) == (3558538316) {
						goto __owned_continuation_0
					} else {
						goto __owned_branch_0
					}
				} else {
					goto __owned_branch_0
				}
			} else {
				goto __owned_branch_2
			}
		} else {
			goto __owned_branch_2
		}
	} else {
		goto __owned_continuation_4
	}
__owned_branch_0:
	{
		if (__arg1.V3) != (nil) {
			goto __owned_branch_1
		} else {
			goto __owned_branch_2
		}
	}
__owned_branch_1:
	{
		if (__arg1.V3.V0) == (3558538316) {
			goto __owned_continuation_1
		} else {
			goto __owned_branch_2
		}
	}
__owned_branch_2:
	{
		if ((__arg3) != (nil)) && ((__arg3.V0) == (3558538316)) {
			goto __owned_branch_3
		} else {
			goto __owned_continuation_4
		}
	}
__owned_branch_3:
	{
		if (__arg3.V1) != (nil) {
			goto __owned_branch_4
		} else {
			if ((__arg3.V3) != (nil)) && ((__arg3.V3.V0) == (3558538316)) {
				goto __owned_continuation_3
			} else {
				goto __owned_continuation_4
			}
		}
	}
__owned_branch_4:
	{
		if (__arg3.V1.V0) == (3558538316) {
			goto __owned_continuation_2
		} else {
			if ((__arg3.V3) != (nil)) && ((__arg3.V3.V0) == (3558538316)) {
				goto __owned_continuation_3
			} else {
				goto __owned_continuation_4
			}
		}
	}
__owned_continuation_0:
	{
		__let_scalar_1 := int64(__arg1.V2)
		__let_scalar_2 := int64(__arg2)
		__scalar_3 := uint32(3558538316)
		__scalar_4 := uint32(4250879068)
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(4250879068)
		__read_10 := __arg1.V3
		__scalar_11 := int64(__let_scalar_2)
		__read_12 := __arg3
		__donor_slot_15 := __donor
		__dead_13 := __arg1
		__dead_14 := __arg1.V1
		__dead_14.V0 = __scalar_4
		__dead_13.V0 = __scalar_9
		__dead_13.V1 = __read_10
		__dead_13.V2 = __scalar_11
		__dead_13.V3 = __read_12
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_T{1, __scalar_3, __dead_14, __scalar_8, __dead_13})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_14
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_13
		}
		return __cell_16
	}
__owned_continuation_1:
	{
		__let_scalar_1 := int64(__arg1.V3.V2)
		__let_scalar_2 := int64(__arg2)
		__scalar_3 := uint32(3558538316)
		__scalar_4 := uint32(4250879068)
		__read_7 := __arg1.V3.V1
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(4250879068)
		__read_10 := __arg1.V3.V3
		__scalar_11 := int64(__let_scalar_2)
		__read_12 := __arg3
		__donor_slot_15 := __donor
		__dead_13 := __arg1
		__dead_14 := __arg1.V3
		__dead_13.V0 = __scalar_4
		__dead_13.V3 = __read_7
		__dead_14.V0 = __scalar_9
		__dead_14.V1 = __read_10
		__dead_14.V2 = __scalar_11
		__dead_14.V3 = __read_12
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_T{1, __scalar_3, __dead_13, __scalar_8, __dead_14})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_13
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_14
		}
		return __cell_16
	}
__owned_continuation_2:
	{
		__let_scalar_0 := int64(__arg2)
		__let_scalar_1 := int64(__arg3.V1.V2)
		__let_scalar_2 := int64(__arg3.V2)
		__scalar_3 := uint32(3558538316)
		__scalar_4 := uint32(4250879068)
		__read_5 := __arg1
		__scalar_6 := int64(__let_scalar_0)
		__read_7 := __arg3.V1.V1
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(4250879068)
		__read_10 := __arg3.V1.V3
		__scalar_11 := int64(__let_scalar_2)
		__read_12 := __arg3.V3
		__donor_slot_15 := __donor
		__dead_13 := __arg3
		__dead_14 := __arg3.V1
		__dead_13.V0 = __scalar_4
		__dead_13.V1 = __read_5
		__dead_13.V2 = __scalar_6
		__dead_13.V3 = __read_7
		__dead_14.V0 = __scalar_9
		__dead_14.V1 = __read_10
		__dead_14.V2 = __scalar_11
		__dead_14.V3 = __read_12
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_T{1, __scalar_3, __dead_13, __scalar_8, __dead_14})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_13
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_14
		}
		return __cell_16
	}
__owned_continuation_3:
	{
		__let_scalar_0 := int64(__arg2)
		__let_scalar_1 := int64(__arg3.V2)
		__scalar_3 := uint32(3558538316)
		__scalar_4 := uint32(4250879068)
		__read_5 := __arg1
		__scalar_6 := int64(__let_scalar_0)
		__read_7 := __arg3.V1
		__scalar_8 := int64(__let_scalar_1)
		__scalar_9 := uint32(4250879068)
		__donor_slot_15 := __donor
		__dead_13 := __arg3
		__dead_14 := __arg3.V3
		__dead_13.V0 = __scalar_4
		__dead_13.V1 = __read_5
		__dead_13.V2 = __scalar_6
		__dead_13.V3 = __read_7
		__dead_14.V0 = __scalar_9
		__cell_16 := __donor_slot_15
		__donor_slot_15 = nil
		if (__cell_16) == (nil) {
			__cell_16 = (&Constructor_Main_T{1, __scalar_3, __dead_13, __scalar_8, __dead_14})
		} else {
			__cell_16.V0 = __scalar_3
			__cell_16.V1 = __dead_13
			__cell_16.V2 = __scalar_8
			__cell_16.V3 = __dead_14
		}
		return __cell_16
	}
__owned_continuation_4:
	{
		__let_scalar_0 := uint32(__arg0)
		__let_scalar_1 := int64(__arg2)
		__scalar_2 := uint32(__let_scalar_0)
		__read_3 := __arg1
		__scalar_4 := int64(__let_scalar_1)
		__read_5 := __arg3
		__donor_slot_6 := __donor
		__cell_7 := __donor_slot_6
		__donor_slot_6 = nil
		if (__cell_7) == (nil) {
			__cell_7 = (&Constructor_Main_T{1, __scalar_2, __read_3, __scalar_4, __read_5})
		} else {
			__cell_7.V0 = __scalar_2
			__cell_7.V1 = __read_3
			__cell_7.V2 = __scalar_4
			__cell_7.V3 = __read_5
		}
		return __cell_7
	}
}

func Call_Main___gopurs_owned_balance_0(__arg0 uint32, __arg1 *Constructor_Main_T, __arg2 int64, __arg3 *Constructor_Main_T) *Constructor_Main_T {
	return Call_Main___gopurs_owned_balance_0_consume(__arg0, __arg1, __arg2, __arg3, nil)
}

type Constructor_Main_R struct {
	Rc uint32
}

type Constructor_Main_B struct {
	Rc uint32
}

type Constructor_Main_E struct {
	Rc uint32
}

type Constructor_Main_T struct {
	Rc uint32
	V0 uint32
	V1 *Constructor_Main_T
	V2 int64
	V3 *Constructor_Main_T
}

func Call_Main_max(x_0 int64, y_1 int64) int64 {
	{
		if (x_0) > (y_1) {
			return x_0
		}
	}
	{
		return y_1
	}
}

func Call_Main_depth(v_0 *Constructor_Main_T) int64 {
	if v_0 == nil {
		return int64(0)
	} else {
		__local_var_1_0 := int64(0)
		_ = __local_var_1_0
		if __nc___local_var_1_0 := (v_0).V1; __nc___local_var_1_0 != nil {
			__local_var_1_0 = Call_Main_depth(__nc___local_var_1_0)
		}
		__local_var_2_1 := int64(0)
		_ = __local_var_2_1
		if __nc___local_var_2_1 := (v_0).V3; __nc___local_var_2_1 != nil {
			__local_var_2_1 = Call_Main_depth(__nc___local_var_2_1)
		}
		var __t2 int64
		{
			if (__local_var_1_0) > (__local_var_2_1) {
				__t2 = __local_var_1_0
				goto end_branch_2
			}
		}
		{
			__t2 = __local_var_2_1
		}
	end_branch_2:
		return gopurs_runtime.IntAdd(int64(1), __t2)
	}
}

func Call_Main_balance___gopurs_rslab(v_0 uint32, v1_1 *Constructor_Main_T, v2_2 int64, v3_3 *Constructor_Main_T, __rslab *struct {
	S0 []Constructor_Main_T
	I0 int
	C0 int
}) *Constructor_Main_T {
	{
		if v_0 == 4250879068 {
			{
				if v1_1 != nil {
					{
						var __t_tag_12 uint32 = (v1_1).V0
						_ = __t_tag_12
						if uint32(__t_tag_12) == 3558538316 {
							{
								var __t_tag_17 *Constructor_Main_T = (v1_1).V1
								_ = __t_tag_17
								if __t_tag_17 != nil {
									{
										var __t_tag_22 uint32 = ((v1_1).V1).V0
										_ = __t_tag_22
										if uint32(__t_tag_22) == 3558538316 {
											__local_var_4_23 := ((v1_1).V1).V1
											_ = __local_var_4_23
											__local_var_5_24 := ((v1_1).V1).V3
											_ = __local_var_5_24
											__local_var_6_25 := (v1_1).V3
											_ = __local_var_6_25
											__local_var_7_26 := v3_3
											_ = __local_var_7_26
											__local_var_8_27 := ((v1_1).V1).V2
											_ = __local_var_8_27
											__local_var_9_28 := (v1_1).V2
											_ = __local_var_9_28
											__local_var_10_29 := v2_2
											_ = __local_var_10_29
											var __slab_ptr_3 *Constructor_Main_T
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_3 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_3 = new(Constructor_Main_T)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
													__slab_ptr_3 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_3.Rc = 1
											__slab_ptr_3.V0 = uint32(3558538316)
											__slab_ptr_3.V1 = func() *Constructor_Main_T {
												var __slab_ptr_1 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_1 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_1 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_1 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_1.Rc = 1
												__slab_ptr_1.V0 = uint32(4250879068)
												__slab_ptr_1.V1 = __local_var_4_23
												__slab_ptr_1.V2 = __local_var_8_27
												__slab_ptr_1.V3 = __local_var_5_24
												return __slab_ptr_1
											}()
											__slab_ptr_3.V2 = __local_var_9_28
											__slab_ptr_3.V3 = func() *Constructor_Main_T {
												var __slab_ptr_2 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_2 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_2 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_2 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_2.Rc = 1
												__slab_ptr_2.V0 = uint32(4250879068)
												__slab_ptr_2.V1 = __local_var_6_25
												__slab_ptr_2.V2 = __local_var_10_29
												__slab_ptr_2.V3 = __local_var_7_26
												return __slab_ptr_2
											}()
											return __slab_ptr_3
										}
									}
									{
										var __t_tag_30 *Constructor_Main_T = (v1_1).V3
										_ = __t_tag_30
										if __t_tag_30 != nil {
											{
												var __t_tag_35 uint32 = ((v1_1).V3).V0
												_ = __t_tag_35
												if uint32(__t_tag_35) == 3558538316 {
													__local_var_4_36 := (v1_1).V1
													_ = __local_var_4_36
													__local_var_5_37 := ((v1_1).V3).V1
													_ = __local_var_5_37
													__local_var_6_38 := ((v1_1).V3).V3
													_ = __local_var_6_38
													__local_var_7_39 := v3_3
													_ = __local_var_7_39
													__local_var_8_40 := (v1_1).V2
													_ = __local_var_8_40
													__local_var_9_41 := ((v1_1).V3).V2
													_ = __local_var_9_41
													__local_var_10_42 := v2_2
													_ = __local_var_10_42
													var __slab_ptr_6 *Constructor_Main_T
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_6 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_6 = new(Constructor_Main_T)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
															__slab_ptr_6 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_6.Rc = 1
													__slab_ptr_6.V0 = uint32(3558538316)
													__slab_ptr_6.V1 = func() *Constructor_Main_T {
														var __slab_ptr_4 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_4 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_4 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_4 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_4.Rc = 1
														__slab_ptr_4.V0 = uint32(4250879068)
														__slab_ptr_4.V1 = __local_var_4_36
														__slab_ptr_4.V2 = __local_var_8_40
														__slab_ptr_4.V3 = __local_var_5_37
														return __slab_ptr_4
													}()
													__slab_ptr_6.V2 = __local_var_9_41
													__slab_ptr_6.V3 = func() *Constructor_Main_T {
														var __slab_ptr_5 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_5 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_5 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_5 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_5.Rc = 1
														__slab_ptr_5.V0 = uint32(4250879068)
														__slab_ptr_5.V1 = __local_var_6_38
														__slab_ptr_5.V2 = __local_var_10_42
														__slab_ptr_5.V3 = __local_var_7_39
														return __slab_ptr_5
													}()
													return __slab_ptr_6
												}
											}
											{
												var __t_and_44 bool = false
												if v3_3 != nil {
													var __t_tag_43 uint32 = (v3_3).V0
													_ = __t_tag_43
													__t_and_44 = (uint32(__t_tag_43) == 3558538316)
												}
												if __t_and_44 {
													{
														var __t_tag_49 *Constructor_Main_T = (v3_3).V1
														_ = __t_tag_49
														if __t_tag_49 != nil {
															{
																var __t_tag_54 uint32 = ((v3_3).V1).V0
																_ = __t_tag_54
																if uint32(__t_tag_54) == 3558538316 {
																	__local_var_4_55 := v1_1
																	_ = __local_var_4_55
																	__local_var_5_56 := ((v3_3).V1).V1
																	_ = __local_var_5_56
																	__local_var_6_57 := ((v3_3).V1).V3
																	_ = __local_var_6_57
																	__local_var_7_58 := (v3_3).V3
																	_ = __local_var_7_58
																	__local_var_8_59 := v2_2
																	_ = __local_var_8_59
																	__local_var_9_60 := ((v3_3).V1).V2
																	_ = __local_var_9_60
																	__local_var_10_61 := (v3_3).V2
																	_ = __local_var_10_61
																	var __slab_ptr_9 *Constructor_Main_T
																	if (__rslab.I0) < (len(__rslab.S0)) {
																		__slab_ptr_9 = &__rslab.S0[__rslab.I0]
																		__rslab.I0++
																	} else {
																		if (__rslab.C0) == (1) {
																			__slab_ptr_9 = new(Constructor_Main_T)
																			__rslab.C0 = 4
																		} else {
																			__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																			__slab_ptr_9 = &__rslab.S0[0]
																			__rslab.I0 = 1
																			if __rslab.C0 < 4096 {
																				__rslab.C0 <<= 1
																			}
																		}
																	}
																	__slab_ptr_9.Rc = 1
																	__slab_ptr_9.V0 = uint32(3558538316)
																	__slab_ptr_9.V1 = func() *Constructor_Main_T {
																		var __slab_ptr_7 *Constructor_Main_T
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_7 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_7 = new(Constructor_Main_T)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																				__slab_ptr_7 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_7.Rc = 1
																		__slab_ptr_7.V0 = uint32(4250879068)
																		__slab_ptr_7.V1 = __local_var_4_55
																		__slab_ptr_7.V2 = __local_var_8_59
																		__slab_ptr_7.V3 = __local_var_5_56
																		return __slab_ptr_7
																	}()
																	__slab_ptr_9.V2 = __local_var_9_60
																	__slab_ptr_9.V3 = func() *Constructor_Main_T {
																		var __slab_ptr_8 *Constructor_Main_T
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_8 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_8 = new(Constructor_Main_T)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																				__slab_ptr_8 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_8.Rc = 1
																		__slab_ptr_8.V0 = uint32(4250879068)
																		__slab_ptr_8.V1 = __local_var_6_57
																		__slab_ptr_8.V2 = __local_var_10_61
																		__slab_ptr_8.V3 = __local_var_7_58
																		return __slab_ptr_8
																	}()
																	return __slab_ptr_9
																}
															}
															{
																var __t_tag_62 *Constructor_Main_T = (v3_3).V3
																_ = __t_tag_62
																var __t_and_64 bool = false
																if __t_tag_62 != nil {
																	var __t_tag_63 uint32 = ((v3_3).V3).V0
																	_ = __t_tag_63
																	__t_and_64 = (uint32(__t_tag_63) == 3558538316)
																}
																if __t_and_64 {
																	__local_var_4_65 := v1_1
																	_ = __local_var_4_65
																	__local_var_5_66 := (v3_3).V1
																	_ = __local_var_5_66
																	__local_var_6_67 := ((v3_3).V3).V1
																	_ = __local_var_6_67
																	__local_var_7_68 := ((v3_3).V3).V3
																	_ = __local_var_7_68
																	__local_var_8_69 := v2_2
																	_ = __local_var_8_69
																	__local_var_9_70 := (v3_3).V2
																	_ = __local_var_9_70
																	__local_var_10_71 := ((v3_3).V3).V2
																	_ = __local_var_10_71
																	var __slab_ptr_12 *Constructor_Main_T
																	if (__rslab.I0) < (len(__rslab.S0)) {
																		__slab_ptr_12 = &__rslab.S0[__rslab.I0]
																		__rslab.I0++
																	} else {
																		if (__rslab.C0) == (1) {
																			__slab_ptr_12 = new(Constructor_Main_T)
																			__rslab.C0 = 4
																		} else {
																			__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																			__slab_ptr_12 = &__rslab.S0[0]
																			__rslab.I0 = 1
																			if __rslab.C0 < 4096 {
																				__rslab.C0 <<= 1
																			}
																		}
																	}
																	__slab_ptr_12.Rc = 1
																	__slab_ptr_12.V0 = uint32(3558538316)
																	__slab_ptr_12.V1 = func() *Constructor_Main_T {
																		var __slab_ptr_10 *Constructor_Main_T
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_10 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_10 = new(Constructor_Main_T)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																				__slab_ptr_10 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_10.Rc = 1
																		__slab_ptr_10.V0 = uint32(4250879068)
																		__slab_ptr_10.V1 = __local_var_4_65
																		__slab_ptr_10.V2 = __local_var_8_69
																		__slab_ptr_10.V3 = __local_var_5_66
																		return __slab_ptr_10
																	}()
																	__slab_ptr_12.V2 = __local_var_9_70
																	__slab_ptr_12.V3 = func() *Constructor_Main_T {
																		var __slab_ptr_11 *Constructor_Main_T
																		if (__rslab.I0) < (len(__rslab.S0)) {
																			__slab_ptr_11 = &__rslab.S0[__rslab.I0]
																			__rslab.I0++
																		} else {
																			if (__rslab.C0) == (1) {
																				__slab_ptr_11 = new(Constructor_Main_T)
																				__rslab.C0 = 4
																			} else {
																				__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																				__slab_ptr_11 = &__rslab.S0[0]
																				__rslab.I0 = 1
																				if __rslab.C0 < 4096 {
																					__rslab.C0 <<= 1
																				}
																			}
																		}
																		__slab_ptr_11.Rc = 1
																		__slab_ptr_11.V0 = uint32(4250879068)
																		__slab_ptr_11.V1 = __local_var_6_67
																		__slab_ptr_11.V2 = __local_var_10_71
																		__slab_ptr_11.V3 = __local_var_7_68
																		return __slab_ptr_11
																	}()
																	return __slab_ptr_12
																}
															}
															{
																__local_var_4_50 := v1_1
																_ = __local_var_4_50
																__local_var_5_51 := v3_3
																_ = __local_var_5_51
																__local_var_6_52 := v_0
																_ = __local_var_6_52
																__local_var_7_53 := v2_2
																_ = __local_var_7_53
																var __slab_ptr_13 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_13 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_13 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_13 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_13.Rc = 1
																__slab_ptr_13.V0 = __local_var_6_52
																__slab_ptr_13.V1 = __local_var_4_50
																__slab_ptr_13.V2 = __local_var_7_53
																__slab_ptr_13.V3 = __local_var_5_51
																return __slab_ptr_13
															}
														}
													}
													{
														var __t_tag_73 *Constructor_Main_T = (v3_3).V3
														_ = __t_tag_73
														var __t_and_75 bool = false
														if __t_tag_73 != nil {
															var __t_tag_74 uint32 = ((v3_3).V3).V0
															_ = __t_tag_74
															__t_and_75 = (uint32(__t_tag_74) == 3558538316)
														}
														if __t_and_75 {
															__local_var_4_76 := v1_1
															_ = __local_var_4_76
															__local_var_5_77 := (v3_3).V1
															_ = __local_var_5_77
															__local_var_6_78 := ((v3_3).V3).V1
															_ = __local_var_6_78
															__local_var_7_79 := ((v3_3).V3).V3
															_ = __local_var_7_79
															__local_var_8_80 := v2_2
															_ = __local_var_8_80
															__local_var_9_81 := (v3_3).V2
															_ = __local_var_9_81
															__local_var_10_82 := ((v3_3).V3).V2
															_ = __local_var_10_82
															var __slab_ptr_16 *Constructor_Main_T
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_16 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_16 = new(Constructor_Main_T)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																	__slab_ptr_16 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_16.Rc = 1
															__slab_ptr_16.V0 = uint32(3558538316)
															__slab_ptr_16.V1 = func() *Constructor_Main_T {
																var __slab_ptr_14 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_14 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_14 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_14 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_14.Rc = 1
																__slab_ptr_14.V0 = uint32(4250879068)
																__slab_ptr_14.V1 = __local_var_4_76
																__slab_ptr_14.V2 = __local_var_8_80
																__slab_ptr_14.V3 = __local_var_5_77
																return __slab_ptr_14
															}()
															__slab_ptr_16.V2 = __local_var_9_81
															__slab_ptr_16.V3 = func() *Constructor_Main_T {
																var __slab_ptr_15 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_15 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_15 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_15 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_15.Rc = 1
																__slab_ptr_15.V0 = uint32(4250879068)
																__slab_ptr_15.V1 = __local_var_6_78
																__slab_ptr_15.V2 = __local_var_10_82
																__slab_ptr_15.V3 = __local_var_7_79
																return __slab_ptr_15
															}()
															return __slab_ptr_16
														}
													}
													{
														__local_var_4_45 := v1_1
														_ = __local_var_4_45
														__local_var_5_46 := v3_3
														_ = __local_var_5_46
														__local_var_6_47 := v_0
														_ = __local_var_6_47
														__local_var_7_48 := v2_2
														_ = __local_var_7_48
														var __slab_ptr_17 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_17 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_17 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_17 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_17.Rc = 1
														__slab_ptr_17.V0 = __local_var_6_47
														__slab_ptr_17.V1 = __local_var_4_45
														__slab_ptr_17.V2 = __local_var_7_48
														__slab_ptr_17.V3 = __local_var_5_46
														return __slab_ptr_17
													}
												}
											}
											{
												__local_var_4_31 := v1_1
												_ = __local_var_4_31
												__local_var_5_32 := v3_3
												_ = __local_var_5_32
												__local_var_6_33 := v_0
												_ = __local_var_6_33
												__local_var_7_34 := v2_2
												_ = __local_var_7_34
												var __slab_ptr_18 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_18 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_18 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_18 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_18.Rc = 1
												__slab_ptr_18.V0 = __local_var_6_33
												__slab_ptr_18.V1 = __local_var_4_31
												__slab_ptr_18.V2 = __local_var_7_34
												__slab_ptr_18.V3 = __local_var_5_32
												return __slab_ptr_18
											}
										}
									}
									{
										var __t_and_86 bool = false
										if v3_3 != nil {
											var __t_tag_85 uint32 = (v3_3).V0
											_ = __t_tag_85
											__t_and_86 = (uint32(__t_tag_85) == 3558538316)
										}
										if __t_and_86 {
											{
												var __t_tag_91 *Constructor_Main_T = (v3_3).V1
												_ = __t_tag_91
												if __t_tag_91 != nil {
													{
														var __t_tag_96 uint32 = ((v3_3).V1).V0
														_ = __t_tag_96
														if uint32(__t_tag_96) == 3558538316 {
															__local_var_4_97 := v1_1
															_ = __local_var_4_97
															__local_var_5_98 := ((v3_3).V1).V1
															_ = __local_var_5_98
															__local_var_6_99 := ((v3_3).V1).V3
															_ = __local_var_6_99
															__local_var_7_100 := (v3_3).V3
															_ = __local_var_7_100
															__local_var_8_101 := v2_2
															_ = __local_var_8_101
															__local_var_9_102 := ((v3_3).V1).V2
															_ = __local_var_9_102
															__local_var_10_103 := (v3_3).V2
															_ = __local_var_10_103
															var __slab_ptr_21 *Constructor_Main_T
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_21 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_21 = new(Constructor_Main_T)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																	__slab_ptr_21 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_21.Rc = 1
															__slab_ptr_21.V0 = uint32(3558538316)
															__slab_ptr_21.V1 = func() *Constructor_Main_T {
																var __slab_ptr_19 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_19 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_19 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_19 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_19.Rc = 1
																__slab_ptr_19.V0 = uint32(4250879068)
																__slab_ptr_19.V1 = __local_var_4_97
																__slab_ptr_19.V2 = __local_var_8_101
																__slab_ptr_19.V3 = __local_var_5_98
																return __slab_ptr_19
															}()
															__slab_ptr_21.V2 = __local_var_9_102
															__slab_ptr_21.V3 = func() *Constructor_Main_T {
																var __slab_ptr_20 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_20 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_20 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_20 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_20.Rc = 1
																__slab_ptr_20.V0 = uint32(4250879068)
																__slab_ptr_20.V1 = __local_var_6_99
																__slab_ptr_20.V2 = __local_var_10_103
																__slab_ptr_20.V3 = __local_var_7_100
																return __slab_ptr_20
															}()
															return __slab_ptr_21
														}
													}
													{
														var __t_tag_104 *Constructor_Main_T = (v3_3).V3
														_ = __t_tag_104
														var __t_and_106 bool = false
														if __t_tag_104 != nil {
															var __t_tag_105 uint32 = ((v3_3).V3).V0
															_ = __t_tag_105
															__t_and_106 = (uint32(__t_tag_105) == 3558538316)
														}
														if __t_and_106 {
															__local_var_4_107 := v1_1
															_ = __local_var_4_107
															__local_var_5_108 := (v3_3).V1
															_ = __local_var_5_108
															__local_var_6_109 := ((v3_3).V3).V1
															_ = __local_var_6_109
															__local_var_7_110 := ((v3_3).V3).V3
															_ = __local_var_7_110
															__local_var_8_111 := v2_2
															_ = __local_var_8_111
															__local_var_9_112 := (v3_3).V2
															_ = __local_var_9_112
															__local_var_10_113 := ((v3_3).V3).V2
															_ = __local_var_10_113
															var __slab_ptr_24 *Constructor_Main_T
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_24 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_24 = new(Constructor_Main_T)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																	__slab_ptr_24 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_24.Rc = 1
															__slab_ptr_24.V0 = uint32(3558538316)
															__slab_ptr_24.V1 = func() *Constructor_Main_T {
																var __slab_ptr_22 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_22 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_22 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_22 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_22.Rc = 1
																__slab_ptr_22.V0 = uint32(4250879068)
																__slab_ptr_22.V1 = __local_var_4_107
																__slab_ptr_22.V2 = __local_var_8_111
																__slab_ptr_22.V3 = __local_var_5_108
																return __slab_ptr_22
															}()
															__slab_ptr_24.V2 = __local_var_9_112
															__slab_ptr_24.V3 = func() *Constructor_Main_T {
																var __slab_ptr_23 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_23 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_23 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_23 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_23.Rc = 1
																__slab_ptr_23.V0 = uint32(4250879068)
																__slab_ptr_23.V1 = __local_var_6_109
																__slab_ptr_23.V2 = __local_var_10_113
																__slab_ptr_23.V3 = __local_var_7_110
																return __slab_ptr_23
															}()
															return __slab_ptr_24
														}
													}
													{
														__local_var_4_92 := v1_1
														_ = __local_var_4_92
														__local_var_5_93 := v3_3
														_ = __local_var_5_93
														__local_var_6_94 := v_0
														_ = __local_var_6_94
														__local_var_7_95 := v2_2
														_ = __local_var_7_95
														var __slab_ptr_25 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_25 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_25 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_25 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_25.Rc = 1
														__slab_ptr_25.V0 = __local_var_6_94
														__slab_ptr_25.V1 = __local_var_4_92
														__slab_ptr_25.V2 = __local_var_7_95
														__slab_ptr_25.V3 = __local_var_5_93
														return __slab_ptr_25
													}
												}
											}
											{
												var __t_tag_115 *Constructor_Main_T = (v3_3).V3
												_ = __t_tag_115
												var __t_and_117 bool = false
												if __t_tag_115 != nil {
													var __t_tag_116 uint32 = ((v3_3).V3).V0
													_ = __t_tag_116
													__t_and_117 = (uint32(__t_tag_116) == 3558538316)
												}
												if __t_and_117 {
													__local_var_4_118 := v1_1
													_ = __local_var_4_118
													__local_var_5_119 := (v3_3).V1
													_ = __local_var_5_119
													__local_var_6_120 := ((v3_3).V3).V1
													_ = __local_var_6_120
													__local_var_7_121 := ((v3_3).V3).V3
													_ = __local_var_7_121
													__local_var_8_122 := v2_2
													_ = __local_var_8_122
													__local_var_9_123 := (v3_3).V2
													_ = __local_var_9_123
													__local_var_10_124 := ((v3_3).V3).V2
													_ = __local_var_10_124
													var __slab_ptr_28 *Constructor_Main_T
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_28 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_28 = new(Constructor_Main_T)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
															__slab_ptr_28 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_28.Rc = 1
													__slab_ptr_28.V0 = uint32(3558538316)
													__slab_ptr_28.V1 = func() *Constructor_Main_T {
														var __slab_ptr_26 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_26 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_26 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_26 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_26.Rc = 1
														__slab_ptr_26.V0 = uint32(4250879068)
														__slab_ptr_26.V1 = __local_var_4_118
														__slab_ptr_26.V2 = __local_var_8_122
														__slab_ptr_26.V3 = __local_var_5_119
														return __slab_ptr_26
													}()
													__slab_ptr_28.V2 = __local_var_9_123
													__slab_ptr_28.V3 = func() *Constructor_Main_T {
														var __slab_ptr_27 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_27 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_27 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_27 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_27.Rc = 1
														__slab_ptr_27.V0 = uint32(4250879068)
														__slab_ptr_27.V1 = __local_var_6_120
														__slab_ptr_27.V2 = __local_var_10_124
														__slab_ptr_27.V3 = __local_var_7_121
														return __slab_ptr_27
													}()
													return __slab_ptr_28
												}
											}
											{
												__local_var_4_87 := v1_1
												_ = __local_var_4_87
												__local_var_5_88 := v3_3
												_ = __local_var_5_88
												__local_var_6_89 := v_0
												_ = __local_var_6_89
												__local_var_7_90 := v2_2
												_ = __local_var_7_90
												var __slab_ptr_29 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_29 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_29 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_29 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_29.Rc = 1
												__slab_ptr_29.V0 = __local_var_6_89
												__slab_ptr_29.V1 = __local_var_4_87
												__slab_ptr_29.V2 = __local_var_7_90
												__slab_ptr_29.V3 = __local_var_5_88
												return __slab_ptr_29
											}
										}
									}
									{
										__local_var_4_18 := v1_1
										_ = __local_var_4_18
										__local_var_5_19 := v3_3
										_ = __local_var_5_19
										__local_var_6_20 := v_0
										_ = __local_var_6_20
										__local_var_7_21 := v2_2
										_ = __local_var_7_21
										var __slab_ptr_30 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_30 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_30 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_30 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_30.Rc = 1
										__slab_ptr_30.V0 = __local_var_6_20
										__slab_ptr_30.V1 = __local_var_4_18
										__slab_ptr_30.V2 = __local_var_7_21
										__slab_ptr_30.V3 = __local_var_5_19
										return __slab_ptr_30
									}
								}
							}
							{
								var __t_tag_127 *Constructor_Main_T = (v1_1).V3
								_ = __t_tag_127
								if __t_tag_127 != nil {
									{
										var __t_tag_132 uint32 = ((v1_1).V3).V0
										_ = __t_tag_132
										if uint32(__t_tag_132) == 3558538316 {
											__local_var_4_133 := (v1_1).V1
											_ = __local_var_4_133
											__local_var_5_134 := ((v1_1).V3).V1
											_ = __local_var_5_134
											__local_var_6_135 := ((v1_1).V3).V3
											_ = __local_var_6_135
											__local_var_7_136 := v3_3
											_ = __local_var_7_136
											__local_var_8_137 := (v1_1).V2
											_ = __local_var_8_137
											__local_var_9_138 := ((v1_1).V3).V2
											_ = __local_var_9_138
											__local_var_10_139 := v2_2
											_ = __local_var_10_139
											var __slab_ptr_33 *Constructor_Main_T
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_33 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_33 = new(Constructor_Main_T)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
													__slab_ptr_33 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_33.Rc = 1
											__slab_ptr_33.V0 = uint32(3558538316)
											__slab_ptr_33.V1 = func() *Constructor_Main_T {
												var __slab_ptr_31 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_31 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_31 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_31 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_31.Rc = 1
												__slab_ptr_31.V0 = uint32(4250879068)
												__slab_ptr_31.V1 = __local_var_4_133
												__slab_ptr_31.V2 = __local_var_8_137
												__slab_ptr_31.V3 = __local_var_5_134
												return __slab_ptr_31
											}()
											__slab_ptr_33.V2 = __local_var_9_138
											__slab_ptr_33.V3 = func() *Constructor_Main_T {
												var __slab_ptr_32 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_32 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_32 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_32 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_32.Rc = 1
												__slab_ptr_32.V0 = uint32(4250879068)
												__slab_ptr_32.V1 = __local_var_6_135
												__slab_ptr_32.V2 = __local_var_10_139
												__slab_ptr_32.V3 = __local_var_7_136
												return __slab_ptr_32
											}()
											return __slab_ptr_33
										}
									}
									{
										var __t_and_141 bool = false
										if v3_3 != nil {
											var __t_tag_140 uint32 = (v3_3).V0
											_ = __t_tag_140
											__t_and_141 = (uint32(__t_tag_140) == 3558538316)
										}
										if __t_and_141 {
											{
												var __t_tag_146 *Constructor_Main_T = (v3_3).V1
												_ = __t_tag_146
												if __t_tag_146 != nil {
													{
														var __t_tag_151 uint32 = ((v3_3).V1).V0
														_ = __t_tag_151
														if uint32(__t_tag_151) == 3558538316 {
															__local_var_4_152 := v1_1
															_ = __local_var_4_152
															__local_var_5_153 := ((v3_3).V1).V1
															_ = __local_var_5_153
															__local_var_6_154 := ((v3_3).V1).V3
															_ = __local_var_6_154
															__local_var_7_155 := (v3_3).V3
															_ = __local_var_7_155
															__local_var_8_156 := v2_2
															_ = __local_var_8_156
															__local_var_9_157 := ((v3_3).V1).V2
															_ = __local_var_9_157
															__local_var_10_158 := (v3_3).V2
															_ = __local_var_10_158
															var __slab_ptr_36 *Constructor_Main_T
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_36 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_36 = new(Constructor_Main_T)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																	__slab_ptr_36 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_36.Rc = 1
															__slab_ptr_36.V0 = uint32(3558538316)
															__slab_ptr_36.V1 = func() *Constructor_Main_T {
																var __slab_ptr_34 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_34 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_34 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_34 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_34.Rc = 1
																__slab_ptr_34.V0 = uint32(4250879068)
																__slab_ptr_34.V1 = __local_var_4_152
																__slab_ptr_34.V2 = __local_var_8_156
																__slab_ptr_34.V3 = __local_var_5_153
																return __slab_ptr_34
															}()
															__slab_ptr_36.V2 = __local_var_9_157
															__slab_ptr_36.V3 = func() *Constructor_Main_T {
																var __slab_ptr_35 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_35 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_35 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_35 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_35.Rc = 1
																__slab_ptr_35.V0 = uint32(4250879068)
																__slab_ptr_35.V1 = __local_var_6_154
																__slab_ptr_35.V2 = __local_var_10_158
																__slab_ptr_35.V3 = __local_var_7_155
																return __slab_ptr_35
															}()
															return __slab_ptr_36
														}
													}
													{
														var __t_tag_159 *Constructor_Main_T = (v3_3).V3
														_ = __t_tag_159
														var __t_and_161 bool = false
														if __t_tag_159 != nil {
															var __t_tag_160 uint32 = ((v3_3).V3).V0
															_ = __t_tag_160
															__t_and_161 = (uint32(__t_tag_160) == 3558538316)
														}
														if __t_and_161 {
															__local_var_4_162 := v1_1
															_ = __local_var_4_162
															__local_var_5_163 := (v3_3).V1
															_ = __local_var_5_163
															__local_var_6_164 := ((v3_3).V3).V1
															_ = __local_var_6_164
															__local_var_7_165 := ((v3_3).V3).V3
															_ = __local_var_7_165
															__local_var_8_166 := v2_2
															_ = __local_var_8_166
															__local_var_9_167 := (v3_3).V2
															_ = __local_var_9_167
															__local_var_10_168 := ((v3_3).V3).V2
															_ = __local_var_10_168
															var __slab_ptr_39 *Constructor_Main_T
															if (__rslab.I0) < (len(__rslab.S0)) {
																__slab_ptr_39 = &__rslab.S0[__rslab.I0]
																__rslab.I0++
															} else {
																if (__rslab.C0) == (1) {
																	__slab_ptr_39 = new(Constructor_Main_T)
																	__rslab.C0 = 4
																} else {
																	__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																	__slab_ptr_39 = &__rslab.S0[0]
																	__rslab.I0 = 1
																	if __rslab.C0 < 4096 {
																		__rslab.C0 <<= 1
																	}
																}
															}
															__slab_ptr_39.Rc = 1
															__slab_ptr_39.V0 = uint32(3558538316)
															__slab_ptr_39.V1 = func() *Constructor_Main_T {
																var __slab_ptr_37 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_37 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_37 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_37 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_37.Rc = 1
																__slab_ptr_37.V0 = uint32(4250879068)
																__slab_ptr_37.V1 = __local_var_4_162
																__slab_ptr_37.V2 = __local_var_8_166
																__slab_ptr_37.V3 = __local_var_5_163
																return __slab_ptr_37
															}()
															__slab_ptr_39.V2 = __local_var_9_167
															__slab_ptr_39.V3 = func() *Constructor_Main_T {
																var __slab_ptr_38 *Constructor_Main_T
																if (__rslab.I0) < (len(__rslab.S0)) {
																	__slab_ptr_38 = &__rslab.S0[__rslab.I0]
																	__rslab.I0++
																} else {
																	if (__rslab.C0) == (1) {
																		__slab_ptr_38 = new(Constructor_Main_T)
																		__rslab.C0 = 4
																	} else {
																		__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																		__slab_ptr_38 = &__rslab.S0[0]
																		__rslab.I0 = 1
																		if __rslab.C0 < 4096 {
																			__rslab.C0 <<= 1
																		}
																	}
																}
																__slab_ptr_38.Rc = 1
																__slab_ptr_38.V0 = uint32(4250879068)
																__slab_ptr_38.V1 = __local_var_6_164
																__slab_ptr_38.V2 = __local_var_10_168
																__slab_ptr_38.V3 = __local_var_7_165
																return __slab_ptr_38
															}()
															return __slab_ptr_39
														}
													}
													{
														__local_var_4_147 := v1_1
														_ = __local_var_4_147
														__local_var_5_148 := v3_3
														_ = __local_var_5_148
														__local_var_6_149 := v_0
														_ = __local_var_6_149
														__local_var_7_150 := v2_2
														_ = __local_var_7_150
														var __slab_ptr_40 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_40 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_40 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_40 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_40.Rc = 1
														__slab_ptr_40.V0 = __local_var_6_149
														__slab_ptr_40.V1 = __local_var_4_147
														__slab_ptr_40.V2 = __local_var_7_150
														__slab_ptr_40.V3 = __local_var_5_148
														return __slab_ptr_40
													}
												}
											}
											{
												var __t_tag_170 *Constructor_Main_T = (v3_3).V3
												_ = __t_tag_170
												var __t_and_172 bool = false
												if __t_tag_170 != nil {
													var __t_tag_171 uint32 = ((v3_3).V3).V0
													_ = __t_tag_171
													__t_and_172 = (uint32(__t_tag_171) == 3558538316)
												}
												if __t_and_172 {
													__local_var_4_173 := v1_1
													_ = __local_var_4_173
													__local_var_5_174 := (v3_3).V1
													_ = __local_var_5_174
													__local_var_6_175 := ((v3_3).V3).V1
													_ = __local_var_6_175
													__local_var_7_176 := ((v3_3).V3).V3
													_ = __local_var_7_176
													__local_var_8_177 := v2_2
													_ = __local_var_8_177
													__local_var_9_178 := (v3_3).V2
													_ = __local_var_9_178
													__local_var_10_179 := ((v3_3).V3).V2
													_ = __local_var_10_179
													var __slab_ptr_43 *Constructor_Main_T
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_43 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_43 = new(Constructor_Main_T)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
															__slab_ptr_43 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_43.Rc = 1
													__slab_ptr_43.V0 = uint32(3558538316)
													__slab_ptr_43.V1 = func() *Constructor_Main_T {
														var __slab_ptr_41 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_41 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_41 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_41 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_41.Rc = 1
														__slab_ptr_41.V0 = uint32(4250879068)
														__slab_ptr_41.V1 = __local_var_4_173
														__slab_ptr_41.V2 = __local_var_8_177
														__slab_ptr_41.V3 = __local_var_5_174
														return __slab_ptr_41
													}()
													__slab_ptr_43.V2 = __local_var_9_178
													__slab_ptr_43.V3 = func() *Constructor_Main_T {
														var __slab_ptr_42 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_42 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_42 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_42 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_42.Rc = 1
														__slab_ptr_42.V0 = uint32(4250879068)
														__slab_ptr_42.V1 = __local_var_6_175
														__slab_ptr_42.V2 = __local_var_10_179
														__slab_ptr_42.V3 = __local_var_7_176
														return __slab_ptr_42
													}()
													return __slab_ptr_43
												}
											}
											{
												__local_var_4_142 := v1_1
												_ = __local_var_4_142
												__local_var_5_143 := v3_3
												_ = __local_var_5_143
												__local_var_6_144 := v_0
												_ = __local_var_6_144
												__local_var_7_145 := v2_2
												_ = __local_var_7_145
												var __slab_ptr_44 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_44 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_44 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_44 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_44.Rc = 1
												__slab_ptr_44.V0 = __local_var_6_144
												__slab_ptr_44.V1 = __local_var_4_142
												__slab_ptr_44.V2 = __local_var_7_145
												__slab_ptr_44.V3 = __local_var_5_143
												return __slab_ptr_44
											}
										}
									}
									{
										__local_var_4_128 := v1_1
										_ = __local_var_4_128
										__local_var_5_129 := v3_3
										_ = __local_var_5_129
										__local_var_6_130 := v_0
										_ = __local_var_6_130
										__local_var_7_131 := v2_2
										_ = __local_var_7_131
										var __slab_ptr_45 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_45 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_45 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_45 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_45.Rc = 1
										__slab_ptr_45.V0 = __local_var_6_130
										__slab_ptr_45.V1 = __local_var_4_128
										__slab_ptr_45.V2 = __local_var_7_131
										__slab_ptr_45.V3 = __local_var_5_129
										return __slab_ptr_45
									}
								}
							}
							{
								var __t_and_183 bool = false
								if v3_3 != nil {
									var __t_tag_182 uint32 = (v3_3).V0
									_ = __t_tag_182
									__t_and_183 = (uint32(__t_tag_182) == 3558538316)
								}
								if __t_and_183 {
									{
										var __t_tag_188 *Constructor_Main_T = (v3_3).V1
										_ = __t_tag_188
										if __t_tag_188 != nil {
											{
												var __t_tag_193 uint32 = ((v3_3).V1).V0
												_ = __t_tag_193
												if uint32(__t_tag_193) == 3558538316 {
													__local_var_4_194 := v1_1
													_ = __local_var_4_194
													__local_var_5_195 := ((v3_3).V1).V1
													_ = __local_var_5_195
													__local_var_6_196 := ((v3_3).V1).V3
													_ = __local_var_6_196
													__local_var_7_197 := (v3_3).V3
													_ = __local_var_7_197
													__local_var_8_198 := v2_2
													_ = __local_var_8_198
													__local_var_9_199 := ((v3_3).V1).V2
													_ = __local_var_9_199
													__local_var_10_200 := (v3_3).V2
													_ = __local_var_10_200
													var __slab_ptr_48 *Constructor_Main_T
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_48 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_48 = new(Constructor_Main_T)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
															__slab_ptr_48 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_48.Rc = 1
													__slab_ptr_48.V0 = uint32(3558538316)
													__slab_ptr_48.V1 = func() *Constructor_Main_T {
														var __slab_ptr_46 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_46 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_46 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_46 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_46.Rc = 1
														__slab_ptr_46.V0 = uint32(4250879068)
														__slab_ptr_46.V1 = __local_var_4_194
														__slab_ptr_46.V2 = __local_var_8_198
														__slab_ptr_46.V3 = __local_var_5_195
														return __slab_ptr_46
													}()
													__slab_ptr_48.V2 = __local_var_9_199
													__slab_ptr_48.V3 = func() *Constructor_Main_T {
														var __slab_ptr_47 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_47 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_47 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_47 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_47.Rc = 1
														__slab_ptr_47.V0 = uint32(4250879068)
														__slab_ptr_47.V1 = __local_var_6_196
														__slab_ptr_47.V2 = __local_var_10_200
														__slab_ptr_47.V3 = __local_var_7_197
														return __slab_ptr_47
													}()
													return __slab_ptr_48
												}
											}
											{
												var __t_tag_201 *Constructor_Main_T = (v3_3).V3
												_ = __t_tag_201
												var __t_and_203 bool = false
												if __t_tag_201 != nil {
													var __t_tag_202 uint32 = ((v3_3).V3).V0
													_ = __t_tag_202
													__t_and_203 = (uint32(__t_tag_202) == 3558538316)
												}
												if __t_and_203 {
													__local_var_4_204 := v1_1
													_ = __local_var_4_204
													__local_var_5_205 := (v3_3).V1
													_ = __local_var_5_205
													__local_var_6_206 := ((v3_3).V3).V1
													_ = __local_var_6_206
													__local_var_7_207 := ((v3_3).V3).V3
													_ = __local_var_7_207
													__local_var_8_208 := v2_2
													_ = __local_var_8_208
													__local_var_9_209 := (v3_3).V2
													_ = __local_var_9_209
													__local_var_10_210 := ((v3_3).V3).V2
													_ = __local_var_10_210
													var __slab_ptr_51 *Constructor_Main_T
													if (__rslab.I0) < (len(__rslab.S0)) {
														__slab_ptr_51 = &__rslab.S0[__rslab.I0]
														__rslab.I0++
													} else {
														if (__rslab.C0) == (1) {
															__slab_ptr_51 = new(Constructor_Main_T)
															__rslab.C0 = 4
														} else {
															__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
															__slab_ptr_51 = &__rslab.S0[0]
															__rslab.I0 = 1
															if __rslab.C0 < 4096 {
																__rslab.C0 <<= 1
															}
														}
													}
													__slab_ptr_51.Rc = 1
													__slab_ptr_51.V0 = uint32(3558538316)
													__slab_ptr_51.V1 = func() *Constructor_Main_T {
														var __slab_ptr_49 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_49 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_49 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_49 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_49.Rc = 1
														__slab_ptr_49.V0 = uint32(4250879068)
														__slab_ptr_49.V1 = __local_var_4_204
														__slab_ptr_49.V2 = __local_var_8_208
														__slab_ptr_49.V3 = __local_var_5_205
														return __slab_ptr_49
													}()
													__slab_ptr_51.V2 = __local_var_9_209
													__slab_ptr_51.V3 = func() *Constructor_Main_T {
														var __slab_ptr_50 *Constructor_Main_T
														if (__rslab.I0) < (len(__rslab.S0)) {
															__slab_ptr_50 = &__rslab.S0[__rslab.I0]
															__rslab.I0++
														} else {
															if (__rslab.C0) == (1) {
																__slab_ptr_50 = new(Constructor_Main_T)
																__rslab.C0 = 4
															} else {
																__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
																__slab_ptr_50 = &__rslab.S0[0]
																__rslab.I0 = 1
																if __rslab.C0 < 4096 {
																	__rslab.C0 <<= 1
																}
															}
														}
														__slab_ptr_50.Rc = 1
														__slab_ptr_50.V0 = uint32(4250879068)
														__slab_ptr_50.V1 = __local_var_6_206
														__slab_ptr_50.V2 = __local_var_10_210
														__slab_ptr_50.V3 = __local_var_7_207
														return __slab_ptr_50
													}()
													return __slab_ptr_51
												}
											}
											{
												__local_var_4_189 := v1_1
												_ = __local_var_4_189
												__local_var_5_190 := v3_3
												_ = __local_var_5_190
												__local_var_6_191 := v_0
												_ = __local_var_6_191
												__local_var_7_192 := v2_2
												_ = __local_var_7_192
												var __slab_ptr_52 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_52 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_52 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_52 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_52.Rc = 1
												__slab_ptr_52.V0 = __local_var_6_191
												__slab_ptr_52.V1 = __local_var_4_189
												__slab_ptr_52.V2 = __local_var_7_192
												__slab_ptr_52.V3 = __local_var_5_190
												return __slab_ptr_52
											}
										}
									}
									{
										var __t_tag_212 *Constructor_Main_T = (v3_3).V3
										_ = __t_tag_212
										var __t_and_214 bool = false
										if __t_tag_212 != nil {
											var __t_tag_213 uint32 = ((v3_3).V3).V0
											_ = __t_tag_213
											__t_and_214 = (uint32(__t_tag_213) == 3558538316)
										}
										if __t_and_214 {
											__local_var_4_215 := v1_1
											_ = __local_var_4_215
											__local_var_5_216 := (v3_3).V1
											_ = __local_var_5_216
											__local_var_6_217 := ((v3_3).V3).V1
											_ = __local_var_6_217
											__local_var_7_218 := ((v3_3).V3).V3
											_ = __local_var_7_218
											__local_var_8_219 := v2_2
											_ = __local_var_8_219
											__local_var_9_220 := (v3_3).V2
											_ = __local_var_9_220
											__local_var_10_221 := ((v3_3).V3).V2
											_ = __local_var_10_221
											var __slab_ptr_55 *Constructor_Main_T
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_55 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_55 = new(Constructor_Main_T)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
													__slab_ptr_55 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_55.Rc = 1
											__slab_ptr_55.V0 = uint32(3558538316)
											__slab_ptr_55.V1 = func() *Constructor_Main_T {
												var __slab_ptr_53 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_53 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_53 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_53 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_53.Rc = 1
												__slab_ptr_53.V0 = uint32(4250879068)
												__slab_ptr_53.V1 = __local_var_4_215
												__slab_ptr_53.V2 = __local_var_8_219
												__slab_ptr_53.V3 = __local_var_5_216
												return __slab_ptr_53
											}()
											__slab_ptr_55.V2 = __local_var_9_220
											__slab_ptr_55.V3 = func() *Constructor_Main_T {
												var __slab_ptr_54 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_54 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_54 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_54 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_54.Rc = 1
												__slab_ptr_54.V0 = uint32(4250879068)
												__slab_ptr_54.V1 = __local_var_6_217
												__slab_ptr_54.V2 = __local_var_10_221
												__slab_ptr_54.V3 = __local_var_7_218
												return __slab_ptr_54
											}()
											return __slab_ptr_55
										}
									}
									{
										__local_var_4_184 := v1_1
										_ = __local_var_4_184
										__local_var_5_185 := v3_3
										_ = __local_var_5_185
										__local_var_6_186 := v_0
										_ = __local_var_6_186
										__local_var_7_187 := v2_2
										_ = __local_var_7_187
										var __slab_ptr_56 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_56 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_56 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_56 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_56.Rc = 1
										__slab_ptr_56.V0 = __local_var_6_186
										__slab_ptr_56.V1 = __local_var_4_184
										__slab_ptr_56.V2 = __local_var_7_187
										__slab_ptr_56.V3 = __local_var_5_185
										return __slab_ptr_56
									}
								}
							}
							{
								__local_var_4_13 := v1_1
								_ = __local_var_4_13
								__local_var_5_14 := v3_3
								_ = __local_var_5_14
								__local_var_6_15 := v_0
								_ = __local_var_6_15
								__local_var_7_16 := v2_2
								_ = __local_var_7_16
								var __slab_ptr_57 *Constructor_Main_T
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_57 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_57 = new(Constructor_Main_T)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
										__slab_ptr_57 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_57.Rc = 1
								__slab_ptr_57.V0 = __local_var_6_15
								__slab_ptr_57.V1 = __local_var_4_13
								__slab_ptr_57.V2 = __local_var_7_16
								__slab_ptr_57.V3 = __local_var_5_14
								return __slab_ptr_57
							}
						}
					}
					{
						var __t_and_225 bool = false
						if v3_3 != nil {
							var __t_tag_224 uint32 = (v3_3).V0
							_ = __t_tag_224
							__t_and_225 = (uint32(__t_tag_224) == 3558538316)
						}
						if __t_and_225 {
							{
								var __t_tag_230 *Constructor_Main_T = (v3_3).V1
								_ = __t_tag_230
								if __t_tag_230 != nil {
									{
										var __t_tag_235 uint32 = ((v3_3).V1).V0
										_ = __t_tag_235
										if uint32(__t_tag_235) == 3558538316 {
											__local_var_4_236 := v1_1
											_ = __local_var_4_236
											__local_var_5_237 := ((v3_3).V1).V1
											_ = __local_var_5_237
											__local_var_6_238 := ((v3_3).V1).V3
											_ = __local_var_6_238
											__local_var_7_239 := (v3_3).V3
											_ = __local_var_7_239
											__local_var_8_240 := v2_2
											_ = __local_var_8_240
											__local_var_9_241 := ((v3_3).V1).V2
											_ = __local_var_9_241
											__local_var_10_242 := (v3_3).V2
											_ = __local_var_10_242
											var __slab_ptr_60 *Constructor_Main_T
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_60 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_60 = new(Constructor_Main_T)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
													__slab_ptr_60 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_60.Rc = 1
											__slab_ptr_60.V0 = uint32(3558538316)
											__slab_ptr_60.V1 = func() *Constructor_Main_T {
												var __slab_ptr_58 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_58 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_58 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_58 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_58.Rc = 1
												__slab_ptr_58.V0 = uint32(4250879068)
												__slab_ptr_58.V1 = __local_var_4_236
												__slab_ptr_58.V2 = __local_var_8_240
												__slab_ptr_58.V3 = __local_var_5_237
												return __slab_ptr_58
											}()
											__slab_ptr_60.V2 = __local_var_9_241
											__slab_ptr_60.V3 = func() *Constructor_Main_T {
												var __slab_ptr_59 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_59 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_59 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_59 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_59.Rc = 1
												__slab_ptr_59.V0 = uint32(4250879068)
												__slab_ptr_59.V1 = __local_var_6_238
												__slab_ptr_59.V2 = __local_var_10_242
												__slab_ptr_59.V3 = __local_var_7_239
												return __slab_ptr_59
											}()
											return __slab_ptr_60
										}
									}
									{
										var __t_tag_243 *Constructor_Main_T = (v3_3).V3
										_ = __t_tag_243
										var __t_and_245 bool = false
										if __t_tag_243 != nil {
											var __t_tag_244 uint32 = ((v3_3).V3).V0
											_ = __t_tag_244
											__t_and_245 = (uint32(__t_tag_244) == 3558538316)
										}
										if __t_and_245 {
											__local_var_4_246 := v1_1
											_ = __local_var_4_246
											__local_var_5_247 := (v3_3).V1
											_ = __local_var_5_247
											__local_var_6_248 := ((v3_3).V3).V1
											_ = __local_var_6_248
											__local_var_7_249 := ((v3_3).V3).V3
											_ = __local_var_7_249
											__local_var_8_250 := v2_2
											_ = __local_var_8_250
											__local_var_9_251 := (v3_3).V2
											_ = __local_var_9_251
											__local_var_10_252 := ((v3_3).V3).V2
											_ = __local_var_10_252
											var __slab_ptr_63 *Constructor_Main_T
											if (__rslab.I0) < (len(__rslab.S0)) {
												__slab_ptr_63 = &__rslab.S0[__rslab.I0]
												__rslab.I0++
											} else {
												if (__rslab.C0) == (1) {
													__slab_ptr_63 = new(Constructor_Main_T)
													__rslab.C0 = 4
												} else {
													__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
													__slab_ptr_63 = &__rslab.S0[0]
													__rslab.I0 = 1
													if __rslab.C0 < 4096 {
														__rslab.C0 <<= 1
													}
												}
											}
											__slab_ptr_63.Rc = 1
											__slab_ptr_63.V0 = uint32(3558538316)
											__slab_ptr_63.V1 = func() *Constructor_Main_T {
												var __slab_ptr_61 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_61 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_61 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_61 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_61.Rc = 1
												__slab_ptr_61.V0 = uint32(4250879068)
												__slab_ptr_61.V1 = __local_var_4_246
												__slab_ptr_61.V2 = __local_var_8_250
												__slab_ptr_61.V3 = __local_var_5_247
												return __slab_ptr_61
											}()
											__slab_ptr_63.V2 = __local_var_9_251
											__slab_ptr_63.V3 = func() *Constructor_Main_T {
												var __slab_ptr_62 *Constructor_Main_T
												if (__rslab.I0) < (len(__rslab.S0)) {
													__slab_ptr_62 = &__rslab.S0[__rslab.I0]
													__rslab.I0++
												} else {
													if (__rslab.C0) == (1) {
														__slab_ptr_62 = new(Constructor_Main_T)
														__rslab.C0 = 4
													} else {
														__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
														__slab_ptr_62 = &__rslab.S0[0]
														__rslab.I0 = 1
														if __rslab.C0 < 4096 {
															__rslab.C0 <<= 1
														}
													}
												}
												__slab_ptr_62.Rc = 1
												__slab_ptr_62.V0 = uint32(4250879068)
												__slab_ptr_62.V1 = __local_var_6_248
												__slab_ptr_62.V2 = __local_var_10_252
												__slab_ptr_62.V3 = __local_var_7_249
												return __slab_ptr_62
											}()
											return __slab_ptr_63
										}
									}
									{
										__local_var_4_231 := v1_1
										_ = __local_var_4_231
										__local_var_5_232 := v3_3
										_ = __local_var_5_232
										__local_var_6_233 := v_0
										_ = __local_var_6_233
										__local_var_7_234 := v2_2
										_ = __local_var_7_234
										var __slab_ptr_64 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_64 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_64 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_64 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_64.Rc = 1
										__slab_ptr_64.V0 = __local_var_6_233
										__slab_ptr_64.V1 = __local_var_4_231
										__slab_ptr_64.V2 = __local_var_7_234
										__slab_ptr_64.V3 = __local_var_5_232
										return __slab_ptr_64
									}
								}
							}
							{
								var __t_tag_254 *Constructor_Main_T = (v3_3).V3
								_ = __t_tag_254
								var __t_and_256 bool = false
								if __t_tag_254 != nil {
									var __t_tag_255 uint32 = ((v3_3).V3).V0
									_ = __t_tag_255
									__t_and_256 = (uint32(__t_tag_255) == 3558538316)
								}
								if __t_and_256 {
									__local_var_4_257 := v1_1
									_ = __local_var_4_257
									__local_var_5_258 := (v3_3).V1
									_ = __local_var_5_258
									__local_var_6_259 := ((v3_3).V3).V1
									_ = __local_var_6_259
									__local_var_7_260 := ((v3_3).V3).V3
									_ = __local_var_7_260
									__local_var_8_261 := v2_2
									_ = __local_var_8_261
									__local_var_9_262 := (v3_3).V2
									_ = __local_var_9_262
									__local_var_10_263 := ((v3_3).V3).V2
									_ = __local_var_10_263
									var __slab_ptr_67 *Constructor_Main_T
									if (__rslab.I0) < (len(__rslab.S0)) {
										__slab_ptr_67 = &__rslab.S0[__rslab.I0]
										__rslab.I0++
									} else {
										if (__rslab.C0) == (1) {
											__slab_ptr_67 = new(Constructor_Main_T)
											__rslab.C0 = 4
										} else {
											__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
											__slab_ptr_67 = &__rslab.S0[0]
											__rslab.I0 = 1
											if __rslab.C0 < 4096 {
												__rslab.C0 <<= 1
											}
										}
									}
									__slab_ptr_67.Rc = 1
									__slab_ptr_67.V0 = uint32(3558538316)
									__slab_ptr_67.V1 = func() *Constructor_Main_T {
										var __slab_ptr_65 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_65 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_65 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_65 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_65.Rc = 1
										__slab_ptr_65.V0 = uint32(4250879068)
										__slab_ptr_65.V1 = __local_var_4_257
										__slab_ptr_65.V2 = __local_var_8_261
										__slab_ptr_65.V3 = __local_var_5_258
										return __slab_ptr_65
									}()
									__slab_ptr_67.V2 = __local_var_9_262
									__slab_ptr_67.V3 = func() *Constructor_Main_T {
										var __slab_ptr_66 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_66 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_66 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_66 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_66.Rc = 1
										__slab_ptr_66.V0 = uint32(4250879068)
										__slab_ptr_66.V1 = __local_var_6_259
										__slab_ptr_66.V2 = __local_var_10_263
										__slab_ptr_66.V3 = __local_var_7_260
										return __slab_ptr_66
									}()
									return __slab_ptr_67
								}
							}
							{
								__local_var_4_226 := v1_1
								_ = __local_var_4_226
								__local_var_5_227 := v3_3
								_ = __local_var_5_227
								__local_var_6_228 := v_0
								_ = __local_var_6_228
								__local_var_7_229 := v2_2
								_ = __local_var_7_229
								var __slab_ptr_68 *Constructor_Main_T
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_68 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_68 = new(Constructor_Main_T)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
										__slab_ptr_68 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_68.Rc = 1
								__slab_ptr_68.V0 = __local_var_6_228
								__slab_ptr_68.V1 = __local_var_4_226
								__slab_ptr_68.V2 = __local_var_7_229
								__slab_ptr_68.V3 = __local_var_5_227
								return __slab_ptr_68
							}
						}
					}
					{
						__local_var_4_8 := v1_1
						_ = __local_var_4_8
						__local_var_5_9 := v3_3
						_ = __local_var_5_9
						__local_var_6_10 := v_0
						_ = __local_var_6_10
						__local_var_7_11 := v2_2
						_ = __local_var_7_11
						var __slab_ptr_69 *Constructor_Main_T
						if (__rslab.I0) < (len(__rslab.S0)) {
							__slab_ptr_69 = &__rslab.S0[__rslab.I0]
							__rslab.I0++
						} else {
							if (__rslab.C0) == (1) {
								__slab_ptr_69 = new(Constructor_Main_T)
								__rslab.C0 = 4
							} else {
								__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
								__slab_ptr_69 = &__rslab.S0[0]
								__rslab.I0 = 1
								if __rslab.C0 < 4096 {
									__rslab.C0 <<= 1
								}
							}
						}
						__slab_ptr_69.Rc = 1
						__slab_ptr_69.V0 = __local_var_6_10
						__slab_ptr_69.V1 = __local_var_4_8
						__slab_ptr_69.V2 = __local_var_7_11
						__slab_ptr_69.V3 = __local_var_5_9
						return __slab_ptr_69
					}
				}
			}
			{
				var __t_and_267 bool = false
				if v3_3 != nil {
					var __t_tag_266 uint32 = (v3_3).V0
					_ = __t_tag_266
					__t_and_267 = (uint32(__t_tag_266) == 3558538316)
				}
				if __t_and_267 {
					{
						var __t_tag_272 *Constructor_Main_T = (v3_3).V1
						_ = __t_tag_272
						if __t_tag_272 != nil {
							{
								var __t_tag_277 uint32 = ((v3_3).V1).V0
								_ = __t_tag_277
								if uint32(__t_tag_277) == 3558538316 {
									__local_var_4_278 := v1_1
									_ = __local_var_4_278
									__local_var_5_279 := ((v3_3).V1).V1
									_ = __local_var_5_279
									__local_var_6_280 := ((v3_3).V1).V3
									_ = __local_var_6_280
									__local_var_7_281 := (v3_3).V3
									_ = __local_var_7_281
									__local_var_8_282 := v2_2
									_ = __local_var_8_282
									__local_var_9_283 := ((v3_3).V1).V2
									_ = __local_var_9_283
									__local_var_10_284 := (v3_3).V2
									_ = __local_var_10_284
									var __slab_ptr_72 *Constructor_Main_T
									if (__rslab.I0) < (len(__rslab.S0)) {
										__slab_ptr_72 = &__rslab.S0[__rslab.I0]
										__rslab.I0++
									} else {
										if (__rslab.C0) == (1) {
											__slab_ptr_72 = new(Constructor_Main_T)
											__rslab.C0 = 4
										} else {
											__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
											__slab_ptr_72 = &__rslab.S0[0]
											__rslab.I0 = 1
											if __rslab.C0 < 4096 {
												__rslab.C0 <<= 1
											}
										}
									}
									__slab_ptr_72.Rc = 1
									__slab_ptr_72.V0 = uint32(3558538316)
									__slab_ptr_72.V1 = func() *Constructor_Main_T {
										var __slab_ptr_70 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_70 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_70 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_70 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_70.Rc = 1
										__slab_ptr_70.V0 = uint32(4250879068)
										__slab_ptr_70.V1 = __local_var_4_278
										__slab_ptr_70.V2 = __local_var_8_282
										__slab_ptr_70.V3 = __local_var_5_279
										return __slab_ptr_70
									}()
									__slab_ptr_72.V2 = __local_var_9_283
									__slab_ptr_72.V3 = func() *Constructor_Main_T {
										var __slab_ptr_71 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_71 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_71 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_71 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_71.Rc = 1
										__slab_ptr_71.V0 = uint32(4250879068)
										__slab_ptr_71.V1 = __local_var_6_280
										__slab_ptr_71.V2 = __local_var_10_284
										__slab_ptr_71.V3 = __local_var_7_281
										return __slab_ptr_71
									}()
									return __slab_ptr_72
								}
							}
							{
								var __t_tag_285 *Constructor_Main_T = (v3_3).V3
								_ = __t_tag_285
								var __t_and_287 bool = false
								if __t_tag_285 != nil {
									var __t_tag_286 uint32 = ((v3_3).V3).V0
									_ = __t_tag_286
									__t_and_287 = (uint32(__t_tag_286) == 3558538316)
								}
								if __t_and_287 {
									__local_var_4_288 := v1_1
									_ = __local_var_4_288
									__local_var_5_289 := (v3_3).V1
									_ = __local_var_5_289
									__local_var_6_290 := ((v3_3).V3).V1
									_ = __local_var_6_290
									__local_var_7_291 := ((v3_3).V3).V3
									_ = __local_var_7_291
									__local_var_8_292 := v2_2
									_ = __local_var_8_292
									__local_var_9_293 := (v3_3).V2
									_ = __local_var_9_293
									__local_var_10_294 := ((v3_3).V3).V2
									_ = __local_var_10_294
									var __slab_ptr_75 *Constructor_Main_T
									if (__rslab.I0) < (len(__rslab.S0)) {
										__slab_ptr_75 = &__rslab.S0[__rslab.I0]
										__rslab.I0++
									} else {
										if (__rslab.C0) == (1) {
											__slab_ptr_75 = new(Constructor_Main_T)
											__rslab.C0 = 4
										} else {
											__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
											__slab_ptr_75 = &__rslab.S0[0]
											__rslab.I0 = 1
											if __rslab.C0 < 4096 {
												__rslab.C0 <<= 1
											}
										}
									}
									__slab_ptr_75.Rc = 1
									__slab_ptr_75.V0 = uint32(3558538316)
									__slab_ptr_75.V1 = func() *Constructor_Main_T {
										var __slab_ptr_73 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_73 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_73 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_73 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_73.Rc = 1
										__slab_ptr_73.V0 = uint32(4250879068)
										__slab_ptr_73.V1 = __local_var_4_288
										__slab_ptr_73.V2 = __local_var_8_292
										__slab_ptr_73.V3 = __local_var_5_289
										return __slab_ptr_73
									}()
									__slab_ptr_75.V2 = __local_var_9_293
									__slab_ptr_75.V3 = func() *Constructor_Main_T {
										var __slab_ptr_74 *Constructor_Main_T
										if (__rslab.I0) < (len(__rslab.S0)) {
											__slab_ptr_74 = &__rslab.S0[__rslab.I0]
											__rslab.I0++
										} else {
											if (__rslab.C0) == (1) {
												__slab_ptr_74 = new(Constructor_Main_T)
												__rslab.C0 = 4
											} else {
												__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
												__slab_ptr_74 = &__rslab.S0[0]
												__rslab.I0 = 1
												if __rslab.C0 < 4096 {
													__rslab.C0 <<= 1
												}
											}
										}
										__slab_ptr_74.Rc = 1
										__slab_ptr_74.V0 = uint32(4250879068)
										__slab_ptr_74.V1 = __local_var_6_290
										__slab_ptr_74.V2 = __local_var_10_294
										__slab_ptr_74.V3 = __local_var_7_291
										return __slab_ptr_74
									}()
									return __slab_ptr_75
								}
							}
							{
								__local_var_4_273 := v1_1
								_ = __local_var_4_273
								__local_var_5_274 := v3_3
								_ = __local_var_5_274
								__local_var_6_275 := v_0
								_ = __local_var_6_275
								__local_var_7_276 := v2_2
								_ = __local_var_7_276
								var __slab_ptr_76 *Constructor_Main_T
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_76 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_76 = new(Constructor_Main_T)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
										__slab_ptr_76 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_76.Rc = 1
								__slab_ptr_76.V0 = __local_var_6_275
								__slab_ptr_76.V1 = __local_var_4_273
								__slab_ptr_76.V2 = __local_var_7_276
								__slab_ptr_76.V3 = __local_var_5_274
								return __slab_ptr_76
							}
						}
					}
					{
						var __t_tag_296 *Constructor_Main_T = (v3_3).V3
						_ = __t_tag_296
						var __t_and_298 bool = false
						if __t_tag_296 != nil {
							var __t_tag_297 uint32 = ((v3_3).V3).V0
							_ = __t_tag_297
							__t_and_298 = (uint32(__t_tag_297) == 3558538316)
						}
						if __t_and_298 {
							__local_var_4_299 := v1_1
							_ = __local_var_4_299
							__local_var_5_300 := (v3_3).V1
							_ = __local_var_5_300
							__local_var_6_301 := ((v3_3).V3).V1
							_ = __local_var_6_301
							__local_var_7_302 := ((v3_3).V3).V3
							_ = __local_var_7_302
							__local_var_8_303 := v2_2
							_ = __local_var_8_303
							__local_var_9_304 := (v3_3).V2
							_ = __local_var_9_304
							__local_var_10_305 := ((v3_3).V3).V2
							_ = __local_var_10_305
							var __slab_ptr_79 *Constructor_Main_T
							if (__rslab.I0) < (len(__rslab.S0)) {
								__slab_ptr_79 = &__rslab.S0[__rslab.I0]
								__rslab.I0++
							} else {
								if (__rslab.C0) == (1) {
									__slab_ptr_79 = new(Constructor_Main_T)
									__rslab.C0 = 4
								} else {
									__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
									__slab_ptr_79 = &__rslab.S0[0]
									__rslab.I0 = 1
									if __rslab.C0 < 4096 {
										__rslab.C0 <<= 1
									}
								}
							}
							__slab_ptr_79.Rc = 1
							__slab_ptr_79.V0 = uint32(3558538316)
							__slab_ptr_79.V1 = func() *Constructor_Main_T {
								var __slab_ptr_77 *Constructor_Main_T
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_77 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_77 = new(Constructor_Main_T)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
										__slab_ptr_77 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_77.Rc = 1
								__slab_ptr_77.V0 = uint32(4250879068)
								__slab_ptr_77.V1 = __local_var_4_299
								__slab_ptr_77.V2 = __local_var_8_303
								__slab_ptr_77.V3 = __local_var_5_300
								return __slab_ptr_77
							}()
							__slab_ptr_79.V2 = __local_var_9_304
							__slab_ptr_79.V3 = func() *Constructor_Main_T {
								var __slab_ptr_78 *Constructor_Main_T
								if (__rslab.I0) < (len(__rslab.S0)) {
									__slab_ptr_78 = &__rslab.S0[__rslab.I0]
									__rslab.I0++
								} else {
									if (__rslab.C0) == (1) {
										__slab_ptr_78 = new(Constructor_Main_T)
										__rslab.C0 = 4
									} else {
										__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
										__slab_ptr_78 = &__rslab.S0[0]
										__rslab.I0 = 1
										if __rslab.C0 < 4096 {
											__rslab.C0 <<= 1
										}
									}
								}
								__slab_ptr_78.Rc = 1
								__slab_ptr_78.V0 = uint32(4250879068)
								__slab_ptr_78.V1 = __local_var_6_301
								__slab_ptr_78.V2 = __local_var_10_305
								__slab_ptr_78.V3 = __local_var_7_302
								return __slab_ptr_78
							}()
							return __slab_ptr_79
						}
					}
					{
						__local_var_4_268 := v1_1
						_ = __local_var_4_268
						__local_var_5_269 := v3_3
						_ = __local_var_5_269
						__local_var_6_270 := v_0
						_ = __local_var_6_270
						__local_var_7_271 := v2_2
						_ = __local_var_7_271
						var __slab_ptr_80 *Constructor_Main_T
						if (__rslab.I0) < (len(__rslab.S0)) {
							__slab_ptr_80 = &__rslab.S0[__rslab.I0]
							__rslab.I0++
						} else {
							if (__rslab.C0) == (1) {
								__slab_ptr_80 = new(Constructor_Main_T)
								__rslab.C0 = 4
							} else {
								__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
								__slab_ptr_80 = &__rslab.S0[0]
								__rslab.I0 = 1
								if __rslab.C0 < 4096 {
									__rslab.C0 <<= 1
								}
							}
						}
						__slab_ptr_80.Rc = 1
						__slab_ptr_80.V0 = __local_var_6_270
						__slab_ptr_80.V1 = __local_var_4_268
						__slab_ptr_80.V2 = __local_var_7_271
						__slab_ptr_80.V3 = __local_var_5_269
						return __slab_ptr_80
					}
				}
			}
			{
				__local_var_4_4 := v1_1
				_ = __local_var_4_4
				__local_var_5_5 := v3_3
				_ = __local_var_5_5
				__local_var_6_6 := v_0
				_ = __local_var_6_6
				__local_var_7_7 := v2_2
				_ = __local_var_7_7
				var __slab_ptr_81 *Constructor_Main_T
				if (__rslab.I0) < (len(__rslab.S0)) {
					__slab_ptr_81 = &__rslab.S0[__rslab.I0]
					__rslab.I0++
				} else {
					if (__rslab.C0) == (1) {
						__slab_ptr_81 = new(Constructor_Main_T)
						__rslab.C0 = 4
					} else {
						__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
						__slab_ptr_81 = &__rslab.S0[0]
						__rslab.I0 = 1
						if __rslab.C0 < 4096 {
							__rslab.C0 <<= 1
						}
					}
				}
				__slab_ptr_81.Rc = 1
				__slab_ptr_81.V0 = __local_var_6_6
				__slab_ptr_81.V1 = __local_var_4_4
				__slab_ptr_81.V2 = __local_var_7_7
				__slab_ptr_81.V3 = __local_var_5_5
				return __slab_ptr_81
			}
		}
	}
	{
		__local_var_4_0 := v1_1
		_ = __local_var_4_0
		__local_var_5_1 := v3_3
		_ = __local_var_5_1
		__local_var_6_2 := v_0
		_ = __local_var_6_2
		__local_var_7_3 := v2_2
		_ = __local_var_7_3
		var __slab_ptr_82 *Constructor_Main_T
		if (__rslab.I0) < (len(__rslab.S0)) {
			__slab_ptr_82 = &__rslab.S0[__rslab.I0]
			__rslab.I0++
		} else {
			if (__rslab.C0) == (1) {
				__slab_ptr_82 = new(Constructor_Main_T)
				__rslab.C0 = 4
			} else {
				__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
				__slab_ptr_82 = &__rslab.S0[0]
				__rslab.I0 = 1
				if __rslab.C0 < 4096 {
					__rslab.C0 <<= 1
				}
			}
		}
		__slab_ptr_82.Rc = 1
		__slab_ptr_82.V0 = __local_var_6_2
		__slab_ptr_82.V1 = __local_var_4_0
		__slab_ptr_82.V2 = __local_var_7_3
		__slab_ptr_82.V3 = __local_var_5_1
		return __slab_ptr_82
	}
}

func Call_Main_balance(v_0 uint32, v1_1 *Constructor_Main_T, v2_2 int64, v3_3 *Constructor_Main_T) *Constructor_Main_T {
	__rslab := struct {
		S0 []Constructor_Main_T
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_balance___gopurs_rslab(v_0, v1_1, v2_2, v3_3, &__rslab)
}

func Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0 int64, v_3 *Constructor_Main_T, __rslab *struct {
	S0 []Constructor_Main_T
	I0 int
	C0 int
}) *Constructor_Main_T {
	if v_3 == nil {
		var __slab_ptr_0 *Constructor_Main_T
		if (__rslab.I0) < (len(__rslab.S0)) {
			__slab_ptr_0 = &__rslab.S0[__rslab.I0]
			__rslab.I0++
		} else {
			if (__rslab.C0) == (1) {
				__slab_ptr_0 = new(Constructor_Main_T)
				__rslab.C0 = 4
			} else {
				__rslab.S0 = make([]Constructor_Main_T, __rslab.C0)
				__slab_ptr_0 = &__rslab.S0[0]
				__rslab.I0 = 1
				if __rslab.C0 < 4096 {
					__rslab.C0 <<= 1
				}
			}
		}
		__slab_ptr_0.Rc = 1
		__slab_ptr_0.V0 = uint32(3558538316)
		__slab_ptr_0.V1 = (*Constructor_Main_T)(nil)
		__slab_ptr_0.V2 = __cap_0
		__slab_ptr_0.V3 = (*Constructor_Main_T)(nil)
		return __slab_ptr_0
	} else {
		{
			if (__cap_0) < ((v_3).V2) {
				return Call_Main_balance___gopurs_rslab((v_3).V0, Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0, (v_3).V1, __rslab), (v_3).V2, (v_3).V3, __rslab)
			}
		}
		{
			{
				if (__cap_0) > ((v_3).V2) {
					return Call_Main_balance___gopurs_rslab((v_3).V0, (v_3).V1, (v_3).V2, Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0, (v_3).V3, __rslab), __rslab)
				}
			}
			{
				return v_3
			}
		}
	}
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, v_3 *Constructor_Main_T) *Constructor_Main_T {
	__rslab := struct {
		S0 []Constructor_Main_T
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0, v_3, &__rslab)
}

func Call_Main_insert___gopurs_rslab(x_0 int64, s_1 *Constructor_Main_T, __rslab *struct {
	S0 []Constructor_Main_T
	I0 int
	C0 int
}) *Constructor_Main_T {
	__local_var_3_4 := Call_Main___gopurs_localrec_1___gopurs_rslab(x_0, s_1, __rslab)
	_ = __local_var_3_4
	if __local_var_3_4 != nil {
		var __reuse_5 *Constructor_Main_T
		if ((__local_var_3_4) != (nil)) && (((__local_var_3_4).V0) == (uint32(4250879068))) {
			__reuse_5 = __local_var_3_4
		} else {
			__reuse_5 = (&Constructor_Main_T{1, uint32(4250879068), (__local_var_3_4).V1, (__local_var_3_4).V2, (__local_var_3_4).V3})
		}
		return __reuse_5
	} else {
		return (*Constructor_Main_T)(nil)
	}
}

func Call_Main_insert(x_0 int64, s_1 *Constructor_Main_T) *Constructor_Main_T {
	__local_var_3_4 := Call_Main___gopurs_localrec_1(x_0, s_1)
	_ = __local_var_3_4
	if __local_var_3_4 != nil {
		var __reuse_5 *Constructor_Main_T
		if ((__local_var_3_4) != (nil)) && (((__local_var_3_4).V0) == (uint32(4250879068))) {
			__reuse_5 = __local_var_3_4
		} else {
			__reuse_5 = (&Constructor_Main_T{1, uint32(4250879068), (__local_var_3_4).V1, (__local_var_3_4).V2, (__local_var_3_4).V3})
		}
		return __reuse_5
	} else {
		return (*Constructor_Main_T)(nil)
	}
}

func Call_Main_buildTree(v_0_loop int64, v1_1_loop *Constructor_Main_T) *Constructor_Main_T {
	__rslab_h_0 := struct {
		S0 []Constructor_Main_T
		I0 int
		C0 int
	}{C0: 16}
buildTree:
	for {
		if false {
			continue buildTree
		}
		var v_0 int64 = v_0_loop
		_ = v_0
		var v1_1 *Constructor_Main_T = v1_1_loop
		_ = v1_1
		{
			if (v_0) == (int64(0)) {
				return v1_1
			}
		}
		{
			v_0_loop = gopurs_runtime.IntSub(v_0, int64(1))
			v1_1_loop = Call_Main_insert___gopurs_rslab(v_0, v1_1, &__rslab_h_0)
			continue buildTree
		}
	}
}

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
}
