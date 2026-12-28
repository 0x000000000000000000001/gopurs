package gopurs_runtime

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrencyEventLoopShutdownAndRetainRaces(t *testing.T) {
	// Verify concurrent Retain/Release waves racing against concurrent
	// EventLoopWait callers never trigger a WaitGroup reuse panic or data race.
	for iter := 0; iter < 250; iter++ {
		Retain()
		var wg sync.WaitGroup
		wg.Add(4)
		go func() {
			defer wg.Done()
			EventLoopWait()
		}()
		go func() {
			defer wg.Done()
			EventLoopWait()
		}()
		go func() {
			defer wg.Done()
			runtime.Gosched()
			Release()
		}()
		go func() {
			defer wg.Done()
			runtime.Gosched()
			Retain()
			Release()
		}()
		wg.Wait()
		EventLoopWait()
	}

	// Verify nested retained work spawned by an exiting worker keeps
	// EventLoopWait blocked until the entire chain completes.
	var completed atomic.Int32
	Retain()
	go func() {
		defer Release()
		Retain()
		go func() {
			defer Release()
			runtime.Gosched()
			completed.Add(1)
		}()
		completed.Add(1)
	}()
	EventLoopWait()
	if got := completed.Load(); got != 2 {
		t.Fatalf("EventLoopWait returned early: completed=%d want 2", got)
	}
}

func TestConcurrencyEffectFnAffParallelForksAndCancellationRaces(t *testing.T) {
	// Subcase A: worker has already started and acquired a resource; completion
	// races directly with two concurrent cancelers and a self-canceling callback.
	const forks = 48
	var wg sync.WaitGroup
	for i := 0; i < forks; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			var delivered, released, canceled atomic.Int32
			started := make(chan struct{})
			gate := make(chan struct{})
			finished := make(chan struct{})
			action := EffectFnAffAcquire(func(ctx context.Context) (Value, func(), error) {
				defer close(finished)
				close(started)
				<-gate
				release := func() { released.Add(1) }
				if id%3 == 0 {
					return Value{}, release, errors.New("boom")
				}
				if id%5 == 0 {
					select {
					case <-ctx.Done():
						return Value{}, release, context.Cause(ctx)
					default:
					}
				}
				return Int(int64(id)), release, nil
			})
			var canceler atomic.Pointer[Value]
			onError := Func(func(_ Value) Value {
				delivered.Add(1)
				return Value{}
			})
			onSuccess := Func(func(_ Value) Value {
				delivered.Add(1)
				if id%4 == 0 {
					if c := canceler.Load(); c != nil {
						Apply3(*c, Value{}, Value{}, Func(func(Value) Value {
							canceled.Add(1)
							return Value{}
						}))
					}
				}
				return Value{}
			})
			c := Apply2(action, onError, onSuccess)
			canceler.Store(&c)

			<-started
			var raceWG sync.WaitGroup
			raceWG.Add(2)
			go func() {
				defer raceWG.Done()
				<-gate
				Apply3(c, Box(errors.New("cancel-1")), onError, Func(func(Value) Value {
					canceled.Add(1)
					return Value{}
				}))
			}()
			go func() {
				defer raceWG.Done()
				<-gate
				Apply3(c, Box(errors.New("cancel-2")), onError, Func(func(Value) Value {
					canceled.Add(1)
					return Value{}
				}))
			}()
			close(gate)
			raceWG.Wait()
			<-finished

			// Allow the winning callback or late release to complete after run returns.
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				if id%3 == 0 {
					if released.Load() == 1 {
						break
					}
				} else if delivered.Load()+released.Load() == 1 {
					break
				}
				runtime.Gosched()
			}
			if id%3 == 0 {
				if released.Load() != 1 {
					t.Errorf("fork %d (error path): released=%d want 1", id, released.Load())
				}
			} else {
				if sum := delivered.Load() + released.Load(); sum != 1 {
					t.Errorf("fork %d (acquire path): delivered=%d released=%d want sum=1", id, delivered.Load(), released.Load())
				}
			}
		}(i)
	}
	wg.Wait()

	// Subcase B: cancellation races with goroutine startup (may cancel before
	// run starts or during execution; ownership is never duplicated).
	var startupWG sync.WaitGroup
	for i := 0; i < 32; i++ {
		startupWG.Add(1)
		go func(id int) {
			defer startupWG.Done()
			var delivered, released atomic.Int32
			action := EffectFnAffAcquire(func(ctx context.Context) (Value, func(), error) {
				return Int(int64(id)), func() { released.Add(1) }, nil
			})
			cb := Func(func(_ Value) Value { delivered.Add(1); return Value{} })
			c := Apply2(action, cb, cb)
			ack := make(chan struct{}, 1)
			Apply3(c, Box(errors.New("early-cancel")), cb, Func(func(Value) Value {
				select {
				case ack <- struct{}{}:
				default:
				}
				return Value{}
			}))
			<-ack
			if delivered.Load()+released.Load() > 1 {
				t.Errorf("startup fork %d: duplicated ownership delivered=%d released=%d", id, delivered.Load(), released.Load())
			}
		}(i)
	}
	startupWG.Wait()
}

