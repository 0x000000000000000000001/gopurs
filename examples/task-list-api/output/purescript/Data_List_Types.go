package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

var cache_Data_List_Types_Nil gopurs_runtime.Value
var once_Data_List_Types_Nil sync.Once

func Get_Data_List_Types_Nil() gopurs_runtime.Value {
	once_Data_List_Types_Nil.Do(func() {
		cache_Data_List_Types_Nil = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}
	})
	return cache_Data_List_Types_Nil
}

//go:noinline
func Get_Data_List_Types_Cons() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(value0 gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Func(func(value1 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, value0, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](value1)}))}
		})
	})
}

func Get_Data_List_Types_NonEmptyList() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 3111306138, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_3123684004_1293498952(Call_Data_List_Types_NonEmptyList(Rebox_Data_List_Types_1293498952_3123684004(gopurs_runtime.CoerceToStruct[Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]](x_0_box)))))}
	})
}

func Get_Data_List_Types_listMap() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_List_Types_listMap)
}

var cache_Data_List_Types_functorList gopurs_runtime.Value
var once_Data_List_Types_functorList sync.Once

func Get_Data_List_Types_functorList() gopurs_runtime.Value {
	once_Data_List_Types_functorList.Do(func() {
		cache_Data_List_Types_functorList = gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_3262795586_2812149806((&Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, Get_Data_List_Types_listMap()})))}
	})
	return cache_Data_List_Types_functorList
}

var cache_Data_List_Types_foldableList gopurs_runtime.Value
var once_Data_List_Types_foldableList sync.Once

