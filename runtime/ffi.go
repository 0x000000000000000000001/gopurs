package gopurs_runtime

import (
	"math"
	"reflect"
	"unsafe"
)

func unboxCompositeSlow(val Value, zero any) any {
	switch zero.(type) {
	case map[string]any:
		m := RecordToMap(val)
		res := make(map[string]any, len(m))
		for k, v2 := range m {
			res[k] = v2
		}
		return res
	case []Value:
		return ArrayValues(val)
	case []int64:
		return UnboxIntArray(val)
	case []float64:
		return UnboxFloatArray(val)
	case []string:
		return UnboxStringArray(val)
	case []any:
		if val.Type == TypeInt32Array {
			var src []int32
			if val.UnsafePtr != nil {
				src = Int32Slice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Int(int64(v2))
			}
			return res
		}
		if val.Type == TypeIntArray {
			var src []int64
			if val.UnsafePtr != nil {
				src = Int64Slice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Int(v2)
			}
			return res
		}
		if val.Type == TypeStringArray {
			var src []string
			if val.UnsafePtr != nil {
				src = StringSlice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Str(v2)
			}
			return res
		}
		if val.Type == TypeFloatArray {
			var src []float64
			if val.UnsafePtr != nil {
				src = Float64Slice(val)
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = Float(v2)
			}
			return res
		}
		if val.Type == TypeTypedArray {
			var src []Value
			if val.UnsafePtr != nil {
				src = (*(*typedArrayOps)(val.UnsafePtr)).vals()
			}
			res := make([]any, len(src))
			for i, v2 := range src {
				res[i] = v2
			}
			return res
		}
		arr := ValueSlice(val)
		res := make([]any, len(arr))
		for i, v2 := range arr {
			res[i] = v2
		}
		return res
	case func(any) any:
		return func(arg any) any { return Apply(val, Box(arg)) }
	}
	panic("unboxCompositeSlow: unexpected type")
}

func Box[T any](val T) Value {
	if v, ok := any(val).(Value); ok {
		return v
	}
	return boxSlow(any(val))
}

// Keep Value identity small enough to inline at generated FFI boundaries.
// All other representations retain the same conversion and closure behavior.
func boxSlow(val any) Value {
	switch v := val.(type) {
	case int32:
		return Int(int64(v))
	case int64:
		return Int(v)
	case int:
		return Int(int64(v))
	case string:
		return Str(v)
	case float64:
		return Value{Type: TypeFloat, IntVal: int64(math.Float64bits(v))}
	case bool:
		if v {
			return Value{Type: TypeBool, IntVal: 1}
		}
		return Value{Type: TypeBool, IntVal: 0}
	case func():
		return Func(func(_ Value) Value { v(); return Value{} })
	case func() bool:
		return Func(func(_ Value) Value {
			if v() {
				return Value{Type: TypeBool, IntVal: 1}
			}
			return Value{Type: TypeBool, IntVal: 0}
		})
	case func() int:
		return Func(func(_ Value) Value { return Int(int64(v())) })
	case func() int64:
		return Func(func(_ Value) Value { return Int(v()) })
	case func() string:
		return Func(func(_ Value) Value { return Str(v()) })
	case func() float64:
		return Func(func(_ Value) Value { return Value{Type: TypeFloat, IntVal: int64(math.Float64bits(v()))} })
	case func() Value:
		return Func(func(_ Value) Value { return v() })
	case func(Value) Value:
		return Func(v)
	case func(any) func(any) func(any) any:
		return Func(func(arg Value) Value { return Box(v(arg)) })
	case func(any) func(any) any:
		return Func(func(arg Value) Value { return Box(v(arg)) })
	case func(any) any:
		return Func(func(arg Value) Value { return Box(v(arg)) })
	case []any:
		arr := make([]Value, len(v))
		for i, val := range v {
			arr[i] = Box(val)
		}
		return Array(arr)
	case []Value:
		return Array(v)
	case []string:
		return StringArray(v)
	case []float64:
		return FloatArray(v)
	case *OrdMap:
		return OrdMapVal(v)
	case *LazyCell:
		return Value{Type: TypeLazy, UnsafePtr: unsafe.Pointer(v)}
	case *LazyStepCell:
		return Value{Type: TypeLazyStep, UnsafePtr: unsafe.Pointer(v)}

	case Value:
		return v
	default:
		return Any(v)
	}
}

