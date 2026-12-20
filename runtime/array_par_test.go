package gopurs_runtime

import (
	"context"
	"math"
	"sync"
	"sync/atomic"
	"testing"
)

func resetAutoParForTest(disabled bool, workers int, trace bool) {
	autoParInitOnce = sync.Once{}
	autoParInitOnce.Do(func() {
		autoParDisabled = disabled
		autoParWorkers = workers
		autoParTrace = trace
	})
	autoParActive.Store(0)
}

func TestParForRangesExactAndBoundary(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	for _, n := range []int{0, 1, 7, 15, 16, 17, 255, 256, 257, 4096, 10003} {
		dst := make([]int64, n)
		ParForRanges(n, 16, "test-map", func(lo, hi int64) int64 {
			for i := lo; i < hi; i++ {
				dst[i] = i*7 + 3
			}
			return 0
		})
		for i := 0; i < n; i++ {
			want := int64(i*7 + 3)
			if dst[i] != want {
				t.Fatalf("n=%d i=%d: got %d, want %d", n, i, dst[i], want)
			}
		}
	}
}

func TestParForRangesNestedNoDeadlockOrOversubscribe(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	const outerN = 128
	const innerN = 64
	out := make([][]int64, outerN)
	var innerRanSeq atomic.Int64
	ParForRanges(outerN, 16, "outer", func(lo, hi int64) int64 {
		for i := lo; i < hi; i++ {
			row := make([]int64, innerN)
			ParForRanges(innerN, 16, "inner", func(ilo, ihi int64) int64 {
				if ilo == 0 && ihi == innerN {
					innerRanSeq.Add(1)
				}
				for j := ilo; j < ihi; j++ {
					row[j] = i*1000 + j
				}
				return 0
			})
			out[i] = row
		}
		return 0
	})
	if innerRanSeq.Load() != outerN {
		t.Fatalf("expected all %d nested calls to stay sequential, got %d", outerN, innerRanSeq.Load())
	}
	for i := 0; i < outerN; i++ {
		for j := 0; j < innerN; j++ {
			if out[i][j] != int64(i*1000+j) {
				t.Fatalf("out[%d][%d]=%d", i, j, out[i][j])
			}
		}
	}
}

func TestParForRangesPanicPropagation(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	defer func() {
		r := recover()
		if r != "boom-worker" {
			t.Fatalf("expected panic boom-worker, got %v", r)
		}
		if autoParActive.Load() != 0 {
			t.Fatalf("autoParActive leaked as %d after panic", autoParActive.Load())
		}
	}()
	ParForRanges(2048, 16, "panic-map", func(lo, hi int64) int64 {
		for i := lo; i < hi; i++ {
			if i == 1024 {
				panic("boom-worker")
			}
		}
		return 0
	})
	t.Fatal("expected panic")
}

func TestParFilterChunksOrderPreserved(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	for _, n := range []int{0, 1, 15, 16, 257, 5000} {
		got := ParFilterChunks(n, 16, "test-filter", func(lo, hi int64) []int64 {
			var chunk []int64
			for i := lo; i < hi; i++ {
				if i%3 == 0 || i%7 == 0 {
					chunk = append(chunk, i)
				}
			}
			return chunk
		})
		var want []int64
		for i := 0; i < n; i++ {
			if i%3 == 0 || i%7 == 0 {
				want = append(want, int64(i))
			}
		}
		if len(got) != len(want) {
			t.Fatalf("n=%d len=%d want=%d", n, len(got), len(want))
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("n=%d idx=%d got=%d want=%d", n, i, got[i], want[i])
			}
		}
	}
}