// testAVarCell models a concurrent AVar-like coordination cell built purely on
// gopurs_runtime callbacks and boxed Values, exercising concurrent Value
// dispatch, cancellation, and error propagation under -race.
type testAVarWaiter struct {
	val      Value
	cb       Value
	canceled bool
	consumed bool
}

type testAVarCell struct {
	mu       sync.Mutex
	draining bool
	filled   bool
	killed   bool
	err      Value
	val      Value
	puts     []*testAVarWaiter
	takes    []*testAVarWaiter
	reads    []*testAVarWaiter
}

func (c *testAVarCell) drain() {
	c.mu.Lock()
	if c.draining {
		c.mu.Unlock()
		return
	}
	c.draining = true
	locked := true
	defer func() {
		if !locked {
			c.mu.Lock()
		}
		c.draining = false
		c.mu.Unlock()
	}()
	pop := func(q *[]*testAVarWaiter) *testAVarWaiter {
		for len(*q) > 0 {
			w := (*q)[0]
			(*q)[0] = nil
			*q = (*q)[1:]
			if !w.canceled {
				w.consumed = true
				return w
			}
		}
		return nil
	}
	invoke := func(cb, payload Value) {
		locked = false
		c.mu.Unlock()
		Apply2(cb, payload, Value{})
		c.mu.Lock()
		locked = true
	}
	for {
		if c.killed {
			errVal := c.err
			for w := pop(&c.puts); w != nil; w = pop(&c.puts) {
				invoke(w.cb, Constructor("Left", []Value{errVal}))
			}
			for w := pop(&c.reads); w != nil; w = pop(&c.reads) {
				invoke(w.cb, Constructor("Left", []Value{errVal}))
			}
			for w := pop(&c.takes); w != nil; w = pop(&c.takes) {
				invoke(w.cb, Constructor("Left", []Value{errVal}))
			}
			return
		}
		var p *testAVarWaiter
		if !c.filled {
			if p = pop(&c.puts); p != nil {
				c.val = p.val
				c.filled = true
			}
		}
		if c.filled {
			cur := c.val
			tk := pop(&c.takes)
			for r := pop(&c.reads); r != nil; r = pop(&c.reads) {
				invoke(r.cb, Constructor("Right", []Value{cur}))
			}
			if tk != nil {
				c.filled = false
				c.val = Value{}
				invoke(tk.cb, Constructor("Right", []Value{cur}))
			}
		}
		if p != nil {
			invoke(p.cb, Constructor("Right", []Value{Value{}}))
		}
		if (!c.filled && len(c.puts) == 0) || (c.filled && len(c.takes) == 0 && len(c.reads) == 0) {
			return
		}
	}
}

