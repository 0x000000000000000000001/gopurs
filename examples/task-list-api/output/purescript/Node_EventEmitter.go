package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

type Constructor_Node_EventEmitter_EventHandle[T_emitterType any, T_pureScriptCallback any, T_javaScriptCallback any] struct {
	Rc uint32
	V0 string
	V1 gopurs_runtime.Value
}

func Get_Node_EventEmitter_eventNamesImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_EventNamesImpl
}

func Get_Node_EventEmitter_getMaxListenersImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_GetMaxListenersImpl
}

func Get_Node_EventEmitter_listenerCountImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_ListenerCountImpl
}

func Get_Node_EventEmitter_go__new() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_Go__new
}

func Get_Node_EventEmitter_setMaxListenersImpl() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_SetMaxListenersImpl
}

func Get_Node_EventEmitter_symbolOrStr() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_SymbolOrStr
}

func Get_Node_EventEmitter_unsafeEmitFn() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_UnsafeEmitFn
}

func Get_Node_EventEmitter_unsafeOff() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_UnsafeOff
}

func Get_Node_EventEmitter_unsafeOn() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_UnsafeOn
}

func Get_Node_EventEmitter_unsafeOnce() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_UnsafeOnce
}

func Get_Node_EventEmitter_unsafePrependListener() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_UnsafePrependListener
}

func Get_Node_EventEmitter_unsafePrependOnceListener() gopurs_runtime.Value {
	return _Gopurs_Node_EventEmitter_UnsafePrependOnceListener
}
