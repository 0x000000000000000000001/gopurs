package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	sync "sync"
	unsafe "unsafe"
)

type GRec_Main_1705206073 = struct {
	P_offset int64
	P_row    int64
}

var cache_Main_Leftward gopurs_runtime.Value
var once_Main_Leftward sync.Once

func Get_Main_Leftward() gopurs_runtime.Value {
	once_Main_Leftward.Do(func() {
		cache_Main_Leftward = gopurs_runtime.Value{Type: 9, IntVal: int64(1170353925), UnsafePtr: nil}
	})
	return cache_Main_Leftward
}

var cache_Main_Rightward gopurs_runtime.Value
var once_Main_Rightward sync.Once

func Get_Main_Rightward() gopurs_runtime.Value {
	once_Main_Rightward.Do(func() {
		cache_Main_Rightward = gopurs_runtime.Value{Type: 9, IntVal: int64(1220419870), UnsafePtr: nil}
	})
	return cache_Main_Rightward
}

var cache_Main_Stationary gopurs_runtime.Value
var once_Main_Stationary sync.Once

func Get_Main_Stationary() gopurs_runtime.Value {
	once_Main_Stationary.Do(func() {
		cache_Main_Stationary = gopurs_runtime.Value{Type: 9, IntVal: int64(736340654), UnsafePtr: nil}
	})
	return cache_Main_Stationary
}

func Get_Main_makeStack() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(size_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3475607551_849153993(Call_Main_makeStack(size_0_box.IntVal, seed_1_box.IntVal)))}
	})
}

func Get_Main_sumStack() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(stack_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumStack(Rebox_Main_849153993_3475607551(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](stack_0_box))))
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, size_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_run(count_0_box.IntVal, size_1_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		seedRef_1_0 := gopurs_runtime.NewEffectRef(gopurs_runtime.Int(int64(3)))
		refRd_st_2 := gopurs_runtime.AsEffectRef(seedRef_1_0)
		refRd_st_2.Mu.Lock()
		refRd_val_2 := refRd_st_2.Val
		refRd_st_2.Mu.Unlock()
		seed_2_1 := refRd_val_2
		__local_var_3_3 := Call_Main_sumStack(Call_Main_makeStack(int64(3), seed_2_1.IntVal))
		message_4_4 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(21)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_3_3))
		result_5_5 := (__local_var_3_3) == (int64(21))
		_ = result_5_5
		__local_var_6_6 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_4_4))
		_ = __local_var_6_6
		var __t9 gopurs_runtime.Value
		if (result_5_5) != (true) {
			__t9 = gopurs_runtime.Apply(__local_var_6_6, gopurs_runtime.Value{})
		} else {
			__t9 = Get_Data_Unit_unit()
		}
		_unused21_7_8 := __t9
		_ = _unused21_7_8
		__ffi_effect_arg_11 := message_4_4
		__ffi_effect_arg_12 := result_5_5
		_unused12_7_7 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_11, __ffi_effect_arg_12)
		_ = _unused12_7_7
		__local_var_8_13 := Call_Main_sumStack(Call_Main_makeStack(int64(0), seed_2_1.IntVal))
		message_9_14 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(0)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_8_13))
		result_10_15 := (__local_var_8_13) == (int64(0))
		_ = result_10_15
		__local_var_11_16 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_9_14))
		_ = __local_var_11_16
		var __t19 gopurs_runtime.Value
		if (result_10_15) != (true) {
			__t19 = gopurs_runtime.Apply(__local_var_11_16, gopurs_runtime.Value{})
		} else {
			__t19 = Get_Data_Unit_unit()
		}
		_unused21_12_18 := __t19
		_ = _unused21_12_18
		__ffi_effect_arg_21 := message_9_14
		__ffi_effect_arg_22 := result_10_15
		_unused17_12_17 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_21, __ffi_effect_arg_22)
		_ = _unused17_12_17
		__local_var_13_23 := Call_Main_run(seed_2_1.IntVal, int64(2))
		message_14_24 := gopurs_runtime.ConcatString4("Expected: ", Data_Show_ShowIntImpl(int64(30)), "\x0aActual:   ", Data_Show_ShowIntImpl(__local_var_13_23))
		result_15_25 := (__local_var_13_23) == (int64(30))
		_ = result_15_25
		__local_var_16_26 := gopurs_runtime.Apply(Get_Effect_Console_error(), gopurs_runtime.Str(message_14_24))
		_ = __local_var_16_26
		var __t29 gopurs_runtime.Value
		if (result_15_25) != (true) {
			__t29 = gopurs_runtime.Apply(__local_var_16_26, gopurs_runtime.Value{})
		} else {
			__t29 = Get_Data_Unit_unit()
		}
		_unused21_17_28 := __t29
		_ = _unused21_17_28
		__ffi_effect_arg_31 := message_14_24
		__ffi_effect_arg_32 := result_15_25
		_unused22_17_27 := Test_Assert_AssertImpl_runEffectWorker(__ffi_effect_arg_31, __ffi_effect_arg_32)
		_ = _unused22_17_27
		__ffi_effect_arg_34 := "Done"
		return Effect_Console_Log_runEffectWorker(__ffi_effect_arg_34)
	})
}

