package gopurs_runtime

import (
	"math"
	"math/bits"
	"strconv"
	"strings"
	"unicode/utf8"
	"unsafe"
)

func OrdMapMapValues(f func(Value) Value, m Value) Value {
	om := AsOrdMap(m)
	res := om.MapValues(f)
	if res == om && m.Type == TypeOrdMap {
		return m
	}
	return OrdMapVal(res)
}

// ---- Linear O(N) OrdMap collectors, bottom-up B-tree bulk loaders, and O(N+M) merges ----

func collectOrdInt(n *ordIntNode, keys *[]int64, vals *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*keys = append(*keys, n.keys[:cnt]...)
		*vals = append(*vals, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdInt(n.children[i], keys, vals)
		*keys = append(*keys, n.keys[i])
		*vals = append(*vals, n.vals[i])
	}
	collectOrdInt(n.children[cnt], keys, vals)
}

func collectOrdVal(n *ordValNode, items *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*items = append(*items, n.items[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdVal(n.children[i], items)
		*items = append(*items, n.items[i])
	}
	collectOrdVal(n.children[cnt], items)
}

func collectOrdMapItems(m *OrdMap) []OrdMapItem {
	if m == nil || m.size == 0 {
		return nil
	}
	return collectOrdMapItemsInto(m, make([]OrdMapItem, 0, m.size))
}

func collectOrdMapItemsInto(m *OrdMap, out []OrdMapItem) []OrdMapItem {
	if m == nil || m.size == 0 {
		return out
	}
	if m.intFlat != nil {
		if m.intFlat.bits != nil {
			for wi, w := range m.intFlat.bits {
				base := m.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					out = append(out, OrdMapItem{Key: Int(base + int64(tz))})
					w &= w - 1
				}
			}
			return out
		}
		if m.intFlat.vals == nil {
			for _, k := range m.intFlat.keys {
				out = append(out, OrdMapItem{Key: Int(k)})
			}
		} else {
			for i, k := range m.intFlat.keys {
				out = append(out, OrdMapItem{Key: Int(k), Val: m.intFlat.vals[i]})
			}
		}
		return out
	}
	if m.intOA != nil {
		slots := m.intOA.slots
		if m.tx != 0 && m.intOA.size <= 16 {
			start := len(out)
			for i := range slots {
				if slots[i].used == 1 {
					out = append(out, OrdMapItem{Key: Int(slots[i].key), Val: slots[i].val})
				}
			}
			for i := start + 1; i < len(out); i++ {
				cur := out[i]
				j := i - 1
				for j >= start && out[j].Key.IntVal > cur.Key.IntVal {
					out[j+1] = out[j]
					j--
				}
				out[j+1] = cur
			}
			return out
		}
		for _, si := range m.intOA.ensureSorted() {
			out = append(out, OrdMapItem{Key: Int(slots[si].key), Val: slots[si].val})
		}
		return out
	}
	if m.tupleIIOA != nil {
		for _, si := range m.tupleIIOA.ensureSorted() {
			k0, k1, origKey, val := m.tupleIIOA.entryAt(si)
			out = append(out, OrdMapItem{Key: ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, m.boxTupleII), Val: val})
		}
		return out
	}
	if m.strOA != nil {
		entries := m.strOA.entries
		if m.tx != 0 && m.strOA.size <= 16 {
			start := len(out)
			for i := range entries {
				if entries[i].hash != 0 {
					out = append(out, OrdMapItem{Key: Str(entries[i].key), Val: entries[i].val})
				}
			}
			for i := start + 1; i < len(out); i++ {
				cur := out[i]
				j := i - 1
				for j >= start && out[j].Key.StrVal() > cur.Key.StrVal() {
					out[j+1] = out[j]
					j--
				}
				out[j+1] = cur
			}
			return out
		}
		for _, ei := range m.strOA.ensureSorted() {
			out = append(out, OrdMapItem{Key: Str(entries[ei].key), Val: entries[ei].val})
		}
		return out
	}
	if m.tupleIS != nil {
		for _, ei := range m.tupleIS.ensureSorted() {
			out = append(out, OrdMapItem{Key: m.tupleIS.origKeys[ei], Val: m.tupleIS.vals[ei]})
		}
		return out
	}
	if m.tupleIIRoot != nil {
		collectOrdTupleIIItems(m.tupleIIRoot, m.boxTupleII, &out)
		return out
	}
	if m.valRoot != nil {
		collectOrdVal(m.valRoot, &out)
		return out
	}
	if m.intRoot != nil {
		collectOrdIntItems(m.intRoot, &out)
	}
	return out
}

