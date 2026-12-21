package gopurs_runtime

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

var (
	autoParInitOnce sync.Once
	autoParDisabled bool
	autoParWorkers  int
	autoParTrace    bool
	autoParActive   atomic.Int32
	parJoinActive   atomic.Int32
)

func initAutoPar() {
	disabled := strings.TrimSpace(strings.ToLower(os.Getenv("GOPURS_NO_AUTO_PAR")))
	autoParDisabled = disabled == "1" || disabled == "true"

	trace := strings.TrimSpace(strings.ToLower(os.Getenv("GOPURS_ROUTE_TRACE")))
	autoParTrace = trace == "1" || trace == "true"

	workers := runtime.GOMAXPROCS(0)
	if raw := strings.TrimSpace(os.Getenv("GOPURS_THREADS")); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 1 {
			workers = parsed
		}
	}
	if workers < 1 {
		workers = 1
	}
	autoParWorkers = workers
}

func autoParChunkCount(n, minLen, workers int) int {
	chunks := workers * 12
	minChunk := minLen / 4
	if minChunk < 16 {
		minChunk = 16
	}
	if maxChunks := n / minChunk; maxChunks < chunks {
		chunks = maxChunks
	}
	if chunks < workers {
		chunks = workers
	}
	if chunks > n {
		chunks = n
	}
	if chunks < 1 {
		chunks = 1
	}
	return chunks
}

