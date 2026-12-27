package gopurs_runtime

import (
	"math/bits"
	"unsafe"
)

func OrdMapMapValues(f func(Value) Value, m Value) Value {
	if m.Type == TypeOrdMapStrTree {
		if m.UnsafePtr == nil || m.IntVal == 0 {
			return OrdMapEmptyVal
		}
		return Value{Type: TypeOrdMapStrTree, IntVal: m.IntVal, UnsafePtr: unsafe.Pointer((*ordStrTreeNode)(m.UnsafePtr).mapValues(f))}
	}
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
	if m.Type == TypeOrdMapStrTree {
		n := int(m.IntVal)
		if m.UnsafePtr == nil || n <= 0 {
			return nil
		}
		out := make([]OrdMapItem, 0, n)
		ordStrTreeCollectItems((*ordStrTreeNode)(m.UnsafePtr), &out)
		return out
	}
	return collectOrdMapItems(AsOrdMap(m))
}

// OrdMapItemsFill writes all entries of m in sorted key order into dst without
// letting dst escape to the heap. Returns the count written (>= 0), or -1 if
// len(dst) is too small or m uses a representation that needs OrdMapItems(m).
func OrdMapItemsFill(m Value, dst []OrdMapItem) int {
	if m.Type == TypeOrdMapStrTree {
		n := int(m.IntVal)
		if n == 0 || m.UnsafePtr == nil {
			return 0
		}
		if n > len(dst) {
			return -1
		}
		return ordStrTreeFillItems((*ordStrTreeNode)(m.UnsafePtr), dst, 0)
	}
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
	if m.Type == TypeOrdMapStrTree {
		n := int(m.IntVal)
		if n == 0 || m.UnsafePtr == nil {
			return 0
		}
		if n > len(dst) {
			return -1
		}
		return ordStrTreeFillStrValItems((*ordStrTreeNode)(m.UnsafePtr), dst, 0)
	}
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
	if m.Type == TypeOrdMapStrTree {
		n := int(m.IntVal)
		if m.UnsafePtr == nil || n <= 0 {
			return []OrdMapTypedStrItem[Value]{}
		}
		out := make([]OrdMapTypedStrItem[Value], 0, n)
		ordStrTreeCollectStrValItems((*ordStrTreeNode)(m.UnsafePtr), &out)
		return out
	}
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
	if m.Type == TypeOrdMapStrTree {
		n := int(m.IntVal)
		if m.UnsafePtr == nil || n <= 0 {
			return []Value{}
		}
		res := make([]Value, 0, n)
		ordStrTreeCollectKeys((*ordStrTreeNode)(m.UnsafePtr), &res)
		return res
	}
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
	if m.Type == TypeOrdMapStrTree {
		n := int(m.IntVal)
		if m.UnsafePtr == nil || n <= 0 {
			return []Value{}
		}
		res := make([]Value, 0, n)
		ordStrTreeCollectValues((*ordStrTreeNode)(m.UnsafePtr), &res)
		return res
	}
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