func collectOrdIntItems(n *ordIntNode, out *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, OrdMapItem{Key: Int(n.keys[i]), Val: n.vals[i]})
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdIntItems(n.children[i], out)
		*out = append(*out, OrdMapItem{Key: Int(n.keys[i]), Val: n.vals[i]})
	}
	collectOrdIntItems(n.children[cnt], out)
}

func ordMapEqValue(eqV, a, b Value) bool {
	return Apply2(eqV, a, b).IntVal != 0
}

func OrdMapEq(eqK, eqV, m1Val, m2Val Value) bool {
	a := AsOrdMap(m1Val)
	b := AsOrdMap(m2Val)
	if a.size != b.size {
		return false
	}
	if a.size == 0 {
		return true
	}
	var ia, ib []OrdMapItem
	if a.size <= 16 {
		var bufA, bufB [16]OrdMapItem
		ia = collectOrdMapItemsInto(a, bufA[:0])
		ib = collectOrdMapItemsInto(b, bufB[:0])
	} else {
		ia = collectOrdMapItems(a)
		ib = collectOrdMapItems(b)
	}
	if len(ia) != len(ib) {
		return false
	}
	for i := range ia {
		if Apply2(eqK, ia[i].Key, ib[i].Key).IntVal == 0 {
			return false
		}
	}
	for i := range ia {
		if !ordMapEqValue(eqV, ia[i].Val, ib[i].Val) {
			return false
		}
	}
	return true
}

func OrdMapEqStr(eqV, m1Val, m2Val Value) bool {
	a := AsOrdMap(m1Val)
	b := AsOrdMap(m2Val)
	if a.size != b.size {
		return false
	}
	if a.size == 0 {
		return true
	}
	if a.strOA != nil && b.strOA != nil {
		entries := a.strOA.entries
		for i := range entries {
			bv, ok := b.strOA.lookup(entries[i].key)
			if !ok || !ordMapEqValue(eqV, entries[i].val, bv) {
				return false
			}
		}
		return true
	}
	if a.strOA != nil && b.valRoot != nil {
		entries := a.strOA.entries
		for i := range entries {
			bv, ok := b.valRoot.lookupStr(entries[i].key)
			if !ok || !ordMapEqValue(eqV, entries[i].val, bv) {
				return false
			}
		}
		return true
	}
	if b.strOA != nil && a.valRoot != nil {
		entries := b.strOA.entries
		for i := range entries {
			av, ok := a.valRoot.lookupStr(entries[i].key)
			if !ok || !ordMapEqValue(eqV, av, entries[i].val) {
				return false
			}
		}
		return true
	}
	var ia, ib []OrdMapItem
	if a.size <= 16 {
		var bufA, bufB [16]OrdMapItem
		ia = collectOrdMapItemsInto(a, bufA[:0])
		ib = collectOrdMapItemsInto(b, bufB[:0])
	} else {
		ia = collectOrdMapItems(a)
		ib = collectOrdMapItems(b)
	}
	if len(ia) != len(ib) {
		return false
	}
	for i := range ia {
		if ia[i].Key.StrVal() != ib[i].Key.StrVal() {
			return false
		}
	}
	for i := range ia {
		if !ordMapEqValue(eqV, ia[i].Val, ib[i].Val) {
			return false
		}
	}
	return true
}

