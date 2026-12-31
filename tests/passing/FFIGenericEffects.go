var trace string

func ResetTrace() {
	trace = ""
}

func ReadTrace() string {
	return trace
}

func IdentityMono(value string) string {
	trace += "M"
	return value
}

func IdentityGeneric[A any](value A) A {
	trace += "G"
	return value
}

func IdentityGenericConcrete[A any](value A) A {
	trace += "C"
	return value
}

func PickSecondGeneric[A, B any](_ A, second B) B {
	trace += "P"
	return second
}

func ManualFactoryGeneric[A any](value A) func() A {
	trace += "F"
	return func() A {
		trace += "E"
		return value
	}
}