type Constructor_Main_Leftward struct {
	Rc uint32
}

type Constructor_Main_Rightward struct {
	Rc uint32
}

type Constructor_Main_Stationary struct {
	Rc uint32
}

func Call_Main_makeStack(size_0 int64, seed_1 int64) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]] {
	{
		var n_3_loop int64 = size_0
		_ = n_3_loop
		var rest_4_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]] = (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]])(nil)
		_ = rest_4_loop
		var __slab_0 []Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]
		var __slab_idx_0 int
		__slab_cap_0 := 1
		if __scLo, __scHi := int64(0), n_3_loop; __scHi > __scLo {
			if __scN := uint64(__scHi - __scLo); __scN > 1 {
				if __scN > 65536 {
					__scN = 65536
				}
				__slab_cap_0 = int(__scN)
			}
		}
		var __slab_1 []Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]]
		var __slab_idx_1 int
		__slab_cap_1 := 1
		if __scLo, __scHi := int64(0), n_3_loop; __scHi > __scLo {
			if __scN := uint64(__scHi - __scLo); __scN > 1 {
				if __scN > 65536 {
					__scN = 65536
				}
				__slab_cap_1 = int(__scN)
			}
		}
	go__go_2_0_0:
		for {
			if false {
				continue go__go_2_0_0
			}
			var n_3 int64 = n_3_loop
			_ = n_3
			var rest_4 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
				P_offset int64
				P_row    int64
			}, uint32]] = rest_4_loop
			_ = rest_4
			{
				if (n_3) <= (int64(0)) {
					return rest_4
				}
			}
			{
				var __t2 uint32
				{
					if ((n_3) % (int64(3))) == (0) {
						__t2 = uint32(736340654)
						goto end_branch_2
					}
				}
				{
					var __t1 uint32
					{
						if (gopurs_runtime.IntModPos64(n_3, int64(3))) == (int64(1)) {
							__t1 = uint32(1170353925)
							goto end_branch_1
						}
					}
					{
						__t1 = uint32(1220419870)
					}
				end_branch_1:
					__t2 = __t1
				}
			end_branch_2:
				n_3_loop = gopurs_runtime.IntSub(n_3, int64(1))
				var __slab_ptr_0 *Constructor_Data_Tuple_Tuple[struct {
					P_offset int64
					P_row    int64
				}, uint32]
				if (__slab_idx_0) < (len(__slab_0)) {
					__slab_ptr_0 = &__slab_0[__slab_idx_0]
					__slab_idx_0++
				} else {
					if (__slab_cap_0) == (1) {
						__slab_ptr_0 = new(Constructor_Data_Tuple_Tuple[struct {
							P_offset int64
							P_row    int64
						}, uint32])
						__slab_cap_0 = 4
					} else {
						__slab_0 = make([]Constructor_Data_Tuple_Tuple[struct {
							P_offset int64
							P_row    int64
						}, uint32], __slab_cap_0)
						__slab_ptr_0 = &__slab_0[0]
						__slab_idx_0 = 1
						if __slab_cap_0 < 4096 {
							__slab_cap_0 <<= 1
						}
					}
				}
				__slab_ptr_0.Rc = 1
				__slab_ptr_0.V0 = GRec_Main_1705206073{gopurs_runtime.IntAdd(seed_1, n_3), n_3}
				__slab_ptr_0.V1 = __t2
				var __slab_ptr_1 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
					P_offset int64
					P_row    int64
				}, uint32]]
				if (__slab_idx_1) < (len(__slab_1)) {
					__slab_ptr_1 = &__slab_1[__slab_idx_1]
					__slab_idx_1++
				} else {
					if (__slab_cap_1) == (1) {
						__slab_ptr_1 = new(Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
							P_offset int64
							P_row    int64
						}, uint32]])
						__slab_cap_1 = 4
					} else {
						__slab_1 = make([]Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
							P_offset int64
							P_row    int64
						}, uint32]], __slab_cap_1)
						__slab_ptr_1 = &__slab_1[0]
						__slab_idx_1 = 1
						if __slab_cap_1 < 4096 {
							__slab_cap_1 <<= 1
						}
					}
				}
				__slab_ptr_1.Rc = 1
				__slab_ptr_1.V0 = __slab_ptr_0
				__slab_ptr_1.V1 = rest_4
				rest_4_loop = __slab_ptr_1
				continue go__go_2_0_0
			}
		}
	}
}

