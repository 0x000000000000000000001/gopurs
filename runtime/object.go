package gopurs_runtime

import (
	"sort"
	"sync"
	"unsafe"
)

// ---- Thread-safe Effect.Ref runtime representation ----

type EffectRef struct {
	Mu  sync.Mutex
	Val Value
}

func NewEffectRef(val Value) Value {
	return Any(&EffectRef{Val: val})
}

func AsEffectRef(ref Value) *EffectRef {
	return ref.AnyVal().(*EffectRef)
}

// ---- Native map[string]Value & Compact Open-Addressing ObjectTable for Foreign.Object ----

type ObjectTable struct {
	Keys    []string
	Hashes  []uint32
	IntVals []int32
	Vals    []Value
	Index   []int32
	Mask    uint32
	IsInt32 bool
}

var emptyObjectTable = ObjectTable{Index: make([]int32, 8), Mask: 7, IsInt32: true}

func hashObjectKey(s string) uint32 {
	n := len(s)
	if n == 0 {
		return 0x9e3779b1
	}
	p := unsafe.Pointer(unsafe.StringData(s))
	var x uint64
	if n <= 8 {
		if n >= 4 {
			lo := uint64(*(*uint32)(p))
			hi := uint64(*(*uint32)(unsafe.Add(p, n-4)))
			x = (lo | (hi << 32)) ^ (uint64(n) * 0x9e3779b97f4a7c15)
		} else if n >= 2 {
			x = uint64(*(*uint16)(p)) | (uint64(*(*byte)(unsafe.Add(p, n-1))) << 16) | (uint64(n) << 24)
		} else {
			x = uint64(*(*byte)(p)) | (1 << 24)
		}
	} else {
		x = uint64(n) * 0x9e3779b97f4a7c15
		for i := 0; i <= n-8; i += 8 {
			x = (x ^ *(*uint64)(unsafe.Add(p, i))) * 0x9e3779b97f4a7c15
		}
		x = (x ^ *(*uint64)(unsafe.Add(p, n-8))) * 0x9e3779b97f4a7c15
	}
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	return uint32(x ^ (x >> 32))
}

func objectTableCap(n int) int {
	need := (n*3)/2 + 1
	c := 8
	for c < need {
		c <<= 1
	}
	return c
}

func NewObjectTable(capHint int, int32Mode bool) *ObjectTable {
	idxCap := objectTableCap(capHint)
	t := &ObjectTable{
		Keys:    make([]string, 0, capHint),
		Hashes:  make([]uint32, 0, capHint),
		Index:   make([]int32, idxCap),
		Mask:    uint32(idxCap - 1),
		IsInt32: int32Mode,
	}
	if int32Mode {
		t.IntVals = make([]int32, 0, capHint)
	} else {
		t.Vals = make([]Value, 0, capHint)
	}
	return t
}

func ObjectTableVal(t *ObjectTable) Value {
	if t == nil || len(t.Keys) == 0 {
		return Value{Type: TypeObjectTable, UnsafePtr: unsafe.Pointer(&emptyObjectTable)}
	}
	return Value{Type: TypeObjectTable, UnsafePtr: unsafe.Pointer(t)}
}

func (t *ObjectTable) promoteToVals() {
	if !t.IsInt32 {
		return
	}
	vals := make([]Value, len(t.IntVals), cap(t.IntVals))
	for i, v := range t.IntVals {
		vals[i] = Value{Type: TypeInt, IntVal: int64(v)}
	}
	t.IntVals = nil
	t.Vals = vals
	t.IsInt32 = false
}

func (t *ObjectTable) growIndex() {
	newCap := len(t.Index) << 1
	if newCap < 8 {
		newCap = 8
	}
	idx := make([]int32, newCap)
	mask := uint32(newCap - 1)
	for i, h := range t.Hashes {
		slot := h & mask
		for idx[slot] != 0 {
			slot = (slot + 1) & mask
		}
		idx[slot] = int32(i + 1)
	}
	t.Index = idx
	t.Mask = mask
}

func (t *ObjectTable) valAt(i int) Value {
	if t.IsInt32 {
		return Value{Type: TypeInt, IntVal: int64(t.IntVals[i])}
	}
	return t.Vals[i]
}

