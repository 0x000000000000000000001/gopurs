package helloffi

import "fmt"

func Greet(name string) string {
	return "Hello from " + name
}

func AddInts(a, b int64) int64 {
	return a + b
}

func PrintLine(message string) {
	fmt.Println(message)
}