func Get_Data_List_Types_foldableList() gopurs_runtime.Value {
	once_Data_List_Types_foldableList.Do(func() {
		cache_Data_List_Types_foldableList = gopurs_runtime.Value{Type: 9, IntVal: 4280266298, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_1022383170_1680800814((&Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(dictMonoid_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Semigroup0_1_0 *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] = gopurs_runtime.CoerceToStruct[Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value]](gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictMonoid_0, "Semigroup0"), gopurs_runtime.Value{}))
			_ = Semigroup0_1_0
			mempty_2_1 := Call_Data_Monoid_mempty(dictMonoid_0)
			return gopurs_runtime.Func(func(f_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(Rebox_Data_List_Types_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V1, gopurs_runtime.Func(func(acc_4 gopurs_runtime.Value) gopurs_runtime.Value {
					__local_var_5_2 := gopurs_runtime.Apply(Semigroup0_1_0.V0, acc_4)
					return gopurs_runtime.Func(func(x_6 gopurs_runtime.Value) gopurs_runtime.Value {
						return gopurs_runtime.Apply(__local_var_5_2, gopurs_runtime.Apply(f_3, x_6))
					})
				}), mempty_2_1)
			})
		}), gopurs_runtime.Func(func(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
			var Call_local_Data_List_Types_go__go_1_3_2 func(gopurs_runtime.Value, *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value = func(b_2_loop gopurs_runtime.Value, v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) gopurs_runtime.Value {
			go__go_1_3_2:
				for {
					if false {
						continue go__go_1_3_2
					}
					var b_2 gopurs_runtime.Value = b_2_loop
					_ = b_2
					var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
					_ = v_3
					var __t4 gopurs_runtime.Value
					{
						if v_3 == nil {
							__t4 = b_2
							goto end_branch_4
						}
					}
					{
						if v_3 != nil {
							b_2_loop = gopurs_runtime.Apply2(f_0, b_2, (v_3).V0)
							v_3_loop = (v_3).V1
							continue go__go_1_3_2
							__t4 = func() gopurs_runtime.Value { panic("unreachable") }()
							goto end_branch_4
						}
					}
					{
						__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match")
					}
				end_branch_4:
					return __t4
				}
			}
			_ = Call_local_Data_List_Types_go__go_1_3_2
			var go__go_1_3_2 gopurs_runtime.Value
			_ = go__go_1_3_2
			go__go_1_3_2 = gopurs_runtime.Func2(func(b_2_loop_val gopurs_runtime.Value, v_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return Call_local_Data_List_Types_go__go_1_3_2(b_2_loop_val, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_3_loop_val))
			})
			return go__go_1_3_2
		}), gopurs_runtime.Func2(func(f_0 gopurs_runtime.Value, b_1 gopurs_runtime.Value) gopurs_runtime.Value {
			__local_var_2_5 := gopurs_runtime.Apply2(Rebox_Data_List_Types_1680800814_1022383170(gopurs_runtime.CoerceToStruct[Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]](Get_Data_List_Types_foldableList())).V1, gopurs_runtime.Func2(func(b_2 gopurs_runtime.Value, a_3 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply2(f_0, a_3, b_2)
			}), b_1)
			_ = __local_var_2_5
			var Call_local_Data_List_Types_go__go_3_6_3 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
				var __slab_0 []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
				var __slab_idx_0 int
				__slab_cap_0 := 1
			go__go_3_6_3:
				for {
					if false {
						continue go__go_3_6_3
					}
					var v_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_4_loop
					_ = v_4
					var v1_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_5_loop
					_ = v1_5
					var __t7 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
					{
						if v1_5 == nil {
							__t7 = v_4
							goto end_branch_7
						}
					}
					{
						if v1_5 != nil {
							var __slab_ptr_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
							if (__slab_idx_0) < (len(__slab_0)) {
								__slab_ptr_0 = &__slab_0[__slab_idx_0]
								__slab_idx_0++
							} else {
								if (__slab_cap_0) == (1) {
									__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
									__slab_cap_0 = 4
								} else {
									__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
									__slab_ptr_0 = &__slab_0[0]
									__slab_idx_0 = 1
									if __slab_cap_0 < 4096 {
										__slab_cap_0 <<= 1
									}
								}
							}
							__slab_ptr_0.Rc = 1
							__slab_ptr_0.V0 = (v1_5).V0
							__slab_ptr_0.V1 = v_4
							v_4_loop = __slab_ptr_0
							v1_5_loop = (v1_5).V1
							continue go__go_3_6_3
							__t7 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
							goto end_branch_7
						}
					}
					{
						__t7 = gopurs_runtime.Fail[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]("Failed pattern match")
					}
				end_branch_7:
					return __t7
				}
			}
			_ = Call_local_Data_List_Types_go__go_3_6_3
			var go__go_3_6_3 gopurs_runtime.Value
			_ = go__go_3_6_3
			go__go_3_6_3 = gopurs_runtime.Func2(func(v_4_loop_val gopurs_runtime.Value, v1_5_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_Types_go__go_3_6_3(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_4_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_5_loop_val)))}
			})
			__local_var_4_8 := gopurs_runtime.Apply(go__go_3_6_3, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
			return gopurs_runtime.Func(func(x_5 gopurs_runtime.Value) gopurs_runtime.Value {
				return gopurs_runtime.Apply(__local_var_2_5, gopurs_runtime.Apply(__local_var_4_8, x_5))
			})
		})})))}
	})
	return cache_Data_List_Types_foldableList
}

var cache_Data_List_Types_semigroupList gopurs_runtime.Value
var once_Data_List_Types_semigroupList sync.Once

func Get_Data_List_Types_semigroupList() gopurs_runtime.Value {
	once_Data_List_Types_semigroupList.Do(func() {
		cache_Data_List_Types_semigroupList = gopurs_runtime.Value{Type: 9, IntVal: 2053112122, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_4022093634_4179793454((&Constructor_Data_Semigroup_Semigroup[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				listFold_2_cur := Call_Data_List_Types___gopurs_localrec_5((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0))
				_ = listFold_2_cur
				listFold_2_acc := ys_1
				for ; listFold_2_cur != nil; listFold_2_cur = listFold_2_cur.V1 {
					listFold_2_snap := listFold_2_acc
					_ = listFold_2_snap
					listFold_2_v := listFold_2_cur.V0
					_ = listFold_2_v
					listFold_2_acc = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, listFold_2_v, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](listFold_2_snap)}))}
				}
				return listFold_2_acc
			}()
		})})))}
	})
	return cache_Data_List_Types_semigroupList
}

func Get_Data_List_Types_showList() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_List_Types_showList)
}

func Get_Data_List_Types_showNonEmptyList() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Data_List_Types_showNonEmptyList)
}

var cache_Data_List_Types_altList gopurs_runtime.Value
var once_Data_List_Types_altList sync.Once