func TestConcurrencyAVarStyleCallbackContention(t *testing.T) {
	for iter := 0; iter < 30; iter++ {
		cell := &testAVarCell{}
		var settled atomic.Int64
		cb := Func2(func(either, _ Value) Value {
			_ = either.Type
			settled.Add(1)
			return Value{}
		})
		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for k := 0; k < 20; k++ {
					w := &testAVarWaiter{val: RecordDict2("id", "k", Int(int64(id)), Int(int64(k))), cb: cb}
					cell.mu.Lock()
					switch (id + k) % 3 {
					case 0:
						cell.puts = append(cell.puts, w)
					case 1:
						cell.takes = append(cell.takes, w)
					case 2:
						cell.reads = append(cell.reads, w)
					}
					cell.mu.Unlock()
					cell.drain()
					if k%4 == 0 {
						cell.mu.Lock()
						w.canceled = true
						if !w.consumed {
							w.cb = Value{}
							w.val = Value{}
						}
						cell.mu.Unlock()
					}
				}
			}(g)
		}
		wg.Wait()
		cell.mu.Lock()
		cell.killed = true
		cell.err = Str("closed")
		cell.mu.Unlock()
		cell.drain()
		if settled.Load() == 0 {
			t.Fatal("expected settled callbacks under contention")
		}
	}
}

func TestConcurrencyLazyCellForcingAndPanicRecovery(t *testing.T) {
	// 1. Concurrent forcing evaluates thunk exactly once.
	for iter := 0; iter < 50; iter++ {
		var evals atomic.Int32
		inner := LazyDefer(func() Value {
			evals.Add(1)
			return Int(19)
		})
		outer := LazyDeferFunc(Func(func(_ Value) Value {
			return Int(LazyForce(inner).IntVal * 2)
		}))
		var wg sync.WaitGroup
		for g := 0; g < 12; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if got := LazyForce(outer).IntVal; got != 38 {
					t.Errorf("outer got %d want 38", got)
				}
			}()
		}
		wg.Wait()
		if got := evals.Load(); got != 1 {
			t.Fatalf("lazy thunk evaluated %d times want 1", got)
		}
	}

	// 2. Transient panic inside LazyCell must unlock mutex so subsequent
	// concurrent forces succeed instead of deadlocking.
	for iter := 0; iter < 30; iter++ {
		var attempts atomic.Int32
		cell := LazyDefer(func() Value {
			if attempts.Add(1) == 1 {
				panic("transient lazy failure")
			}
			return Int(42)
		})
		func() {
			defer func() { _ = recover() }()
			_ = LazyForce(cell)
		}()
		var wg sync.WaitGroup
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if got := LazyForce(cell).IntVal; got != 42 {
					t.Errorf("post-panic LazyForce got %d want 42", got)
				}
			}()
		}
		wg.Wait()
	}
}

func TestConcurrencyLazyStepChainsAndPanicRetry(t *testing.T) {
	for iter := 0; iter < 25; iter++ {
		var tripped atomic.Bool
		cur := LazyInt(1)
		var mid Value
		for k := int64(1); k <= 150; k++ {
			cur = LazyDeferStep(cur, k, func(prev Value, step int64) Value {
				if step == 75 && tripped.CompareAndSwap(false, true) {
					panic("mid-chain transient panic")
				}
				return Int(prev.IntVal + step)
			})
			if k == 75 {
				mid = cur
			}
		}
		const wantFull = 1 + (150*151)/2
		const wantMid = 1 + (75*76)/2
		var wg sync.WaitGroup
		var okCount atomic.Int32
		for g := 0; g < 8; g++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for tries := 0; tries < 4; tries++ {
					panicked := false
					var got int64
					func() {
						defer func() {
							if recover() != nil {
								panicked = true
							}
						}()
						if id%2 == 0 {
							got = LazyForceInt(mid)
						} else {
							got = LazyForceInt(cur)
						}
					}()
					if !panicked {
						want := int64(wantFull)
						if id%2 == 0 {
							want = wantMid
						}
						if got != want {
							t.Errorf("id=%d got %d want %d", id, got, want)
						}
						okCount.Add(1)
						return
					}
				}
			}(g)
		}
		wg.Wait()
		if okCount.Load() != 8 {
			t.Fatalf("expected all 8 goroutines to recover and succeed, got %d", okCount.Load())
		}
	}
}