func (t *ObjectTable) Set(k string, v Value) {
	h := hashObjectKey(k)
	mask := t.Mask
	slot := h & mask
	for {
		idx := t.Index[slot]
		if idx == 0 {
			if (len(t.Keys)+1)*3 > len(t.Index)*2 {
				t.growIndex()
				mask = t.Mask
				slot = h & mask
				for t.Index[slot] != 0 {
					slot = (slot + 1) & mask
				}
			}
			t.Keys = append(t.Keys, k)
			t.Hashes = append(t.Hashes, h)
			if t.IsInt32 {
				if v.Type == TypeInt && int64(int32(v.IntVal)) == v.IntVal {
					t.IntVals = append(t.IntVals, int32(v.IntVal))
				} else {
					t.promoteToVals()
					t.Vals = append(t.Vals, v)
				}
			} else {
				t.Vals = append(t.Vals, v)
			}
			t.Index[slot] = int32(len(t.Keys))
			return
		}
		pos := idx - 1
		if t.Hashes[pos] == h && t.Keys[pos] == k {
			if t.IsInt32 {
				if v.Type == TypeInt && int64(int32(v.IntVal)) == v.IntVal {
					t.IntVals[pos] = int32(v.IntVal)
				} else {
					t.promoteToVals()
					t.Vals[pos] = v
				}
			} else {
				t.Vals[pos] = v
			}
			return
		}
		slot = (slot + 1) & mask
	}
}

func (t *ObjectTable) SetInt(k string, v int64) {
	h := hashObjectKey(k)
	mask := t.Mask
	slot := h & mask
	for {
		idx := t.Index[slot]
		if idx == 0 {
			if (len(t.Keys)+1)*3 > len(t.Index)*2 {
				t.growIndex()
				mask = t.Mask
				slot = h & mask
				for t.Index[slot] != 0 {
					slot = (slot + 1) & mask
				}
			}
			t.Keys = append(t.Keys, k)
			t.Hashes = append(t.Hashes, h)
			if t.IsInt32 {
				if int64(int32(v)) == v {
					t.IntVals = append(t.IntVals, int32(v))
				} else {
					t.promoteToVals()
					t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
				}
			} else {
				t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
			}
			t.Index[slot] = int32(len(t.Keys))
			return
		}
		pos := idx - 1
		if t.Hashes[pos] == h && t.Keys[pos] == k {
			if t.IsInt32 {
				if int64(int32(v)) == v {
					t.IntVals[pos] = int32(v)
				} else {
					t.promoteToVals()
					t.Vals[pos] = Value{Type: TypeInt, IntVal: v}
				}
			} else {
				t.Vals[pos] = Value{Type: TypeInt, IntVal: v}
			}
			return
		}
		slot = (slot + 1) & mask
	}
}

func (t *ObjectTable) AddUniqueInt32(k string, h uint32, v int32) {
	if (len(t.Keys)+1)*3 > len(t.Index)*2 {
		t.growIndex()
	}
	mask := t.Mask
	slot := h & mask
	for t.Index[slot] != 0 {
		slot = (slot + 1) & mask
	}
	t.Keys = append(t.Keys, k)
	t.Hashes = append(t.Hashes, h)
	if t.IsInt32 {
		t.IntVals = append(t.IntVals, v)
	} else {
		t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: int64(v)})
	}
	t.Index[slot] = int32(len(t.Keys))
}

func (t *ObjectTable) AddUniqueInt(k string, h uint32, v int64) {
	if (len(t.Keys)+1)*3 > len(t.Index)*2 {
		t.growIndex()
	}
	mask := t.Mask
	slot := h & mask
	for t.Index[slot] != 0 {
		slot = (slot + 1) & mask
	}
	t.Keys = append(t.Keys, k)
	t.Hashes = append(t.Hashes, h)
	if t.IsInt32 {
		if int64(int32(v)) == v {
			t.IntVals = append(t.IntVals, int32(v))
		} else {
			t.promoteToVals()
			t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
		}
	} else {
		t.Vals = append(t.Vals, Value{Type: TypeInt, IntVal: v})
	}
	t.Index[slot] = int32(len(t.Keys))
}

