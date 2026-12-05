package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
	unsafe "unsafe"
)

func Get_Foreign_Object_thawST() gopurs_runtime.Value {
	return Get_Foreign_Object__copyST()
}

func Get_Foreign_Object_mutate() gopurs_runtime.Value {
	return gopurs_runtime.Func2(Call_Foreign_Object_mutate)
}

func Get_Foreign_Object_lookup() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__local_var_0_box gopurs_runtime.Value, __local_var_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Foreign_Object_lookup(__local_var_0_box.StrVal(), __local_var_1_box)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Foreign_Object_lookup__1777685996() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_1_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Foreign_Object_lookup__1777685996(__eta_norm_1_0_box.StrVal(), __eta_norm_0_1_box)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: _v.V0})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Foreign_Object_lookup__2830175038() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(__eta_norm_0_0_box gopurs_runtime.Value, __local_var_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return func() gopurs_runtime.Value {
			_v := Call_Foreign_Object_lookup__2830175038(__eta_norm_0_0_box.StrVal(), __local_var_1_box)
			if _v.V1 {
				return gopurs_runtime.Value{Type: 9, IntVal: 930809136, UnsafePtr: unsafe.Pointer(&Constructor_Data_Maybe_Just[gopurs_runtime.Value]{Rc: 1, V0: gopurs_runtime.Str(_v.V0)})}
			}
			return gopurs_runtime.Value{Type: 9, IntVal: 930809136}
		}()
	})
}

func Get_Foreign_Object_insert() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(k_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_Object_insert(k_0_box.StrVal(), v_1_box)
	})
}

func Get_Foreign_Object_insert__1072177850() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(k_0_box gopurs_runtime.Value, v_1_box gopurs_runtime.Value, __eta_norm_0_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Foreign_Object_insert__1072177850(k_0_box.StrVal(), v_1_box, __eta_norm_0_2_box)
	})
}

func Call_Foreign_Object_mutate(f_0 gopurs_runtime.Value, m_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Foreign_Object_runST(), gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		__local_var_2_0 := gopurs_runtime.Apply(Get_Foreign_Object__copyST(), m_1)
		s_3_1 := gopurs_runtime.Apply(__local_var_2_0, gopurs_runtime.Value{})
		_dollar___unused_4_2 := gopurs_runtime.Apply2(f_0, s_3_1, gopurs_runtime.Value{})
		_ = _dollar___unused_4_2
		return s_3_1
	}))
}

func Call_Foreign_Object_lookup(__local_var_0 string, __local_var_1 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	return func(_m gopurs_runtime.Value, _k string) struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{_v, _ok} }(__local_var_1, __local_var_0)
}

func Call_Foreign_Object_lookup__1777685996(__eta_norm_1_0 string, __eta_norm_0_1 gopurs_runtime.Value) struct {
	V0 gopurs_runtime.Value
	V1 bool
} {
	return func(_m gopurs_runtime.Value, _k string) struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{_v, _ok} }(__eta_norm_0_1, __eta_norm_1_0)
}

func Call_Foreign_Object_lookup__2830175038(__eta_norm_0_0 string, __local_var_1 gopurs_runtime.Value) struct {
	V0 string
	V1 bool
} {
	return func() struct {
		V0 string
		V1 bool
	} { _sv := func(_m gopurs_runtime.Value, _k string) struct {
		V0 gopurs_runtime.Value
		V1 bool
	} { _v, _ok := gopurs_runtime.ObjectLookup(_m, _k); return struct {
		V0 gopurs_runtime.Value
		V1 bool
	}{_v, _ok} }(__local_var_1, __eta_norm_0_0); if _sv.V1 {
		return struct {
			V0 string
			V1 bool
		}{_sv.V0.StrVal(), true}
	}; return struct {
		V0 string
		V1 bool
	}{"", false} }()
}

func Call_Foreign_Object_insert(k_0 string, v_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Foreign_Object_mutate(), gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.Str(k_0), v_1))
}

func Call_Foreign_Object_insert__1072177850(k_0 string, v_1 gopurs_runtime.Value, __eta_norm_0_2 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Foreign_Object_mutate(gopurs_runtime.Apply2(Get_Foreign_Object_ST_poke(), gopurs_runtime.Str(k_0), v_1), __eta_norm_0_2)
}

func Get_Foreign_Object__copyST() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__CopyST
}

func Get_Foreign_Object__fmapObject() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__FmapObject
}

func Get_Foreign_Object__foldM() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__FoldM
}

func Get_Foreign_Object__foldSCObject() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__FoldSCObject
}

func Get_Foreign_Object__lookup() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__Lookup
}

func Get_Foreign_Object__lookupST() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__LookupST
}

func Get_Foreign_Object__mapWithKey() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object__MapWithKey
}

func Get_Foreign_Object_all() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object_All
}

func Get_Foreign_Object_empty() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object_Empty
}

func Get_Foreign_Object_keys() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object_Keys
}

func Get_Foreign_Object_runST() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object_RunST
}

func Get_Foreign_Object_size() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object_Size
}

func Get_Foreign_Object_toArrayWithKey() gopurs_runtime.Value {
	return _Gopurs_Foreign_Object_ToArrayWithKey
}
