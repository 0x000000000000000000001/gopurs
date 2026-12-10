package gopurs_runtime

import "math/bits"

// --- Public Generic Comparator OrdMap API ---

func (m *OrdMap) LookupCmp(k Value, cmp func(Value, Value) int) (Value, bool) {
	if m == nil || m.size == 0 {
		return Value{}, false
	}
	if m.valRoot != nil {
		return m.valRoot.lookupCmp(k, cmp)
	}
	if m.intOA != nil {
		idx := m.intOA.ensureSorted()
		slots := m.intOA.slots
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			s := &slots[idx[mid]]
			c := cmp(k, Int(s.key))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return s.val, true
			}
		}
		return Value{}, false
	}
	if m.tupleIIOA != nil {
		idx := m.tupleIIOA.ensureSorted()
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			k0, k1, origKey, val := m.tupleIIOA.entryAt(idx[mid])
			c := cmp(k, ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, m.boxTupleII))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return val, true
			}
		}
		return Value{}, false
	}
	if m.strOA != nil {
		idx := m.strOA.ensureSorted()
		entries := m.strOA.entries
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			ei := idx[mid]
			c := cmp(k, Str(entries[ei].key))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return entries[ei].val, true
			}
		}
		return Value{}, false
	}
	if m.tupleIIRoot != nil {
		cur := m.tupleIIRoot
		for cur != nil {
			lo, hi := 0, int(cur.n)
			for lo < hi {
				mid := int(uint(lo+hi) >> 1)
				c := cmp(k, ordTupleIIKeyVal(cur.origKeys[mid], cur.keys[mid], m.boxTupleII))
				if c > 0 {
					lo = mid + 1
				} else if c < 0 {
					hi = mid
				} else {
					return cur.vals[mid], true
				}
			}
			if cur.leaf {
				return Value{}, false
			}
			cur = cur.children[lo]
		}
		return Value{}, false
	}
	if m.tupleIS != nil {
		idx := m.tupleIS.ensureSorted()
		lo, hi := 0, len(idx)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			ei := idx[mid]
			c := cmp(k, m.tupleIS.origKeys[ei])
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return m.tupleIS.vals[ei], true
			}
		}
		return Value{}, false
	}
	if m.intFlat != nil {
		ks, vs := collectOrdMapInts(m)
		lo, hi := 0, len(ks)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			c := cmp(k, Int(ks[mid]))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				if vs == nil {
					return Value{}, true
				}
				return vs[mid], true
			}
		}
		return Value{}, false
	}
	// Polymorphic comparator on an Int-optimized tree: walk intRoot without allocating.
	cur := m.intRoot
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			c := cmp(k, Int(cur.keys[mid]))
			if c > 0 {
				lo = mid + 1
			} else if c < 0 {
				hi = mid
			} else {
				return cur.vals[mid], true
			}
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (m *OrdMap) InsertCmp(k, v Value, cmp func(Value, Value) int) *OrdMap {
	if m != nil && m.tx != 0 {
		root := m.materializeValRoot()
		m.valRoot, m.size = ordValRootInsertCmp(root, m.size, k, v, cmp, false, m.tx)
		m.intRoot = nil
		m.tupleIIRoot = nil
		m.intFlat = nil
		m.intOA = nil
		m.tupleIIOA = nil
		m.strOA = nil
		m.tupleIS = nil
		m.setOnly = false
		return m
	}
	if m == nil || m.size == 0 {
		nr, ns := ordValRootInsertCmp(nil, 0, k, v, cmp, false, 0)
		return &OrdMap{valRoot: nr, size: ns}
	}
	root := m.materializeValRoot()
	nr, ns := ordValRootInsertCmp(root, m.size, k, v, cmp, false, 0)
	return &OrdMap{valRoot: nr, size: ns}
}

func (m *OrdMap) DeleteCmp(k Value, cmp func(Value, Value) int) *OrdMap {
	if m == nil || m.size == 0 {
		return m
	}
	if m.tx != 0 {
		root := m.materializeValRoot()
		nr, ns, del := ordValRootDeleteCmp(root, m.size, k, cmp, m.tx)
		if del {
			m.valRoot = nr
			m.size = ns
			m.intRoot = nil
			m.tupleIIRoot = nil
			m.intFlat = nil
			m.intOA = nil
			m.tupleIIOA = nil
			m.strOA = nil
			m.tupleIS = nil
			m.setOnly = false
		}
		return m
	}
	root := m.materializeValRoot()
	nr, ns, del := ordValRootDeleteCmp(root, m.size, k, cmp, 0)
	if !del {
		return m
	}
	return &OrdMap{valRoot: nr, size: ns}
}

