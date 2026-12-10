package gopurs_runtime

import "unsafe"

func Record(m map[string]Value) Value {
	ptr := new(map[string]Value)
	*ptr = m
	return Value{Type: TypeRecord, UnsafePtr: unsafe.Pointer(ptr)}
}

func RecordGet(obj Value, key string) Value {
	if obj.Type == 0 {
		panic("Attempt to read property '" + key + "' on uninitialized value")
	}
	if obj.Type == TypeAny {
		v := obj.PtrVal()
		if m, ok := v.(map[string]any); ok {
			return Box(m[key])
		}
		if m, ok := v.(map[string]Value); ok {
			return m[key]
		}
		if object, ok := v.(JSONObject); ok {
			value, _ := object.JSONLookup(key)
			return Box(value)
		}
	}
	switch obj.Type {
	case TypeRecord:
		return (*(*map[string]Value)(obj.UnsafePtr))[key]
	case TypeRecord1:
		r := (*RecordData1)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
	case TypeRecord2, TypeRecord2Int32:
		keys, v0, v1 := RecordFields2(obj)
		if keys.K0 == key {
			return v0
		}
		if keys.K1 == key {
			return v1
		}
	case TypeRecord3:
		r := (*RecordData3)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
		if r.K1 == key {
			return r.V1
		}
		if r.K2 == key {
			return r.V2
		}
	case TypeRecord4:
		r := (*RecordData4)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
		if r.K1 == key {
			return r.V1
		}
		if r.K2 == key {
			return r.V2
		}
		if r.K3 == key {
			return r.V3
		}
	case TypeRecord5:
		r := (*RecordData5)(obj.UnsafePtr)
		if r.K0 == key {
			return r.V0
		}
		if r.K1 == key {
			return r.V1
		}
		if r.K2 == key {
			return r.V2
		}
		if r.K3 == key {
			return r.V3
		}
		if r.K4 == key {
			return r.V4
		}
	case TypeRecordData:
		r := (*RecordData)(obj.UnsafePtr)
		for i, k := range r.Keys {
			if k == key {
				return r.Vals[i]
			}
		}
	case TypeConstructor:
		slotIdx := uint64(obj.IntVal) & 2047
		if slot := structGetterFast[slotIdx].Load(); slot != nil && slot.tag == obj.IntVal {
			if slot.fn != nil {
				return slot.fn(obj.UnsafePtr, key)
			}
			return readValueDictField(obj.UnsafePtr, slot.name, slot.fields, key)
		}
		if getter, ok := StructGetters[obj.IntVal]; ok {
			structGetterFast[slotIdx].Store(&structGetterSlot{tag: obj.IntVal, fn: getter})
			return getter(obj.UnsafePtr, key)
		}
		if meta, ok := StructValueDicts[obj.IntVal]; ok {
			structGetterFast[slotIdx].Store(&structGetterSlot{tag: obj.IntVal, name: meta.name, fields: meta.fields})
			return readValueDictField(obj.UnsafePtr, meta.name, meta.fields, key)
		}
	}
	strVal := ""
	if obj.Type == TypeString && obj.UnsafePtr != nil {
		strVal = StrValue(obj)
	}
	panic("Key '" + key + "' not found in record. Object type: " + rtItoa(int64(obj.Type)) + ", String value: '" + strVal + "'\n")
}

