package gopurs_runtime

import (
	"math/bits"
	"unsafe"
)

func OrdMapMemberInt(k int64, m Value) bool {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.intIntDense != nil {
			_, ok := om.intIntDense.lookup(k)
			return ok
		}
		if om.intIntOA != nil {
			_, ok := om.intIntOA.lookup(k)
			return ok
		}
		if om.typedOA != nil {
			return om.typedOA.memberInt(k)
		}
	}
	_, ok := OrdMapLookupInt(k, m)
	return ok
}

func (m *ordStrOAMap) lookupKey(k string) (string, bool) {
	entries := m.entries
	if m.slots == nil {
		for i := range entries {
			if entries[i].hash != 0 && entries[i].key == k {
				return entries[i].key, true
			}
		}
		return "", false
	}
	n := len(k)
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h := ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return "", false
			}
			if (sl & 0xffffffff00000000) == htag {
				ek := entries[uint32(sl)-1].key
				if ordStrEq4to8(ek, kb) {
					return ek, true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return "", false
		}
		if (sl & 0xffffffff00000000) == htag {
			ek := entries[uint32(sl)-1].key
			if ek == k {
				return ek, true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) has(k string) bool {
	entries := m.entries
	if m.slots == nil {
		for i := range entries {
			if entries[i].hash != 0 && entries[i].key == k {
				return true
			}
		}
		return false
	}
	n := len(k)
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h := ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return false
			}
			if (sl & 0xffffffff00000000) == htag {
				if ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					return true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return false
		}
		if (sl & 0xffffffff00000000) == htag {
			if entries[uint32(sl)-1].key == k {
				return true
			}
		}
		idx = (idx + 1) & mask
	}
}

func OrdMapMemberStr(k string, m Value) bool {
	if m.Type == TypeOrdMapStrTree {
		_, ok := ordStrTreeLookup((*ordStrTreeNode)(m.UnsafePtr), k)
		return ok
	}
	if m.Type == TypeOrdMapTinyStrInt {
		_, ok := ordStrTinyIntLookup(m, k)
		return ok
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.strShort != nil {
			return om.strShort.has(k)
		}
		if om.strOA != nil {
			return om.strOA.has(k)
		}
		if om.typedOA != nil {
			return om.typedOA.memberStr(k)
		}
	}
	return ordMapMemberStrSlow(k, m)
}

//go:noinline
func ordMapMemberStrSlow(k string, m Value) bool {
	_, ok := OrdMapLookupStr(k, m)
	return ok
}

func OrdMapMemberStr2Key(a, b string, m Value) (string, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if ss := om.strShort; ss != nil {
			la, lb := len(a), len(b)
			n := la + lb
			if n > 7 {
				return "", false
			}
			var pk uint64
			var sh uint
			for i := 0; i < la; i++ {
				pk |= uint64(a[i]) << sh
				sh += 8
			}
			for i := 0; i < lb; i++ {
				pk |= uint64(b[i]) << sh
				sh += 8
			}
			pk |= uint64(n+1) << 56
			return ss.lookupPacked(pk)
		}
		if oa := om.strOA; oa != nil {
			la, lb := len(a), len(b)
			n := la + lb
			if n >= 4 && n <= 8 && oa.slots != nil {
				var buf [8]byte
				p := 0
				for i := 0; i < la; i++ {
					buf[p] = a[i]
					p++
				}
				for i := 0; i < lb; i++ {
					buf[p] = b[i]
					p++
				}
				bs := buf[:n]
				h := ordStrHash32_4to8(bs)
				htag := uint64(h) << 32
				slots := oa.slots
				mask := oa.mask
				entries := oa.entries
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						return "", false
					}
					if (sl & 0xffffffff00000000) == htag {
						k := entries[uint32(sl)-1].key
						if ordStrEq4to8(k, bs) {
							return k, true
						}
					}
					idx = (idx + 1) & mask
				}
			}
			if n <= 64 {
				if n == 0 {
					return oa.lookupKey("")
				}
				var buf [64]byte
				p := copy(buf[:], a)
				copy(buf[p:], b)
				return oa.lookupKey(unsafe.String(&buf[0], n))
			}
		}
	}
	return ordMapMemberStr2KeySlow(a, b, m)
}

//go:noinline
func ordMapMemberStr2KeySlow(a, b string, m Value) (string, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return "", false
	}
	s := ConcatString(a, b)
	if OrdMapMemberStr(s, m) {
		return s, true
	}
	return "", false
}