func Wrap0[R any](f func() R) Value {
	return Func(func(_ Value) Value {
		return Box(f())
	})
}

func Wrap1[A, R any](f func(A) R) Value {
	return Func(func(a Value) Value {
		return Box(f(Unbox[A](a)))
	})
}

func Wrap2[A, B, R any](f func(A, B) R) Value {
	return Func2(func(a, b Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b)))
	})
}

func Wrap3[A, B, C, R any](f func(A, B, C) R) Value {
	return Func3(func(a, b, c Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b), Unbox[C](c)))
	})
}

func Wrap4[A, B, C, D, R any](f func(A, B, C, D) R) Value {
	return Func4(func(a, b, c, d Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b), Unbox[C](c), Unbox[D](d)))
	})
}

func Wrap5[A, B, C, D, E, R any](f func(A, B, C, D, E) R) Value {
	return Func5(func(a, b, c, d, e Value) Value {
		return Box(f(Unbox[A](a), Unbox[B](b), Unbox[C](c), Unbox[D](d), Unbox[E](e)))
	})
}

func Apply6(f Value, arg1, arg2, arg3, arg4, arg5, arg6 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply6((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6)
	case TypeFunc6:
		return (*(*func(Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6)
	case TypeFunc7:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a) })
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c, d) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func5(func(a, b, c, d, e Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, a, b, c, d, e) })
	}
	return Apply(Apply5(f, arg1, arg2, arg3, arg4, arg5), arg6)
}

func Apply7(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply7((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	case TypeFunc7:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7)
	case TypeFunc8:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a) })
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b, c) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func4(func(a, b, c, d Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, a, b, c, d) })
	}
	return Apply(Apply6(f, arg1, arg2, arg3, arg4, arg5, arg6), arg7)
}

func AnyToValue(val any) Value {
	// The old ST FFI reads the reference envelope through this bridge too.
	// Return a Value copy so subsequent writes cannot change read snapshots.
	if cell, ok := val.(*stValueCell); ok {
		return cell.value
	}
	if val == nil {
		return Value{}
	}
	return Box(val)
}

func ValueToAny(val Value) any {
	switch val.Type {
	case TypeInt:
		return val.IntVal
	case TypeFloat:
		return val.FloatVal()
	case TypeString:
		return StrValue(val)
	case TypeBool:
		return val.IntVal != 0
	}
	return val
}

func Apply8(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply8((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	case TypeFunc8:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8)
	case TypeFunc9:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a) })
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a, b) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func3(func(a, b, c Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, a, b, c) })
	}
	return Apply(Apply7(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7), arg8)
}

func Apply9(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply9((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9)
	case TypeFunc9:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9)
	case TypeFunc10:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, a) })
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func2(func(a, b Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, a, b) })
	}
	return Apply(Apply8(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8), arg9)
}

func Apply10(f Value, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10 Value) Value {
	switch f.Type {
	case TypeFunctionData:
		return Apply10((*functionData)(f.UnsafePtr).function, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10)
	case TypeFunc10:
		return (*(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr)))(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10)
	case TypeFunc11:
		fn := *(*func(Value, Value, Value, Value, Value, Value, Value, Value, Value, Value, Value) Value)(unsafe.Pointer(&f.UnsafePtr))
		return Func(func(a Value) Value { return fn(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, a) })
	}
	return Apply(Apply9(f, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9), arg10)
}