func Call_Main_sumStack(stack_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]]) int64 {
	{
		var total_2_loop int64 = int64(0)
		_ = total_2_loop
		var _dollar_case_arg_0_3_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]] = stack_0
		_ = _dollar_case_arg_0_3_loop
	go__go_1_0_1:
		for {
			if false {
				continue go__go_1_0_1
			}
			var total_2 int64 = total_2_loop
			_ = total_2
			var _dollar_case_arg_0_3 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
				P_offset int64
				P_row    int64
			}, uint32]] = _dollar_case_arg_0_3_loop
			_ = _dollar_case_arg_0_3
			if _dollar_case_arg_0_3 == nil {
				return total_2
			} else {
				var __t4 int64
				var __t_sw_4_0 uint32 = ((_dollar_case_arg_0_3).V0).V1
				switch uint32(__t_sw_4_0) {
				case 1170353925:
					__t4 = int64(-1)
					goto end_branch_4
				case 1220419870:
					__t4 = int64(1)
					goto end_branch_4
				case 736340654:
					__t4 = int64(0)
					goto end_branch_4
				}
				{
					__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").IntVal
				}
			end_branch_4:
				total_2_loop = int64((((int32(total_2)) + (int32(((_dollar_case_arg_0_3).V0).V0.P_offset))) + (int32(((_dollar_case_arg_0_3).V0).V0.P_row))) + (int32(__t4)))
				_dollar_case_arg_0_3_loop = (_dollar_case_arg_0_3).V1
				continue go__go_1_0_1
			}
		}
	}
}

func Call_Main_run(count_0 int64, size_1 int64) int64 {
	{
		var n_3_loop int64 = count_0
		_ = n_3_loop
		var total_4_loop int64 = int64(0)
		_ = total_4_loop
	go__go_2_0_2:
		for {
			if false {
				continue go__go_2_0_2
			}
			var n_3 int64 = n_3_loop
			_ = n_3
			var total_4 int64 = total_4_loop
			_ = total_4
			{
				if (n_3) <= (int64(0)) {
					return total_4
				}
			}
			{
				n_3_loop = gopurs_runtime.IntSub(n_3, int64(1))
				total_4_loop = gopurs_runtime.IntAdd(total_4, Call_Main_sumStack(Call_Main_makeStack(size_1, gopurs_runtime.IntModPos64(n_3, int64(11)))))
				continue go__go_2_0_2
			}
		}
	}
}