func ParIntMin(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func ParIntMax(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// ParForRanges executes fn(lo, hi) over disjoint subranges covering [0, n).
// When n < minLen, auto-parallelism is disabled, only 1 worker is configured,
// or another parallel array operation is already active on the process, it
// executes fn(0, n) directly on the calling goroutine without spawning work.
func ParForRanges(n, minLen int, op string, fn func(lo, hi int64) int64) {
	if n <= 0 {
		return
	}
	autoParInitOnce.Do(initAutoPar)
	if n < minLen || autoParDisabled || autoParWorkers <= 1 || !autoParActive.CompareAndSwap(0, 1) {
		if autoParTrace {
			fmt.Fprintf(os.Stderr, "[gopurs-route] %s len=%d min_len=%d -> 1core\n", op, n, minLen)
		}
		_ = fn(0, int64(n))
		return
	}
	defer autoParActive.Store(0)

	workers := autoParWorkers
	if workers > n {
		workers = n
	}
	if autoParTrace {
		fmt.Fprintf(os.Stderr, "[gopurs-route] %s len=%d min_len=%d -> cpu-par(workers=%d)\n", op, n, minLen, workers)
	}

	chunks := autoParChunkCount(n, minLen, workers)
	var next atomic.Int64
	var wg sync.WaitGroup
	var panicOnce sync.Once
	var panicVal any
	var panicked atomic.Bool

	runWorker := func() {
		defer func() {
			if r := recover(); r != nil {
				panicOnce.Do(func() {
					panicVal = r
					panicked.Store(true)
				})
			}
		}()
		for {
			if panicked.Load() {
				return
			}
			c := int(next.Add(1) - 1)
			if c >= chunks {
				return
			}
			lo := (c * n) / chunks
			hi := ((c + 1) * n) / chunks
			if lo < hi {
				_ = fn(int64(lo), int64(hi))
			}
		}
	}

	extra := workers - 1
	wg.Add(extra)
	for w := 0; w < extra; w++ {
		go func() {
			defer wg.Done()
			runWorker()
		}()
	}
	runWorker()
	wg.Wait()

	if panicked.Load() {
		panic(panicVal)
	}
}

// ParFilterChunks executes work(lo, hi) over ordered chunks covering [0, n)
// and concatenates the kept elements in exact input order.
func ParFilterChunks[T any](n, minLen int, op string, work func(lo, hi int64) []T) []T {
	if n <= 0 {
		return make([]T, 0)
	}
	autoParInitOnce.Do(initAutoPar)
	if n < minLen || autoParDisabled || autoParWorkers <= 1 || !autoParActive.CompareAndSwap(0, 1) {
		if autoParTrace {
			fmt.Fprintf(os.Stderr, "[gopurs-route] %s len=%d min_len=%d -> 1core\n", op, n, minLen)
		}
		out := work(0, int64(n))
		if out == nil {
			return make([]T, 0)
		}
		return out
	}
	defer autoParActive.Store(0)

	workers := autoParWorkers
	if workers > n {
		workers = n
	}
	if autoParTrace {
		fmt.Fprintf(os.Stderr, "[gopurs-route] %s len=%d min_len=%d -> cpu-par(workers=%d)\n", op, n, minLen, workers)
	}

	chunks := autoParChunkCount(n, minLen, workers)
	results := make([][]T, chunks)
	var next atomic.Int64
	var wg sync.WaitGroup
	var panicOnce sync.Once
	var panicVal any
	var panicked atomic.Bool

	runWorker := func() {
		defer func() {
			if r := recover(); r != nil {
				panicOnce.Do(func() {
					panicVal = r
					panicked.Store(true)
				})
			}
		}()
		for {
			if panicked.Load() {
				return
			}
			c := int(next.Add(1) - 1)
			if c >= chunks {
				return
			}
			lo := (c * n) / chunks
			hi := ((c + 1) * n) / chunks
			if lo < hi {
				results[c] = work(int64(lo), int64(hi))
			}
		}
	}

	extra := workers - 1
	wg.Add(extra)
	for w := 0; w < extra; w++ {
		go func() {
			defer wg.Done()
			runWorker()
		}()
	}
	runWorker()
	wg.Wait()

	if panicked.Load() {
		panic(panicVal)
	}

	total := 0
	for _, s := range results {
		total += len(s)
	}
	out := make([]T, 0, total)
	for _, s := range results {
		if len(s) > 0 {
			out = append(out, s...)
		}
	}
	return out
}

// ParFoldInt64 reduces [0, n) with a strictly associative 32-bit Int combine
// operator (IntAdd, IntBitAnd, IntBitOr, IntBitXor, ParIntMin, ParIntMax).
// Each chunk folds [lo, hi) starting from identity, then chunk partials are
// combined in left-to-right order starting from initVal.
func ParFoldInt64(n, minLen int, op string, initVal, identity int64, combine func(int64, int64) int64, work func(lo, hi, seed int64) int64) int64 {
	if n <= 0 {
		return initVal
	}
	autoParInitOnce.Do(initAutoPar)
	if n < minLen || autoParDisabled || autoParWorkers <= 1 || !autoParActive.CompareAndSwap(0, 1) {
		if autoParTrace {
			fmt.Fprintf(os.Stderr, "[gopurs-route] %s len=%d min_len=%d -> 1core\n", op, n, minLen)
		}
		return work(0, int64(n), initVal)
	}
	defer autoParActive.Store(0)

	workers := autoParWorkers
	if workers > n {
		workers = n
	}
	if autoParTrace {
		fmt.Fprintf(os.Stderr, "[gopurs-route] %s len=%d min_len=%d -> cpu-par(workers=%d)\n", op, n, minLen, workers)
	}

	chunks := autoParChunkCount(n, minLen, workers)
	partials := make([]int64, chunks)
	used := make([]bool, chunks)
	var next atomic.Int64
	var wg sync.WaitGroup
	var panicOnce sync.Once
	var panicVal any
	var panicked atomic.Bool

	runWorker := func() {
		defer func() {
			if r := recover(); r != nil {
				panicOnce.Do(func() {
					panicVal = r
					panicked.Store(true)
				})
			}
		}()
		for {
			if panicked.Load() {
				return
			}
			c := int(next.Add(1) - 1)
			if c >= chunks {
				return
			}
			lo := (c * n) / chunks
			hi := ((c + 1) * n) / chunks
			if lo < hi {
				partials[c] = work(int64(lo), int64(hi), identity)
				used[c] = true
			}
		}
	}

	extra := workers - 1
	wg.Add(extra)
	for w := 0; w < extra; w++ {
		go func() {
			defer wg.Done()
			runWorker()
		}()
	}
	runWorker()
	wg.Wait()

	if panicked.Load() {
		panic(panicVal)
	}

	acc := initVal
	for c := 0; c < chunks; c++ {
		if used[c] {
			acc = combine(acc, partials[c])
		}
	}
	return acc
}

// ParJoin2 runs fa and fb in parallel when workers are available and below the
// reentrant fork-join concurrency cap, otherwise runs sequentially inline.
// Panics from either branch are cleanly propagated without leaking active slots.
func ParJoin2[A, B any](fa func() A, fb func() B) (A, B) {
	autoParInitOnce.Do(initAutoPar)
	limit := int32(autoParWorkers * 2)
	if autoParDisabled || autoParWorkers <= 1 || parJoinActive.Load() >= limit {
		return fa(), fb()
	}
	if parJoinActive.Add(1) > limit {
		parJoinActive.Add(-1)
		return fa(), fb()
	}
	if autoParTrace {
		fmt.Fprintf(os.Stderr, "[gopurs-route] fork-join2 -> cpu-par(workers=%d)\n", autoParWorkers)
	}
	var rb B
	var panicB any
	var panickedB bool
	done := make(chan struct{})
	go func() {
		defer func() {
			if r := recover(); r != nil {
				panicB = r
				panickedB = true
			}
			parJoinActive.Add(-1)
			close(done)
		}()
		rb = fb()
	}()
	var ra A
	var panicA any
	var panickedA bool
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicA = r
				panickedA = true
			}
		}()
		ra = fa()
	}()
	<-done
	if panickedA {
		panic(panicA)
	}
	if panickedB {
		panic(panicB)
	}
	return ra, rb
}

// ParJoin2Values is the Value-typed 2-way fork-join helper returning a stack
// array [2]Value without heap slice allocation for generated code.
func ParJoin2Values(fa, fb func() Value) [2]Value {
	a, b := ParJoin2(fa, fb)
	return [2]Value{a, b}
}

