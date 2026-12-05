package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Data_Array_index() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__local_var_0_box gopurs_runtime.Value, __local_var_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Array_index(gopurs_runtime.ArrayValues(__local_var_0_box), __local_var_1_box.IntVal)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Data_Array_index__3792059139() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Array_2807397954_3094389156(Call_Data_Array_index__3792059139(func() [][]gopurs_runtime.Value {
			arr := gopurs_runtime.ArrayValues(__eta_norm_1_0_box)
			unboxed := make([][]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.ArrayValues(v)
			}
			return unboxed
		}(), __eta_norm_0_1_box.IntVal)))}
	})
}

func Get_Data_Array_head() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(xs_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Data_Array_head(gopurs_runtime.ArrayValues(xs_0_box))
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Data_Array_head__3867246685() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(xs_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(Rebox_Data_Array_2807397954_3094389156(Call_Data_Array_head__3867246685(func() [][]gopurs_runtime.Value {
			arr := gopurs_runtime.ArrayValues(xs_0_box)
			unboxed := make([][]gopurs_runtime.Value, len(arr))
			for i, v := range arr {
				unboxed[i] = gopurs_runtime.ArrayValues(v)
			}
			return unboxed
		}())))}
	})
}

func Get_Data_Array_all() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__local_var_0_box gopurs_runtime.Value, __local_var_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Array_all(__local_var_0_box, gopurs_runtime.ArrayValues(__local_var_1_box)))
	})
}

//go:noinline
func Get_Data_Array_all__3951006479() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.Bool(Call_Data_Array_all__3951006479(func(boxedFn gopurs_runtime.Value) func(string) bool {
			if _native, _ok := gopurs_runtime.FunctionData[func(string) bool](boxedFn); _ok {
				return _native
			}
			return func(fnArg0 string) bool {
				return (gopurs_runtime.Apply(boxedFn, gopurs_runtime.Str(fnArg0)).IntVal) != (0)
			}
		}(__eta_norm_1_0_box), gopurs_runtime.BorrowStringArray(__eta_norm_0_1_box)))
	})
}

func Call_Data_Array_index(__local_var_0 []gopurs_runtime.Value, __local_var_1 int64) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	arrayIndex_arg_0 := __local_var_0
	arrayIndex_arg_1 := __local_var_1
	return func() struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { arrayIndex_value := arrayIndex_arg_0; arrayIndex_source_2 := arrayIndex_value; _ = arrayIndex_source_2; if ((arrayIndex_arg_1) >= (0)) && ((arrayIndex_arg_1) < (int64(len(arrayIndex_source_2)))) {
		return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{(arrayIndex_source_2)[arrayIndex_arg_1], true}
	}; return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{gopurs_runtime.Value{}, false} }()
}

func Call_Data_Array_index__3792059139(__eta_norm_1_0 [][]gopurs_runtime.Value, __eta_norm_0_1 int64) *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] {
	arrayIndex_arg_0 := __eta_norm_1_0
	_ = arrayIndex_arg_0
	arrayIndex_arg_1 := __eta_norm_0_1
	_ = arrayIndex_arg_1
	return func() *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] {
		_v := func() struct {
			V0 gopurs_runtime.Value
			V1 bool
		} { arrayIndex_value := arrayIndex_arg_0; arrayIndex_source_2 := arrayIndex_value; _ = arrayIndex_source_2; if ((arrayIndex_arg_1) >= (0)) && ((arrayIndex_arg_1) < (int64(len(arrayIndex_source_2)))) {
			return struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{gopurs_runtime.Array((arrayIndex_source_2)[arrayIndex_arg_1]), true}
		}; return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{gopurs_runtime.Value{}, false} }()
		if _v.V1 {
			return &Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.ArrayValues(_v.V0)}
		}
		return nil
	}()
}

func Call_Data_Array_head(xs_0 []gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	arrayIndex_arg_0 := xs_0
	arrayIndex_arg_1 := int64(0)
	return func() struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { arrayIndex_value := arrayIndex_arg_0; arrayIndex_source_2 := arrayIndex_value; _ = arrayIndex_source_2; if ((arrayIndex_arg_1) >= (0)) && ((arrayIndex_arg_1) < (int64(len(arrayIndex_source_2)))) {
		return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{(arrayIndex_source_2)[arrayIndex_arg_1], true}
	}; return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{gopurs_runtime.Value{}, false} }()
}