func Get_Data_List_Types_altList() gopurs_runtime.Value {
	once_Data_List_Types_altList.Do(func() {
		cache_Data_List_Types_altList = gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_257347157_3421983481((&Constructor_Control_Alt_Alt[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_List_Types_functorList()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 929368378, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Data_Functor_Functor[gopurs_runtime.Value]](Get_Data_List_Types_functorList()))}
		}), gopurs_runtime.Func2(func(xs_0 gopurs_runtime.Value, ys_1 gopurs_runtime.Value) gopurs_runtime.Value {
			return func() gopurs_runtime.Value {
				listFold_2_cur := Call_Data_List_Types___gopurs_localrec_9((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](xs_0))
				_ = listFold_2_cur
				listFold_2_acc := ys_1
				for ; listFold_2_cur != nil; listFold_2_cur = listFold_2_cur.V1 {
					listFold_2_snap := listFold_2_acc
					_ = listFold_2_snap
					listFold_2_v := listFold_2_cur.V0
					_ = listFold_2_v
					listFold_2_acc = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((&Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{1, listFold_2_v, gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](listFold_2_snap)}))}
				}
				return listFold_2_acc
			}()
		})})))}
	})
	return cache_Data_List_Types_altList
}

var cache_Data_List_Types_plusList gopurs_runtime.Value
var once_Data_List_Types_plusList sync.Once

func Get_Data_List_Types_plusList() gopurs_runtime.Value {
	once_Data_List_Types_plusList.Do(func() {
		cache_Data_List_Types_plusList = gopurs_runtime.Value{Type: 9, IntVal: 3709470893, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_2173899317_3706288089((&Constructor_Control_Plus_Plus[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(_dollar___unused_0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](Get_Data_List_Types_altList()))}
		}), func(_dollar___unused_0 struct{}) gopurs_runtime.Value {
			return gopurs_runtime.Value{Type: 9, IntVal: 4060500237, UnsafePtr: unsafe.Pointer(gopurs_runtime.CoerceToStruct[Constructor_Control_Alt_Alt[gopurs_runtime.Value]](Get_Data_List_Types_altList()))}
		}), gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))}})))}
	})
	return cache_Data_List_Types_plusList
}

type Constructor_Data_List_Types_Nil[T_a any] struct {
	Rc uint32
}

type Constructor_Data_List_Types_Cons[T_a any] struct {
	Rc uint32
	V0 T_a
	V1 *Constructor_Data_List_Types_Cons[T_a]
}

func Call_Data_List_Types_NonEmptyList(x_0 *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	return x_0
}