func (m *OrdMap) AlterCmp(k Value, cmp func(Value, Value) int, f func(Value, bool) (Value, bool)) *OrdMap {
	oldV, ok := m.LookupCmp(k, cmp)
	nv, keep := f(oldV, ok)
	if keep {
		return m.InsertCmp(k, nv, cmp)
	}
	if ok {
		return m.DeleteCmp(k, cmp)
	}
	if m == nil {
		return &ordMapEmptyInstance
	}
	return m
}

type OrdMapCmpTx struct {
	root *ordValNode
	size int
	tx   uint64
	cmp  func(Value, Value) int
}

func OrdMapBeginCmp(m Value, cmp func(Value, Value) int) OrdMapCmpTx {
	om := AsOrdMap(m)
	tx := nextOrdMapTx()
	root := om.materializeValRoot()
	return OrdMapCmpTx{root: root, size: om.size, tx: tx, cmp: cmp}
}

func (b *OrdMapCmpTx) Lookup(k Value) (Value, bool) {
	if b.size == 0 || b.root == nil {
		return Value{}, false
	}
	return b.root.lookupCmp(k, b.cmp)
}

func (b *OrdMapCmpTx) Insert(k, v Value) {
	b.root, b.size = ordValRootInsertCmp(b.root, b.size, k, v, b.cmp, false, b.tx)
}

func (b *OrdMapCmpTx) Delete(k Value) {
	if b.size == 0 {
		return
	}
	b.root, b.size, _ = ordValRootDeleteCmp(b.root, b.size, k, b.cmp, b.tx)
}

func (b *OrdMapCmpTx) Alter(k Value, f func(Value, bool) (Value, bool)) {
	cur := b.root
	for cur != nil {
		i, found := cur.findCmp(k, b.cmp)
		if found {
			nv, keep := f(cur.items[i].Val, true)
			if keep {
				if cur.owner == b.tx {
					cur.items[i].Val = nv
				} else {
					b.root, b.size = ordValRootInsertCmp(b.root, b.size, k, nv, b.cmp, false, b.tx)
				}
			} else {
				b.root, b.size, _ = ordValRootDeleteCmp(b.root, b.size, k, b.cmp, b.tx)
			}
			return
		}
		if cur.leaf {
			break
		}
		cur = cur.children[i]
	}
	nv, keep := f(Value{}, false)
	if keep {
		b.root, b.size = ordValRootInsertCmp(b.root, b.size, k, nv, b.cmp, false, b.tx)
	}
}

func (b *OrdMapCmpTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	return OrdMapVal(&OrdMap{valRoot: b.root, size: b.size})
}

func (m *OrdMap) Size() int {
	if m == nil {
		return 0
	}
	return m.size
}

func (m *OrdMap) FoldlWithKey(z Value, f func(Value, Value, Value) Value) Value {
	if m == nil || m.size == 0 {
		return z
	}
	if m.intFlat != nil {
		acc := z
		if m.intFlat.bits != nil {
			for wi, w := range m.intFlat.bits {
				base := m.intFlat.base + int64(wi<<6)
				for w != 0 {
					tz := bits.TrailingZeros64(w)
					acc = f(acc, Int(base+int64(tz)), Value{})
					w &= w - 1
				}
			}
			return acc
		}
		if m.intFlat.vals == nil {
			for _, k := range m.intFlat.keys {
				acc = f(acc, Int(k), Value{})
			}
		} else {
			for i, k := range m.intFlat.keys {
				acc = f(acc, Int(k), m.intFlat.vals[i])
			}
		}
		return acc
	}
	if m.intOA != nil {
		acc := z
		slots := m.intOA.slots
		for _, si := range m.intOA.ensureSorted() {
			acc = f(acc, Int(slots[si].key), slots[si].val)
		}
		return acc
	}
	if m.tupleIIOA != nil {
		acc := z
		for _, si := range m.tupleIIOA.ensureSorted() {
			k0, k1, origKey, val := m.tupleIIOA.entryAt(si)
			acc = f(acc, ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, m.boxTupleII), val)
		}
		return acc
	}
	if m.strOA != nil {
		acc := z
		entries := m.strOA.entries
		for _, ei := range m.strOA.ensureSorted() {
			acc = f(acc, Str(entries[ei].key), entries[ei].val)
		}
		return acc
	}
	if m.tupleIS != nil {
		acc := z
		for _, ei := range m.tupleIS.ensureSorted() {
			acc = f(acc, m.tupleIS.origKeys[ei], m.tupleIS.vals[ei])
		}
		return acc
	}
	if m.tupleIIRoot != nil {
		return m.tupleIIRoot.foldlWithKey(z, m.boxTupleII, f)
	}
	if m.intRoot != nil {
		return m.intRoot.foldlWithKey(z, f)
	}
	return m.valRoot.foldlWithKey(z, f)
}