func OrdMapMemberStr3Key(a, b, c string, m Value) (string, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if ss := om.strShort; ss != nil {
			la, lb, lc := len(a), len(b), len(c)
			n := la + lb + lc
			if n > 7 {
				return "", false
			}
			var pk uint64
			switch la {
			case 0:
			case 1:
				pk = uint64(a[0])
			case 2:
				pk = uint64(a[0]) | uint64(a[1])<<8
			case 3:
				pk = uint64(a[0]) | uint64(a[1])<<8 | uint64(a[2])<<16
			default:
				pk = packStr7Raw(a)
			}
			sh := uint(la) * 8
			if lb == 1 {
				pk |= uint64(b[0]) << sh
				sh += 8
			} else if lb > 0 {
				pk |= packStr7Raw(b) << sh
				sh += uint(lb) * 8
			}
			switch lc {
			case 0:
			case 1:
				pk |= uint64(c[0]) << sh
			case 2:
				pk |= (uint64(c[0]) | uint64(c[1])<<8) << sh
			case 3:
				pk |= (uint64(c[0]) | uint64(c[1])<<8 | uint64(c[2])<<16) << sh
			default:
				pk |= packStr7Raw(c) << sh
			}
			pk |= uint64(n+1) << 56
			if ss.pkeys != nil {
				pkeys := ss.pkeys
				mask := ss.mask
				idx := (pk * 0x9e3779b97f4a7c15) >> ss.shift
				for {
					p := pkeys[idx]
					if p == pk {
						if ss.sidx != nil {
							return ss.skeys[ss.sidx[idx]], true
						}
						return ss.skeys[idx], true
					}
					if p == 0 {
						return "", false
					}
					idx = (idx + 1) & mask
				}
			}
			return ss.lookupPacked(pk)
		}
		if oa := om.strOA; oa != nil {
			return ordMapMemberStr3KeyOA(a, b, c, oa)
		}
	}
	return ordMapMemberStr3KeySlow(a, b, c, m)
}

//go:noinline
func ordMapMemberStr3KeyOA(a, b, c string, oa *ordStrOAMap) (string, bool) {
	la, lb, lc := len(a), len(b), len(c)
	n := la + lb + lc
	if n >= 4 && n <= 8 && oa.slots != nil {
		var buf [8]byte
		p := 0
		for i := 0; i < la; i++ {
			buf[p] = a[i]
			p++
		}
		for i := 0; i < lb; i++ {
			buf[p] = b[i]
			p++
		}
		for i := 0; i < lc; i++ {
			buf[p] = c[i]
			p++
		}
		bs := buf[:n]
		h := ordStrHash32_4to8(bs)
		htag := uint64(h) << 32
		slots := oa.slots
		mask := oa.mask
		entries := oa.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return "", false
			}
			if (sl & 0xffffffff00000000) == htag {
				k := entries[uint32(sl)-1].key
				if ordStrEq4to8(k, bs) {
					return k, true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	if n <= 64 {
		if n == 0 {
			return oa.lookupKey("")
		}
		var buf [64]byte
		p := copy(buf[:], a)
		p += copy(buf[p:], b)
		copy(buf[p:], c)
		return oa.lookupKey(unsafe.String(&buf[0], n))
	}
	s := ConcatString3(a, b, c)
	if oa.has(s) {
		return s, true
	}
	return "", false
}

//go:noinline
func ordMapMemberStr3KeySlow(a, b, c string, m Value) (string, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return "", false
	}
	s := ConcatString3(a, b, c)
	if OrdMapMemberStr(s, m) {
		return s, true
	}
	return "", false
}

func OrdMapMemberNum(k float64, m Value) bool {
	_, ok := OrdMapLookupNum(k, m)
	return ok
}

func OrdMapFilterKeys(m Value, pred func(Value) bool) Value {
	return OrdMapFilterWithKey(m, func(k, _ Value) bool { return pred(k) })
}

func OrdMapFindMin(m Value) (Value, Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return Value{}, Value{}, false
			}
			s := &om.intOA.slots[idx[0]]
			return Int(s.key), s.val, true
		}
	}
	if om.tupleIIOA != nil {
		if om.tx != 0 {
			om.promoteTupleIIOAToBTree()
		} else {
			k0, k1, origKey, val, ok := om.tupleIIOA.findMinEntry()
			if !ok {
				return Value{}, Value{}, false
			}
			return ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, om.boxTupleII), val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[0]
		}
		return Int(n.keys[0]), n.vals[0], true
	}
	if om.tupleIIRoot != nil {
		n := om.tupleIIRoot
		for !n.leaf {
			n = n.children[0]
		}
		return ordTupleIIKeyVal(n.origKeys[0], n.keys[0], om.boxTupleII), n.vals[0], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				if w != 0 {
					return Int(om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w))), Value{}, true
				}
			}
			return Value{}, Value{}, false
		}
		if len(om.intFlat.keys) == 0 {
			return Value{}, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[0]
		}
		return Int(om.intFlat.keys[0]), v, true
	}
	if om.valRoot != nil {
		n := om.valRoot
		for !n.leaf {
			n = n.children[0]
		}
		return n.items[0].Key, n.items[0].Val, true
	}
	if om.strOA != nil {
		idx := om.strOA.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		e := &om.strOA.entries[idx[0]]
		return Str(e.key), e.val, true
	}
	if om.tupleIS != nil {
		idx := om.tupleIS.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		ei := idx[0]
		return om.tupleIS.origKeys[ei], om.tupleIS.vals[ei], true
	}
	return Value{}, Value{}, false
}