func TestParFoldInt64AssocOpsAndOverflow(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	vals := make([]int64, 4099)
	for i := range vals {
		// Deliberately exercise signed 32-bit boundaries and wrapping.
		switch i % 5 {
		case 0:
			vals[i] = math.MaxInt32 - int64(i)
		case 1:
			vals[i] = math.MinInt32 + int64(i)
		case 2:
			vals[i] = -int64(i*17 + 1)
		case 3:
			vals[i] = int64(i * 12345)
		default:
			vals[i] = 0
		}
	}

	cases := []struct {
		name     string
		initVal  int64
		identity int64
		combine  func(int64, int64) int64
	}{
		{"add", 123456789, 0, IntAdd},
		{"and", -1, -1, IntBitAnd},
		{"or", 0x55aa, 0, IntBitOr},
		{"xor", 0x13572468, 0, IntBitXor},
		{"min", 0, math.MaxInt32, ParIntMin},
		{"max", 0, math.MinInt32, ParIntMax},
	}

	for _, tc := range cases {
		seq := tc.initVal
		for _, v := range vals {
			seq = tc.combine(seq, v)
		}
		par := ParFoldInt64(len(vals), 16, "test-fold-"+tc.name, tc.initVal, tc.identity, tc.combine, func(lo, hi, seed int64) int64 {
			acc := seed
			for i := lo; i < hi; i++ {
				acc = tc.combine(acc, vals[i])
			}
			return acc
		})
		if par != seq {
			t.Fatalf("%s: par=%d want=%d", tc.name, par, seq)
		}
		empty := ParFoldInt64(0, 16, "test-fold-empty-"+tc.name, tc.initVal, tc.identity, tc.combine, func(lo, hi, seed int64) int64 {
			t.Fatal("empty should not invoke work")
			return seed
		})
		if empty != tc.initVal {
			t.Fatalf("%s empty: got=%d want=%d", tc.name, empty, tc.initVal)
		}
	}
}

func TestParJoin2NestedAndPanic(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	parJoinActive.Store(0)
	var fib func(int64) int64
	fib = func(n int64) int64 {
		if n <= 12 {
			a, b := int64(0), int64(1)
			for i := int64(0); i < n; i++ {
				a, b = b, a+b
			}
			return a
		}
		x, y := ParJoin2(func() int64 { return fib(n - 1) }, func() int64 { return fib(n - 2) })
		return x + y
	}
	if got := fib(22); got != 17711 {
		t.Fatalf("fib(22)=%d want 17711", got)
	}
	if active := parJoinActive.Load(); active != 0 {
		t.Fatalf("parJoinActive leaked: %d", active)
	}

	func() {
		defer func() {
			r := recover()
			if r != "join-boom" {
				t.Fatalf("expected join-boom, got %v", r)
			}
			if active := parJoinActive.Load(); active != 0 {
				t.Fatalf("parJoinActive leaked after panic: %d", active)
			}
		}()
		_, _ = ParJoin2(func() int64 { return 1 }, func() int64 { panic("join-boom") })
		t.Fatal("expected panic")
	}()
}

func TestParJoinNOrderAndAffThunk(t *testing.T) {
	resetAutoParForTest(false, 4, false)
	parJoinActive.Store(0)
	tasks := make([]func() int64, 16)
	for i := range tasks {
		v := int64(i)
		tasks[i] = func() int64 { return v*v + 3 }
	}
	got := ParJoinN(tasks...)
	for i, x := range got {
		want := int64(i*i + 3)
		if x != want {
			t.Fatalf("ParJoinN[%d]=%d want %d", i, x, want)
		}
	}
	if active := parJoinActive.Load(); active != 0 {
		t.Fatalf("parJoinActive leaked: %d", active)
	}

	thunk := ParAffThunk(func() Value { return Int(99) })
	affFn := Unbox[func(context.Context) (any, error)](thunk)
	res, err := affFn(context.Background())
	if err != nil || res.(Value).IntVal != 99 {
		t.Fatalf("ParAffThunk ok failed: res=%v err=%v", res, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, cerr := affFn(ctx)
	if cerr == nil {
		t.Fatal("ParAffThunk canceled context should return error")
	}
}
