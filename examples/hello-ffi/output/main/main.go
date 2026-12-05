package main

import (
	"gopurs/output/gopurs_runtime"
	"gopurs/output/purescript"
)

func main() {
	gopurs_runtime.Apply(purescript.Get_Main_main(), gopurs_runtime.Value{})

	gopurs_runtime.EventLoopWait()
}
