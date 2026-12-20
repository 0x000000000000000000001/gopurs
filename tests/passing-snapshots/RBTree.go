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

func Get_Main_balance() gopurs_runtime.Value {
	return gopurs_runtime.Func4(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value, _dollar_clause2_2_box gopurs_runtime.Value, _dollar_clause3_3_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_balance(uint32(_dollar_clause0_0_box.IntVal), gopurs_runtime.CoerceToStruct[Constructor_Main_T](_dollar_clause1_1_box), _dollar_clause2_2_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](_dollar_clause3_3_box)))}
	})
}

func Get_Main_insert() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, s_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_insert(x_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](s_1_box)))}
	})
}

func Get_Main_buildTree() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(_dollar_clause0_0_box gopurs_runtime.Value, _dollar_clause1_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 990467018, UnsafePtr: unsafe.Pointer(Call_Main_buildTree(_dollar_clause0_0_box.IntVal, gopurs_runtime.CoerceToStruct[Constructor_Main_T](_dollar_clause1_1_box)))}
	})
}

func Get_Main_max() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(x_0_box gopurs_runtime.Value, y_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_max(x_0_box.IntVal, y_1_box.IntVal))
	})
}

func Get_Main_depth() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_dollar_clause0_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_depth(gopurs_runtime.CoerceToStruct[Constructor_Main_T](_dollar_clause0_0_box)))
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

var cache_Main_act gopurs_runtime.Value
var once_Main_act sync.Once

func Get_Main_act() gopurs_runtime.Value {
	once_Main_act.Do(func() {
		cache_Main_act = gopurs_runtime.Apply(Get_Effect_Console_log(), gopurs_runtime.Str(Data_Show_ShowIntImpl(Call_Main_depth(Call_Main_buildTree(int64(100000), (*Constructor_Main_T)(nil))))))
	})
	return cache_Main_act
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		_unused3_0_0 := gopurs_runtime.Apply(Get_Main_describe(), gopurs_runtime.Value{})
		_ = _unused3_0_0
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
		__scalar_0 := uint32(3558538316)
		__scalar_1 := uint32(4250879068)
		__scalar_5 := int64(__arg1.V2)
		__scalar_6 := uint32(4250879068)
		__read_7 := __arg1.V3
		__scalar_8 := int64(__arg2)
		__read_9 := __arg3
		__donor_slot_12 := __donor
		__dead_10 := __arg1
		__dead_11 := __arg1.V1
		__dead_11.V0 = __scalar_1
		__dead_10.V0 = __scalar_6
		__dead_10.V1 = __read_7
		__dead_10.V2 = __scalar_8
		__dead_10.V3 = __read_9
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_T{1, __scalar_0, __dead_11, __scalar_5, __dead_10})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_11
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_10
		}
		return __cell_13
	}
__owned_continuation_1:
	{
		__scalar_0 := uint32(3558538316)
		__scalar_1 := uint32(4250879068)
		__read_4 := __arg1.V3.V1
		__scalar_5 := int64(__arg1.V3.V2)
		__scalar_6 := uint32(4250879068)
		__read_7 := __arg1.V3.V3
		__scalar_8 := int64(__arg2)
		__read_9 := __arg3
		__donor_slot_12 := __donor
		__dead_10 := __arg1
		__dead_11 := __arg1.V3
		__dead_10.V0 = __scalar_1
		__dead_10.V3 = __read_4
		__dead_11.V0 = __scalar_6
		__dead_11.V1 = __read_7
		__dead_11.V2 = __scalar_8
		__dead_11.V3 = __read_9
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_T{1, __scalar_0, __dead_10, __scalar_5, __dead_11})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_10
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_11
		}
		return __cell_13
	}
__owned_continuation_2:
	{
		__scalar_0 := uint32(3558538316)
		__scalar_1 := uint32(4250879068)
		__read_2 := __arg1
		__scalar_3 := int64(__arg2)
		__read_4 := __arg3.V1.V1
		__scalar_5 := int64(__arg3.V1.V2)
		__scalar_6 := uint32(4250879068)
		__read_7 := __arg3.V1.V3
		__scalar_8 := int64(__arg3.V2)
		__read_9 := __arg3.V3
		__donor_slot_12 := __donor
		__dead_10 := __arg3
		__dead_11 := __arg3.V1
		__dead_10.V0 = __scalar_1
		__dead_10.V1 = __read_2
		__dead_10.V2 = __scalar_3
		__dead_10.V3 = __read_4
		__dead_11.V0 = __scalar_6
		__dead_11.V1 = __read_7
		__dead_11.V2 = __scalar_8
		__dead_11.V3 = __read_9
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_T{1, __scalar_0, __dead_10, __scalar_5, __dead_11})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_10
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_11
		}
		return __cell_13
	}