func (t *ObjectTable) Lookup(k string) (Value, bool) {
	if len(t.Keys) == 0 {
		return Value{}, false
	}
	h := hashObjectKey(k)
	mask := t.Mask
	index := t.Index
	hashes := t.Hashes
	keys := t.Keys
	slot := h & mask
	for {
		idx := index[slot]
		if idx == 0 {
			return Value{}, false
		}
		pos := idx - 1
		if hashes[pos] == h && keys[pos] == k {
			if t.IsInt32 {
				return Value{Type: TypeInt, IntVal: int64(t.IntVals[pos])}, true
			}
			return t.Vals[pos], true
		}
		slot = (slot + 1) & mask
	}
}

func ObjectTableSortedKeys(t *ObjectTable) []string {
	keys := make([]string, len(t.Keys))
	copy(keys, t.Keys)
	sort.Strings(keys)
	return keys
}

func (t *ObjectTable) AddUniqueVal(k string, h uint32, v Value) {
	if (len(t.Keys)+1)*3 > len(t.Index)*2 {
		t.growIndex()
	}
	mask := t.Mask
	slot := h & mask
	for t.Index[slot] != 0 {
		slot = (slot + 1) & mask
	}
	t.Keys = append(t.Keys, k)
	t.Hashes = append(t.Hashes, h)
	if t.IsInt32 {
		if v.Type == TypeInt && int64(int32(v.IntVal)) == v.IntVal {
			t.IntVals = append(t.IntVals, int32(v.IntVal))
		} else {
			t.promoteToVals()
			t.Vals = append(t.Vals, v)
		}
	} else {
		t.Vals = append(t.Vals, v)
	}
	t.Index[slot] = int32(len(t.Keys))
}

func (t *ObjectTable) ToMap() map[string]Value {
	out := make(map[string]Value, len(t.Keys))
	if t.IsInt32 {
		for i, k := range t.Keys {
			out[k] = Value{Type: TypeInt, IntVal: int64(t.IntVals[i])}
		}
	} else {
		for i, k := range t.Keys {
			out[k] = t.Vals[i]
		}
	}
	return out
}

func ObjectMap(m map[string]Value) Value {
	if m == nil {
		m = make(map[string]Value)
	}
	ptr := new(map[string]Value)
	*ptr = m
	return Value{Type: TypeObject, UnsafePtr: unsafe.Pointer(ptr)}
}

func AsObjectMap(v Value) map[string]Value {
	if v.Type == TypeObject && v.UnsafePtr != nil {
		return *(*map[string]Value)(v.UnsafePtr)
	}
	if v.Type == TypeObjectTable && v.UnsafePtr != nil {
		return (*ObjectTable)(v.UnsafePtr).ToMap()
	}
	if v.Type == TypeAny && v.UnsafePtr != nil {
		raw := v.PtrVal()
		switch m := raw.(type) {
		case map[string]Value:
			return m
		case map[string]any:
			out := make(map[string]Value, len(m))
			for k, x := range m {
				out[k] = AnyToValue(x)
			}
			return out
		case JSONObject:
			n := m.JSONLength()
			out := make(map[string]Value, n)
			for i := 0; i < n; i++ {
				k, x := m.JSONEntry(i)
				out[k] = AnyToValue(x)
			}
			return out
		}
	}
	if v.Type == TypeRecord || (v.Type >= TypeRecord0 && v.Type <= TypeRecordData) || v.Type == TypeRecord2Int32 {
		return RecordToMap(v)
	}
	return nil
}

func ObjectLookup(m Value, k string) (Value, bool) {
	if m.Type == TypeObjectTable && m.UnsafePtr != nil {
		t := (*ObjectTable)(m.UnsafePtr)
		if len(t.Keys) == 0 {
			return Value{}, false
		}
		h := hashObjectKey(k)
		mask := t.Mask
		index := t.Index
		hashes := t.Hashes
		keys := t.Keys
		slot := h & mask
		for {
			idx := index[slot]
			if idx == 0 {
				return Value{}, false
			}
			pos := idx - 1
			if hashes[pos] == h && keys[pos] == k {
				if t.IsInt32 {
					return Value{Type: TypeInt, IntVal: int64(t.IntVals[pos])}, true
				}
				return t.Vals[pos], true
			}
			slot = (slot + 1) & mask
		}
	}
	return objectLookupSlow(m, k)
}

