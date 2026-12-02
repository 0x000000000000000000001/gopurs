package helloffi

import "testing"

func TestGreetAndAddInts(t *testing.T) {
	if got := Greet("gopurs"); got != "Hello from gopurs" {
		t.Fatalf("Greet(\"gopurs\") = %q, want %q", got, "Hello from gopurs")
	}
	if got := AddInts(2, 2); got != 4 {
		t.Fatalf("AddInts(2, 2) = %d, want 4", got)
	}
}
