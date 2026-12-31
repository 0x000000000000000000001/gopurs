package purescript

import "gopurs/output/gopurs_runtime"

var trace string

func Main_ResetTrace() {
	trace = ""
}

func Main_ReadTrace() string {
	return trace
}

func Main_IdentityMono(value string) string {
	trace += "M"
	return value
}

func Main_IdentityGeneric[A any](value A) A {
	trace += "G"
	return value
}

func Main_IdentityGenericConcrete[A any](value A) A {
	trace += "C"
	return value
}

func Main_PickSecondGeneric[A, B any](_ A, second B) B {
	trace += "P"
	return second
}

func Main_ManualFactoryGeneric[A any](value A) func() A {
	trace += "F"
	return func() A {
		trace += "E"
		return value
	}
}

// --- Auto-generated FFI wrappers ---
var _Gopurs_Main_IdentityGeneric = gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		go_arg0 := arg0
		go_res := Main_IdentityGeneric[gopurs_runtime.Value](go_arg0)
		return go_res
	})
})
var _Gopurs_Main_IdentityGenericConcrete = gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		go_arg0 := arg0
		go_res := Main_IdentityGenericConcrete[gopurs_runtime.Value](go_arg0)
		return go_res
	})
})
var _Gopurs_Main_IdentityMono = gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		go_arg0 := gopurs_runtime.Unbox[string](arg0)
		go_res := Main_IdentityMono(go_arg0)
		return gopurs_runtime.Str(go_res)
	})
})
var _Gopurs_Main_ManualFactoryGeneric = // TAST: (ForAll [a] (Func [(TypeVar a)] (ADT ["Effect","Effect"] [(TypeVar a)])))
gopurs_runtime.Func(func(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_res := Main_ManualFactoryGeneric[gopurs_runtime.Value](go_arg0)
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		inner_res := go_res()
		return inner_res
	})
})
var _Gopurs_Main_PickSecondGeneric = gopurs_runtime.Func2(func(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		go_arg0 := arg0
		go_arg1 := arg1
		go_res := Main_PickSecondGeneric[gopurs_runtime.Value, gopurs_runtime.Value](go_arg0, go_arg1)
		return go_res
	})
})
var _Gopurs_Main_ReadTrace = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {

	go_res := Main_ReadTrace()
	return gopurs_runtime.Str(go_res)
})
var _Gopurs_Main_ResetTrace = gopurs_runtime.Func(func(_ gopurs_runtime.Value) gopurs_runtime.Value {

	Main_ResetTrace()
	return gopurs_runtime.Value{}
})

// --- Boxed-result FFI workers ---
func Main_IdentityGeneric_runEffectWorker(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	return Main_IdentityGeneric[gopurs_runtime.Value](go_arg0)
}

func Main_IdentityGenericConcrete_runEffectWorker(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	return Main_IdentityGenericConcrete[gopurs_runtime.Value](go_arg0)
}

func Main_IdentityMono_runEffectWorker(arg0 string) string {
	go_arg0 := arg0
	return Main_IdentityMono(go_arg0)
}

func Main_ManualFactoryGeneric_runEffectWorker(arg0 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_action := Main_ManualFactoryGeneric[gopurs_runtime.Value](go_arg0)
	go_result := go_action()
	return go_result
}

func Main_PickSecondGeneric_runEffectWorker(arg0 gopurs_runtime.Value, arg1 gopurs_runtime.Value) gopurs_runtime.Value {
	go_arg0 := arg0
	go_arg1 := arg1
	return Main_PickSecondGeneric[gopurs_runtime.Value, gopurs_runtime.Value](go_arg0, go_arg1)
}
