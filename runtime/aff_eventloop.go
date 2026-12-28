package gopurs_runtime

import (
	"context"
	"sync"
	"sync/atomic"
)

func rtItoa(n int64) string {
	if n == 0 {
		return "0"
	}
	var buf [24]byte
	i := len(buf)
	neg := n < 0
	var u uint64
	if neg {
		u = uint64(-n)
	} else {
		u = uint64(n)
	}
	for u > 0 {
		i--
		buf[i] = byte('0' + u%10)
		u /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

var (
	eventLoopMu    sync.Mutex
	eventLoopCount int64
	eventLoopDone  chan struct{}
)

// Keep the published *any reference envelope. A private payload lets new
// writes replace Value fields without allocating another boxed interface.
// Legacy writes may replace the payload; the next new write promotes it again.
type stValueCell struct{ value Value }

func NewSTRef(value Value) Value {
	var cell any = &stValueCell{value}
	return Any(&cell)
}

func ReadSTRef(ref Value) Value {
	slot := ref.PtrVal().(*any)
	if cell, ok := (*slot).(*stValueCell); ok {
		return cell.value
	}
	return AnyToValue(*slot)
}

func WriteSTRef(ref, value Value) Value {
	slot := ref.PtrVal().(*any)
	if cell, ok := (*slot).(*stValueCell); ok {
		cell.value = value
	} else {
		*slot = &stValueCell{value}
	}
	return value
}

func Retain() {
	eventLoopMu.Lock()
	eventLoopCount++
	eventLoopMu.Unlock()
}

func Release() {
	eventLoopMu.Lock()
	if eventLoopCount <= 0 {
		eventLoopMu.Unlock()
		panic("gopurs_runtime: Release without matching Retain")
	}
	eventLoopCount--
	if eventLoopCount == 0 && eventLoopDone != nil {
		close(eventLoopDone)
		eventLoopDone = nil
	}
	eventLoopMu.Unlock()
}

func EventLoopWait() {
	for {
		eventLoopMu.Lock()
		if eventLoopCount == 0 {
			eventLoopMu.Unlock()
			return
		}
		if eventLoopDone == nil {
			eventLoopDone = make(chan struct{})
		}
		done := eventLoopDone
		eventLoopMu.Unlock()
		<-done
	}
}

// FFIContext lets generated wrappers name the standard context type without
// introducing an import that could collide with imports in handwritten Go.
type FFIContext = context.Context

// EffectFnAff is the compiler's adapter for ordinary Go operations. Constructing
// the value does not start work. Each installation starts a fresh operation and
// returns its canceler without waiting for a blocking call to finish.
//
// Cancellation stops delivery and cancels the operation's context. An operation
// that ignores its context may continue running. It owns any resources it does
// not deliver; the adapter never guesses a destructor for a late result. Use an
// acquisition/release bracket when ownership must survive cancellation.
//
// Only error results enter the failure callback. A typed nil error retains Go's
// non-nil interface semantics. Panics are deliberately not recovered here.
func EffectFnAff(run func(context.Context) (Value, error)) Value {
	return EffectFnAffAcquire(func(ctx context.Context) (Value, func(), error) {
		value, err := run(ctx)
		return value, nil, err
	})
}

// EffectFnAffAcquire adds an explicit release function for acquired results.
// A non-nil release is called once on error or when cancellation wins before
// delivery. Successful delivery transfers ownership to the caller and does not
// call release; an application's normal bracket/close remains responsible.
// Release runs in the worker after the operation returns, even when the caller
// has already stopped waiting. Its panics retain ordinary Go panic semantics.
func EffectFnAffAcquire(run func(context.Context) (Value, func(), error)) Value {
	return Func2(func(onError, onSuccess Value) Value {
		operation := newFFIAffOperation(onError, onSuccess)
		go operation.runAcquire(run)
		return Func3(func(reason, _ Value, onCanceled Value) Value {
			delivered := operation.stop(reason)
			if delivered == nil {
				Apply(onCanceled, Value{})
			} else {
				select {
				case <-delivered:
					Apply(onCanceled, Value{})
				default:
					// A callback may invoke its own canceler. Return from the
					// call immediately, but acknowledge only after publication.
					go func() { <-delivered; Apply(onCanceled, Value{}) }()
				}
			}
			return Value{}
		})
	})
}

// pending -> completed or canceled is the single arbitration point. Callback
// delivery belongs to the winning completion, including when cancellation is
// requested while that callback is already executing.
type ffiAffOperation struct {
	state     atomic.Uint32
	ctx       context.Context
	cancel    context.CancelCauseFunc
	delivered chan struct{}
	onError   Value
	onSuccess Value
}

func newFFIAffOperation(onError, onSuccess Value) *ffiAffOperation {
	ctx, cancel := context.WithCancelCause(context.Background())
	return &ffiAffOperation{ctx: ctx, cancel: cancel, delivered: make(chan struct{}), onError: onError, onSuccess: onSuccess}
}

func (operation *ffiAffOperation) run(run func(context.Context) (Value, error)) {
	operation.runAcquire(func(ctx context.Context) (Value, func(), error) {
		value, err := run(ctx)
		return value, nil, err
	})
}

func (operation *ffiAffOperation) runAcquire(run func(context.Context) (Value, func(), error)) {
	defer func() {
		operation.cancel(nil)
		close(operation.delivered)
	}()
	if operation.state.Load() != 0 {
		return
	}
	value, release, err := run(operation.ctx)
	if err != nil && release != nil {
		release()
		release = nil
	}
	if !operation.state.CompareAndSwap(0, 1) {
		if release != nil {
			release()
		}
		return
	}
	if err != nil {
		Apply(operation.onError, Box(err))
	} else {
		Apply(operation.onSuccess, value)
	}
}

func (operation *ffiAffOperation) stop(reason Value) <-chan struct{} {
	if operation.state.CompareAndSwap(0, 2) {
		var cause error
		if reason.Type != 0 {
			cause = Unbox[error](reason)
		}
		operation.cancel(cause)
	} else if operation.state.Load() == 1 {
		// Completion already owns the result. Acknowledge cancellation only
		// after its callback has published it, so Aff cannot abandon ownership
		// between this adapter's arbitration and its own callback boundary.
		return operation.delivered
	}
	return nil
}