func Call_Data_List_Types_listMap(f_0 gopurs_runtime.Value) gopurs_runtime.Value {
	var Call_local_Data_List_Types_chunkedRevMap_1_0_0 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v_2_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		var __slab_0 []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var __slab_idx_0 int
		__slab_cap_0 := 1
	chunkedRevMap_1_0_0:
		for {
			if false {
				continue chunkedRevMap_1_0_0
			}
			var v_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_2_loop
			_ = v_2
			var v1_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_3_loop
			_ = v1_3
			var __t19 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			{
				var __t_and_18 bool = false
				if v1_3 != nil {
					var __t_tag_15 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v1_3).V1
					_ = __t_tag_15
					var __t_and_17 bool = false
					if __t_tag_15 != nil {
						var __t_tag_16 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((v1_3).V1).V1
						_ = __t_tag_16
						__t_and_17 = (__t_tag_16 != nil)
					}
					__t_and_18 = __t_and_17
				}
				if __t_and_18 {
					var __slab_ptr_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
					if (__slab_idx_0) < (len(__slab_0)) {
						__slab_ptr_0 = &__slab_0[__slab_idx_0]
						__slab_idx_0++
					} else {
						if (__slab_cap_0) == (1) {
							__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
							__slab_cap_0 = 4
						} else {
							__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
							__slab_ptr_0 = &__slab_0[0]
							__slab_idx_0 = 1
							if __slab_cap_0 < 4096 {
								__slab_cap_0 <<= 1
							}
						}
					}
					__slab_ptr_0.Rc = 1
					__slab_ptr_0.V0 = gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(v1_3)}
					__slab_ptr_0.V1 = v_2
					v_2_loop = __slab_ptr_0
					v1_3_loop = (((v1_3).V1).V1).V1
					continue chunkedRevMap_1_0_0
					__t19 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
					goto end_branch_19
				}
			}
			{
				var Call_local_Data_List_Types_reverseUnrolledMap_4_1_1 func(*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = func(v2_5_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v3_6_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
					var __slab_0 []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
					var __slab_idx_0 int
					__slab_cap_0 := 1
				reverseUnrolledMap_4_1_1:
					for {
						if false {
							continue reverseUnrolledMap_4_1_1
						}
						var v2_5 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v2_5_loop
						_ = v2_5
						var v3_6 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v3_6_loop
						_ = v3_6
						var __t8 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
						{
							var __t_and_7 bool = false
							if v2_5 != nil {
								var __t_tag_2 gopurs_runtime.Value = (v2_5).V0
								_ = __t_tag_2
								var __t_and_6 bool = false
								if __t_tag_2.Type == 9 && __t_tag_2.IntVal == 1358893437 && __t_tag_2.UnsafePtr != nil {
									var __t_tag_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])((v2_5).V0.UnsafePtr).V1
									_ = __t_tag_3
									var __t_and_5 bool = false
									if __t_tag_3 != nil {
										var __t_tag_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])((v2_5).V0.UnsafePtr).V1).V1
										_ = __t_tag_4
										__t_and_5 = (__t_tag_4 != nil)
									}
									__t_and_6 = __t_and_5
								}
								__t_and_7 = __t_and_6
							}
							if __t_and_7 {
								v2_5_loop = (v2_5).V1
								var __slab_ptr_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
								if (__slab_idx_0) < (len(__slab_0)) {
									__slab_ptr_0 = &__slab_0[__slab_idx_0]
									__slab_idx_0++
								} else {
									if (__slab_cap_0) == (1) {
										__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
										__slab_cap_0 = 4
									} else {
										__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
										__slab_ptr_0 = &__slab_0[0]
										__slab_idx_0 = 1
										if __slab_cap_0 < 4096 {
											__slab_cap_0 <<= 1
										}
									}
								}
								__slab_ptr_0.Rc = 1
								__slab_ptr_0.V0 = gopurs_runtime.Apply(f_0, (((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])((v2_5).V0.UnsafePtr).V1).V1).V0)
								__slab_ptr_0.V1 = v3_6
								var __slab_ptr_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
								if (__slab_idx_0) < (len(__slab_0)) {
									__slab_ptr_1 = &__slab_0[__slab_idx_0]
									__slab_idx_0++
								} else {
									if (__slab_cap_0) == (1) {
										__slab_ptr_1 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
										__slab_cap_0 = 4
									} else {
										__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
										__slab_ptr_1 = &__slab_0[0]
										__slab_idx_0 = 1
										if __slab_cap_0 < 4096 {
											__slab_cap_0 <<= 1
										}
									}
								}
								__slab_ptr_1.Rc = 1
								__slab_ptr_1.V0 = gopurs_runtime.Apply(f_0, ((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])((v2_5).V0.UnsafePtr).V1).V0)
								__slab_ptr_1.V1 = __slab_ptr_0
								var __slab_ptr_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
								if (__slab_idx_0) < (len(__slab_0)) {
									__slab_ptr_2 = &__slab_0[__slab_idx_0]
									__slab_idx_0++
								} else {
									if (__slab_cap_0) == (1) {
										__slab_ptr_2 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
										__slab_cap_0 = 4
									} else {
										__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
										__slab_ptr_2 = &__slab_0[0]
										__slab_idx_0 = 1
										if __slab_cap_0 < 4096 {
											__slab_cap_0 <<= 1
										}
									}
								}
								__slab_ptr_2.Rc = 1
								__slab_ptr_2.V0 = gopurs_runtime.Apply(f_0, (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])((v2_5).V0.UnsafePtr).V0)
								__slab_ptr_2.V1 = __slab_ptr_1
								v3_6_loop = __slab_ptr_2
								continue reverseUnrolledMap_4_1_1
								__t8 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
								goto end_branch_8
							}
						}
						{
							__t8 = v3_6
						}
					end_branch_8:
						return __t8
					}
				}
				_ = Call_local_Data_List_Types_reverseUnrolledMap_4_1_1
				var __t14 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
				{
					if v1_3 != nil {
						var __t13 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
						{
							var __t_tag_9 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v1_3).V1
							_ = __t_tag_9
							if __t_tag_9 != nil {
								var __t11 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
								{
									var __t_tag_10 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = ((v1_3).V1).V1
									_ = __t_tag_10
									if __t_tag_10 == nil {
										var __slab_ptr_1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
										if (__slab_idx_0) < (len(__slab_0)) {
											__slab_ptr_1 = &__slab_0[__slab_idx_0]
											__slab_idx_0++
										} else {
											if (__slab_cap_0) == (1) {
												__slab_ptr_1 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
												__slab_cap_0 = 4
											} else {
												__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
												__slab_ptr_1 = &__slab_0[0]
												__slab_idx_0 = 1
												if __slab_cap_0 < 4096 {
													__slab_cap_0 <<= 1
												}
											}
										}
										__slab_ptr_1.Rc = 1
										__slab_ptr_1.V0 = gopurs_runtime.Apply(f_0, ((v1_3).V1).V0)
										__slab_ptr_1.V1 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
										var __slab_ptr_2 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
										if (__slab_idx_0) < (len(__slab_0)) {
											__slab_ptr_2 = &__slab_0[__slab_idx_0]
											__slab_idx_0++
										} else {
											if (__slab_cap_0) == (1) {
												__slab_ptr_2 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
												__slab_cap_0 = 4
											} else {
												__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
												__slab_ptr_2 = &__slab_0[0]
												__slab_idx_0 = 1
												if __slab_cap_0 < 4096 {
													__slab_cap_0 <<= 1
												}
											}
										}
										__slab_ptr_2.Rc = 1
										__slab_ptr_2.V0 = gopurs_runtime.Apply(f_0, (v1_3).V0)
										__slab_ptr_2.V1 = __slab_ptr_1
										__t11 = __slab_ptr_2
										goto end_branch_11
									}
								}
								{
									__t11 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
								}
							end_branch_11:
								__t13 = __t11
								goto end_branch_13
							}
						}
						{
							var __t_tag_12 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = (v1_3).V1
							_ = __t_tag_12
							if __t_tag_12 == nil {
								var __slab_ptr_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
								if (__slab_idx_0) < (len(__slab_0)) {
									__slab_ptr_3 = &__slab_0[__slab_idx_0]
									__slab_idx_0++
								} else {
									if (__slab_cap_0) == (1) {
										__slab_ptr_3 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
										__slab_cap_0 = 4
									} else {
										__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
										__slab_ptr_3 = &__slab_0[0]
										__slab_idx_0 = 1
										if __slab_cap_0 < 4096 {
											__slab_cap_0 <<= 1
										}
									}
								}
								__slab_ptr_3.Rc = 1
								__slab_ptr_3.V0 = gopurs_runtime.Apply(f_0, (v1_3).V0)
								__slab_ptr_3.V1 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
								__t13 = __slab_ptr_3
								goto end_branch_13
							}
						}
						{
							__t13 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
						}
					end_branch_13:
						__t14 = __t13
						goto end_branch_14
					}
				}
				{
					__t14 = (*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil)
				}
			end_branch_14:
				__t19 = Call_local_Data_List_Types_reverseUnrolledMap_4_1_1(v_2, __t14)
			}
		end_branch_19:
			return __t19
		}
	}
	_ = Call_local_Data_List_Types_chunkedRevMap_1_0_0
	var chunkedRevMap_1_0_0 gopurs_runtime.Value
	_ = chunkedRevMap_1_0_0
	chunkedRevMap_1_0_0 = gopurs_runtime.Func2(func(v_2_loop_val gopurs_runtime.Value, v1_3_loop_val gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Call_local_Data_List_Types_chunkedRevMap_1_0_0(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v_2_loop_val), gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](v1_3_loop_val)))}
	})
	return gopurs_runtime.Apply(chunkedRevMap_1_0_0, gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer((*Constructor_Data_List_Types_Cons[gopurs_runtime.Value])(nil))})
}