func OrdMapEqInt(eqV, m1Val, m2Val Value) bool {
	a := AsOrdMap(m1Val)
	b := AsOrdMap(m2Val)
	if a.size != b.size {
		return false
	}
	if a.size == 0 {
		return true
	}
	if a.intOA != nil {
		slots := a.intOA.slots
		for i := range slots {
			if slots[i].used == 1 {
				bv, ok := OrdMapLookupInt(slots[i].key, m2Val)
				if !ok || !ordMapEqValue(eqV, slots[i].val, bv) {
					return false
				}
			}
		}
		return true
	}
	if b.intOA != nil {
		slots := b.intOA.slots
		for i := range slots {
			if slots[i].used == 1 {
				av, ok := OrdMapLookupInt(slots[i].key, m1Val)
				if !ok || !ordMapEqValue(eqV, av, slots[i].val) {
					return false
				}
			}
		}
		return true
	}
	var ia, ib []OrdMapItem
	if a.size <= 16 {
		var bufA, bufB [16]OrdMapItem
		ia = collectOrdMapItemsInto(a, bufA[:0])
		ib = collectOrdMapItemsInto(b, bufB[:0])
	} else {
		ia = collectOrdMapItems(a)
		ib = collectOrdMapItems(b)
	}
	if len(ia) != len(ib) {
		return false
	}
	for i := range ia {
		if ia[i].Key.IntVal != ib[i].Key.IntVal {
			return false
		}
	}
	for i := range ia {
		if !ordMapEqValue(eqV, ia[i].Val, ib[i].Val) {
			return false
		}
	}
	return true
}

func collectOrdIntKeys(n *ordIntNode, ks *[]int64) {
	if n == nil {
		return
	}
	if n.leaf {
		*ks = append(*ks, n.keys[:n.n]...)
		return
	}
	for i := 0; i < int(n.n); i++ {
		collectOrdIntKeys(n.children[i], ks)
		*ks = append(*ks, n.keys[i])
	}
	collectOrdIntKeys(n.children[n.n], ks)
}