func OrdMapFindMax(m Value) (Value, Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return Value{}, Value{}, false
			}
			s := &om.intOA.slots[idx[len(idx)-1]]
			return Int(s.key), s.val, true
		}
	}
	if om.tupleIIOA != nil {
		if om.tx != 0 {
			om.promoteTupleIIOAToBTree()
		} else {
			k0, k1, origKey, val, ok := om.tupleIIOA.findMaxEntry()
			if !ok {
				return Value{}, Value{}, false
			}
			return ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, om.boxTupleII), val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return Int(n.keys[last]), n.vals[last], true
	}
	if om.tupleIIRoot != nil {
		n := om.tupleIIRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return ordTupleIIKeyVal(n.origKeys[last], n.keys[last], om.boxTupleII), n.vals[last], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi := len(om.intFlat.bits) - 1; wi >= 0; wi-- {
				if w := om.intFlat.bits[wi]; w != 0 {
					pos := 63 - bits.LeadingZeros64(w)
					return Int(om.intFlat.base + int64(wi<<6) + int64(pos)), Value{}, true
				}
			}
			return Value{}, Value{}, false
		}
		last := len(om.intFlat.keys) - 1
		if last < 0 {
			return Value{}, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[last]
		}
		return Int(om.intFlat.keys[last]), v, true
	}
	if om.valRoot != nil {
		n := om.valRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return n.items[last].Key, n.items[last].Val, true
	}
	if om.strOA != nil {
		idx := om.strOA.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		e := &om.strOA.entries[idx[len(idx)-1]]
		return Str(e.key), e.val, true
	}
	if om.tupleIS != nil {
		idx := om.tupleIS.ensureSorted()
		if len(idx) == 0 {
			return Value{}, Value{}, false
		}
		ei := idx[len(idx)-1]
		return om.tupleIS.origKeys[ei], om.tupleIS.vals[ei], true
	}
	return Value{}, Value{}, false
}

func OrdMapFindMinInt(m Value) (int64, Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.intIntDense != nil {
			k, v, ok := om.intIntDense.findMin()
			if !ok {
				return 0, Value{}, false
			}
			return k, Int(v), true
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return 0, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return 0, Value{}, false
			}
			s := &om.intOA.slots[idx[0]]
			return s.key, s.val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[0]
		}
		return n.keys[0], n.vals[0], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi, w := range om.intFlat.bits {
				if w != 0 {
					return om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w)), Value{}, true
				}
			}
			return 0, Value{}, false
		}
		if len(om.intFlat.keys) == 0 {
			return 0, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[0]
		}
		return om.intFlat.keys[0], v, true
	}
	k, v, ok := OrdMapFindMin(m)
	return k.IntVal, v, ok
}

func OrdMapFindMaxInt(m Value) (int64, Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.intIntDense != nil {
			k, v, ok := om.intIntDense.findMax()
			if !ok {
				return 0, Value{}, false
			}
			return k, Int(v), true
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return 0, Value{}, false
	}
	if om.intOA != nil {
		if om.tx != 0 {
			om.promoteIntOAToBTree()
		} else {
			idx := om.intOA.ensureSorted()
			if len(idx) == 0 {
				return 0, Value{}, false
			}
			s := &om.intOA.slots[idx[len(idx)-1]]
			return s.key, s.val, true
		}
	}
	if om.intRoot != nil {
		n := om.intRoot
		for !n.leaf {
			n = n.children[n.n]
		}
		last := int(n.n) - 1
		return n.keys[last], n.vals[last], true
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil {
			for wi := len(om.intFlat.bits) - 1; wi >= 0; wi-- {
				if w := om.intFlat.bits[wi]; w != 0 {
					pos := 63 - bits.LeadingZeros64(w)
					return om.intFlat.base + int64(wi<<6) + int64(pos), Value{}, true
				}
			}
			return 0, Value{}, false
		}
		last := len(om.intFlat.keys) - 1
		if last < 0 {
			return 0, Value{}, false
		}
		var v Value
		if om.intFlat.vals != nil {
			v = om.intFlat.vals[last]
		}
		return om.intFlat.keys[last], v, true
	}
	k, v, ok := OrdMapFindMax(m)
	return k.IntVal, v, ok
}