func Call_Data_List_Types___gopurs_localrec_5(v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	var __slab_0 []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	var __slab_idx_0 int
	__slab_cap_0 := 1
go__go_2_0_4:
	for {
		if false {
			continue go__go_2_0_4
		}
		var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
		_ = v_3
		var v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_4_loop
		_ = v1_4
		var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		{
			if v1_4 == nil {
				__t1 = v_3
				goto end_branch_1
			}
		}
		{
			if v1_4 != nil {
				var __slab_ptr_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
				if (__slab_idx_0) < (len(__slab_0)) {
					__slab_ptr_0 = &__slab_0[__slab_idx_0]
					__slab_idx_0++
				} else {
					if (__slab_cap_0) == (1) {
						__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
						__slab_cap_0 = 4
					} else {
						__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
						__slab_ptr_0 = &__slab_0[0]
						__slab_idx_0 = 1
						if __slab_cap_0 < 4096 {
							__slab_cap_0 <<= 1
						}
					}
				}
				__slab_ptr_0.Rc = 1
				__slab_ptr_0.V0 = (v1_4).V0
				__slab_ptr_0.V1 = v_3
				v_3_loop = __slab_ptr_0
				v1_4_loop = (v1_4).V1
				continue go__go_2_0_4
				__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Fail[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]("Failed pattern match")
		}
	end_branch_1:
		return __t1
	}
}

//go:noinline
func Call_Data_List_Types___gopurs_cold_branch_6(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) gopurs_runtime.Value {
	listMap_0_fn := cold_arg_0
	_ = listMap_0_fn
	return gopurs_runtime.Str(gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Data_List_Types_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](cold_arg_1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)"))
}

func Call_Data_List_Types_showList(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
	show_1_0 := Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0))
	_ = show_1_0
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_3351995458_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t3 gopurs_runtime.Value
		{
			if v_2.Type == 9 && v_2.IntVal == 1358893437 && v_2.UnsafePtr == nil {
				__t3 = gopurs_runtime.StrWithCodeUnits("Nil", 3)
				goto end_branch_3
			}
		}
		__t3 = Call_Data_List_Types___gopurs_cold_branch_6(show_1_0, v_2)
	end_branch_3:
		return __t3
	})})))}
}