__owned_continuation_3:
	{
		__scalar_0 := uint32(3558538316)
		__scalar_1 := uint32(4250879068)
		__read_2 := __arg1
		__scalar_3 := int64(__arg2)
		__read_4 := __arg3.V1
		__scalar_5 := int64(__arg3.V2)
		__scalar_6 := uint32(4250879068)
		__donor_slot_12 := __donor
		__dead_10 := __arg3
		__dead_11 := __arg3.V3
		__dead_10.V0 = __scalar_1
		__dead_10.V1 = __read_2
		__dead_10.V2 = __scalar_3
		__dead_10.V3 = __read_4
		__dead_11.V0 = __scalar_6
		__cell_13 := __donor_slot_12
		__donor_slot_12 = nil
		if (__cell_13) == (nil) {
			__cell_13 = (&Constructor_Main_T{1, __scalar_0, __dead_10, __scalar_5, __dead_11})
		} else {
			__cell_13.V0 = __scalar_0
			__cell_13.V1 = __dead_10
			__cell_13.V2 = __scalar_5
			__cell_13.V3 = __dead_11
		}
		return __cell_13
	}
__owned_continuation_4:
	{
		__scalar_0 := uint32(__arg0)
		__read_1 := __arg1
		__scalar_2 := int64(__arg2)
		__read_3 := __arg3
		__donor_slot_4 := __donor
		__cell_5 := __donor_slot_4
		__donor_slot_4 = nil
		if (__cell_5) == (nil) {
			__cell_5 = (&Constructor_Main_T{1, __scalar_0, __read_1, __scalar_2, __read_3})
		} else {
			__cell_5.V0 = __scalar_0
			__cell_5.V1 = __read_1
			__cell_5.V2 = __scalar_2
			__cell_5.V3 = __read_3
		}
		return __cell_5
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

func Call_Main_balance___gopurs_rslab(_dollar_clause0_0 uint32, _dollar_clause1_1 *Constructor_Main_T, _dollar_clause2_2 int64, _dollar_clause3_3 *Constructor_Main_T, __rslab *struct {
	S0 []Constructor_Main_T
	I0 int
	C0 int
}) *Constructor_Main_T {
	{
		if _dollar_clause0_0 == 4250879068 {
			{
				if _dollar_clause1_1 != nil {
					{
						var __t_tag_0 uint32 = (_dollar_clause1_1).V0
						_ = __t_tag_0
						if uint32(__t_tag_0) == 3558538316 {
							{
								var __t_tag_1 *Constructor_Main_T = (_dollar_clause1_1).V1
								_ = __t_tag_1
								if __t_tag_1 != nil {
									{
										var __t_tag_2 uint32 = ((_dollar_clause1_1).V1).V0
										_ = __t_tag_2
										if uint32(__t_tag_2) == 3558538316 {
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
												__slab_ptr_1.V1 = ((_dollar_clause1_1).V1).V1
												__slab_ptr_1.V2 = ((_dollar_clause1_1).V1).V2
												__slab_ptr_1.V3 = ((_dollar_clause1_1).V1).V3
												return __slab_ptr_1
											}()
											__slab_ptr_3.V2 = (_dollar_clause1_1).V2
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
												__slab_ptr_2.V1 = (_dollar_clause1_1).V3
												__slab_ptr_2.V2 = _dollar_clause2_2
												__slab_ptr_2.V3 = _dollar_clause3_3
												return __slab_ptr_2
											}()
											return __slab_ptr_3
										}
									}
									{
										var __t_tag_3 *Constructor_Main_T = (_dollar_clause1_1).V3
										_ = __t_tag_3
										if __t_tag_3 != nil {
											{
												var __t_tag_4 uint32 = ((_dollar_clause1_1).V3).V0
												_ = __t_tag_4
												if uint32(__t_tag_4) == 3558538316 {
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
														__slab_ptr_4.V1 = (_dollar_clause1_1).V1
														__slab_ptr_4.V2 = (_dollar_clause1_1).V2
														__slab_ptr_4.V3 = ((_dollar_clause1_1).V3).V1
														return __slab_ptr_4
													}()
													__slab_ptr_6.V2 = ((_dollar_clause1_1).V3).V2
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
														__slab_ptr_5.V1 = ((_dollar_clause1_1).V3).V3
														__slab_ptr_5.V2 = _dollar_clause2_2
														__slab_ptr_5.V3 = _dollar_clause3_3
														return __slab_ptr_5
													}()
													return __slab_ptr_6
												}
											}
											{
												var __t_and_6 bool = false
												if _dollar_clause3_3 != nil {
													var __t_tag_5 uint32 = (_dollar_clause3_3).V0
													_ = __t_tag_5
													__t_and_6 = (uint32(__t_tag_5) == 3558538316)
												}
												if __t_and_6 {
													{
														var __t_tag_7 *Constructor_Main_T = (_dollar_clause3_3).V1
														_ = __t_tag_7
														if __t_tag_7 != nil {
															{
																var __t_tag_8 uint32 = ((_dollar_clause3_3).V1).V0
																_ = __t_tag_8
																if uint32(__t_tag_8) == 3558538316 {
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
																		__slab_ptr_7.V1 = _dollar_clause1_1
																		__slab_ptr_7.V2 = _dollar_clause2_2
																		__slab_ptr_7.V3 = ((_dollar_clause3_3).V1).V1
																		return __slab_ptr_7
																	}()
																	__slab_ptr_9.V2 = ((_dollar_clause3_3).V1).V2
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
																		__slab_ptr_8.V1 = ((_dollar_clause3_3).V1).V3
																		__slab_ptr_8.V2 = (_dollar_clause3_3).V2
																		__slab_ptr_8.V3 = (_dollar_clause3_3).V3
																		return __slab_ptr_8
																	}()
																	return __slab_ptr_9
																}
															}
															{
																var __t_tag_9 *Constructor_Main_T = (_dollar_clause3_3).V3
																_ = __t_tag_9
																var __t_and_11 bool = false
																if __t_tag_9 != nil {
																	var __t_tag_10 uint32 = ((_dollar_clause3_3).V3).V0
																	_ = __t_tag_10
																	__t_and_11 = (uint32(__t_tag_10) == 3558538316)
																}
																if __t_and_11 {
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
																		__slab_ptr_10.V1 = _dollar_clause1_1
																		__slab_ptr_10.V2 = _dollar_clause2_2
																		__slab_ptr_10.V3 = (_dollar_clause3_3).V1
																		return __slab_ptr_10
																	}()
																	__slab_ptr_12.V2 = (_dollar_clause3_3).V2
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
																		__slab_ptr_11.V1 = ((_dollar_clause3_3).V3).V1
																		__slab_ptr_11.V2 = ((_dollar_clause3_3).V3).V2
																		__slab_ptr_11.V3 = ((_dollar_clause3_3).V3).V3
																		return __slab_ptr_11
																	}()
																	return __slab_ptr_12
																}
															}
															{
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
																__slab_ptr_13.V0 = _dollar_clause0_0
																__slab_ptr_13.V1 = _dollar_clause1_1
																__slab_ptr_13.V2 = _dollar_clause2_2
																__slab_ptr_13.V3 = _dollar_clause3_3
																return __slab_ptr_13
															}
														}
													}
													{
														var __t_tag_13 *Constructor_Main_T = (_dollar_clause3_3).V3
														_ = __t_tag_13
														var __t_and_15 bool = false
														if __t_tag_13 != nil {
															var __t_tag_14 uint32 = ((_dollar_clause3_3).V3).V0
															_ = __t_tag_14
															__t_and_15 = (uint32(__t_tag_14) == 3558538316)
														}
														if __t_and_15 {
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
																__slab_ptr_14.V1 = _dollar_clause1_1
																__slab_ptr_14.V2 = _dollar_clause2_2
																__slab_ptr_14.V3 = (_dollar_clause3_3).V1
																return __slab_ptr_14
															}()
															__slab_ptr_16.V2 = (_dollar_clause3_3).V2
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
																__slab_ptr_15.V1 = ((_dollar_clause3_3).V3).V1
																__slab_ptr_15.V2 = ((_dollar_clause3_3).V3).V2
																__slab_ptr_15.V3 = ((_dollar_clause3_3).V3).V3
																return __slab_ptr_15
															}()
															return __slab_ptr_16
														}
													}
													{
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
														__slab_ptr_17.V0 = _dollar_clause0_0
														__slab_ptr_17.V1 = _dollar_clause1_1
														__slab_ptr_17.V2 = _dollar_clause2_2
														__slab_ptr_17.V3 = _dollar_clause3_3
														return __slab_ptr_17
													}
												}
											}
											{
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
												__slab_ptr_18.V0 = _dollar_clause0_0
												__slab_ptr_18.V1 = _dollar_clause1_1
												__slab_ptr_18.V2 = _dollar_clause2_2
												__slab_ptr_18.V3 = _dollar_clause3_3
												return __slab_ptr_18
											}
										}
									}
									{
										var __t_and_19 bool = false
										if _dollar_clause3_3 != nil {
											var __t_tag_18 uint32 = (_dollar_clause3_3).V0
											_ = __t_tag_18
											__t_and_19 = (uint32(__t_tag_18) == 3558538316)
										}
										if __t_and_19 {
											{
												var __t_tag_20 *Constructor_Main_T = (_dollar_clause3_3).V1
												_ = __t_tag_20
												if __t_tag_20 != nil {
													{
														var __t_tag_21 uint32 = ((_dollar_clause3_3).V1).V0
														_ = __t_tag_21
														if uint32(__t_tag_21) == 3558538316 {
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
																__slab_ptr_19.V1 = _dollar_clause1_1
																__slab_ptr_19.V2 = _dollar_clause2_2
																__slab_ptr_19.V3 = ((_dollar_clause3_3).V1).V1
																return __slab_ptr_19
															}()
															__slab_ptr_21.V2 = ((_dollar_clause3_3).V1).V2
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
																__slab_ptr_20.V1 = ((_dollar_clause3_3).V1).V3
																__slab_ptr_20.V2 = (_dollar_clause3_3).V2
																__slab_ptr_20.V3 = (_dollar_clause3_3).V3
																return __slab_ptr_20
															}()
															return __slab_ptr_21
														}
													}
													{
														var __t_tag_22 *Constructor_Main_T = (_dollar_clause3_3).V3
														_ = __t_tag_22
														var __t_and_24 bool = false
														if __t_tag_22 != nil {
															var __t_tag_23 uint32 = ((_dollar_clause3_3).V3).V0
															_ = __t_tag_23
															__t_and_24 = (uint32(__t_tag_23) == 3558538316)
														}
														if __t_and_24 {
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
																__slab_ptr_22.V1 = _dollar_clause1_1
																__slab_ptr_22.V2 = _dollar_clause2_2
																__slab_ptr_22.V3 = (_dollar_clause3_3).V1
																return __slab_ptr_22
															}()
															__slab_ptr_24.V2 = (_dollar_clause3_3).V2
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
																__slab_ptr_23.V1 = ((_dollar_clause3_3).V3).V1
																__slab_ptr_23.V2 = ((_dollar_clause3_3).V3).V2
																__slab_ptr_23.V3 = ((_dollar_clause3_3).V3).V3
																return __slab_ptr_23
															}()
															return __slab_ptr_24
														}
													}
													{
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
														__slab_ptr_25.V0 = _dollar_clause0_0
														__slab_ptr_25.V1 = _dollar_clause1_1
														__slab_ptr_25.V2 = _dollar_clause2_2
														__slab_ptr_25.V3 = _dollar_clause3_3
														return __slab_ptr_25
													}
												}
											}
											{
												var __t_tag_26 *Constructor_Main_T = (_dollar_clause3_3).V3
												_ = __t_tag_26
												var __t_and_28 bool = false
												if __t_tag_26 != nil {
													var __t_tag_27 uint32 = ((_dollar_clause3_3).V3).V0
													_ = __t_tag_27
													__t_and_28 = (uint32(__t_tag_27) == 3558538316)
												}
												if __t_and_28 {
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
														__slab_ptr_26.V1 = _dollar_clause1_1
														__slab_ptr_26.V2 = _dollar_clause2_2
														__slab_ptr_26.V3 = (_dollar_clause3_3).V1
														return __slab_ptr_26
													}()
													__slab_ptr_28.V2 = (_dollar_clause3_3).V2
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
														__slab_ptr_27.V1 = ((_dollar_clause3_3).V3).V1
														__slab_ptr_27.V2 = ((_dollar_clause3_3).V3).V2
														__slab_ptr_27.V3 = ((_dollar_clause3_3).V3).V3
														return __slab_ptr_27
													}()
													return __slab_ptr_28
												}
											}
											{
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
												__slab_ptr_29.V0 = _dollar_clause0_0
												__slab_ptr_29.V1 = _dollar_clause1_1
												__slab_ptr_29.V2 = _dollar_clause2_2
												__slab_ptr_29.V3 = _dollar_clause3_3
												return __slab_ptr_29
											}
										}
									}
									{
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
										__slab_ptr_30.V0 = _dollar_clause0_0
										__slab_ptr_30.V1 = _dollar_clause1_1
										__slab_ptr_30.V2 = _dollar_clause2_2
										__slab_ptr_30.V3 = _dollar_clause3_3
										return __slab_ptr_30
									}
								}
							}
							{
								var __t_tag_31 *Constructor_Main_T = (_dollar_clause1_1).V3
								_ = __t_tag_31
								if __t_tag_31 != nil {
									{
										var __t_tag_32 uint32 = ((_dollar_clause1_1).V3).V0
										_ = __t_tag_32
										if uint32(__t_tag_32) == 3558538316 {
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
												__slab_ptr_31.V1 = (_dollar_clause1_1).V1
												__slab_ptr_31.V2 = (_dollar_clause1_1).V2
												__slab_ptr_31.V3 = ((_dollar_clause1_1).V3).V1
												return __slab_ptr_31
											}()
											__slab_ptr_33.V2 = ((_dollar_clause1_1).V3).V2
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
												__slab_ptr_32.V1 = ((_dollar_clause1_1).V3).V3
												__slab_ptr_32.V2 = _dollar_clause2_2
												__slab_ptr_32.V3 = _dollar_clause3_3
												return __slab_ptr_32
											}()
											return __slab_ptr_33
										}
									}
									{
										var __t_and_34 bool = false
										if _dollar_clause3_3 != nil {
											var __t_tag_33 uint32 = (_dollar_clause3_3).V0
											_ = __t_tag_33
											__t_and_34 = (uint32(__t_tag_33) == 3558538316)
										}
										if __t_and_34 {
											{
												var __t_tag_35 *Constructor_Main_T = (_dollar_clause3_3).V1
												_ = __t_tag_35
												if __t_tag_35 != nil {
													{
														var __t_tag_36 uint32 = ((_dollar_clause3_3).V1).V0
														_ = __t_tag_36
														if uint32(__t_tag_36) == 3558538316 {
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
																__slab_ptr_34.V1 = _dollar_clause1_1
																__slab_ptr_34.V2 = _dollar_clause2_2
																__slab_ptr_34.V3 = ((_dollar_clause3_3).V1).V1
																return __slab_ptr_34
															}()
															__slab_ptr_36.V2 = ((_dollar_clause3_3).V1).V2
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
																__slab_ptr_35.V1 = ((_dollar_clause3_3).V1).V3
																__slab_ptr_35.V2 = (_dollar_clause3_3).V2
																__slab_ptr_35.V3 = (_dollar_clause3_3).V3
																return __slab_ptr_35
															}()
															return __slab_ptr_36
														}
													}
													{
														var __t_tag_37 *Constructor_Main_T = (_dollar_clause3_3).V3
														_ = __t_tag_37
														var __t_and_39 bool = false
														if __t_tag_37 != nil {
															var __t_tag_38 uint32 = ((_dollar_clause3_3).V3).V0
															_ = __t_tag_38
															__t_and_39 = (uint32(__t_tag_38) == 3558538316)
														}
														if __t_and_39 {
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
																__slab_ptr_37.V1 = _dollar_clause1_1
																__slab_ptr_37.V2 = _dollar_clause2_2
																__slab_ptr_37.V3 = (_dollar_clause3_3).V1
																return __slab_ptr_37
															}()
															__slab_ptr_39.V2 = (_dollar_clause3_3).V2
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
																__slab_ptr_38.V1 = ((_dollar_clause3_3).V3).V1
																__slab_ptr_38.V2 = ((_dollar_clause3_3).V3).V2
																__slab_ptr_38.V3 = ((_dollar_clause3_3).V3).V3
																return __slab_ptr_38
															}()
															return __slab_ptr_39
														}
													}
													{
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
														__slab_ptr_40.V0 = _dollar_clause0_0
														__slab_ptr_40.V1 = _dollar_clause1_1
														__slab_ptr_40.V2 = _dollar_clause2_2
														__slab_ptr_40.V3 = _dollar_clause3_3
														return __slab_ptr_40
													}
												}
											}
											{
												var __t_tag_41 *Constructor_Main_T = (_dollar_clause3_3).V3
												_ = __t_tag_41
												var __t_and_43 bool = false
												if __t_tag_41 != nil {
													var __t_tag_42 uint32 = ((_dollar_clause3_3).V3).V0
													_ = __t_tag_42
													__t_and_43 = (uint32(__t_tag_42) == 3558538316)
												}
												if __t_and_43 {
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
														__slab_ptr_41.V1 = _dollar_clause1_1
														__slab_ptr_41.V2 = _dollar_clause2_2
														__slab_ptr_41.V3 = (_dollar_clause3_3).V1
														return __slab_ptr_41
													}()
													__slab_ptr_43.V2 = (_dollar_clause3_3).V2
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
														__slab_ptr_42.V1 = ((_dollar_clause3_3).V3).V1
														__slab_ptr_42.V2 = ((_dollar_clause3_3).V3).V2
														__slab_ptr_42.V3 = ((_dollar_clause3_3).V3).V3
														return __slab_ptr_42
													}()
													return __slab_ptr_43
												}
											}
											{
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
												__slab_ptr_44.V0 = _dollar_clause0_0
												__slab_ptr_44.V1 = _dollar_clause1_1
												__slab_ptr_44.V2 = _dollar_clause2_2
												__slab_ptr_44.V3 = _dollar_clause3_3
												return __slab_ptr_44
											}
										}
									}
									{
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
										__slab_ptr_45.V0 = _dollar_clause0_0
										__slab_ptr_45.V1 = _dollar_clause1_1
										__slab_ptr_45.V2 = _dollar_clause2_2
										__slab_ptr_45.V3 = _dollar_clause3_3
										return __slab_ptr_45
									}
								}
							}
							{
								var __t_and_47 bool = false
								if _dollar_clause3_3 != nil {
									var __t_tag_46 uint32 = (_dollar_clause3_3).V0
									_ = __t_tag_46
									__t_and_47 = (uint32(__t_tag_46) == 3558538316)
								}
								if __t_and_47 {
									{
										var __t_tag_48 *Constructor_Main_T = (_dollar_clause3_3).V1
										_ = __t_tag_48
										if __t_tag_48 != nil {
											{
												var __t_tag_49 uint32 = ((_dollar_clause3_3).V1).V0
												_ = __t_tag_49
												if uint32(__t_tag_49) == 3558538316 {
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
														__slab_ptr_46.V1 = _dollar_clause1_1
														__slab_ptr_46.V2 = _dollar_clause2_2
														__slab_ptr_46.V3 = ((_dollar_clause3_3).V1).V1
														return __slab_ptr_46
													}()
													__slab_ptr_48.V2 = ((_dollar_clause3_3).V1).V2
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
														__slab_ptr_47.V1 = ((_dollar_clause3_3).V1).V3
														__slab_ptr_47.V2 = (_dollar_clause3_3).V2
														__slab_ptr_47.V3 = (_dollar_clause3_3).V3
														return __slab_ptr_47
													}()
													return __slab_ptr_48
												}
											}
											{
												var __t_tag_50 *Constructor_Main_T = (_dollar_clause3_3).V3
												_ = __t_tag_50
												var __t_and_52 bool = false
												if __t_tag_50 != nil {
													var __t_tag_51 uint32 = ((_dollar_clause3_3).V3).V0
													_ = __t_tag_51
													__t_and_52 = (uint32(__t_tag_51) == 3558538316)
												}
												if __t_and_52 {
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
														__slab_ptr_49.V1 = _dollar_clause1_1
														__slab_ptr_49.V2 = _dollar_clause2_2
														__slab_ptr_49.V3 = (_dollar_clause3_3).V1
														return __slab_ptr_49
													}()
													__slab_ptr_51.V2 = (_dollar_clause3_3).V2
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
														__slab_ptr_50.V1 = ((_dollar_clause3_3).V3).V1
														__slab_ptr_50.V2 = ((_dollar_clause3_3).V3).V2
														__slab_ptr_50.V3 = ((_dollar_clause3_3).V3).V3
														return __slab_ptr_50
													}()
													return __slab_ptr_51
												}
											}
											{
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
												__slab_ptr_52.V0 = _dollar_clause0_0
												__slab_ptr_52.V1 = _dollar_clause1_1
												__slab_ptr_52.V2 = _dollar_clause2_2
												__slab_ptr_52.V3 = _dollar_clause3_3
												return __slab_ptr_52
											}
										}
									}
									{
										var __t_tag_54 *Constructor_Main_T = (_dollar_clause3_3).V3
										_ = __t_tag_54
										var __t_and_56 bool = false
										if __t_tag_54 != nil {
											var __t_tag_55 uint32 = ((_dollar_clause3_3).V3).V0
											_ = __t_tag_55
											__t_and_56 = (uint32(__t_tag_55) == 3558538316)
										}
										if __t_and_56 {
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
												__slab_ptr_53.V1 = _dollar_clause1_1
												__slab_ptr_53.V2 = _dollar_clause2_2
												__slab_ptr_53.V3 = (_dollar_clause3_3).V1
												return __slab_ptr_53
											}()
											__slab_ptr_55.V2 = (_dollar_clause3_3).V2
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
												__slab_ptr_54.V1 = ((_dollar_clause3_3).V3).V1
												__slab_ptr_54.V2 = ((_dollar_clause3_3).V3).V2
												__slab_ptr_54.V3 = ((_dollar_clause3_3).V3).V3
												return __slab_ptr_54
											}()
											return __slab_ptr_55
										}
									}
									{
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
										__slab_ptr_56.V0 = _dollar_clause0_0
										__slab_ptr_56.V1 = _dollar_clause1_1
										__slab_ptr_56.V2 = _dollar_clause2_2
										__slab_ptr_56.V3 = _dollar_clause3_3
										return __slab_ptr_56
									}
								}
							}
							{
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
								__slab_ptr_57.V0 = _dollar_clause0_0
								__slab_ptr_57.V1 = _dollar_clause1_1
								__slab_ptr_57.V2 = _dollar_clause2_2
								__slab_ptr_57.V3 = _dollar_clause3_3
								return __slab_ptr_57
							}
						}
					}
					{
						var __t_and_60 bool = false
						if _dollar_clause3_3 != nil {
							var __t_tag_59 uint32 = (_dollar_clause3_3).V0
							_ = __t_tag_59
							__t_and_60 = (uint32(__t_tag_59) == 3558538316)
						}
						if __t_and_60 {
							{
								var __t_tag_61 *Constructor_Main_T = (_dollar_clause3_3).V1
								_ = __t_tag_61
								if __t_tag_61 != nil {
									{
										var __t_tag_62 uint32 = ((_dollar_clause3_3).V1).V0
										_ = __t_tag_62
										if uint32(__t_tag_62) == 3558538316 {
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
												__slab_ptr_58.V1 = _dollar_clause1_1
												__slab_ptr_58.V2 = _dollar_clause2_2
												__slab_ptr_58.V3 = ((_dollar_clause3_3).V1).V1
												return __slab_ptr_58
											}()
											__slab_ptr_60.V2 = ((_dollar_clause3_3).V1).V2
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
												__slab_ptr_59.V1 = ((_dollar_clause3_3).V1).V3
												__slab_ptr_59.V2 = (_dollar_clause3_3).V2
												__slab_ptr_59.V3 = (_dollar_clause3_3).V3
												return __slab_ptr_59
											}()
											return __slab_ptr_60
										}
									}
									{
										var __t_tag_63 *Constructor_Main_T = (_dollar_clause3_3).V3
										_ = __t_tag_63
										var __t_and_65 bool = false
										if __t_tag_63 != nil {
											var __t_tag_64 uint32 = ((_dollar_clause3_3).V3).V0
											_ = __t_tag_64
											__t_and_65 = (uint32(__t_tag_64) == 3558538316)
										}
										if __t_and_65 {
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
												__slab_ptr_61.V1 = _dollar_clause1_1
												__slab_ptr_61.V2 = _dollar_clause2_2
												__slab_ptr_61.V3 = (_dollar_clause3_3).V1
												return __slab_ptr_61
											}()
											__slab_ptr_63.V2 = (_dollar_clause3_3).V2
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
												__slab_ptr_62.V1 = ((_dollar_clause3_3).V3).V1
												__slab_ptr_62.V2 = ((_dollar_clause3_3).V3).V2
												__slab_ptr_62.V3 = ((_dollar_clause3_3).V3).V3
												return __slab_ptr_62
											}()
											return __slab_ptr_63
										}
									}
									{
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
										__slab_ptr_64.V0 = _dollar_clause0_0
										__slab_ptr_64.V1 = _dollar_clause1_1
										__slab_ptr_64.V2 = _dollar_clause2_2
										__slab_ptr_64.V3 = _dollar_clause3_3
										return __slab_ptr_64
									}
								}
							}
							{
								var __t_tag_67 *Constructor_Main_T = (_dollar_clause3_3).V3
								_ = __t_tag_67
								var __t_and_69 bool = false
								if __t_tag_67 != nil {
									var __t_tag_68 uint32 = ((_dollar_clause3_3).V3).V0
									_ = __t_tag_68
									__t_and_69 = (uint32(__t_tag_68) == 3558538316)
								}
								if __t_and_69 {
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
										__slab_ptr_65.V1 = _dollar_clause1_1
										__slab_ptr_65.V2 = _dollar_clause2_2
										__slab_ptr_65.V3 = (_dollar_clause3_3).V1
										return __slab_ptr_65
									}()
									__slab_ptr_67.V2 = (_dollar_clause3_3).V2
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
										__slab_ptr_66.V1 = ((_dollar_clause3_3).V3).V1
										__slab_ptr_66.V2 = ((_dollar_clause3_3).V3).V2
										__slab_ptr_66.V3 = ((_dollar_clause3_3).V3).V3
										return __slab_ptr_66
									}()
									return __slab_ptr_67
								}
							}
							{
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
								__slab_ptr_68.V0 = _dollar_clause0_0
								__slab_ptr_68.V1 = _dollar_clause1_1
								__slab_ptr_68.V2 = _dollar_clause2_2
								__slab_ptr_68.V3 = _dollar_clause3_3
								return __slab_ptr_68
							}
						}
					}
					{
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
						__slab_ptr_69.V0 = _dollar_clause0_0
						__slab_ptr_69.V1 = _dollar_clause1_1
						__slab_ptr_69.V2 = _dollar_clause2_2
						__slab_ptr_69.V3 = _dollar_clause3_3
						return __slab_ptr_69
					}
				}
			}
			{
				var __t_and_73 bool = false
				if _dollar_clause3_3 != nil {
					var __t_tag_72 uint32 = (_dollar_clause3_3).V0
					_ = __t_tag_72
					__t_and_73 = (uint32(__t_tag_72) == 3558538316)
				}
				if __t_and_73 {
					{
						var __t_tag_74 *Constructor_Main_T = (_dollar_clause3_3).V1
						_ = __t_tag_74
						if __t_tag_74 != nil {
							{
								var __t_tag_75 uint32 = ((_dollar_clause3_3).V1).V0
								_ = __t_tag_75
								if uint32(__t_tag_75) == 3558538316 {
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
										__slab_ptr_70.V1 = _dollar_clause1_1
										__slab_ptr_70.V2 = _dollar_clause2_2
										__slab_ptr_70.V3 = ((_dollar_clause3_3).V1).V1
										return __slab_ptr_70
									}()
									__slab_ptr_72.V2 = ((_dollar_clause3_3).V1).V2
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
										__slab_ptr_71.V1 = ((_dollar_clause3_3).V1).V3
										__slab_ptr_71.V2 = (_dollar_clause3_3).V2
										__slab_ptr_71.V3 = (_dollar_clause3_3).V3
										return __slab_ptr_71
									}()
									return __slab_ptr_72
								}
							}
							{
								var __t_tag_76 *Constructor_Main_T = (_dollar_clause3_3).V3
								_ = __t_tag_76
								var __t_and_78 bool = false
								if __t_tag_76 != nil {
									var __t_tag_77 uint32 = ((_dollar_clause3_3).V3).V0
									_ = __t_tag_77
									__t_and_78 = (uint32(__t_tag_77) == 3558538316)
								}
								if __t_and_78 {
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
										__slab_ptr_73.V1 = _dollar_clause1_1
										__slab_ptr_73.V2 = _dollar_clause2_2
										__slab_ptr_73.V3 = (_dollar_clause3_3).V1
										return __slab_ptr_73
									}()
									__slab_ptr_75.V2 = (_dollar_clause3_3).V2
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
										__slab_ptr_74.V1 = ((_dollar_clause3_3).V3).V1
										__slab_ptr_74.V2 = ((_dollar_clause3_3).V3).V2
										__slab_ptr_74.V3 = ((_dollar_clause3_3).V3).V3
										return __slab_ptr_74
									}()
									return __slab_ptr_75
								}
							}
							{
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
								__slab_ptr_76.V0 = _dollar_clause0_0
								__slab_ptr_76.V1 = _dollar_clause1_1
								__slab_ptr_76.V2 = _dollar_clause2_2
								__slab_ptr_76.V3 = _dollar_clause3_3
								return __slab_ptr_76
							}
						}
					}
					{
						var __t_tag_80 *Constructor_Main_T = (_dollar_clause3_3).V3
						_ = __t_tag_80
						var __t_and_82 bool = false
						if __t_tag_80 != nil {
							var __t_tag_81 uint32 = ((_dollar_clause3_3).V3).V0
							_ = __t_tag_81
							__t_and_82 = (uint32(__t_tag_81) == 3558538316)
						}
						if __t_and_82 {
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
								__slab_ptr_77.V1 = _dollar_clause1_1
								__slab_ptr_77.V2 = _dollar_clause2_2
								__slab_ptr_77.V3 = (_dollar_clause3_3).V1
								return __slab_ptr_77
							}()
							__slab_ptr_79.V2 = (_dollar_clause3_3).V2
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
								__slab_ptr_78.V1 = ((_dollar_clause3_3).V3).V1
								__slab_ptr_78.V2 = ((_dollar_clause3_3).V3).V2
								__slab_ptr_78.V3 = ((_dollar_clause3_3).V3).V3
								return __slab_ptr_78
							}()
							return __slab_ptr_79
						}
					}
					{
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
						__slab_ptr_80.V0 = _dollar_clause0_0
						__slab_ptr_80.V1 = _dollar_clause1_1
						__slab_ptr_80.V2 = _dollar_clause2_2
						__slab_ptr_80.V3 = _dollar_clause3_3
						return __slab_ptr_80
					}
				}
			}
			{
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
				__slab_ptr_81.V0 = _dollar_clause0_0
				__slab_ptr_81.V1 = _dollar_clause1_1
				__slab_ptr_81.V2 = _dollar_clause2_2
				__slab_ptr_81.V3 = _dollar_clause3_3
				return __slab_ptr_81
			}
		}
	}
	{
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
		__slab_ptr_82.V0 = _dollar_clause0_0
		__slab_ptr_82.V1 = _dollar_clause1_1
		__slab_ptr_82.V2 = _dollar_clause2_2
		__slab_ptr_82.V3 = _dollar_clause3_3
		return __slab_ptr_82
	}
}