func (m *OrdMap) FoldrWithKey(z Value, f func(Value, Value, Value) Value) Value {
	if m == nil || m.size == 0 {
		return z
	}
	if m.intFlat != nil {
		acc := z
		if m.intFlat.bits != nil {
			for wi := len(m.intFlat.bits) - 1; wi >= 0; wi-- {
				w := m.intFlat.bits[wi]
				base := m.intFlat.base + int64(wi<<6)
				for w != 0 {
					pos := 63 - bits.LeadingZeros64(w)
					acc = f(acc, Int(base+int64(pos)), Value{})
					w &^= uint64(1) << pos
				}
			}
			return acc
		}
		if m.intFlat.vals == nil {
			for i := len(m.intFlat.keys) - 1; i >= 0; i-- {
				acc = f(acc, Int(m.intFlat.keys[i]), Value{})
			}
		} else {
			for i := len(m.intFlat.keys) - 1; i >= 0; i-- {
				acc = f(acc, Int(m.intFlat.keys[i]), m.intFlat.vals[i])
			}
		}
		return acc
	}
	if m.intOA != nil {
		idx := m.intOA.ensureSorted()
		slots := m.intOA.slots
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			s := &slots[idx[i]]
			acc = f(acc, Int(s.key), s.val)
		}
		return acc
	}
	if m.tupleIIOA != nil {
		idx := m.tupleIIOA.ensureSorted()
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			k0, k1, origKey, val := m.tupleIIOA.entryAt(idx[i])
			acc = f(acc, ordTupleIIKeyVal(origKey, ordTupleIIKey{k0, k1}, m.boxTupleII), val)
		}
		return acc
	}
	if m.strOA != nil {
		idx := m.strOA.ensureSorted()
		entries := m.strOA.entries
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			ei := idx[i]
			acc = f(acc, Str(entries[ei].key), entries[ei].val)
		}
		return acc
	}
	if m.tupleIS != nil {
		idx := m.tupleIS.ensureSorted()
		acc := z
		for i := len(idx) - 1; i >= 0; i-- {
			ei := idx[i]
			acc = f(acc, m.tupleIS.origKeys[ei], m.tupleIS.vals[ei])
		}
		return acc
	}
	if m.tupleIIRoot != nil {
		return m.tupleIIRoot.foldrWithKey(z, m.boxTupleII, f)
	}
	if m.intRoot != nil {
		return m.intRoot.foldrWithKey(z, f)
	}
	return m.valRoot.foldrWithKey(z, f)
}

func (n *ordIntNode) mapValuesTx(f func(Value) Value, tx uint64) *ordIntNode {
	if n == nil {
		return nil
	}
	w := n.writable(tx)
	cnt := int(w.n)
	if w.leaf {
		for i := 0; i < cnt; i++ {
			w.vals[i] = f(w.vals[i])
		}
		return w
	}
	for i := 0; i < cnt; i++ {
		w.children[i] = w.children[i].mapValuesTx(f, tx)
		w.vals[i] = f(w.vals[i])
	}
	w.children[cnt] = w.children[cnt].mapValuesTx(f, tx)
	return w
}

func (n *ordValNode) mapValuesTx(f func(Value) Value, tx uint64) *ordValNode {
	if n == nil {
		return nil
	}
	w := n.writable(tx)
	cnt := int(w.n)
	if w.leaf {
		for i := 0; i < cnt; i++ {
			w.items[i].Val = f(w.items[i].Val)
		}
		return w
	}
	for i := 0; i < cnt; i++ {
		w.children[i] = w.children[i].mapValuesTx(f, tx)
		w.items[i].Val = f(w.items[i].Val)
	}
	w.children[cnt] = w.children[cnt].mapValuesTx(f, tx)
	return w
}