func Call_Data_Array_head__3867246685(xs_0 [][]gopurs_runtime.Value) *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] {
	arrayIndex_arg_0 := xs_0
	_ = arrayIndex_arg_0
	arrayIndex_arg_1 := int64(0)
	_ = arrayIndex_arg_1
	return func() *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value] {
		_v := func() struct {
			V0 gopurs_runtime.Value
			V1 bool
		} { arrayIndex_value := arrayIndex_arg_0; arrayIndex_source_2 := arrayIndex_value; _ = arrayIndex_source_2; if ((arrayIndex_arg_1) >= (0)) && ((arrayIndex_arg_1) < (int64(len(arrayIndex_source_2)))) {
			return struct {
				V0 gopurs_runtime.Value
				V1 bool
			}{gopurs_runtime.Array((arrayIndex_source_2)[arrayIndex_arg_1]), true}
		}; return struct {
			V0 gopurs_runtime.Value
			V1 bool
		}{gopurs_runtime.Value{}, false} }()
		if _v.V1 {
			return &Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.ArrayValues(_v.V0)}
		}
		return nil
	}()
}

func Call_Data_Array_all(__local_var_0 gopurs_runtime.Value, __local_var_1 []gopurs_runtime.Value) bool {
	return (gopurs_runtime.UncurriedApp2(Get_Data_Array_allImpl(), __local_var_0, gopurs_runtime.Array(__local_var_1)).IntVal) != (0)
}

func Call_Data_Array_all__3951006479(__eta_norm_1_0 func(string) bool, __eta_norm_0_1 []string) bool {
	return (gopurs_runtime.UncurriedApp2(Get_Data_Array_allImpl(), func(nativeFn func(string) bool) gopurs_runtime.Value {
		return gopurs_runtime.WithFunctionData(gopurs_runtime.Func(func(boxFnArg0 gopurs_runtime.Value) gopurs_runtime.Value {
			return gopurs_runtime.Bool(nativeFn(boxFnArg0.StrVal()))
		}), nativeFn)
	}(__eta_norm_1_0), gopurs_runtime.StringArray(__eta_norm_0_1)).IntVal) != (0)
}

func Rebox_Data_Array_2807397954_3094389156(in *Constructor_Data_Maybe_Just[[]gopurs_runtime.Value]) *Constructor_Data_Maybe_Just[gopurs_runtime.Value] {
	if in == nil {
		return nil
	}
	out := &Constructor_Data_Maybe_Just[gopurs_runtime.Value]{}
	out.V0 = gopurs_runtime.Array(in.V0)
	return out
}

func Get_Data_Array__deleteAt() gopurs_runtime.Value {
	return _Gopurs_Data_Array__DeleteAt
}

func Get_Data_Array__insertAt() gopurs_runtime.Value {
	return _Gopurs_Data_Array__InsertAt
}

func Get_Data_Array__updateAt() gopurs_runtime.Value {
	return _Gopurs_Data_Array__UpdateAt
}

func Get_Data_Array_allImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_AllImpl
}

func Get_Data_Array_anyImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_AnyImpl
}

func Get_Data_Array_concat() gopurs_runtime.Value {
	return _Gopurs_Data_Array_Concat
}

func Get_Data_Array_filterImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_FilterImpl
}

func Get_Data_Array_findIndexImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_FindIndexImpl
}

func Get_Data_Array_findLastIndexImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_FindLastIndexImpl
}

func Get_Data_Array_findMapImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_FindMapImpl
}

func Get_Data_Array_fromFoldableImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_FromFoldableImpl
}

func Get_Data_Array_indexImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_IndexImpl
}

func Get_Data_Array_length() gopurs_runtime.Value {
	return _Gopurs_Data_Array_Length
}

func Get_Data_Array_partitionImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_PartitionImpl
}

func Get_Data_Array_rangeImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_RangeImpl
}

func Get_Data_Array_replicateImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_ReplicateImpl
}

func Get_Data_Array_reverse() gopurs_runtime.Value {
	return _Gopurs_Data_Array_Reverse
}

func Get_Data_Array_scanlImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_ScanlImpl
}

func Get_Data_Array_scanrImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_ScanrImpl
}

func Get_Data_Array_sliceImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_SliceImpl
}

func Get_Data_Array_sortByImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_SortByImpl
}

func Get_Data_Array_unconsImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_UnconsImpl
}

func Get_Data_Array_unsafeIndexImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_UnsafeIndexImpl
}

func Get_Data_Array_zipWithImpl() gopurs_runtime.Value {
	return _Gopurs_Data_Array_ZipWithImpl
}
