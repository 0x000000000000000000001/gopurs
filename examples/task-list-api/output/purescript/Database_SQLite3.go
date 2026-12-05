package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type GRec_Database_SQLite3_2476523829 = struct {
	P_completed gopurs_runtime.Value
	P_failed    gopurs_runtime.Value
	P_killed    gopurs_runtime.Value
}

func Get_Database_SQLite3_query() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(db_0_box gopurs_runtime.Value, sql_1_box gopurs_runtime.Value, params_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Database_SQLite3_query(db_0_box, sql_1_box.StrVal(), gopurs_runtime.ArrayValues(params_2_box))
	})
}

func Get_Database_SQLite3_open() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(x_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Database_SQLite3_open(x_0_box.StrVal())
	})
}

func Get_Database_SQLite3_execute() gopurs_runtime.Value {
	return gopurs_runtime.Func3(func(db_0_box gopurs_runtime.Value, sql_1_box gopurs_runtime.Value, params_2_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Database_SQLite3_execute(db_0_box, sql_1_box.StrVal(), gopurs_runtime.ArrayValues(params_2_box))
	})
}

func Get_Database_SQLite3_go__close() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Database_SQLite3_go__close)
}

func Get_Database_SQLite3_withDatabase() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(path_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Database_SQLite3_withDatabase(path_0_box.StrVal())
	})
}

func Get_Database_SQLite3_withDatabase__3802547991() gopurs_runtime.Value {
	return gopurs_runtime.Func2(func(path_0_box gopurs_runtime.Value, __eta_norm_0_1_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Database_SQLite3_withDatabase__3802547991(path_0_box.StrVal(), __eta_norm_0_1_box)
	})
}

func Call_Database_SQLite3_query(db_0 gopurs_runtime.Value, sql_1 string, params_2 []gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_Compat_fromEffectFnAff__2546930558(gopurs_runtime.Apply3(Get_Database_SQLite3_queryImpl(), db_0, gopurs_runtime.Str(sql_1), gopurs_runtime.Array(params_2)))
}

func Call_Database_SQLite3_open(x_0 string) gopurs_runtime.Value {
	return Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Database_SQLite3_openImpl(), gopurs_runtime.Str(x_0)))
}

func Call_Database_SQLite3_execute(db_0 gopurs_runtime.Value, sql_1 string, params_2 []gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_Compat_fromEffectFnAff__560502078(gopurs_runtime.Apply3(Get_Database_SQLite3_executeImpl(), db_0, gopurs_runtime.Str(sql_1), gopurs_runtime.Array(params_2)))
}

func Call_Database_SQLite3_go__close(x_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Database_SQLite3_closeImpl(), x_0))
}

func Call_Database_SQLite3_withDatabase(path_0 string) gopurs_runtime.Value {
	__callback_fn_0 := Get_Effect_Aff_generalBracket()
	__callback_arg_1 := Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Database_SQLite3_openImpl(), gopurs_runtime.Str(path_0)))
	__callback_arg_2 := GRec_Database_SQLite3_2476523829{gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Get_Database_SQLite3_go__close()
	}), gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Get_Database_SQLite3_go__close()
	}), gopurs_runtime.Func(func(v_1 gopurs_runtime.Value) gopurs_runtime.Value {
		return Get_Database_SQLite3_go__close()
	})}
	return func(__native_callback func(gopurs_runtime.Value, GRec_Database_SQLite3_2476523829) gopurs_runtime.Value, __native_callback_ok bool) gopurs_runtime.Value {
		if __native_callback_ok {
			return __native_callback(__callback_arg_1, __callback_arg_2)
		}
		return gopurs_runtime.Apply2(__callback_fn_0, __callback_arg_1, BoxRec_Database_SQLite3_2476523829(__callback_arg_2))
	}(gopurs_runtime.FunctionData[func(gopurs_runtime.Value, GRec_Database_SQLite3_2476523829) gopurs_runtime.Value](__callback_fn_0))
}

func Call_Database_SQLite3_withDatabase__3802547991(path_0 string, __eta_norm_0_1 gopurs_runtime.Value) gopurs_runtime.Value {
	return Call_Effect_Aff_bracket__939099628(Call_Effect_Aff_Compat_fromEffectFnAff(gopurs_runtime.Apply(Get_Database_SQLite3_openImpl(), gopurs_runtime.Str(path_0))), Get_Database_SQLite3_go__close(), __eta_norm_0_1)
}

func BoxRec_Database_SQLite3_2476523829(orig GRec_Database_SQLite3_2476523829) gopurs_runtime.Value {
	_ = orig
	return gopurs_runtime.RecordShape3(GopursRecordKeys_44617461626173655f53514c69746533_0, orig.P_completed, orig.P_failed, orig.P_killed)
}

func Get_Database_SQLite3_beginImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_BeginImpl
}

func Get_Database_SQLite3_closeImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_CloseImpl
}

func Get_Database_SQLite3_commitImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_CommitImpl
}

func Get_Database_SQLite3_executeImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_ExecuteImpl
}

func Get_Database_SQLite3_executeTransactionImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_ExecuteTransactionImpl
}

func Get_Database_SQLite3_integer64Impl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_Integer64Impl
}

func Get_Database_SQLite3_integerTextImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_IntegerTextImpl
}

func Get_Database_SQLite3_null() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_Null
}

func Get_Database_SQLite3_openImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_OpenImpl
}

func Get_Database_SQLite3_queryImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_QueryImpl
}

func Get_Database_SQLite3_queryTransactionImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_QueryTransactionImpl
}

func Get_Database_SQLite3_rollbackImpl() gopurs_runtime.Value {
	return _Gopurs_Database_SQLite3_RollbackImpl
}

var GopursRecordKeys_44617461626173655f53514c69746533_0 = gopurs_runtime.InternRecordKeys3("completed", "failed", "killed")