func collectOrdMapIntKeys(m *OrdMap) []int64 {
	if m == nil || m.size == 0 {
		return nil
	}
	if m.intFlat != nil {
		if m.intFlat.keys != nil {
			return m.intFlat.keys
		}
		ks := make([]int64, 0, m.size)
		for wi, w := range m.intFlat.bits {
			base := m.intFlat.base + int64(wi<<6)
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		return ks
	}
	ks := make([]int64, 0, m.size)
	if m.intOA != nil {
		slots := m.intOA.slots
		for _, si := range m.intOA.ensureSorted() {
			ks = append(ks, slots[si].key)
		}
		return ks
	}
	if m.intRoot != nil {
		collectOrdIntKeys(m.intRoot, &ks)
		return ks
	}
	if m.valRoot != nil {
		items := make([]OrdMapItem, 0, m.size)
		collectOrdVal(m.valRoot, &items)
		for _, it := range items {
			ks = append(ks, it.Key.IntVal)
		}
	}
	return ks
}

func collectOrdMapInts(m *OrdMap) ([]int64, []Value) {
	if m == nil || m.size == 0 {
		return nil, nil
	}
	if m.intFlat != nil {
		if m.intFlat.keys != nil {
			if m.intFlat.vals != nil {
				return m.intFlat.keys, m.intFlat.vals
			}
			return m.intFlat.keys, make([]Value, len(m.intFlat.keys))
		}
		ks := make([]int64, 0, m.size)
		for wi, w := range m.intFlat.bits {
			base := m.intFlat.base + int64(wi<<6)
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		return ks, make([]Value, len(ks))
	}
	ks := make([]int64, 0, m.size)
	vs := make([]Value, 0, m.size)
	if m.intOA != nil {
		slots := m.intOA.slots
		for _, si := range m.intOA.ensureSorted() {
			ks = append(ks, slots[si].key)
			vs = append(vs, slots[si].val)
		}
		return ks, vs
	}
	if m.intRoot != nil {
		collectOrdInt(m.intRoot, &ks, &vs)
		return ks, vs
	}
	if m.valRoot != nil {
		items := make([]OrdMapItem, 0, m.size)
		collectOrdVal(m.valRoot, &items)
		for _, it := range items {
			ks = append(ks, it.Key.IntVal)
			vs = append(vs, it.Val)
		}
	}
	return ks, vs
}

func ordBulkTotalNodes(n int) int {
	total := 0
	rem := n
	for rem > ordMaxItems {
		k := (rem + ordMaxItems + 1) / (ordMaxItems + 1)
		total += k
		rem = k - 1
	}
	return total + 1
}

func ordIntBulkLoad(keys []int64, vals []Value) *OrdMap {
	n := len(keys)
	if n == 0 {
		return &ordMapEmptyInstance
	}
	if n <= ordMaxItems {
		root := &ordIntNode{n: uint8(n), leaf: true}
		copy(root.keys[:n], keys)
		if vals != nil {
			copy(root.vals[:n], vals)
		}
		return &OrdMap{intRoot: root, size: n, setOnly: vals == nil}
	}
	// Allocate all B-tree nodes from a single contiguous cache-friendly slab.
	slab := make([]ordIntNode, ordBulkTotalNodes(n))
	slabPos := 0
	// Partition n sorted items into k leaves (5 <= leafLen <= 11) + (k-1) separators.
	k := (n + ordMaxItems + 1) / (ordMaxItems + 1)
	totalLeaf := n - (k - 1)
	base := totalLeaf / k
	rem := totalLeaf % k
	nodes := make([]*ordIntNode, k)
	sepKeys := make([]int64, k-1)
	var sepVals []Value
	if vals != nil {
		sepVals = make([]Value, k-1)
	}
	pos := 0
	for i := 0; i < k; i++ {
		sz := base
		if i < rem {
			sz++
		}
		leaf := &slab[slabPos]
		slabPos++
		leaf.n = uint8(sz)
		leaf.leaf = true
		copy(leaf.keys[:sz], keys[pos:pos+sz])
		if vals != nil {
			copy(leaf.vals[:sz], vals[pos:pos+sz])
		}
		nodes[i] = leaf
		pos += sz
		if i < k-1 {
			sepKeys[i] = keys[pos]
			if vals != nil {
				sepVals[i] = vals[pos]
			}
			pos++
		}
	}
	for len(sepKeys) > ordMaxItems {
		m := len(sepKeys)
		p := (m + ordMaxItems + 1) / (ordMaxItems + 1)
		totalKeys := m - (p - 1)
		pBase := totalKeys / p
		pRem := totalKeys % p
		nextNodes := make([]*ordIntNode, p)
		nextSepKeys := make([]int64, p-1)
		var nextSepVals []Value
		if vals != nil {
			nextSepVals = make([]Value, p-1)
		}
		kPos := 0
		cPos := 0
		for i := 0; i < p; i++ {
			sz := pBase
			if i < pRem {
				sz++
			}
			parent := &slab[slabPos]
			slabPos++
			parent.n = uint8(sz)
			copy(parent.keys[:sz], sepKeys[kPos:kPos+sz])
			if vals != nil {
				copy(parent.vals[:sz], sepVals[kPos:kPos+sz])
			}
			copy(parent.children[:sz+1], nodes[cPos:cPos+sz+1])
			nextNodes[i] = parent
			kPos += sz
			cPos += sz + 1
			if i < p-1 {
				nextSepKeys[i] = sepKeys[kPos]
				if vals != nil {
					nextSepVals[i] = sepVals[kPos]
				}
				kPos++
			}
		}
		nodes = nextNodes
		sepKeys = nextSepKeys
		sepVals = nextSepVals
	}
	root := &slab[slabPos]
	root.n = uint8(len(sepKeys))
	copy(root.keys[:len(sepKeys)], sepKeys)
	if vals != nil {
		copy(root.vals[:len(sepVals)], sepVals)
	}
	copy(root.children[:len(nodes)], nodes)
	return &OrdMap{intRoot: root, size: n, setOnly: vals == nil}
}

func ordValBulkLoad(items []OrdMapItem) *OrdMap {
	n := len(items)
	if n == 0 {
		return &ordMapEmptyInstance
	}
	if n <= ordMaxItems {
		root := &ordValNode{n: uint8(n), leaf: true}
		copy(root.items[:n], items)
		return &OrdMap{valRoot: root, size: n}
	}
	slab := make([]ordValNode, ordBulkTotalNodes(n))
	slabPos := 0
	k := (n + ordMaxItems + 1) / (ordMaxItems + 1)
	totalLeaf := n - (k - 1)
	base := totalLeaf / k
	rem := totalLeaf % k
	nodes := make([]*ordValNode, k)
	seps := make([]OrdMapItem, k-1)
	pos := 0
	for i := 0; i < k; i++ {
		sz := base
		if i < rem {
			sz++
		}
		leaf := &slab[slabPos]
		slabPos++
		leaf.n = uint8(sz)
		leaf.leaf = true
		copy(leaf.items[:sz], items[pos:pos+sz])
		nodes[i] = leaf
		pos += sz
		if i < k-1 {
			seps[i] = items[pos]
			pos++
		}
	}
	for len(seps) > ordMaxItems {
		m := len(seps)
		p := (m + ordMaxItems + 1) / (ordMaxItems + 1)
		totalKeys := m - (p - 1)
		pBase := totalKeys / p
		pRem := totalKeys % p
		nextNodes := make([]*ordValNode, p)
		nextSeps := make([]OrdMapItem, p-1)
		kPos := 0
		cPos := 0
		for i := 0; i < p; i++ {
			sz := pBase
			if i < pRem {
				sz++
			}
			parent := &slab[slabPos]
			slabPos++
			parent.n = uint8(sz)
			copy(parent.items[:sz], seps[kPos:kPos+sz])
			copy(parent.children[:sz+1], nodes[cPos:cPos+sz+1])
			nextNodes[i] = parent
			kPos += sz
			cPos += sz + 1
			if i < p-1 {
				nextSeps[i] = seps[kPos]
				kPos++
			}
		}
		nodes = nextNodes
		seps = nextSeps
	}
	root := &slab[slabPos]
	root.n = uint8(len(seps))
	copy(root.items[:len(seps)], seps)
	copy(root.children[:len(nodes)], nodes)
	return &OrdMap{valRoot: root, size: n}
}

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

func collectOrdIntValues(n *ordIntNode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*out = append(*out, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdIntValues(n.children[i], out)
		*out = append(*out, n.vals[i])
	}
	collectOrdIntValues(n.children[cnt], out)
}

func collectOrdValValues(n *ordValNode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, n.items[i].Val)
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdValValues(n.children[i], out)
		*out = append(*out, n.items[i].Val)
	}
	collectOrdValValues(n.children[cnt], out)
}