//go:noinline
func objectLookupSlow(m Value, k string) (Value, bool) {
	if m.Type == TypeObject && m.UnsafePtr != nil {
		val, ok := (*(*map[string]Value)(m.UnsafePtr))[k]
		return val, ok
	}
	if obj, ok := ReadJSONObjectValue(m); ok {
		if raw, found := obj.Lookup(k); found {
			return AnyToValue(raw), true
		}
	}
	return Value{}, false
}

func ObjectSize(m Value) int64 {
	if m.Type == TypeObjectTable && m.UnsafePtr != nil {
		return int64(len((*ObjectTable)(m.UnsafePtr).Keys))
	}
	if m.Type == TypeObject && m.UnsafePtr != nil {
		return int64(len(*(*map[string]Value)(m.UnsafePtr)))
	}
	if obj, ok := ReadJSONObjectValue(m); ok {
		return int64(obj.Length())
	}
	return 0
}

func ObjectCopy(m Value) Value {
	if m.Type == TypeObjectTable && m.UnsafePtr != nil {
		src := (*ObjectTable)(m.UnsafePtr)
		return ObjectMap(src.ToMap())
	}
	src := AsObjectMap(m)
	dst := make(map[string]Value, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return ObjectMap(dst)
}

func ObjectUnion(m1 Value, m2 Value) Value {
	if m1.Type == TypeObjectTable && m2.Type == TypeObjectTable && m1.UnsafePtr != nil && m2.UnsafePtr != nil {
		a := (*ObjectTable)(m1.UnsafePtr)
		b := (*ObjectTable)(m2.UnsafePtr)
		na := len(a.Keys)
		nb := len(b.Keys)
		if na == 0 {
			return m2
		}
		if nb == 0 {
			return m1
		}
		total := na + nb
		idxCap := objectTableCap(total)
		index := make([]int32, idxCap)
		mask := uint32(idxCap - 1)
		keys := make([]string, na, total)
		copy(keys, a.Keys)
		hashes := make([]uint32, na, total)
		copy(hashes, a.Hashes)
		for i, h := range a.Hashes {
			slot := h & mask
			for index[slot] != 0 {
				slot = (slot + 1) & mask
			}
			index[slot] = int32(i + 1)
		}
		if a.IsInt32 && b.IsInt32 {
			intVals := make([]int32, na, total)
			copy(intVals, a.IntVals)
			bKeys := b.Keys
			bVals := b.IntVals
			for i, h := range b.Hashes {
				bk := bKeys[i]
				slot := h & mask
				for {
					idx := index[slot]
					if idx == 0 {
						pos := len(keys)
						keys = append(keys, bk)
						hashes = append(hashes, h)
						intVals = append(intVals, bVals[i])
						index[slot] = int32(pos + 1)
						break
					}
					if hashes[idx-1] == h && keys[idx-1] == bk {
						break
					}
					slot = (slot + 1) & mask
				}
			}
			return ObjectTableVal(&ObjectTable{
				Keys:    keys,
				Hashes:  hashes,
				IntVals: intVals,
				Index:   index,
				Mask:    mask,
				IsInt32: true,
			})
		}
		vals := make([]Value, na, total)
		if a.IsInt32 {
			for i, v := range a.IntVals {
				vals[i] = Value{Type: TypeInt, IntVal: int64(v)}
			}
		} else {
			copy(vals, a.Vals)
		}
		bKeys := b.Keys
		for i, h := range b.Hashes {
			bk := bKeys[i]
			slot := h & mask
			for {
				idx := index[slot]
				if idx == 0 {
					pos := len(keys)
					keys = append(keys, bk)
					hashes = append(hashes, h)
					vals = append(vals, b.valAt(i))
					index[slot] = int32(pos + 1)
					break
				}
				if hashes[idx-1] == h && keys[idx-1] == bk {
					break
				}
				slot = (slot + 1) & mask
			}
		}
		return ObjectTableVal(&ObjectTable{
			Keys:    keys,
			Hashes:  hashes,
			Vals:    vals,
			Index:   index,
			Mask:    mask,
			IsInt32: false,
		})
	}
	a := AsObjectMap(m1)
	b := AsObjectMap(m2)
	capHint := len(a) + len(b)
	dst := make(map[string]Value, capHint)
	for k, v := range b {
		dst[k] = v
	}
	for k, v := range a {
		dst[k] = v
	}
	return ObjectMap(dst)
}

func ObjectSortedKeys(m map[string]Value) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// JSONObject is an immutable, compact JSON object supplied by the parser.
// Accessors borrow it; APIs needing a mutable foreign map materialise their own
// container. The object and every string it contains own their storage.
type JSONObject interface {
	JSONLookup(string) (any, bool)
	JSONLength() int
	JSONEntry(int) (string, any)
}

type JSONObjectView struct {
	raw     map[string]any
	boxed   map[string]Value
	compact JSONObject
}

func ReadJSONObject(raw any) (JSONObjectView, bool) {
	switch value := raw.(type) {
	case map[string]any:
		return JSONObjectView{raw: value}, true
	case map[string]Value:
		return JSONObjectView{boxed: value}, true
	case JSONObject:
		return JSONObjectView{compact: value}, true
	case Value:
		return ReadJSONObjectValue(value)
	}
	return JSONObjectView{}, false
}

// Value-level FFI callers avoid allocating an interface box for a Value merely
// to unwrap its TypeAny payload again.
func ReadJSONObjectValue(value Value) (JSONObjectView, bool) {
	if value.Type == TypeObject && value.UnsafePtr != nil {
		return JSONObjectView{boxed: *(*map[string]Value)(value.UnsafePtr)}, true
	}
	if value.Type == TypeObjectTable && value.UnsafePtr != nil {
		return JSONObjectView{boxed: AsObjectMap(value)}, true
	}
	if value.Type == TypeAny && value.UnsafePtr != nil {
		return ReadJSONObject(value.PtrVal())
	}
	if value.Type == TypeRecord || (value.Type >= TypeRecord0 && value.Type <= TypeRecordData) || value.Type == TypeRecord2Int32 {
		return JSONObjectView{boxed: RecordToMap(value)}, true
	}
	return JSONObjectView{}, false
}

func (object JSONObjectView) Lookup(key string) (any, bool) {
	if object.compact != nil {
		return object.compact.JSONLookup(key)
	}
	if object.boxed != nil {
		v, ok := object.boxed[key]
		return v, ok
	}
	v, ok := object.raw[key]
	return v, ok
}

func (object JSONObjectView) Length() int {
	if object.compact != nil {
		return object.compact.JSONLength()
	}
	return len(object.raw) + len(object.boxed)
}

func (object JSONObjectView) Each(visit func(string, any)) {
	if object.compact != nil {
		for i := 0; i < object.compact.JSONLength(); i++ {
			key, value := object.compact.JSONEntry(i)
			visit(key, value)
		}
		return
	}
	for key, value := range object.raw {
		visit(key, value)
	}
	for key, value := range object.boxed {
		visit(key, value)
	}
}

func (object JSONObjectView) Keys() []string {
	keys := make([]string, 0, object.Length())
	object.Each(func(key string, _ any) { keys = append(keys, key) })
	return keys
}

func UnboxObject(v Value) map[string]any {
	if v.Type == TypeAny {
		val := v.PtrVal()
		if m, ok := val.(map[string]any); ok {
			return m
		}
		if object, ok := val.(JSONObject); ok {
			result := make(map[string]any, object.JSONLength())
			for i := 0; i < object.JSONLength(); i++ {
				key, value := object.JSONEntry(i)
				result[key] = value
			}
			return result
		}
	}
	m := RecordToMap(v)
	res := make(map[string]any, len(m))
	for k, v2 := range m {
		res[k] = v2
	}
	return res
}