//go:noinline
func Call_Data_List_Types___gopurs_cold_branch_7(cold_arg_0 gopurs_runtime.Value, cold_arg_1 gopurs_runtime.Value) string {
	listMap_0_fn := cold_arg_0
	_ = listMap_0_fn
	return gopurs_runtime.ConcatString3("(", Call_Data_Foldable_intercalate__211762506(" : ", Rebox_Data_List_Types_849153993_128126966(func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
		listMap_0_cur := gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]((*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(cold_arg_1.UnsafePtr).V1)
		_ = listMap_0_cur
		var listMap_0_head *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		var listMap_0_sidx int
		listMap_0_scap := 64
		for ; listMap_0_cur != nil; listMap_0_cur = listMap_0_cur.V1 {
			var listMap_0_node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
			if (listMap_0_sidx) < (len(listMap_0_slab)) {
				listMap_0_node = &listMap_0_slab[listMap_0_sidx]
				listMap_0_sidx++
			} else {
				listMap_0_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], listMap_0_scap)
				listMap_0_node = &listMap_0_slab[0]
				listMap_0_sidx = 1
				if listMap_0_scap < 4096 {
					listMap_0_scap <<= 1
				}
			}
			listMap_0_node.Rc = 1
			listMap_0_node.V0 = gopurs_runtime.Apply(listMap_0_fn, listMap_0_cur.V0)
			if listMap_0_tail == nil {
				listMap_0_head = listMap_0_node
				listMap_0_tail = listMap_0_node
			} else {
				listMap_0_tail.V1 = listMap_0_node
				listMap_0_tail = listMap_0_node
			}
		}
		return listMap_0_head
	}())), " : Nil)")
}