func OrdMapItems(m Value) []OrdMapItem {
	return collectOrdMapItems(AsOrdMap(m))
}

// OrdMapItemsFill writes all entries of m in sorted key order into dst without
// letting dst escape to the heap. Returns the count written (>= 0), or -1 if
// len(dst) is too small or m uses a representation that needs OrdMapItems(m).
func OrdMapItemsFill(m Value, dst []OrdMapItem) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.strOA != nil {
		entries := om.strOA.entries
		if om.tx != 0 {
			n := 0
			for i := range entries {
				if entries[i].hash != 0 {
					dst[n] = OrdMapItem{Key: Str(entries[i].key), Val: entries[i].val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				curK := cur.Key.StrVal()
				j := i - 1
				for j >= 0 && dst[j].Key.StrVal() > curK {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
		sorted := om.strOA.ensureSorted()
		if len(sorted) > len(dst) {
			return -1
		}
		for i, ei := range sorted {
			dst[i] = OrdMapItem{Key: Str(entries[ei].key), Val: entries[ei].val}
		}
		return len(sorted)
	}
	if om.intOA != nil {
		slots := om.intOA.slots
		if om.tx != 0 {
			n := 0
			for i := range slots {
				if slots[i].used == 1 {
					dst[n] = OrdMapItem{Key: Int(slots[i].key), Val: slots[i].val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key.IntVal > cur.Key.IntVal {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
		sorted := om.intOA.ensureSorted()
		if len(sorted) > len(dst) {
			return -1
		}
		for i, si := range sorted {
			dst[i] = OrdMapItem{Key: Int(slots[si].key), Val: slots[si].val}
		}
		return len(sorted)
	}
	if om.intRoot != nil && om.intRoot.leaf {
		cnt := int(om.intRoot.n)
		if cnt > len(dst) {
			return -1
		}
		for i := 0; i < cnt; i++ {
			dst[i] = OrdMapItem{Key: Int(om.intRoot.keys[i]), Val: om.intRoot.vals[i]}
		}
		return cnt
	}
	if om.valRoot != nil && om.valRoot.leaf {
		cnt := int(om.valRoot.n)
		if cnt > len(dst) {
			return -1
		}
		copy(dst[:cnt], om.valRoot.items[:cnt])
		return cnt
	}
	return -1
}

// OrdMapItemsStrValFill writes string-keyed entries (Key string, Val Value) into
// caller stack storage dst without heap-escaping dst or boxing string keys.
func OrdMapItemsStrValFill(m Value, dst []OrdMapTypedStrItem[Value]) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.strOA != nil {
		entries := om.strOA.entries
		if om.tx != 0 {
			n := 0
			for i := range entries {
				if entries[i].hash != 0 {
					dst[n] = OrdMapTypedStrItem[Value]{Key: entries[i].key, Val: entries[i].val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key > cur.Key {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
		sorted := om.strOA.ensureSorted()
		if len(sorted) > len(dst) {
			return -1
		}
		for i, ei := range sorted {
			dst[i] = OrdMapTypedStrItem[Value]{Key: entries[ei].key, Val: entries[ei].val}
		}
		return len(sorted)
	}
	if om.valRoot != nil && om.valRoot.leaf {
		cnt := int(om.valRoot.n)
		if cnt > len(dst) {
			return -1
		}
		for i := 0; i < cnt; i++ {
			dst[i] = OrdMapTypedStrItem[Value]{Key: om.valRoot.items[i].Key.StrVal(), Val: om.valRoot.items[i].Val}
		}
		return cnt
	}
	return -1
}

func OrdMapItemsStrVal(m Value) []OrdMapTypedStrItem[Value] {
	raw := OrdMapItems(m)
	out := make([]OrdMapTypedStrItem[Value], len(raw))
	for i, it := range raw {
		out[i] = OrdMapTypedStrItem[Value]{Key: it.Key.StrVal(), Val: it.Val}
	}
	return out
}

func OrdMapItemsIntTypedFill[V any](m Value, dst []OrdMapTypedIntItem[V]) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.typedOA != nil {
		if d, ok := om.typedOA.(*ordIntTypedBitDense[V]); ok {
			return d.fillItems(dst)
		}
		if oa, ok := om.typedOA.(*ordIntTypedOA[V]); ok {
			slots := oa.slots
			n := 0
			for i := range slots {
				if slots[i].Used == 1 {
					if n >= len(dst) {
						return -1
					}
					dst[n] = OrdMapTypedIntItem[V]{Key: slots[i].Key, Val: slots[i].Val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key > cur.Key {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
	}
	return -1
}

func OrdMapItemsStrTypedFill[V any](m Value, dst []OrdMapTypedStrItem[V]) int {
	if m.Type != TypeOrdMap || m.UnsafePtr == nil {
		return -1
	}
	om := (*OrdMap)(m.UnsafePtr)
	if om.size == 0 {
		return 0
	}
	if om.size > len(dst) {
		return -1
	}
	if om.typedOA != nil {
		if st, ok := om.typedOA.(*ordStrShortTyped[V]); ok {
			return st.fillItems(dst)
		}
		if oa, ok := om.typedOA.(*ordStrTypedOA[V]); ok {
			slots := oa.slots
			n := 0
			for i := range slots {
				if slots[i].Hash != 0 {
					if n >= len(dst) {
						return -1
					}
					dst[n] = OrdMapTypedStrItem[V]{Key: slots[i].Key, Val: slots[i].Val}
					n++
				}
			}
			for i := 1; i < n; i++ {
				cur := dst[i]
				j := i - 1
				for j >= 0 && dst[j].Key > cur.Key {
					dst[j+1] = dst[j]
					j--
				}
				dst[j+1] = cur
			}
			return n
		}
	}
	return -1
}

func OrdMapKeys(m Value) []Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return []Value{}
	}
	res := make([]Value, 0, om.size)
	if om.tupleIIRoot != nil {
		collectOrdTupleIIKeys(om.tupleIIRoot, om.boxTupleII, &res)
		return res
	}
	om.FoldlWithKey(Value{}, func(_, k, _ Value) Value {
		res = append(res, k)
		return Value{}
	})
	return res
}

func OrdMapValues(m Value) []Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return []Value{}
	}
	res := make([]Value, 0, om.size)
	if om.intOA != nil {
		slots := om.intOA.slots
		for _, si := range om.intOA.ensureSorted() {
			res = append(res, slots[si].val)
		}
		return res
	}
	if om.tupleIIOA != nil {
		for _, si := range om.tupleIIOA.ensureSorted() {
			res = append(res, om.tupleIIOA.valAt(si))
		}
		return res
	}
	if om.intRoot != nil {
		collectOrdIntValues(om.intRoot, &res)
		return res
	}
	if om.tupleIIRoot != nil {
		collectOrdTupleIIValues(om.tupleIIRoot, &res)
		return res
	}
	if om.valRoot != nil {
		collectOrdValValues(om.valRoot, &res)
		return res
	}
	if om.intFlat != nil {
		if om.intFlat.vals != nil {
			res = append(res, om.intFlat.vals...)
		} else {
			res = make([]Value, om.size)
		}
		return res
	}
	if om.strOA != nil {
		entries := om.strOA.entries
		for _, ei := range om.strOA.ensureSorted() {
			res = append(res, entries[ei].val)
		}
		return res
	}
	if om.tupleIS != nil {
		for _, ei := range om.tupleIS.ensureSorted() {
			res = append(res, om.tupleIS.vals[ei])
		}
		return res
	}
	return res
}

// ============================================================================
// Direct Builder Formatters for Closed-Record Show & ASCII-Fast CU Length
// ============================================================================

func AppendShowInt(b *strings.Builder, n int64) {
	var buf [24]byte
	b.Write(strconv.AppendInt(buf[:0], n, 10))
}

func AppendShowBool(b *strings.Builder, v bool) {
	if v {
		b.WriteString("true")
	} else {
		b.WriteString("false")
	}
}

func AppendShowChar(b *strings.Builder, c string) {
	b.WriteByte('\'')
	b.WriteString(c)
	b.WriteByte('\'')
}

func AppendShowNumber(b *strings.Builder, n float64) {
	if n == 0 {
		b.WriteString("0.0")
		return
	}
	if math.IsNaN(n) {
		b.WriteString("NaN")
		return
	}
	if math.IsInf(n, 1) {
		b.WriteString("Infinity")
		return
	}
	if math.IsInf(n, -1) {
		b.WriteString("-Infinity")
		return
	}
	absN := math.Abs(n)
	var buf [32]byte
	if absN >= 1e21 || absN < 1e-6 {
		out := strconv.AppendFloat(buf[:0], n, 'e', -1, 64)
		idx := -1
		for i, c := range out {
			if c == 'e' {
				idx = i
				break
			}
		}
		b.Write(out[:idx+2])
		exp := out[idx+2:]
		for len(exp) > 0 && exp[0] == '0' {
			exp = exp[1:]
		}
		b.Write(exp)
		return
	}
	out := strconv.AppendFloat(buf[:0], n, 'f', -1, 64)
	hasDot := false
	for _, c := range out {
		if c == '.' {
			hasDot = true
			break
		}
	}
	b.Write(out)
	if !hasDot {
		b.WriteString(".0")
	}
}

func AppendShowString(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 0x20 && c < 0x7f) || c == '\n' || c == '\r' || c == '\t') {
			b.WriteString(strconv.Quote(s))
			return
		}
	}
	b.WriteByte('"')
	start := 0
	for i := 0; i < len(s); i++ {
		var esc byte
		switch s[i] {
		case '"':
			esc = '"'
		case '\\':
			esc = '\\'
		case '\n':
			esc = 'n'
		case '\r':
			esc = 'r'
		case '\t':
			esc = 't'
		default:
			continue
		}
		if i > start {
			b.WriteString(s[start:i])
		}
		b.WriteByte('\\')
		b.WriteByte(esc)
		start = i + 1
	}
	if start < len(s) {
		b.WriteString(s[start:])
	}
	b.WriteByte('"')
}

func StringLengthCU(s string) int64 {
	if stringInCachedASCII(s) || firstNonASCIIPrefix(s) == len(s) {
		return int64(len(s))
	}
	return stringLengthCUSlow(s)
}

//go:noinline
func stringLengthCUSlow(s string) int64 {
	units := int64(0)
	for i := 0; i < len(s); {
		if s[i] < 0x80 {
			units++
			i++
			continue
		}
		if len(s)-i >= 3 && s[i] == 0xed && s[i+1] >= 0xa0 && s[i+1] <= 0xbf && s[i+2]&0xc0 == 0x80 {
			units++
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r > 0xffff {
			units += 2
		} else {
			units++
		}
		i += size
	}
	return units
}

// ============================================================================
// Zero-Copy Borrowed String/Float Arrays & Fast Exact Int/Number Parsers
// ============================================================================

func BorrowStringArray(arr Value) []string {
	if arr.Type == TypeStringArray {
		if arr.UnsafePtr == nil {
			return make([]string, 0)
		}
		return StringSlice(arr)
	}
	return UnboxStringArray(arr)
}

func BorrowFloatArray(arr Value) []float64 {
	if arr.Type == TypeFloatArray {
		if arr.UnsafePtr == nil {
			return make([]float64, 0)
		}
		return Float64Slice(arr)
	}
	return UnboxFloatArray(arr)
}

func ParseInt32(s string) (int64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= n {
		return 0, false
	}
	var acc uint64
	for ; i < n; i++ {
		d := s[i] - '0'
		if d > 9 {
			return 0, false
		}
		acc = acc*10 + uint64(d)
		if acc > 2147483648 {
			return 0, false
		}
	}
	if neg {
		if acc > 2147483648 {
			return 0, false
		}
		return -int64(acc), true
	}
	if acc > 2147483647 {
		return 0, false
	}
	return int64(acc), true
}

func ParseInt32Radix(radix int64, s string) (int64, bool) {
	if radix == 10 {
		return ParseInt32(s)
	}
	if radix < 2 || radix > 36 || len(s) == 0 {
		return 0, false
	}
	v, err := strconv.ParseInt(s, int(radix), 32)
	if err != nil {
		return 0, false
	}
	return v, true
}

var pow10Exact = [23]float64{
	1e0, 1e1, 1e2, 1e3, 1e4, 1e5, 1e6, 1e7, 1e8, 1e9, 1e10,
	1e11, 1e12, 1e13, 1e14, 1e15, 1e16, 1e17, 1e18, 1e19, 1e20, 1e21, 1e22,
}

func ParseNumber(s string) (float64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	if s[0] == '-' {
		neg = true
		i = 1
	} else if s[0] == '+' {
		i = 1
	}
	if i >= n {
		return 0, false
	}
	// Quick invalid first character rejection (avoids strconv.NumError heap alloc)
	c0 := s[i]
	if (c0 < '0' || c0 > '9') && c0 != '.' {
		return 0, false
	}

	var mant uint64
	sigDigits := 0
	totalDigits := 0
	fracDigits := 0
	seenDot := false
	exact := true

	for i < n {
		c := s[i]
		if c >= '0' && c <= '9' {
			totalDigits++
			d := uint64(c - '0')
			if sigDigits > 0 || d != 0 {
				sigDigits++
				if sigDigits <= 15 {
					mant = mant*10 + d
				} else {
					exact = false
				}
			}
			if seenDot {
				if sigDigits <= 15 {
					fracDigits++
				} else {
					exact = false
				}
			}
			i++
		} else if c == '.' && !seenDot {
			seenDot = true
			i++
		} else {
			break
		}
	}

	if totalDigits == 0 {
		return 0, false
	}

	expVal := 0
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < n && (s[i] == '-' || s[i] == '+') {
			expNeg = s[i] == '-'
			i++
		}
		if i >= n || s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if expVal < 10000 {
				expVal = expVal*10 + int(s[i]-'0')
			}
			i++
		}
		if expNeg {
			expVal = -expVal
		}
	}

	if i != n {
		return 0, false
	}

	if exact {
		if mant == 0 {
			if neg {
				return math.Copysign(0, -1), true
			}
			return 0, true
		}
		exp10 := expVal - fracDigits
		if exp10 >= 0 && exp10 <= 22 {
			v := float64(mant) * pow10Exact[exp10]
			if neg {
				v = -v
			}
			return v, true
		}
		if exp10 < 0 && exp10 >= -22 {
			v := float64(mant) / pow10Exact[-exp10]
			if neg {
				v = -v
			}
			return v, true
		}
	}

	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}