func Call_Main_balance(_dollar_clause0_0 uint32, _dollar_clause1_1 *Constructor_Main_T, _dollar_clause2_2 int64, _dollar_clause3_3 *Constructor_Main_T) *Constructor_Main_T {
	__rslab := struct {
		S0 []Constructor_Main_T
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main_balance___gopurs_rslab(_dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3, &__rslab)
}

func Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0 int64, _dollar_clause0_3 *Constructor_Main_T, __rslab *struct {
	S0 []Constructor_Main_T
	I0 int
	C0 int
}) *Constructor_Main_T {
	if _dollar_clause0_3 == nil {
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
			if (__cap_0) < ((_dollar_clause0_3).V2) {
				return Call_Main_balance___gopurs_rslab((_dollar_clause0_3).V0, Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0, (_dollar_clause0_3).V1, __rslab), (_dollar_clause0_3).V2, (_dollar_clause0_3).V3, __rslab)
			}
		}
		{
			{
				if (__cap_0) > ((_dollar_clause0_3).V2) {
					return Call_Main_balance___gopurs_rslab((_dollar_clause0_3).V0, (_dollar_clause0_3).V1, (_dollar_clause0_3).V2, Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0, (_dollar_clause0_3).V3, __rslab), __rslab)
				}
			}
			{
				return _dollar_clause0_3
			}
		}
	}
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, _dollar_clause0_3 *Constructor_Main_T) *Constructor_Main_T {
	__rslab := struct {
		S0 []Constructor_Main_T
		I0 int
		C0 int
	}{C0: 1}
	return Call_Main___gopurs_localrec_1___gopurs_rslab(__cap_0, _dollar_clause0_3, &__rslab)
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

func Call_Main_buildTree(_dollar_clause0_0_loop int64, _dollar_clause1_1_loop *Constructor_Main_T) *Constructor_Main_T {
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
		var _dollar_clause0_0 int64 = _dollar_clause0_0_loop
		_ = _dollar_clause0_0
		var _dollar_clause1_1 *Constructor_Main_T = _dollar_clause1_1_loop
		_ = _dollar_clause1_1
		{
			if (_dollar_clause0_0) == (int64(0)) {
				return _dollar_clause1_1
			}
		}
		{
			_dollar_clause0_0_loop = gopurs_runtime.IntSub(_dollar_clause0_0, int64(1))
			_dollar_clause1_1_loop = Call_Main_insert___gopurs_rslab(_dollar_clause0_0, _dollar_clause1_1, &__rslab_h_0)
			continue buildTree
		}
	}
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

func Call_Main_depth(_dollar_clause0_0 *Constructor_Main_T) int64 {
	if _dollar_clause0_0 == nil {
		return int64(0)
	} else {
		__local_var_1_0 := int64(0)
		_ = __local_var_1_0
		if __nc___local_var_1_0 := (_dollar_clause0_0).V1; __nc___local_var_1_0 != nil {
			__local_var_1_0 = Call_Main_depth(__nc___local_var_1_0)
		}
		__local_var_2_1 := int64(0)
		_ = __local_var_2_1
		if __nc___local_var_2_1 := (_dollar_clause0_0).V3; __nc___local_var_2_1 != nil {
			__local_var_2_1 = Call_Main_depth(__nc___local_var_2_1)
		}
		{
			if (__local_var_1_0) > (__local_var_2_1) {
				return gopurs_runtime.IntAdd(int64(1), __local_var_1_0)
			}
		}
		{
			return gopurs_runtime.IntAdd(int64(1), __local_var_2_1)
		}
	}
}
