package gopurs_runtime

import (
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestConcurrentClosuresSurviveGC(t *testing.T) {
	var workers sync.WaitGroup
	for worker := int64(0); worker < 8; worker++ {
		workers.Add(1)
		go func(seed int64) {
			defer workers.Done()
			for iteration := int64(0); iteration < 128; iteration++ {
				captured := seed*1000 + iteration
				unary := Func(func(arg Value) Value { return Int(captured + arg.IntVal) })
				binary := Func2(func(a, b Value) Value { return Int(captured + a.IntVal + b.IntVal) })
				if iteration%32 == 0 {
					runtime.GC()
				}
				if got := Apply(unary, Int(7)).IntVal; got != captured+7 {
					t.Errorf("unary closure: got %d, want %d", got, captured+7)
				}
				// Partial application must retain both the captured value and argument.
				partial := Apply(binary, Int(3))
				if got := Apply(partial, Int(4)).IntVal; got != captured+7 {
					t.Errorf("partial closure: got %d, want %d", got, captured+7)
				}
			}
		}(worker)
	}
	workers.Wait()
}

func TestIntMulMatchesJSExact(t *testing.T) {
	vals := []int64{
		0, 1, -1, 2, -2, 3, -7, 17, 42, -99,
		65535, 65536, -65536,
		(1 << 26) - 1, 1 << 26, -(1 << 26),
		(1 << 27) - 1, 1 << 27, -(1 << 27),
		(1 << 30) - 1, 1 << 30, -(1 << 30),
		(1 << 31) - 1, -(1 << 31),
		(1 << 31) - 2, -(1 << 31) + 1,
		1000000007, -1000000007,
		1 << 40, -(1 << 40),
	}
	for _, a := range vals {
		for _, b := range vals {
			got := IntMul(a, b)
			want := intMulSlow(a, b)
			if got != want {
				t.Fatalf("IntMul(%d, %d) = %d, want %d", a, b, got, want)
			}
		}
	}
}

func TestLazyStepChainAndConcurrent(t *testing.T) {
	step := func(prev Value, k int64) Value {
		return Int((prev.IntVal*2 + k) % 1000003)
	}
	// Chain deeper than inline stackBuf (128) + shared midpoint + concurrent forces.
	cur := LazyInt(7)
	var mid Value
	want := int64(7)
	wantMid := int64(0)
	for k := int64(1); k <= 200; k++ {
		cur = LazyDeferStep(cur, k, step)
		want = (want*2 + k) % 1000003
		if k == 80 {
			mid = cur
			wantMid = want
		}
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			if id%2 == 0 {
				if got := LazyForceInt(mid); got != wantMid {
					t.Errorf("mid got %d, want %d", got, wantMid)
				}
			}
			if got := LazyForceInt(cur); got != want {
				t.Errorf("cur got %d, want %d", got, want)
			}
			if got := LazyForce(cur).IntVal; got != want {
				t.Errorf("LazyForce cur got %d, want %d", got, want)
			}
		}(g)
	}
	wg.Wait()
}

func refShowNumberImpl(n float64) string {
	if n == 0 {
		return "0.0"
	} else if math.IsNaN(n) {
		return "NaN"
	} else if math.IsInf(n, 1) {
		return "Infinity"
	} else if math.IsInf(n, -1) {
		return "-Infinity"
	}
	absN := math.Abs(n)
	if absN >= 1e21 || absN < 1e-6 {
		var buf [32]byte
		str := string(strconv.AppendFloat(buf[:0], n, 'e', -1, 64))
		exponent := strings.IndexByte(str, 'e')
		return str[:exponent+2] + strings.TrimLeft(str[exponent+2:], "0")
	}
	var buf [32]byte
	b := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	if !strings.ContainsRune(string(b), '.') {
		b = append(b, '.', '0')
	}
	return string(b)
}

func TestShowNumberAndIntLength(t *testing.T) {
	ints := []int64{0, 1, -1, 9, -9, 10, -10, 99, 100, 999, 1000, 9999, 10000, -123456789, math.MaxInt32, math.MinInt32, math.MaxInt64, math.MinInt64}
	for _, n := range ints {
		want := int64(len(strconv.FormatInt(n, 10)))
		if got := ShowIntLength(n); got != want {
			t.Fatalf("ShowIntLength(%d) = %d, want %d", n, got, want)
		}
	}
	negZero := math.Copysign(0, -1)
	nums := []float64{
		0, negZero, math.NaN(), math.Inf(1), math.Inf(-1),
		0.25, -0.25, 0.5, -0.5, 0.75, -0.75, 1.0, -1.0, 9.0, 10.0, 99.75, 100.25, -999.5, 1000.0,
		1e-7, -1e-7, 1e-6, -1e-6, 1e-300, 1e13 + 0.25, 1e14, 1e15, 1e20, 1e21, -1e21, 1e100,
		0.1, 0.3, math.Pi, -math.E, math.MaxFloat64, -math.MaxFloat64, math.SmallestNonzeroFloat64,
	}
	for _, x := range nums {
		want := int64(len(refShowNumberImpl(x)))
		if got := ShowNumberLength(x); got != want {
			t.Fatalf("ShowNumberLength(%v) = %d, want %d (%q)", x, got, want, refShowNumberImpl(x))
		}
	}
}