func ExtractVariant(variant interface{}) (string, interface{}, bool) {
	if val, ok := variant.(Value); ok {
		if val.Type == TypeRecord {
			m := *(*map[string]Value)(val.UnsafePtr)
			if typVal, ok := m["type"]; ok {
				if typVal.Type == TypeString {
					str := StrValue(typVal)
					valVal, hasVal := m["value"]
					if hasVal {
						return str, valVal, true
					}
					return str, nil, true
				}
			}
		} else if val.Type == TypeRecord2 || val.Type == TypeRecord2Int32 {
			keys, v0, v1 := RecordFields2(val)
			var str string
			var valVal interface{}
			hasVal := false
			if keys.K0 == "type" && v0.Type == TypeString {
				str = StrValue(v0)
			} else if keys.K1 == "type" && v1.Type == TypeString {
				str = StrValue(v1)
			} else {
				return "", nil, false
			}

			if keys.K0 == "value" {
				valVal = v0
				hasVal = true
			} else if keys.K1 == "value" {
				valVal = v1
				hasVal = true
			}

			if hasVal {
				return str, valVal, true
			}
			return str, nil, true
		} else if val.Type == TypeRecord3 {
			rec := (*RecordData3)(val.UnsafePtr)
			var str string
			var valVal interface{}
			hasVal := false

			if rec.K0 == "type" && rec.V0.Type == TypeString {
				str = StrValue(rec.V0)
			} else if rec.K1 == "type" && rec.V1.Type == TypeString {
				str = StrValue(rec.V1)
			} else if rec.K2 == "type" && rec.V2.Type == TypeString {
				str = StrValue(rec.V2)
			} else {
				return "", nil, false
			}

			if rec.K0 == "value" {
				valVal = rec.V0
				hasVal = true
			} else if rec.K1 == "value" {
				valVal = rec.V1
				hasVal = true
			} else if rec.K2 == "value" {
				valVal = rec.V2
				hasVal = true
			}

			if hasVal {
				return str, valVal, true
			}
			return str, nil, true
		} else if val.Type == TypeString {
			str := StrValue(val)
			return str, nil, true
		}
	}
	return "", nil, false
}

func ReboxStruct[Src any, Dest any](srcVal *Src) *Dest {
	if srcVal == nil {
		return nil
	}

	src := reflect.ValueOf(srcVal).Elem()
	destPtr := reflect.New(reflect.TypeOf(*new(Dest)))
	dest := destPtr.Elem()

	for i := 0; i < src.NumField(); i++ {
		srcField := src.Field(i)
		destField := dest.Field(i)
		destField.Set(copyReflectField(srcField, destField.Type()))
	}

	return destPtr.Interface().(*Dest)
}

func copyReflectField(src reflect.Value, destType reflect.Type) reflect.Value {
	if src.Type() == destType {
		return src
	}

	valueType := reflect.TypeOf(Value{})

	if src.Type() == valueType {
		val := src.Interface().(Value)

		switch destType.Kind() {
		case reflect.Int64:
			if val.Type == TypeFloat {
				return reflect.ValueOf(int64(math.Float64frombits(uint64(val.IntVal))))
			}
			return reflect.ValueOf(val.IntVal)
		case reflect.Int:
			if val.Type == TypeFloat {
				return reflect.ValueOf(int(math.Float64frombits(uint64(val.IntVal))))
			}
			return reflect.ValueOf(int(val.IntVal))
		case reflect.String:
			if val.UnsafePtr != nil {
				return reflect.ValueOf(StrValue(val))
			}
			return reflect.ValueOf("")
		case reflect.Bool:
			return reflect.ValueOf(val.IntVal != 0)
		case reflect.Float64:
			return reflect.ValueOf(math.Float64frombits(uint64(val.IntVal)))
		}
	}

	if destType == valueType {
		return reflect.ValueOf(AnyToValue(src.Interface()))
	}

	if src.Kind() == reflect.Ptr && destType.Kind() == reflect.Ptr {
		if src.IsNil() {
			return reflect.Zero(destType)
		}
		srcElem := src.Elem()
		destElemPtr := reflect.New(destType.Elem())
		destElem := destElemPtr.Elem()

		for i := 0; i < srcElem.NumField(); i++ {
			destElem.Field(i).Set(copyReflectField(srcElem.Field(i), destElem.Field(i).Type()))
		}
		return destElemPtr
	}

	if src.Type().ConvertibleTo(destType) {
		return src.Convert(destType)
	}
	return reflect.Zero(destType)
}

