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

type GRec_Main_3451133678 = struct {
	P_actual   int64
	P_expected int64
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

func Get_Main_sumStack() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(stack_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_sumStack(Rebox_Main_849153993_3475607551(gopurs_runtime.CoerceToStruct[Constructor_Data_List_Types_Cons[gopurs_runtime.Value]](stack_0_box))))
	})
}

func Get_Main_makeStack() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(size_0_box gopurs_runtime.Value, seed_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 1358893437, UnsafePtr: unsafe.Pointer(Rebox_Main_3475607551_849153993(Call_Main_makeStack(size_0_box.IntVal, seed_1_box.IntVal)))}
	})
}

func Get_Main_run() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(count_0_box gopurs_runtime.Value, size_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Int(Call_Main_run(count_0_box.IntVal, size_1_box.IntVal))
	})
}

func Get_Main_main() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_0_0 := gopurs_runtime.Apply(Get_Effect_Ref_go__new(), gopurs_runtime.Int(int64(3)))
		seedRef_1_1 := gopurs_runtime.Apply(__local_var_0_0, gopurs_runtime.Value{})
		refRd_st_3 := gopurs_runtime.AsEffectRef(seedRef_1_1)
		refRd_st_3.Mu.Lock()
		refRd_val_3 := refRd_st_3.Val
		refRd_st_3.Mu.Unlock()
		seed_2_2 := refRd_val_3
		_dollar___unused_3_4 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_sumStack(Call_Main_makeStack(int64(3), seed_2_2.IntVal)), int64(21)}), gopurs_runtime.Value{})
		_ = _dollar___unused_3_4
		_dollar___unused_4_5 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_sumStack(Call_Main_makeStack(int64(0), seed_2_2.IntVal)), int64(0)}), gopurs_runtime.Value{})
		_ = _dollar___unused_4_5
		_dollar___unused_5_6 := gopurs_runtime.Apply2(Call_Test_Assert_assertEqual(gopurs_runtime.CoerceToStruct[Constructor_Data_Eq_Eq[gopurs_runtime.Value]](Get_Data_Eq_eqInt()), gopurs_runtime.CoerceToStruct[Constructor_Data_Show_Show[gopurs_runtime.Value]](Get_Data_Show_showInt())), BoxRec_Main_3451133678(GRec_Main_3451133678{Call_Main_run(seed_2_2.IntVal, int64(2)), int64(30)}), gopurs_runtime.Value{})
		_ = _dollar___unused_5_6
		return gopurs_runtime.Apply2(Get_Effect_Console_log(), gopurs_runtime.StrWithCodeUnits("Done", 4), gopurs_runtime.Value{})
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

func Call_Main___gopurs_localrec_1(total_2_loop int64, v_3_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]]) int64 {
go__go_1_0_0:
	for {
		if false {
			continue go__go_1_0_0
		}
		var total_2 int64 = total_2_loop
		_ = total_2
		var v_3 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]] = v_3_loop
		_ = v_3
		var __t5 int64
		{
			if v_3 == nil {
				__t5 = total_2
				goto end_branch_5
			}
		}
		{
			if v_3 != nil {
				var __t4 int64
				{
					var __t_tag_1 uint32 = ((v_3).V0).V1
					_ = __t_tag_1
					if uint32(__t_tag_1) == 1170353925 {
						__t4 = int64(-1)
						goto end_branch_4
					}
				}
				{
					var __t_tag_2 uint32 = ((v_3).V0).V1
					_ = __t_tag_2
					if uint32(__t_tag_2) == 1220419870 {
						__t4 = int64(1)
						goto end_branch_4
					}
				}
				{
					var __t_tag_3 uint32 = ((v_3).V0).V1
					_ = __t_tag_3
					if uint32(__t_tag_3) == 736340654 {
						__t4 = int64(0)
						goto end_branch_4
					}
				}
				{
					__t4 = gopurs_runtime.Fail[gopurs_runtime.Value]("Failed pattern match").IntVal
				}
			end_branch_4:
				total_2_loop = gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(gopurs_runtime.IntAdd(total_2, ((v_3).V0).V0.P_offset), ((v_3).V0).V0.P_row), __t4)
				v_3_loop = (v_3).V1
				continue go__go_1_0_0
				__t5 = func() int64 { panic("unreachable") }()
				goto end_branch_5
			}
		}
		{
			__t5 = gopurs_runtime.Fail[int64]("Failed pattern match")
		}
	end_branch_5:
		return __t5
	}
}

func Call_Main_sumStack(stack_0 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]]) int64 {
	return Call_Main___gopurs_localrec_1(int64(0), stack_0)
}