// RecordSet inserts or replaces a field without modifying the original record.
// Unlike RecordUpdateDict, it supports extending compact records with new keys.
func RecordSet(orig Value, key string, value Value) Value {
	switch orig.Type {
	case TypeRecord0:
		return RecordDict1(key, value)
	case TypeRecord1:
		r := (*RecordData1)(orig.UnsafePtr)
		if key == r.K0 {
			return RecordShape1(r.RecordKeys1, value)
		}
		return RecordDict2(r.K0, key, r.V0, value)
	case TypeRecord2, TypeRecord2Int32:
		keys, v0, v1 := RecordFields2(orig)
		switch key {
		case keys.K0:
			return RecordShape2(keys, value, v1)
		case keys.K1:
			return RecordShape2(keys, v0, value)
		}
		return RecordDict3(keys.K0, keys.K1, key, v0, v1, value)
	case TypeRecord3:
		r := (*RecordData3)(orig.UnsafePtr)
		switch key {
		case r.K0:
			return RecordShape3(r.RecordKeys3, value, r.V1, r.V2)
		case r.K1:
			return RecordShape3(r.RecordKeys3, r.V0, value, r.V2)
		case r.K2:
			return RecordShape3(r.RecordKeys3, r.V0, r.V1, value)
		}
		return RecordDict4(r.K0, r.K1, r.K2, key, r.V0, r.V1, r.V2, value)
	case TypeRecord4:
		r := (*RecordData4)(orig.UnsafePtr)
		switch key {
		case r.K0:
			return RecordShape4(r.RecordKeys4, value, r.V1, r.V2, r.V3)
		case r.K1:
			return RecordShape4(r.RecordKeys4, r.V0, value, r.V2, r.V3)
		case r.K2:
			return RecordShape4(r.RecordKeys4, r.V0, r.V1, value, r.V3)
		case r.K3:
			return RecordShape4(r.RecordKeys4, r.V0, r.V1, r.V2, value)
		}
		return RecordDict5(r.K0, r.K1, r.K2, r.K3, key, r.V0, r.V1, r.V2, r.V3, value)
	case TypeRecord5:
		r := (*RecordData5)(orig.UnsafePtr)
		switch key {
		case r.K0:
			return RecordShape5(r.RecordKeys5, value, r.V1, r.V2, r.V3, r.V4)
		case r.K1:
			return RecordShape5(r.RecordKeys5, r.V0, value, r.V2, r.V3, r.V4)
		case r.K2:
			return RecordShape5(r.RecordKeys5, r.V0, r.V1, value, r.V3, r.V4)
		case r.K3:
			return RecordShape5(r.RecordKeys5, r.V0, r.V1, r.V2, value, r.V4)
		case r.K4:
			return RecordShape5(r.RecordKeys5, r.V0, r.V1, r.V2, r.V3, value)
		}
		return RecordDict([]string{r.K0, r.K1, r.K2, r.K3, r.K4, key}, []Value{r.V0, r.V1, r.V2, r.V3, r.V4, value})
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		for i, field := range r.Keys {
			if field == key {
				vals := append([]Value(nil), r.Vals...)
				vals[i] = value
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&RecordData{Keys: r.Keys, Vals: vals, Shape: r.Shape})}
			}
		}
		keys := make([]string, len(r.Keys)+1)
		copy(keys, r.Keys)
		keys[len(r.Keys)] = key
		vals := make([]Value, len(r.Vals)+1)
		copy(vals, r.Vals)
		vals[len(r.Vals)] = value
		return RecordDict(keys, vals)
	case TypeRecord:
		return recordMapSet(*(*map[string]Value)(orig.UnsafePtr), key, value)
	case TypeAny:
		switch m := orig.PtrVal().(type) {
		case map[string]Value:
			return recordMapSet(m, key, value)
		case map[string]any:
			result := make(map[string]Value, len(m)+1)
			for k, v := range m {
				result[k] = Box(v)
			}
			result[key] = value
			return Record(result)
		}
	}
	return recordMapSet(RecordToMap(orig), key, value)
}

func recordMapSet(orig map[string]Value, key string, value Value) Value {
	result := make(map[string]Value, len(orig)+1)
	for k, v := range orig {
		result[k] = v
	}
	result[key] = value
	return Record(result)
}

func RecordUpdateDict(orig Value, keys []string, vals []Value) Value {
	switch orig.Type {
	case TypeRecord1:
		clone := *(*RecordData1)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			}
		}
		return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecord2, TypeRecord2Int32:
		shape, v0, v1 := RecordFields2(orig)
		for i, k := range keys {
			if shape.K0 == k {
				v0 = vals[i]
			} else if shape.K1 == k {
				v1 = vals[i]
			}
		}
		return RecordShape2(shape, v0, v1)
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			}
		}
		return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			}
		}
		return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			} else if clone.K4 == k {
				clone.V4 = vals[i]
			}
		}
		return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		newVals := make([]Value, len(r.Vals))
		copy(newVals, r.Vals)
		for i, k := range keys {
			for j, rk := range r.Keys {
				if rk == k {
					newVals[j] = vals[i]
					break
				}
			}
		}
		newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
		return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
	}
	m := RecordToMap(orig)
	for i, k := range keys {
		m[k] = vals[i]
	}
	return Record(m)
}

// RecordSetDict applies BackendSyntax.Update (including Record.Unsafe.unsafeSet),
// updating existing fields on compact shapes in-place or extending when new keys appear.
func RecordSetDict(orig Value, keys []string, vals []Value) Value {
	switch orig.Type {
	case TypeRecord1:
		clone := *(*RecordData1)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord2, TypeRecord2Int32:
		shape, v0, v1 := RecordFields2(orig)
		allFound := true
		for i, k := range keys {
			if shape.K0 == k {
				v0 = vals[i]
			} else if shape.K1 == k {
				v1 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return RecordShape2(shape, v0, v1)
		}
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		allFound := true
		for i, k := range keys {
			if clone.K0 == k {
				clone.V0 = vals[i]
			} else if clone.K1 == k {
				clone.V1 = vals[i]
			} else if clone.K2 == k {
				clone.V2 = vals[i]
			} else if clone.K3 == k {
				clone.V3 = vals[i]
			} else if clone.K4 == k {
				clone.V4 = vals[i]
			} else {
				allFound = false
				break
			}
		}
		if allFound {
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		newVals := make([]Value, len(r.Vals))
		copy(newVals, r.Vals)
		allFound := true
		for i, k := range keys {
			found := false
			for j, rk := range r.Keys {
				if rk == k {
					newVals[j] = vals[i]
					found = true
					break
				}
			}
			if !found {
				allFound = false
				break
			}
		}
		if allFound {
			newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
		}
	}
	cur := orig
	for i, k := range keys {
		cur = RecordSet(cur, k, vals[i])
	}
	return cur
}
