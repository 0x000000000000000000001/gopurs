package gopurs_runtime

import (
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"unsafe"
)

// ============================================================================
// Native LazyCell & Zero-Allocation Immediate Lazy Values
// ============================================================================

type LazyCell struct {
	fn   func() Value
	val  Value
	mu   sync.Mutex
	done atomic.Uint32
}

//go:noinline
func (c *LazyCell) forceSlow() Value {
	c.mu.Lock()
	if c.done.Load() == 0 {
		fn := c.fn
		c.val = fn()
		c.fn = nil
		c.done.Store(1)
	}
	v := c.val
	c.mu.Unlock()
	return v
}

func LazyDefer(fn func() Value) Value {
	return Value{Type: TypeLazy, UnsafePtr: unsafe.Pointer(&LazyCell{fn: fn})}
}

func LazyDeferFunc(thunk Value) Value {
	return LazyDefer(func() Value {
		return Apply(thunk, Value{})
	})
}

func LazyInt(v int64) Value {
	return Value{Type: TypeLazyInt, IntVal: v}
}

func LazyFloat(v float64) Value {
	return Value{Type: TypeLazyFloat, IntVal: int64(math.Float64bits(v))}
}

func LazyBool(v bool) Value {
	if v {
		return Value{Type: TypeLazyBool, IntVal: 1}
	}
	return Value{Type: TypeLazyBool, IntVal: 0}
}

func LazyString(v string) Value {
	s := Str(v)
	s.Type = TypeLazyString
	return s
}

func LazyVal(v Value) Value {
	switch v.Type {
	case TypeInt:
		return Value{Type: TypeLazyInt, IntVal: v.IntVal}
	case TypeFloat:
		return Value{Type: TypeLazyFloat, IntVal: v.IntVal}
	case TypeBool:
		return Value{Type: TypeLazyBool, IntVal: v.IntVal}
	case TypeString:
		v.Type = TypeLazyString
		return v
	default:
		c := &LazyCell{val: v}
		c.done.Store(1)
		return Value{Type: TypeLazy, UnsafePtr: unsafe.Pointer(c)}
	}
}

type LazyStepCell struct {
	prev  *LazyStepCell
	fn    func(Value, int64) Value
	val   Value         // before force: val.IntVal holds arg; after force: memoized result
	state atomic.Uint32 // 0=unforced, 1=computing, 2=done
}

func LazyDeferStep(prev Value, arg int64, fn func(Value, int64) Value) Value {
	if prev.Type == TypeLazyStep && prev.UnsafePtr != nil {
		return Value{
			Type:      TypeLazyStep,
			UnsafePtr: unsafe.Pointer(&LazyStepCell{prev: (*LazyStepCell)(prev.UnsafePtr), fn: fn, val: Value{IntVal: arg}}),
		}
	}
	if prev.Type >= TypeLazyInt && prev.Type <= TypeLazyString {
		base := &LazyStepCell{val: LazyForce(prev)}
		base.state.Store(2)
		return Value{
			Type:      TypeLazyStep,
			UnsafePtr: unsafe.Pointer(&LazyStepCell{prev: base, fn: fn, val: Value{IntVal: arg}}),
		}
	}
	return LazyDefer(func() Value {
		return fn(LazyForce(prev), arg)
	})
}

//go:noinline
func forceLazyStep(root *LazyStepCell) Value {
	var stackBuf [128]*LazyStepCell
	stack := stackBuf[:0]
	completed := false
	defer func() {
		if !completed {
			for _, c := range stack {
				if c.state.Load() == 1 {
					c.state.Store(0)
				}
			}
		}
	}()
	cur := root
	var v Value
	for {
		st := cur.state.Load()
		if st == 2 {
			v = cur.val
			break
		}
		if st == 1 {
			runtime.Gosched()
			continue
		}
		if !cur.state.CompareAndSwap(0, 1) {
			continue
		}
		stack = append(stack, cur)
		cur = cur.prev
	}
	for i := len(stack) - 1; i >= 0; i-- {
		c := stack[i]
		v = c.fn(v, c.val.IntVal)
		c.val = v
		c.prev = nil
		c.fn = nil
		c.state.Store(2)
	}
	completed = true
	return v
}

func LazyForceInt(v Value) int64 {
	switch v.Type {
	case TypeLazyStep:
		c := (*LazyStepCell)(v.UnsafePtr)
		if c.state.Load() == 2 {
			return c.val.IntVal
		}
		return forceLazyStep(c).IntVal
	case TypeLazyInt:
		return v.IntVal
	default:
		return LazyForce(v).IntVal
	}
}

func LazyForce(v Value) Value {
	switch v.Type {
	case TypeLazyStep:
		c := (*LazyStepCell)(v.UnsafePtr)
		if c.state.Load() == 2 {
			return c.val
		}
		return forceLazyStep(c)
	case TypeLazy:
		c := (*LazyCell)(v.UnsafePtr)
		if c.done.Load() != 0 {
			return c.val
		}
		return c.forceSlow()
	case TypeLazyInt:
		return Value{Type: TypeInt, IntVal: v.IntVal}
	case TypeLazyFloat:
		return Value{Type: TypeFloat, IntVal: v.IntVal}
	case TypeLazyBool:
		return Value{Type: TypeBool, IntVal: v.IntVal}
	case TypeLazyString:
		v.Type = TypeString
		return v
	default:
		return Apply(v, Value{})
	}
}