func Call_Main_makeStack(size_0 int64, seed_1 int64) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]] {
	var Call_local_Main_go__go_2_0_2 func(int64, *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]] = func(n_3_loop int64, rest_4_loop *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]] {
		var __slab_0 []Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]
		var __slab_idx_0 int
		__slab_cap_0 := 1
		var __slab_1 []Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
			P_offset int64
			P_row    int64
		}, uint32]]
		var __slab_idx_1 int
		__slab_cap_1 := 1
	go__go_2_0_2:
		for {
			if false {
				continue go__go_2_0_2
			}
			var n_3 int64 = n_3_loop
			_ = n_3
			var rest_4 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
				P_offset int64
				P_row    int64
			}, uint32]] = rest_4_loop
			_ = rest_4
			var __t3 *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
				P_offset int64
				P_row    int64
			}, uint32]]
			{
				if (n_3) <= (int64(0)) {
					__t3 = rest_4
					goto end_branch_3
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
				continue go__go_2_0_2
				__t3 = func() *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
					P_offset int64
					P_row    int64
				}, uint32]] {
					panic("unreachable")
				}()
			}
		end_branch_3:
			return __t3
		}
	}
	_ = Call_local_Main_go__go_2_0_2
	return Call_local_Main_go__go_2_0_2(size_0, (*Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]])(nil))
}

func Call_Main_run(count_0 int64, size_1 int64) int64 {
	var Call_local_Main_go__go_2_0_3 func(int64, int64) int64 = func(n_3_loop int64, total_4_loop int64) int64 {
	go__go_2_0_3:
		for {
			if false {
				continue go__go_2_0_3
			}
			var n_3 int64 = n_3_loop
			_ = n_3
			var total_4 int64 = total_4_loop
			_ = total_4
			var __t1 int64
			{
				if (n_3) <= (int64(0)) {
					__t1 = total_4
					goto end_branch_1
				}
			}
			{
				n_3_loop = gopurs_runtime.IntSub(n_3, int64(1))
				total_4_loop = gopurs_runtime.IntAdd(total_4, Call_Main_sumStack(Call_Main_makeStack(size_1, gopurs_runtime.IntModPos64(n_3, int64(11)))))
				continue go__go_2_0_3
				__t1 = func() int64 { panic("unreachable") }()
			}
		end_branch_1:
			return __t1
		}
	}
	_ = Call_local_Main_go__go_2_0_3
	return Call_local_Main_go__go_2_0_3(count_0, int64(0))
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

func Rebox_Main_1386611502_1636311157(in *Constructor_Data_Show_Show[gopurs_runtime.Value]) *Constructor_Data_Show_Show[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Show_Show[int64])(unsafe.Pointer(in))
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
	out := &Constructor_Data_List_Types_Cons[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Value{Type: 9, IntVal: 2339352186, UnsafePtr: unsafe.Pointer(Rebox_Main_2984966419_138441832(in.V0))}
	out.V1 = Rebox_Main_3475607551_849153993(in.V1)
	return out
}

func Rebox_Main_3790796878_1053099733(in *Constructor_Data_Eq_Eq[gopurs_runtime.Value]) *Constructor_Data_Eq_Eq[int64] {
	if in == nil {
		return nil
	}
	return (*Constructor_Data_Eq_Eq[int64])(unsafe.Pointer(in))
}

func Rebox_Main_849153993_3475607551(in *Constructor_Data_List_Types_Cons[gopurs_runtime.Value]) *Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[GRec_Main_1705206073, uint32]] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_List_Types_Cons[*Constructor_Data_Tuple_Tuple[struct {
		P_offset int64
		P_row    int64
	}, uint32]]{}
	out.V0 = Rebox_Main_138441832_2984966419(gopurs_runtime.CoerceToStruct[Constructor_Data_Tuple_Tuple[gopurs_runtime.Value, gopurs_runtime.Value]](in.V0))
	out.V1 = Rebox_Main_849153993_3475607551(in.V1)
	return out
}

func UnboxRec_Main_1705206073(orig gopurs_runtime.Value) GRec_Main_1705206073 {
	_ = orig
	clone := struct {
		P_offset int64
		P_row    int64
	}{}
	if (orig.Type == gopurs_runtime.TypeRecord2 || orig.Type == gopurs_runtime.TypeRecord2Int32) && orig.UnsafePtr != nil {
		recordProjection_keys, recordProjection_value0, recordProjection_value1 := gopurs_runtime.RecordIntFields2(orig)
		if recordProjection_keys != nil && recordProjection_keys.K0 == "offset" && recordProjection_keys.K1 == "row" {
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
	return gopurs_runtime.RecordDict2("offset", "row", gopurs_runtime.Int(orig.P_offset), gopurs_runtime.Int(orig.P_row))
}

func BoxRec_Main_3451133678(orig GRec_Main_3451133678) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordDict2("actual", "expected", gopurs_runtime.Int(orig.P_actual), gopurs_runtime.Int(orig.P_expected))
}
