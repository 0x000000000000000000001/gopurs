package gopurs_runtime

import "unsafe"

func RecordUpdate1(orig Value, k1 string, v1 Value) Value {
	switch orig.Type {
	case TypeRecord1:
		src := (*RecordData1)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord1, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordDict2(src.K0, k1, src.V0, v1)
	case TypeRecord2, TypeRecord2Int32:
		shape, f0, f1 := RecordFields2(orig)
		if shape.K0 == k1 {
			if f0 == v1 {
				return orig
			}
			f0 = v1
		} else if shape.K1 == k1 {
			if f1 == v1 {
				return orig
			}
			f1 = v1
		} else {
			return RecordDict3(shape.K0, shape.K1, k1, f0, f1, v1)
		}
		return RecordShape2(shape, f0, f1)
	case TypeRecord3:
		src := (*RecordData3)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K1 == k1 {
			if src.V1 == v1 {
				return orig
			}
			out := *src
			out.V1 = v1
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K2 == k1 {
			if src.V2 == v1 {
				return orig
			}
			out := *src
			out.V2 = v1
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordDict4(src.K0, src.K1, src.K2, k1, src.V0, src.V1, src.V2, v1)
	case TypeRecord4:
		src := (*RecordData4)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K1 == k1 {
			if src.V1 == v1 {
				return orig
			}
			out := *src
			out.V1 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K2 == k1 {
			if src.V2 == v1 {
				return orig
			}
			out := *src
			out.V2 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K3 == k1 {
			if src.V3 == v1 {
				return orig
			}
			out := *src
			out.V3 = v1
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordDict5(src.K0, src.K1, src.K2, src.K3, k1, src.V0, src.V1, src.V2, src.V3, v1)
	case TypeRecord5:
		src := (*RecordData5)(orig.UnsafePtr)
		if src.K0 == k1 {
			if src.V0 == v1 {
				return orig
			}
			out := *src
			out.V0 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K1 == k1 {
			if src.V1 == v1 {
				return orig
			}
			out := *src
			out.V1 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K2 == k1 {
			if src.V2 == v1 {
				return orig
			}
			out := *src
			out.V2 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K3 == k1 {
			if src.V3 == v1 {
				return orig
			}
			out := *src
			out.V3 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		} else if src.K4 == k1 {
			if src.V4 == v1 {
				return orig
			}
			out := *src
			out.V4 = v1
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&out)}
		}
		return RecordSet(orig, k1, v1)
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		idx := -1
		for j, rk := range r.Keys {
			if rk == k1 {
				idx = j
				break
			}
		}
		if idx < 0 {
			return RecordSet(orig, k1, v1)
		}
		if r.Vals[idx] == v1 {
			return orig
		}
		switch len(r.Vals) {
		case 6:
			box := new(recordDataInline6)
			copy(box.buf[:], r.Vals)
			box.buf[idx] = v1
			box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
		case 7:
			box := new(recordDataInline7)
			copy(box.buf[:], r.Vals)
			box.buf[idx] = v1
			box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
		case 8:
			box := new(recordDataInline8)
			copy(box.buf[:], r.Vals)
			box.buf[idx] = v1
			box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
		default:
			newVals := make([]Value, len(r.Vals))
			copy(newVals, r.Vals)
			newVals[idx] = v1
			newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
		}
	}
	return RecordSet(orig, k1, v1)
}

func RecordUpdate2(orig Value, k1 string, v1 Value, k2 string, v2 Value) Value {
	switch orig.Type {
	case TypeRecord2, TypeRecord2Int32:
		shape, f0, f1 := RecordFields2(orig)
		m1, m2 := true, true
		if shape.K0 == k1 {
			f0 = v1
		} else if shape.K1 == k1 {
			f1 = v1
		} else {
			m1 = false
		}
		if shape.K0 == k2 {
			f0 = v2
		} else if shape.K1 == k2 {
			f1 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return RecordShape2(shape, f0, f1)
		}
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		m1, m2 := true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		m1, m2 := true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		m1, m2 := true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else if clone.K4 == k1 {
			clone.V4 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else if clone.K4 == k2 {
			clone.V4 = v2
		} else {
			m2 = false
		}
		if m1 && m2 {
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		idx1, idx2 := -1, -1
		for j, rk := range r.Keys {
			if rk == k1 {
				idx1 = j
			}
			if rk == k2 {
				idx2 = j
			}
		}
		if idx1 >= 0 && idx2 >= 0 {
			switch len(r.Vals) {
			case 6:
				box := new(recordDataInline6)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 7:
				box := new(recordDataInline7)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 8:
				box := new(recordDataInline8)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			default:
				newVals := make([]Value, len(r.Vals))
				copy(newVals, r.Vals)
				newVals[idx1] = v1
				newVals[idx2] = v2
				newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
			}
		}
	}
	return RecordSetDict(orig, []string{k1, k2}, []Value{v1, v2})
}

func RecordUpdateShape1(orig Value, shape *RecordShape, idx int, k1 string, v1 Value) Value {
	if orig.Type == TypeRecordData && orig.UnsafePtr != nil {
		r := (*RecordData)(orig.UnsafePtr)
		if r.Shape == shape && uint(idx) < uint(len(r.Vals)) {
			if r.Vals[idx] == v1 {
				return orig
			}
			switch len(r.Vals) {
			case 6:
				box := new(recordDataInline6)
				copy(box.buf[:], r.Vals)
				box.buf[idx] = v1
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 7:
				box := new(recordDataInline7)
				copy(box.buf[:], r.Vals)
				box.buf[idx] = v1
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 8:
				box := new(recordDataInline8)
				copy(box.buf[:], r.Vals)
				box.buf[idx] = v1
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			default:
				newVals := make([]Value, len(r.Vals))
				copy(newVals, r.Vals)
				newVals[idx] = v1
				newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
			}
		}
	}
	return RecordUpdate1(orig, k1, v1)
}

func RecordUpdateShape2(orig Value, shape *RecordShape, idx1 int, k1 string, v1 Value, idx2 int, k2 string, v2 Value) Value {
	if orig.Type == TypeRecordData && orig.UnsafePtr != nil {
		r := (*RecordData)(orig.UnsafePtr)
		if r.Shape == shape && uint(idx1) < uint(len(r.Vals)) && uint(idx2) < uint(len(r.Vals)) {
			switch len(r.Vals) {
			case 6:
				box := new(recordDataInline6)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 7:
				box := new(recordDataInline7)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			case 8:
				box := new(recordDataInline8)
				copy(box.buf[:], r.Vals)
				box.buf[idx1] = v1
				box.buf[idx2] = v2
				box.d = RecordData{Keys: r.Keys, Vals: box.buf[:], Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&box.d)}
			default:
				newVals := make([]Value, len(r.Vals))
				copy(newVals, r.Vals)
				newVals[idx1] = v1
				newVals[idx2] = v2
				newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
				return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
			}
		}
	}
	return RecordUpdate2(orig, k1, v1, k2, v2)
}

func RecordUpdate3(orig Value, k1 string, v1 Value, k2 string, v2 Value, k3 string, v3 Value) Value {
	switch orig.Type {
	case TypeRecord3:
		clone := *(*RecordData3)(orig.UnsafePtr)
		m1, m2, m3 := true, true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else {
			m2 = false
		}
		if clone.K0 == k3 {
			clone.V0 = v3
		} else if clone.K1 == k3 {
			clone.V1 = v3
		} else if clone.K2 == k3 {
			clone.V2 = v3
		} else {
			m3 = false
		}
		if m1 && m2 && m3 {
			return Value{Type: TypeRecord3, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord4:
		clone := *(*RecordData4)(orig.UnsafePtr)
		m1, m2, m3 := true, true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else {
			m2 = false
		}
		if clone.K0 == k3 {
			clone.V0 = v3
		} else if clone.K1 == k3 {
			clone.V1 = v3
		} else if clone.K2 == k3 {
			clone.V2 = v3
		} else if clone.K3 == k3 {
			clone.V3 = v3
		} else {
			m3 = false
		}
		if m1 && m2 && m3 {
			return Value{Type: TypeRecord4, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecord5:
		clone := *(*RecordData5)(orig.UnsafePtr)
		m1, m2, m3 := true, true, true
		if clone.K0 == k1 {
			clone.V0 = v1
		} else if clone.K1 == k1 {
			clone.V1 = v1
		} else if clone.K2 == k1 {
			clone.V2 = v1
		} else if clone.K3 == k1 {
			clone.V3 = v1
		} else if clone.K4 == k1 {
			clone.V4 = v1
		} else {
			m1 = false
		}
		if clone.K0 == k2 {
			clone.V0 = v2
		} else if clone.K1 == k2 {
			clone.V1 = v2
		} else if clone.K2 == k2 {
			clone.V2 = v2
		} else if clone.K3 == k2 {
			clone.V3 = v2
		} else if clone.K4 == k2 {
			clone.V4 = v2
		} else {
			m2 = false
		}
		if clone.K0 == k3 {
			clone.V0 = v3
		} else if clone.K1 == k3 {
			clone.V1 = v3
		} else if clone.K2 == k3 {
			clone.V2 = v3
		} else if clone.K3 == k3 {
			clone.V3 = v3
		} else if clone.K4 == k3 {
			clone.V4 = v3
		} else {
			m3 = false
		}
		if m1 && m2 && m3 {
			return Value{Type: TypeRecord5, UnsafePtr: unsafe.Pointer(&clone)}
		}
	case TypeRecordData:
		r := (*RecordData)(orig.UnsafePtr)
		newVals := make([]Value, len(r.Vals))
		copy(newVals, r.Vals)
		m1, m2, m3 := false, false, false
		for j, rk := range r.Keys {
			if rk == k1 {
				newVals[j] = v1
				m1 = true
			}
			if rk == k2 {
				newVals[j] = v2
				m2 = true
			}
			if rk == k3 {
				newVals[j] = v3
				m3 = true
			}
		}
		if m1 && m2 && m3 {
			newR := RecordData{Keys: r.Keys, Vals: newVals, Shape: r.Shape}
			return Value{Type: TypeRecordData, UnsafePtr: unsafe.Pointer(&newR)}
		}
	}
	return RecordSetDict(orig, []string{k1, k2, k3}, []Value{v1, v2, v3})
}

func RecordUpdate(orig Value, updates map[string]Value) Value {
	keys := make([]string, 0, len(updates))
	vals := make([]Value, 0, len(updates))
	for k, v := range updates {
		keys = append(keys, k)
		vals = append(vals, v)
	}
	return RecordUpdateDict(orig, keys, vals)
}
