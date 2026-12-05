package purescript

import (
	gopurs_runtime "gopurs/output/gopurs_runtime"
)

func Get_Partial_Unsafe_unsafePartial() gopurs_runtime.Value {
	return Get_Partial_Unsafe__unsafePartial()
}

func Get_Partial_Unsafe_unsafePartial__2966824359() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Partial_Unsafe_unsafePartial__2966824359)
}

func Get_Partial_Unsafe_unsafePartial__622842727() gopurs_runtime.Value {
	return gopurs_runtime.Func(Call_Partial_Unsafe_unsafePartial__622842727)
}

func Get_Partial_Unsafe_unsafeCrashWith() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(msg_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Partial_Unsafe_unsafeCrashWith(msg_0_box.StrVal())
	})
}

func Get_Partial_Unsafe_unsafeCrashWith__2212273272() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(msg_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Partial_Unsafe_unsafeCrashWith__2212273272(msg_0_box.StrVal())
	})
}

func Get_Partial_Unsafe_unsafeCrashWith__858630108() gopurs_runtime.Value {
	return gopurs_runtime.Func(func(msg_0_box gopurs_runtime.Value) gopurs_runtime.Value {
		return Call_Partial_Unsafe_unsafeCrashWith__858630108(msg_0_box.StrVal())
	})
}

func Call_Partial_Unsafe_unsafePartial__2966824359(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial_Unsafe__unsafePartial(), __eta_norm_0_0)
}

func Call_Partial_Unsafe_unsafePartial__622842727(__eta_norm_0_0 gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial_Unsafe__unsafePartial(), __eta_norm_0_0)
}

func Call_Partial_Unsafe_unsafeCrashWith(msg_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(msg_0))
}

func Call_Partial_Unsafe_unsafeCrashWith__2212273272(msg_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(msg_0))
}

func Call_Partial_Unsafe_unsafeCrashWith__858630108(msg_0 string) gopurs_runtime.Value {
	return gopurs_runtime.Apply(Get_Partial__crashWith(), gopurs_runtime.Str(msg_0))
}

func Get_Partial_Unsafe__unsafePartial() gopurs_runtime.Value {
	return _Gopurs_Partial_Unsafe__UnsafePartial
}
