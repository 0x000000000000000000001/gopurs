package gopurs_runtime

import (
	"math"
	"testing"
)

func TestNumberPowAndRoundECMAScript(t *testing.T) {
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)
	negZero := math.Copysign(0, -1)

	// ECMAScript Math.pow edge cases (RC-G3).
	for _, tc := range []struct {
		a, b float64
	}{
		{1.0, nan},
		{-1.0, nan},
		{1.0, posInf},
		{1.0, negInf},
		{-1.0, posInf},
		{-1.0, negInf},
		{-2.0, 0.5},
	} {
		if got := NumberPow(tc.a, tc.b); !math.IsNaN(got) {
			t.Fatalf("NumberPow(%v, %v) = %v, want NaN", tc.a, tc.b, got)
		}
	}
	if got := NumberPow(nan, 0.0); got != 1.0 {
		t.Fatalf("NumberPow(NaN, 0) = %v, want 1", got)
	}
	if got := NumberPow(nan, negZero); got != 1.0 {
		t.Fatalf("NumberPow(NaN, -0) = %v, want 1", got)
	}
	if got := NumberPow(2.0, 10.0); got != 1024.0 {
		t.Fatalf("NumberPow(2, 10) = %v, want 1024", got)
	}
	if got := NumberPow(negZero, -1.0); !math.IsInf(got, -1) {
		t.Fatalf("NumberPow(-0, -1) = %v, want -Inf", got)
	}
	if got := NumberPow(negZero, -2.0); !math.IsInf(got, 1) {
		t.Fatalf("NumberPow(-0, -2) = %v, want +Inf", got)
	}

	// ECMAScript Math.round / Data.Int.round edge cases (RC-G4).
	if !math.IsNaN(NumberRound(nan)) {
		t.Fatal("NumberRound(NaN) must be NaN")
	}
	if !math.IsInf(NumberRound(posInf), 1) || !math.IsInf(NumberRound(negInf), -1) {
		t.Fatal("NumberRound(+/-Inf) must preserve sign")
	}
	if got := NumberRound(-0.5); got != 0 || !math.Signbit(got) {
		t.Fatalf("NumberRound(-0.5) = %v (signbit=%v), want -0.0", got, math.Signbit(got))
	}
	if got := NumberRound(-0.1); got != 0 || !math.Signbit(got) {
		t.Fatalf("NumberRound(-0.1) = %v (signbit=%v), want -0.0", got, math.Signbit(got))
	}
	if got := NumberRound(0.0); got != 0 || math.Signbit(got) {
		t.Fatalf("NumberRound(+0.0) = %v (signbit=%v), want +0.0", got, math.Signbit(got))
	}
	if got := NumberRound(negZero); got != 0 || !math.Signbit(got) {
		t.Fatalf("NumberRound(-0.0) = %v (signbit=%v), want -0.0", got, math.Signbit(got))
	}
	// Classic float64 trap: 0.5 - 2^-54 = 0.49999999999999994 must round to 0.0.
	justBelowHalf := math.Nextafter(0.5, 0)
	if got := NumberRound(justBelowHalf); got != 0.0 || math.Signbit(got) {
		t.Fatalf("NumberRound(nextafter(0.5, 0)) = %v, want +0.0", got)
	}
	for _, tc := range []struct {
		in, want float64
		wantInt  int64
	}{
		{-2.5, -2.0, -2},
		{-1.5, -1.0, -1},
		{-1.5000000000000002, -2.0, -2},
		{0.5, 1.0, 1},
		{1.5, 2.0, 2},
		{2.5, 3.0, 3},
		{4503599627370495.5, 4503599627370496.0, 2147483647},
		{-4503599627370495.5, -4503599627370495.0, -2147483648},
		{4503599627370496.0, 4503599627370496.0, 2147483647},
	} {
		if got := NumberRound(tc.in); got != tc.want {
			t.Fatalf("NumberRound(%v) = %v, want %v", tc.in, got, tc.want)
		}
		if got := IntRound(tc.in); got != tc.wantInt {
			t.Fatalf("IntRound(%v) = %d, want %d", tc.in, got, tc.wantInt)
		}
	}
	if got := IntRound(nan); got != 0 {
		t.Fatalf("IntRound(NaN) = %d, want 0", got)
	}
	// PureScript Data.Int.unsafeClamp maps NaN and +/-Infinity to 0, while
	// clamping finite out-of-range values to +/-2147483647/-2147483648.
	for _, tc := range []struct {
		name                           string
		in                             float64
		wantRound, wantFloor, wantCeil int64
	}{
		{"NaN", nan, 0, 0, 0},
		{"+Inf", posInf, 0, 0, 0},
		{"-Inf", negInf, 0, 0, 0},
		{"+0.0", 0.0, 0, 0, 0},
		{"-0.0", negZero, 0, 0, 0},
		{"-0.5", -0.5, 0, -1, 0},
		{"-0.1", -0.1, 0, -1, 0},
		{"0.5", 0.5, 1, 0, 1},
		{"-1.5", -1.5, -1, -2, -1},
		{"1.5", 1.5, 2, 1, 2},
		{"2147483646.5", 2147483646.5, 2147483647, 2147483646, 2147483647},
		{"2147483647.0", 2147483647.0, 2147483647, 2147483647, 2147483647},
		{"2147483647.4", 2147483647.4, 2147483647, 2147483647, 2147483647},
		{"2147483648.0", 2147483648.0, 2147483647, 2147483647, 2147483647},
		{"-2147483647.5", -2147483647.5, -2147483647, -2147483648, -2147483647},
		{"-2147483648.0", -2147483648.0, -2147483648, -2147483648, -2147483648},
		{"-2147483648.5", -2147483648.5, -2147483648, -2147483648, -2147483648},
		{"-2147483649.0", -2147483649.0, -2147483648, -2147483648, -2147483648},
		{"1e20", 1e20, 2147483647, 2147483647, 2147483647},
		{"-1e20", -1e20, -2147483648, -2147483648, -2147483648},
		{"MaxFloat64", math.MaxFloat64, 2147483647, 2147483647, 2147483647},
		{"-MaxFloat64", -math.MaxFloat64, -2147483648, -2147483648, -2147483648},
	} {
		if got := IntRound(tc.in); got != tc.wantRound {
			t.Fatalf("IntRound(%s) = %d, want %d", tc.name, got, tc.wantRound)
		}
		if got := IntFloor(tc.in); got != tc.wantFloor {
			t.Fatalf("IntFloor(%s) = %d, want %d", tc.name, got, tc.wantFloor)
		}
		if got := IntCeil(tc.in); got != tc.wantCeil {
			t.Fatalf("IntCeil(%s) = %d, want %d", tc.name, got, tc.wantCeil)
		}
	}
}