// FjDepthCutoff returns the recursive divide-and-conquer depth cutoff for the
// current worker pool, or 0 when auto-parallelism is disabled, single-core,
// or already saturated by active parallel work.
func FjDepthCutoff() int64 {
	autoParInitOnce.Do(initAutoPar)
	if autoParDisabled || autoParWorkers <= 1 || autoParActive.Load() != 0 {
		return 0
	}
	if parJoinActive.Load() >= int32(autoParWorkers) {
		return 0
	}
	target := autoParWorkers * 4
	var d int64 = 0
	for (1 << d) < target {
		d++
	}
	if d < 5 {
		d = 5
	}
	if d > 8 {
		d = 8
	}
	return d
}

// ParJoinRec2 runs fa and fb in parallel during recursive divide-and-conquer
// fork-join when concurrency budget remains, otherwise runs sequentially.
// Lock-free atomic budget avoids global mutex contention across parallel phases
// and propagates panics deterministically without leaking active slots.
func ParJoinRec2[A any](depth int64, fa, fb func() A) [2]A {
	autoParInitOnce.Do(initAutoPar)
	limit := int32(autoParWorkers * 5)
	if autoParDisabled || autoParWorkers <= 1 || parJoinActive.Load() >= limit {
		a := fa()
		b := fb()
		return [2]A{a, b}
	}
	if parJoinActive.Add(1) > limit {
		parJoinActive.Add(-1)
		a := fa()
		b := fb()
		return [2]A{a, b}
	}
	if autoParTrace && depth == 0 {
		fmt.Fprintf(os.Stderr, "[gopurs-route] tier=cpu-fj op=fork-join-rec workers=%d\n", autoParWorkers)
	}
	var rb A
	var panicB any
	var panickedB bool
	done := make(chan struct{})
	go func() {
		defer func() {
			if r := recover(); r != nil {
				panicB = r
				panickedB = true
			}
			parJoinActive.Add(-1)
			close(done)
		}()
		rb = fb()
	}()
	var ra A
	var panicA any
	var panickedA bool
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicA = r
				panickedA = true
			}
		}()
		ra = fa()
	}()
	<-done
	if panickedA {
		panic(panicA)
	}
	if panickedB {
		panic(panicB)
	}
	return [2]A{ra, rb}
}

// ParJoinRec4 runs four independent recursive divide-and-conquer branches via
// two nested ParJoinRec2 calls, preserving deterministic panic propagation.
func ParJoinRec4[A any](depth int64, f0, f1, f2, f3 func() A) [4]A {
	halves := ParJoinRec2(
		depth,
		func() [2]A { return ParJoinRec2(depth+1, f0, f1) },
		func() [2]A { return ParJoinRec2(depth+1, f2, f3) },
	)
	return [4]A{halves[0][0], halves[0][1], halves[1][0], halves[1][1]}
}

// ParJoinN runs tasks in parallel across bounded goroutines and returns their
// results in exact input order, propagating the first panic if any occurs.
func ParJoinN[T any](tasks ...func() T) []T {
	n := len(tasks)
	if n == 0 {
		return make([]T, 0)
	}
	if n == 1 {
		return []T{tasks[0]()}
	}
	autoParInitOnce.Do(initAutoPar)
	out := make([]T, n)
	limit := int32(autoParWorkers * 2)
	if autoParDisabled || autoParWorkers <= 1 || parJoinActive.Load() >= limit {
		for i, t := range tasks {
			out[i] = t()
		}
		return out
	}
	if autoParTrace {
		fmt.Fprintf(os.Stderr, "[gopurs-route] fork-joinN n=%d -> cpu-par(workers=%d)\n", n, autoParWorkers)
	}
	var wg sync.WaitGroup
	var panicOnce sync.Once
	var panicVal any
	var panicked atomic.Bool
	for i := 1; i < n; i++ {
		idx := i
		if parJoinActive.Add(1) <= limit {
			wg.Add(1)
			go func() {
				defer func() {
					if r := recover(); r != nil {
						panicOnce.Do(func() {
							panicVal = r
							panicked.Store(true)
						})
					}
					parJoinActive.Add(-1)
					wg.Done()
				}()
				out[idx] = tasks[idx]()
			}()
		} else {
			parJoinActive.Add(-1)
			func() {
				defer func() {
					if r := recover(); r != nil {
						panicOnce.Do(func() {
							panicVal = r
							panicked.Store(true)
						})
					}
				}()
				out[idx] = tasks[idx]()
			}()
		}
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				panicOnce.Do(func() {
					panicVal = r
					panicked.Store(true)
				})
			}
		}()
		out[0] = tasks[0]()
	}()
	wg.Wait()
	if panicked.Load() {
		panic(panicVal)
	}
	return out
}

// ParAffThunk lifts a pure parallel computation directly into an Effect.Aff
// function value without building per-element Aff fiber trees, while still
// honoring context cancellation before execution.
func ParAffThunk(fn func() Value) Value {
	var aff func(context.Context) (any, error) = func(ctx context.Context) (any, error) {
		select {
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		default:
			return fn(), nil
		}
	}
	return Box(aff)
}
