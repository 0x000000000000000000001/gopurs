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
		cache_Main_act = Call_Effect_Console_logShow(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt()), gopurs_runtime.Int(Call_Main_depth(Call_Main_buildTree(int64(100000), (*Constructor_Main_T)(nil)))))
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

func Call_Main_balance(_dollar_clause0_0 uint32, _dollar_clause1_1 *Constructor_Main_T, _dollar_clause2_2 int64, _dollar_clause3_3 *Constructor_Main_T) *Constructor_Main_T {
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
											return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause1_1).V1).V1, ((_dollar_clause1_1).V1).V2, ((_dollar_clause1_1).V1).V3}), (_dollar_clause1_1).V2, (&Constructor_Main_T{1, uint32(4250879068), (_dollar_clause1_1).V3, _dollar_clause2_2, _dollar_clause3_3})})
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
													return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), (_dollar_clause1_1).V1, (_dollar_clause1_1).V2, ((_dollar_clause1_1).V3).V1}), ((_dollar_clause1_1).V3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause1_1).V3).V3, _dollar_clause2_2, _dollar_clause3_3})})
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
																	return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
																	return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
																}
															}
															{
																return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
															return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
														}
													}
													{
														return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
													}
												}
											}
											{
												return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
															return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
															return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
														}
													}
													{
														return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
													return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
												}
											}
											{
												return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
											}
										}
									}
									{
										return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
											return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), (_dollar_clause1_1).V1, (_dollar_clause1_1).V2, ((_dollar_clause1_1).V3).V1}), ((_dollar_clause1_1).V3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause1_1).V3).V3, _dollar_clause2_2, _dollar_clause3_3})})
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
															return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
															return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
														}
													}
													{
														return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
													return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
												}
											}
											{
												return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
											}
										}
									}
									{
										return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
													return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
													return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
												}
											}
											{
												return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
											return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
										}
									}
									{
										return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
									}
								}
							}
							{
								return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
											return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
											return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
										}
									}
									{
										return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
									return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
								}
							}
							{
								return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
							}
						}
					}
					{
						return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
									return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, ((_dollar_clause3_3).V1).V1}), ((_dollar_clause3_3).V1).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V1).V3, (_dollar_clause3_3).V2, (_dollar_clause3_3).V3})})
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
									return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
								}
							}
							{
								return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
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
							return (&Constructor_Main_T{1, uint32(3558538316), (&Constructor_Main_T{1, uint32(4250879068), _dollar_clause1_1, _dollar_clause2_2, (_dollar_clause3_3).V1}), (_dollar_clause3_3).V2, (&Constructor_Main_T{1, uint32(4250879068), ((_dollar_clause3_3).V3).V1, ((_dollar_clause3_3).V3).V2, ((_dollar_clause3_3).V3).V3})})
						}
					}
					{
						return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
					}
				}
			}
			{
				return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
			}
		}
	}
	{
		return (&Constructor_Main_T{1, _dollar_clause0_0, _dollar_clause1_1, _dollar_clause2_2, _dollar_clause3_3})
	}
}

func Call_Main___gopurs_localrec_1(__cap_0 int64, _dollar_clause0_3 *Constructor_Main_T) *Constructor_Main_T {
	if _dollar_clause0_3 == nil {
		return (&Constructor_Main_T{1, uint32(3558538316), (*Constructor_Main_T)(nil), __cap_0, (*Constructor_Main_T)(nil)})
	} else {
		{
			if (__cap_0) < ((_dollar_clause0_3).V2) {
				return Call_Main_balance((_dollar_clause0_3).V0, Call_Main___gopurs_localrec_1(__cap_0, (_dollar_clause0_3).V1), (_dollar_clause0_3).V2, (_dollar_clause0_3).V3)
			}
		}
		{
			{
				if (__cap_0) > ((_dollar_clause0_3).V2) {
					return Call_Main_balance((_dollar_clause0_3).V0, (_dollar_clause0_3).V1, (_dollar_clause0_3).V2, Call_Main___gopurs_localrec_1(__cap_0, (_dollar_clause0_3).V3))
				}
			}
			{
				return _dollar_clause0_3
			}
		}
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
			_dollar_clause1_1_loop = Call_Main_insert(_dollar_clause0_0, _dollar_clause1_1)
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