// Undefined has no Go scalar equivalent. This opaque native marker keeps it
// distinct from null and an absent property until an explicit serializer runs.
type foreignUndefined struct{}

// IsForeignUndefined lets specialized Foreign serializers recognize the native
// marker without exposing the boxed PureScript representation to ordinary FFI.
func IsForeignUndefined(value any) bool {
	_, undefined := value.(foreignUndefined)
	return undefined
}

// ForeignValue crosses a dynamic-data boundary, not a serialization boundary.
// Native data keeps its types and identity. Legacy native containers that still
// contain boxed Values are copied only along paths requiring conversion. The
// graph walk preserves cycles and shared children without inspecting opaque
// structs or changing application-level serialization policy.
func ForeignValue(value Value) any {
	graph := foreignDataGraph{}
	graph.scan(value, nil)
	for i := 0; i < len(graph.changed); i++ {
		for _, parent := range graph.changed[i].parents {
			graph.mark(parent)
		}
	}
	return graph.convert(value)
}

type foreignDataKey struct {
	kind    int
	pointer unsafe.Pointer
	length  int
}

type foreignDataNode struct {
	source    any
	parents   []*foreignDataNode
	changed   bool
	converted bool
	result    any
}

type foreignDataGraph struct {
	nodes   map[foreignDataKey]*foreignDataNode
	changed []*foreignDataNode
}

func foreignDataContainerKey(input any) (foreignDataKey, bool) {
	switch value := input.(type) {
	case map[string]any:
		return foreignDataKey{kind: 1, pointer: reflect.ValueOf(value).UnsafePointer()}, value != nil
	case []any:
		return foreignDataKey{kind: 2, pointer: unsafe.Pointer(unsafe.SliceData(value)), length: len(value)}, value != nil
	case map[string]Value:
		return foreignDataKey{kind: 3, pointer: reflect.ValueOf(value).UnsafePointer()}, true
	case []Value:
		return foreignDataKey{kind: 4, pointer: unsafe.Pointer(unsafe.SliceData(value)), length: len(value)}, true
	case Value:
		switch value.Type {
		case TypeArray:
			var values []Value
			if value.UnsafePtr != nil {
				values = ValueSlice(value)
			}
			return foreignDataContainerKey(values)
		case TypeIntArray:
			var ints []int64
			if value.UnsafePtr != nil {
				ints = Int64Slice(value)
			}
			return foreignDataKey{kind: 5, pointer: unsafe.Pointer(unsafe.SliceData(ints)), length: len(ints)}, true
		case TypeInt32Array:
			var ints []int32
			if value.UnsafePtr != nil {
				ints = Int32Slice(value)
			}
			return foreignDataKey{kind: 6, pointer: unsafe.Pointer(unsafe.SliceData(ints)), length: len(ints)}, true
		case TypeStringArray:
			var strs []string
			if value.UnsafePtr != nil {
				strs = StringSlice(value)
			}
			return foreignDataKey{kind: 7, pointer: unsafe.Pointer(unsafe.SliceData(strs)), length: len(strs)}, true
		case TypeFloatArray:
			var floats []float64
			if value.UnsafePtr != nil {
				floats = Float64Slice(value)
			}
			return foreignDataKey{kind: 8, pointer: unsafe.Pointer(unsafe.SliceData(floats)), length: len(floats)}, true
		case TypeTypedArray:
			if value.UnsafePtr != nil {
				ops := *(*typedArrayOps)(value.UnsafePtr)
				return foreignDataKey{kind: 9, pointer: ops.ptr(), length: int(value.IntVal)}, true
			}
			return foreignDataKey{kind: 9}, true
		case TypeObject, TypeObjectTable, TypeRecord, TypeRecord1, TypeRecord2, TypeRecord3, TypeRecord4, TypeRecord5, TypeRecordData:
			return foreignDataKey{kind: value.Type + 100, pointer: value.UnsafePtr}, true
		}
	}
	return foreignDataKey{}, false
}

func (graph *foreignDataGraph) mark(node *foreignDataNode) {
	if node != nil && !node.changed {
		node.changed = true
		graph.changed = append(graph.changed, node)
	}
}