func TestConcurrencySTRefIsolationAndEffectRefContention(t *testing.T) {
	shared := NewEffectRef(Int(0))
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Per-goroutine STRef stays isolated and allocation-minimal.
			local := NewSTRef(Int(int64(id)))
			for i := int64(0); i < 100; i++ {
				cur := ReadSTRef(local).IntVal
				WriteSTRef(local, Int(cur+1))
			}
			if got := ReadSTRef(local).IntVal; got != int64(id)+100 {
				t.Errorf("STRef local got %d want %d", got, int64(id)+100)
			}
			// Shared EffectRef uses Mu synchronization.
			ref := AsEffectRef(shared)
			for i := 0; i < 100; i++ {
				ref.Mu.Lock()
				ref.Val = Int(ref.Val.IntVal + 1)
				ref.Mu.Unlock()
			}
		}(g)
	}
	wg.Wait()
	if got := AsEffectRef(shared).Val.IntVal; got != 800 {
		t.Fatalf("shared EffectRef got %d want 800", got)
	}
}

func TestConcurrencyPersistentOrdMapAndSharedCaches(t *testing.T) {
	mInt := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 64; i++ {
		mInt = OrdMapInsertInt(i*3, Int(i*10), mInt)
	}
	mInt = OrdMapSealOwned(mInt)

	mStr := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 0; i < 64; i++ {
		mStr = OrdMapInsertStr(fmt.Sprintf("key_%02d", i), Int(int64(i)), mStr)
	}
	mStr = OrdMapSealOwned(mStr)

	mTypedInt := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := int64(0); i < 48; i++ {
		mTypedInt = OrdMapInsertIntTyped(i, i*5, mTypedInt, Int)
	}
	mTypedInt = OrdMapSealOwned(mTypedInt)

	mTypedStr := OrdMapEnterOwned(OrdMapEmptyVal)
	for i := 0; i < 48; i++ {
		mTypedStr = OrdMapInsertStrTyped(fmt.Sprintf("ts_%02d", i), int64(i), mTypedStr, Int)
	}
	mTypedStr = OrdMapSealOwned(mTypedStr)

	ts := BoxTypedSlice([]int64{10, 20, 30, 40, 50, 60}, Int)
	inc := Func(func(v Value) Value { return Int(v.IntVal + 1) })
	chain := ComposeIntFn(inc, inc)
	memo := MemoSuperclassThunk(Func(func(_ Value) Value { return RecordDict1("ok", Int(7)) }))
	asciiBig := strings.Repeat("0123456789abcdef", 24)
	uniBig := strings.Repeat("alpha-β-😀-z", 24)
	asciiVal := Str(asciiBig)
	uniVal := Str(uniBig)

	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for r := 0; r < 12; r++ {
				o1 := OrdMapEnterOwned(mInt)
				o1 = OrdMapInsertInt(int64(500+id*20+r), Int(1), o1)
				_ = OrdMapSealOwned(o1)
				if v, ok := OrdMapLookupInt(int64((id+r)%64)*3, mInt); !ok || v.IntVal != int64((id+r)%64)*10 {
					t.Errorf("mInt lookup mismatch")
				}
				_ = OrdMapKeys(mInt)

				o2 := OrdMapEnterOwned(mStr)
				o2 = OrdMapInsertStr(fmt.Sprintf("extra_%d_%d", id, r), Int(2), o2)
				_ = OrdMapSealOwned(o2)
				_ = OrdMapKeys(mStr)

				o3 := OrdMapEnterOwned(mTypedInt)
				o3 = OrdMapInsertIntTyped(int64(200+id), int64(r), o3, Int)
				_ = OrdMapSealOwned(o3)
				_ = AsOrdMap(mTypedInt)

				o4 := OrdMapEnterOwned(mTypedStr)
				o4 = OrdMapInsertStrTyped(fmt.Sprintf("ns_%d_%d", id, r), int64(r), o4, Int)
				_ = OrdMapSealOwned(o4)
				_ = AsOrdMap(mTypedStr)

				vals := ArrayValues(ts)
				if len(vals) != 6 || vals[5].IntVal != 60 {
					t.Errorf("typed slice values mismatch")
				}
				c := ComposeIntFn(inc, chain)
				if Apply(c, Int(int64(r))).IntVal != int64(r+3) {
					t.Errorf("ComposeIntFn mismatch")
				}
				if RecordGet(Apply(memo, Value{}), "ok").IntVal != 7 {
					t.Errorf("MemoSuperclassThunk mismatch")
				}
				_ = StringIsASCIIFast(asciiBig)
				_ = StringIsASCIIFast(uniBig)
				_ = StringCodeUnitsLength(asciiVal)
				_ = StringCodeUnitsLength(uniVal)
				_, _ = StringCharAtCU(int64(12+r), asciiBig)
				_, _ = StringCharAtCU(int64(12+r), uniBig)
				_ = InternRecordShape("a", "b", "c", "d", "e", "f")
			}
		}(g)
	}
	wg.Wait()
}