func (n *ordTupleIINode) mapValuesTx(f func(Value) Value, tx uint64) *ordTupleIINode {
	if n == nil {
		return nil
	}
	w := n.writable(tx)
	cnt := int(w.n)
	if w.leaf {
		for i := 0; i < cnt; i++ {
			w.vals[i] = f(w.vals[i])
		}
		return w
	}
	for i := 0; i < cnt; i++ {
		w.children[i] = w.children[i].mapValuesTx(f, tx)
		w.vals[i] = f(w.vals[i])
	}
	w.children[cnt] = w.children[cnt].mapValuesTx(f, tx)
	return w
}

func (m *OrdMap) MapValues(f func(Value) Value) *OrdMap {
	if m == nil {
		return &ordMapEmptyInstance
	}
	if m.tx != 0 {
		if m.size == 0 {
			return m
		}
		if m.intOA != nil {
			slots := m.intOA.slots
			for i := range slots {
				if slots[i].used == 1 {
					slots[i].val = f(slots[i].val)
				}
			}
			m.setOnly = false
			return m
		}
		if m.tupleIIOA != nil {
			m.tupleIIOA.upgradeToBoxed()
			slots := m.tupleIIOA.slots
			for i := range slots {
				if slots[i].used == 1 {
					slots[i].val = f(slots[i].val)
				}
			}
			m.setOnly = false
			return m
		}
		if m.intRoot != nil {
			m.intRoot = m.intRoot.mapValuesTx(f, m.tx)
			m.setOnly = false
			return m
		}
		if m.strOA != nil {
			for i := range m.strOA.entries {
				if m.strOA.entries[i].hash != 0 {
					m.strOA.entries[i].val = f(m.strOA.entries[i].val)
				}
			}
			m.setOnly = false
			return m
		}
		if m.tupleIIRoot != nil {
			m.tupleIIRoot = m.tupleIIRoot.mapValuesTx(f, m.tx)
			m.setOnly = false
			return m
		}
		if m.valRoot != nil {
			m.valRoot = m.valRoot.mapValuesTx(f, m.tx)
			m.setOnly = false
			return m
		}
		if m.intFlat != nil {
			ks, vs := collectOrdMapInts(m)
			nvs := make([]Value, len(ks))
			for i := range ks {
				var ov Value
				if vs != nil {
					ov = vs[i]
				}
				nvs[i] = f(ov)
			}
			nm := ordIntFlatFromSorted(ks, nvs)
			nm.tx = m.tx
			return nm
		}
		if m.tupleIS != nil {
			oa := m.tupleIS.clone()
			for i, h := range oa.hashes {
				if h != 0 {
					oa.vals[i] = f(oa.vals[i])
				}
			}
			m.tupleIS = oa
			m.setOnly = false
			return m
		}
		return m
	}
	if m.size == 0 {
		return &ordMapEmptyInstance
	}
	if m.intFlat != nil {
		ks, vs := collectOrdMapInts(m)
		nvs := make([]Value, len(ks))
		for i := range ks {
			var ov Value
			if vs != nil {
				ov = vs[i]
			}
			nvs[i] = f(ov)
		}
		return ordIntFlatFromSorted(ks, nvs)
	}
	if m.intOA != nil {
		oa := m.intOA.clone()
		for i := range oa.slots {
			if oa.slots[i].used == 1 {
				oa.slots[i].val = f(oa.slots[i].val)
			}
		}
		return &OrdMap{intOA: oa, size: m.size}
	}
	if m.tupleIIOA != nil {
		oa := m.tupleIIOA.clone()
		oa.upgradeToBoxed()
		for i := range oa.slots {
			if oa.slots[i].used == 1 {
				oa.slots[i].val = f(oa.slots[i].val)
			}
		}
		return &OrdMap{tupleIIOA: oa, boxTupleII: m.boxTupleII, size: m.size}
	}
	if m.strOA != nil {
		oa := m.strOA.clone()
		for i := range oa.entries {
			if oa.entries[i].hash != 0 {
				oa.entries[i].val = f(oa.entries[i].val)
			}
		}
		return &OrdMap{strOA: oa, size: m.size}
	}
	if m.tupleIS != nil {
		oa := m.tupleIS.clone()
		for i, h := range oa.hashes {
			if h != 0 {
				oa.vals[i] = f(oa.vals[i])
			}
		}
		return &OrdMap{tupleIS: oa, size: m.size}
	}
	if m.tupleIIRoot != nil {
		return &OrdMap{tupleIIRoot: m.tupleIIRoot.mapValues(f), boxTupleII: m.boxTupleII, size: m.size}
	}
	if m.intRoot != nil {
		return &OrdMap{intRoot: m.intRoot.mapValues(f), size: m.size}
	}
	return &OrdMap{valRoot: m.valRoot.mapValues(f), size: m.size}
}