var cache___gopurs_record_keys_Main_3 *gopurs_runtime.RecordKeys2 = gopurs_runtime.InternRecordKeys2("offset", "row")

func Get___gopurs_record_keys_Main_3() *gopurs_runtime.RecordKeys2 {
	return cache___gopurs_record_keys_Main_3
}

func Rebox_Main_138441832_2984966419(in *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]) *Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]{}
	out.V0 = UnboxRec_Main_1705206073(in.V0)
	out.V1 = uint32(in.V1.IntVal)
	return out
}

func Rebox_Main_2984966419_138441832(in *Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]) *Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]{}
	out.V0 = BoxRec_Main_1705206073(in.V0)
	out.V1 = gopurs_runtime.Value{Type: 9, IntVal: int64(in.V1), UnsafePtr: nil}
	return out
}

func Rebox_Main_3475607551_849153993(in *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]]) *Constructor_Data_List_Types_Cons[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	var _head, _tail *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	var _slab []Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
	var _sidx int
	_scap := 64
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		var _node *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]
		if _sidx < len(_slab) {
			_node = &_slab[_sidx]
			_sidx++
		} else {
			_slab = make([]Constructor_Data_List_Types_Cons[gopurs_runtime.Value], _scap)
			_node = &_slab[0]
			_sidx = 1
			if _scap < 4096 {
				_scap <<= 1
			}
		}
		_node.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_2984966419_138441832(_cur.V0))}
		if _tail == nil {
			_head = _node
			_tail = _node
		} else {
			_tail.V1 = _node
			_tail = _node
		}
	}
	return _head
}

func Rebox_Main_849153993_3475607551(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]] {
	if in == nil {
		return nil
	}
	var _head, _tail *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]]
	var _slab []Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]]
	var _sidx int
	_scap := 64
	for _cur := in; _cur != nil; _cur = _cur.V1 {
		var _node *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]]
		if _sidx < len(_slab) {
			_node = &_slab[_sidx]
			_sidx++
		} else {
			_slab = make([]Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
				P_offset int64
				P_row    int64
			}, uint32]], _scap)
			_node = &_slab[0]
			_sidx = 1
			if _scap < 4096 {
				_scap <<= 1
			}
		}
		_node.V0 = Rebox_Main_138441832_2984966419(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](_cur.V0))
		if _tail == nil {
			_head = _node
			_tail = _node
		} else {
			_tail.V1 = _node
			_tail = _node
		}
	}
	return _head
}

func UnboxRec_Main_1705206073(orig gopurs_runtime.Value) GRec_Main_1705206073 {
	_ = orig
	clone := struct {
		P_offset int64
		P_row    int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys == Get___gopurs_record_keys_Main_3() || (recordProjection_keys != nil && recordProjection_keys.K0 == "offset" && recordProjection_keys.K1 == "row") {
			clone.P_offset = recordProjection_value0
			clone.P_row = recordProjection_value1
			return clone
		}
	}
	clone.P_offset = gopurs_runtime.RecordGet(orig, "offset").IntVal
	clone.P_row = gopurs_runtime.RecordGet(orig, "row").IntVal
	return clone
}

func BoxRec_Main_1705206073(orig GRec_Main_1705206073) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape2(GopursRecordKeys_4d61696e_0, gopurs_runtime.Int(orig.P_offset), gopurs_runtime.Int(orig.P_row))
}

var GopursRecordKeys_4d61696e_0 = gopurs_runtime.InternRecordKeys2("offset", "row")