func (graph *foreignDataGraph) scan(input any, parent *foreignDataNode) {
	if value, boxed := input.(Value); boxed {
		graph.mark(parent)
		if value.Type == TypeAny {
			if value.UnsafePtr != nil {
				graph.scan(*(*any)(value.UnsafePtr), parent)
			}
			return
		}
	}
	key, container := foreignDataContainerKey(input)
	if !container {
		return
	}
	if node := graph.nodes[key]; node != nil {
		if parent != nil {
			node.parents = append(node.parents, parent)
		}
		return
	}
	if graph.nodes == nil {
		graph.nodes = make(map[foreignDataKey]*foreignDataNode)
	}
	node := &foreignDataNode{source: input}
	graph.nodes[key] = node
	if parent != nil {
		node.parents = append(node.parents, parent)
	}
	if value, boxed := input.(Value); boxed {
		graph.mark(node)
		if value.Type == TypeArray {
			var values []Value
			if value.UnsafePtr != nil {
				values = ValueSlice(value)
			}
			node.source = values
		} else if value.Type == TypeIntArray || value.Type == TypeInt32Array || value.Type == TypeStringArray || value.Type == TypeFloatArray || value.Type == TypeTypedArray {
			node.source = ArrayValues(value)
		} else if value.Type == TypeObject || value.Type == TypeObjectTable {
			node.source = AsObjectMap(value)
		} else {
			node.source = RecordToMap(value)
		}
	}
	switch source := node.source.(type) {
	case map[string]any:
		for _, child := range source {
			graph.scan(child, node)
		}
	case []any:
		for _, child := range source {
			graph.scan(child, node)
		}
	case map[string]Value:
		graph.mark(node)
		for _, child := range source {
			graph.scan(child, node)
		}
	case []Value:
		graph.mark(node)
		for _, child := range source {
			graph.scan(child, node)
		}
	}
}

func (graph *foreignDataGraph) convert(input any) any {
	if value, boxed := input.(Value); boxed {
		switch value.Type {
		case 0:
			return foreignUndefined{}
		case TypeInt:
			return value.IntVal
		case TypeFloat:
			return value.FloatVal()
		case TypeString:
			return StrValue(value)
		case TypeBool:
			return value.IntVal != 0
		case TypeAny:
			if value.UnsafePtr == nil {
				return nil
			}
			return graph.convert(*(*any)(value.UnsafePtr))
		case TypeRecord0:
			return map[string]any{}
		case TypeArray, TypeIntArray, TypeInt32Array, TypeStringArray, TypeFloatArray, TypeTypedArray, TypeObject, TypeObjectTable, TypeRecord, TypeRecord1, TypeRecord2, TypeRecord2Int32, TypeRecord3, TypeRecord4, TypeRecord5, TypeRecordData:
			// Containers use the graph below, including their cycles.
		default:
			panic("FFI Foreign: functions and algebraic constructors require an explicit PureScript conversion to native data")
		}
	}
	key, container := foreignDataContainerKey(input)
	if !container {
		return input
	}
	node := graph.nodes[key]
	if !node.changed {
		return input
	}
	if node.converted {
		return node.result
	}
	node.converted = true
	// Publish the destination before filling it, so a back-edge refers to the
	// converted container instead of retaining an edge into the old graph.
	switch source := node.source.(type) {
	case map[string]any:
		out := make(map[string]any, len(source))
		node.result = out
		for key, child := range source {
			out[key] = graph.convert(child)
		}
	case []any:
		out := make([]any, len(source))
		node.result = out
		for i, child := range source {
			out[i] = graph.convert(child)
		}
	case map[string]Value:
		var out map[string]any
		if source != nil {
			out = make(map[string]any, len(source))
		}
		node.result = out
		for key, child := range source {
			out[key] = graph.convert(child)
		}
	case []Value:
		var out []any
		if source != nil {
			out = make([]any, len(source))
		}
		node.result = out
		for i, child := range source {
			out[i] = graph.convert(child)
		}
	}
	return node.result
}