func Call_Data_List_Types_showNonEmptyList(dictShow_0 gopurs_runtime.Value) gopurs_runtime.Value {
	show_1_0 := Call_Data_Show_show(gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](dictShow_0))
	_ = show_1_0
	return gopurs_runtime.Value{Type: 9, IntVal: 1835580986, UnsafePtr: unsafe.Pointer(Rebox_Data_List_Types_4061813263_1386611502((&Constructor_Data_Show_Show[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]{1, gopurs_runtime.Func(func(v_2 gopurs_runtime.Value) gopurs_runtime.Value {
		var __t4 string
		{
			var __t_tag_3 gopurs_runtime.Value = (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V1
			_ = __t_tag_3
			if __t_tag_3.Type == 9 && __t_tag_3.IntVal == 1358893437 && __t_tag_3.UnsafePtr == nil {
				__t4 = "Nil"
				goto end_branch_4
			}
		}
		__t4 = Call_Data_List_Types___gopurs_cold_branch_7(show_1_0, v_2)
	end_branch_4:
		return gopurs_runtime.Str(gopurs_runtime.ConcatString(gopurs_runtime.ConcatString4("(NonEmptyList (NonEmpty ", gopurs_runtime.Apply(gopurs_runtime.RecordGet(dictShow_0, "show"), (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(v_2.UnsafePtr).V0).StrVal(), " ", __t4), "))"))
	})})))}
}

func Call_Data_List_Types___gopurs_localrec_9(v_3_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value], v1_4_loop *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	var __slab_0 []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	var __slab_idx_0 int
	__slab_cap_0 := 1
go__go_2_0_8:
	for {
		if false {
			continue go__go_2_0_8
		}
		var v_3 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v_3_loop
		_ = v_3
		var v1_4 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] = v1_4_loop
		_ = v1_4
		var __t1 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		{
			if v1_4 == nil {
				__t1 = v_3
				goto end_branch_1
			}
		}
		{
			if v1_4 != nil {
				var __slab_ptr_0 *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
				if (__slab_idx_0) < (len(__slab_0)) {
					__slab_ptr_0 = &__slab_0[__slab_idx_0]
					__slab_idx_0++
				} else {
					if (__slab_cap_0) == (1) {
						__slab_ptr_0 = new(Constructor_Data_List_Types_Cons[gopurs_runtime.Value])
						__slab_cap_0 = 4
					} else {
						__slab_0 = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], __slab_cap_0)
						__slab_ptr_0 = &__slab_0[0]
						__slab_idx_0 = 1
						if __slab_cap_0 < 4096 {
							__slab_cap_0 <<= 1
						}
					}
				}
				__slab_ptr_0.Rc = 1
				__slab_ptr_0.V0 = (v1_4).V0
				__slab_ptr_0.V1 = v_3
				v_3_loop = __slab_ptr_0
				v1_4_loop = (v1_4).V1
				continue go__go_2_0_8
				__t1 = func() *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] { panic("unreachable") }()
				goto end_branch_1
			}
		}
		{
			__t1 = gopurs_runtime.Fail[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]("Failed pattern match")
		}
	end_branch_1:
		return __t1
	}
}

func Rebox_Data_List_Types_1022383170_1680800814(in *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_1293498952_3123684004(in *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_1680800814_1022383170(in *Constructor_Data_Foldable_Foldable[gopurs_runtime.Value]) *Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Foldable_Foldable[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_2173899317_3706288089(in *Constructor_Control_Plus_Plus[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Control_Plus_Plus[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Plus_Plus[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_257347157_3421983481(in *Constructor_Control_Alt_Alt[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Control_Alt_Alt[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Alt_Alt[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_2812149806_3262795586(in *Constructor_Data_Functor_Functor[gopurs_runtime.Value]) *Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_3123684004_1293498952(in *Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]) *Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_NonEmpty_NonEmpty[gopurs_runtime.Value, gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_3262795586_2812149806(in *Constructor_Data_Functor_Functor[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Functor_Functor[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Functor_Functor[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_3351995458_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_3421983481_257347157(in *Constructor_Control_Alt_Alt[gopurs_runtime.Value]) *Constructor_Control_Alt_Alt[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]] {
	if in == nil {
		return nil
	}
	return (*Constructor_Control_Alt_Alt[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_4022093634_4179793454(in *Constructor_Data_Semigroup_Semigroup[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value]]) *Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Semigroup_Semigroup[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_4061813263_1386611502(in *Constructor_Data_Show_Show[*Constructor_Data_NonEmpty_NonEmpty[*Constructor_Data_List_Types_Cons[gopurs_runtime.Value], gopurs_runtime.Value]]) *Constructor_Data_Show_Show[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[gopurs_runtime.Value])(unsafe.Pointer(in))
}

func Rebox_Data_List_Types_849153993_128126966(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[string] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[string]{}
	out.V0 = in.V0.StrVal()
	out.V1 = Rebox_Data_List_Types_849153993_128126966(in.V1)
	return out
}