func TestConcurrencyAutoParAndForkJoinStress(t *testing.T) {
	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			ParForRanges(512, 32, "race-ranges", func(lo, hi int64) int64 { return hi - lo })
			filtered := ParFilterChunks(512, 32, "race-filter", func(lo, hi int64) []int64 {
				out := make([]int64, 0, hi-lo)
				for i := lo; i < hi; i++ {
					if i%2 == 0 {
						out = append(out, i)
					}
				}
				return out
			})
			if len(filtered) != 256 {
				t.Errorf("ParFilterChunks len=%d want 256", len(filtered))
			}
			sum := ParFoldInt64(512, 32, "race-fold", 0, 0, IntAdd, func(lo, hi, seed int64) int64 {
				acc := seed
				for i := lo; i < hi; i++ {
					acc = IntAdd(acc, i)
				}
				return acc
			})
			if sum != 511*512/2 {
				t.Errorf("ParFoldInt64 got %d want %d", sum, 511*512/2)
			}
			a, b := ParJoin2(func() int { return id + 1 }, func() int { return id + 2 })
			if a+b != 2*id+3 {
				t.Errorf("ParJoin2 mismatch")
			}
			r4 := ParJoinRec4(0, func() int { return 1 }, func() int { return 2 }, func() int { return 3 }, func() int { return 4 })
			if r4[0]+r4[1]+r4[2]+r4[3] != 10 {
				t.Errorf("ParJoinRec4 mismatch")
			}
			rn := ParJoinN(func() int { return 1 }, func() int { return 2 }, func() int { return 3 }, func() int { return 4 })
			if len(rn) != 4 || rn[0]+rn[1]+rn[2]+rn[3] != 10 {
				t.Errorf("ParJoinN mismatch")
			}
			func() {
				defer func() { _ = recover() }()
				ParJoin2(func() int { panic("branchA") }, func() int { panic("branchB") })
			}()
			func() {
				defer func() { _ = recover() }()
				ParForRanges(512, 32, "race-panic", func(lo, hi int64) int64 { panic("rangePanic") })
			}()
		}(g)
	}
	wg.Wait()
}