func TestProcessExitCodeState(t *testing.T) {
	processExitMu.Lock()
	prevSet, prevCode, prevHook := processExitSet, processExitCode, processExitHook
	processExitSet, processExitCode, processExitHook = false, 0, nil
	processExitMu.Unlock()
	defer func() {
		processExitMu.Lock()
		processExitSet, processExitCode, processExitHook = prevSet, prevCode, prevHook
		processExitMu.Unlock()
	}()

	if _, ok := GetProcessExitCode(); ok {
		t.Fatal("expected unset initial exit code")
	}
	// ExitIfProcessExitCodeSet must be a no-op when unset.
	ExitIfProcessExitCodeSet()

	SetProcessExitCode(2)
	if code, ok := GetProcessExitCode(); !ok || code != 2 {
		t.Fatalf("GetProcessExitCode() = (%d, %v), want (2, true)", code, ok)
	}
	SetProcessExitCode(0)
	if code, ok := GetProcessExitCode(); !ok || code != 0 {
		t.Fatalf("GetProcessExitCode() = (%d, %v), want (0, true)", code, ok)
	}
	hookCalled := 0
	SetProcessExitHook(func(c int) { hookCalled = c })
	processExitMu.Lock()
	h := processExitHook
	processExitMu.Unlock()
	if h == nil {
		t.Fatal("expected registered hook")
	}
	h(7)
	if hookCalled != 7 {
		t.Fatalf("hookCalled = %d, want 7", hookCalled)
	}
}

func TestStringSplitLengthAndUpperUnicode(t *testing.T) {
	if got := StringSplitLength("", "a\U0001F600b"); got != 4 {
		t.Fatalf("StringSplitLength(\"\", astral) = %d, want 4", got)
	}
	if got := StringSplitLength("", ""); got != 0 {
		t.Fatalf("StringSplitLength(\"\", \"\") = %d, want 0", got)
	}
	if got := StringSplitLength(",", "a,b,c"); got != 3 {
		t.Fatalf("StringSplitLength(\",\", \"a,b,c\") = %d, want 3", got)
	}
	if got := StringToUpperUnicode("caf\u00e9-\u00df-\u03b1-\ufb01"); got != "CAF\u00c9-SS-\u0391-FI" {
		t.Fatalf("StringToUpperUnicode got %q, want %q", got, "CAF\u00c9-SS-\u0391-FI")
	}
	// Preserve WTF-8 lone surrogate unchanged.
	lone := string([]byte{0xed, 0xa0, 0xbd})
	if got := StringToUpperUnicode("a" + lone + "\u00df"); got != "A"+lone+"SS" {
		t.Fatalf("StringToUpperUnicode lone surrogate got %x, want %x", got, "A"+lone+"SS")
	}
}
