package purescript

import "gopurs/output/gopurs_runtime"

import (
	"errors"
	"fmt"
	r "gopurs/output/gopurs_runtime"
)

func Effect_Exception_Error(msg string) error       { return errors.New(msg) }
func Effect_Exception_Message(e error) string       { return e.Error() }
func Effect_Exception_Name(e error) string          { return "Error" }
func Effect_Exception_ShowErrorImpl(e error) string { return e.Error() }
func Effect_Exception_StackImpl(just func(string) r.Value, nothing r.Value, e error) r.Value {
	return nothing
}

func Effect_Exception_ThrowException(e error) func() r.Value {
	return func() r.Value {
		panic(e)
	}
}

func Effect_Exception_CatchException(c func(error) func() r.Value, t func() r.Value) func() r.Value {
	return func() (res r.Value) {
		defer func() {
			if rec := recover(); rec != nil {
				if err, ok := rec.(error); ok {
					res = c(err)()
				} else {
					res = c(fmt.Errorf("%v", rec))()
				}
			}
		}()
		return t()
	}
}

func Effect_Exception_ErrorWithCause(msg string, cause error) error { return errors.New(msg) }
func Effect_Exception_ErrorWithName(name string, msg string) error  { return errors.New(msg) }

// --- Auto-generated FFI wrappers ---
var _Gopurs_Effect_Exception_CatchException = // TAST: (ForAll [a] (Func [(Func [(ADT ["Effect","Exception","Error"] [])] (ADT ["Effect","Effect"] [(TypeVar a)])), (ADT ["Effect","Effect"] [(TypeVar a)])] (ADT ["Effect","Effect"] [(TypeVar a)])))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 error) func() r.Value {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Box(p0_0))
		return func() r.Value {
			inner_res1 := gopurs_runtime.Apply(inner_res0, gopurs_runtime.Value{})
			return gopurs_runtime.Unbox[r.Value](inner_res1)
		}
	}
	go_arg1 := func() r.Value {
		inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Value{})
		return gopurs_runtime.Unbox[r.Value](inner_res0)
	}
	go_res := Effect_Exception_CatchException(go_arg0, go_arg1)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res()
		return gopurs_runtime.Box(inner_res)
	})
})
var _Gopurs_Effect_Exception_Error = // TAST: (Func [String] (ADT ["Effect","Exception","Error"] []))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_res := Effect_Exception_Error(go_arg0)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Effect_Exception_ErrorWithCause = // TAST: (Func [String, (ADT ["Effect","Exception","Error"] [])] (ADT ["Effect","Exception","Error"] []))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[error](arg1)
	go_res := Effect_Exception_ErrorWithCause(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Effect_Exception_ErrorWithName = // TAST: (Func [String, String] (ADT ["Effect","Exception","Error"] []))
gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[string](arg0)
	go_arg1 := gopurs_runtime.Unbox[string](arg1)
	go_res := Effect_Exception_ErrorWithName(go_arg0, go_arg1)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Effect_Exception_Message = // TAST: (Func [(ADT ["Effect","Exception","Error"] [])] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[error](arg0)
	go_res := Effect_Exception_Message(go_arg0)
	return gopurs_runtime.Str(go_res)
})
var _Gopurs_Effect_Exception_Name = // TAST: (Func [(ADT ["Effect","Exception","Error"] [])] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[error](arg0)
	go_res := Effect_Exception_Name(go_arg0)
	return gopurs_runtime.Str(go_res)
})
var _Gopurs_Effect_Exception_ShowErrorImpl = // TAST: (Func [(ADT ["Effect","Exception","Error"] [])] String)
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[error](arg0)
	go_res := Effect_Exception_ShowErrorImpl(go_arg0)
	return gopurs_runtime.Str(go_res)
})
var _Gopurs_Effect_Exception_StackImpl = // TAST: (Func [(ForAll [a] (Func [(TypeVar a)] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)]))), (ForAll [a] (ADT ["Data","Maybe","Maybe"] [(TypeVar a)])), (ADT ["Effect","Exception","Error"] [])] (ADT ["Data","Maybe","Maybe"] [String]))
gopurs_runtime.Func3(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value, arg2 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 string) r.Value {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Str(p0_0))
		return gopurs_runtime.Unbox[r.Value](inner_res0)
	}
	go_arg1 := gopurs_runtime.Unbox[r.Value](arg1)
	go_arg2 := gopurs_runtime.Unbox[error](arg2)
	go_res := Effect_Exception_StackImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
})
var _Gopurs_Effect_Exception_ThrowException = // TAST: (ForAll [a] (Func [(ADT ["Effect","Exception","Error"] [])] (ADT ["Effect","Effect"] [(TypeVar a)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[error](arg0)
	go_res := Effect_Exception_ThrowException(go_arg0)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res()
		return gopurs_runtime.Box(inner_res)
	})
})

// --- Boxed-result FFI workers ---
func Effect_Exception_StackImpl_nativeWorker(arg0 gopurs_runtime.Value, arg1 r.Value, arg2 error) gopurs_runtime.Value {
	go_arg0 := func(p0_0 string) r.Value {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Str(p0_0))
		return gopurs_runtime.Unbox[r.Value](inner_res0)
	}
	go_arg1 := arg1
	go_arg2 := arg2
	go_res := Effect_Exception_StackImpl(go_arg0, go_arg1, go_arg2)
	return gopurs_runtime.Box(go_res)
}

func Effect_Exception_CatchException_runEffectWorker(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := func(p0_0 error) func() r.Value {
		inner_res0 := gopurs_runtime.Apply(arg0, gopurs_runtime.Box(p0_0))
		return func() r.Value {
			inner_res1 := gopurs_runtime.Apply(inner_res0, gopurs_runtime.Value{})
			return gopurs_runtime.Unbox[r.Value](inner_res1)
		}
	}
	go_arg1 := func() r.Value {
		inner_res0 := gopurs_runtime.Apply(arg1, gopurs_runtime.Value{})
		return gopurs_runtime.Unbox[r.Value](inner_res0)
	}
	go_action := Effect_Exception_CatchException(go_arg0, go_arg1)
	go_result := go_action()
	return gopurs_runtime.Box(go_result)
}

func Effect_Exception_ThrowException_runEffectWorker(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := gopurs_runtime.Unbox[error](arg0)
	go_action := Effect_Exception_ThrowException(go_arg0)
	go_result := go_action()
	return gopurs_runtime.Box(go_result)
}
