package gopurs_runtime

import (
	"math/bits"
	"unsafe"
)

const (
	ordIntTxEmpty     uint8 = 0
	ordIntTxSmallBits uint8 = 1 // setOnly keys in [0, 1024), inline stack bitset
	ordIntTxAsc       uint8 = 2 // strictly ascending keys in ascKeys/ascVals
	ordIntTxTree      uint8 = 3 // persistent COW B-tree
	ordIntTxDense     uint8 = 4 // contiguous keys [denseBase, denseBase+len(ascVals)), owned ascVals
	ordIntTxFlat      uint8 = 5 // sorted immutable ascKeys + owned ascVals (in-place updates)
)

func isOrdUnitVal(v Value) bool {
	return v == (Value{}) || (v.Type == TypeAny && v.UnsafePtr != nil && *(*any)(v.UnsafePtr) == nil)
}

// OrdMapIntTx is a single-goroutine transient builder for Int-keyed Maps/Sets.
// Starts in zero-alloc inline bitset mode for small Int sets [0..1023],
// flat ascending slice mode for sorted bulk loads, or COW B-tree for arbitrary keys.
type OrdMapIntTx struct {
	smallBits [16]uint64
	unitVal   Value
	ascKeys   []int64
	ascVals   []Value
	intRoot   *ordIntNode
	valRoot   *ordValNode
	denseBase int64
	size      int
	tx        uint64
	mode      uint8
}

func OrdMapBeginIntSingleton(k int64, v Value) OrdMapIntTx {
	if isOrdUnitVal(v) && uint64(k) < 1024 {
		var b OrdMapIntTx
		b.mode = ordIntTxSmallBits
		b.unitVal = v
		b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
		b.size = 1
		return b
	}
	return OrdMapIntTx{
		mode:    ordIntTxAsc,
		ascKeys: []int64{k},
		ascVals: []Value{v},
		size:    1,
	}
}

func OrdMapBeginInt(m Value) OrdMapIntTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		return OrdMapIntTx{mode: ordIntTxEmpty}
	}
	if om.size == 1 {
		var k int64
		var v Value
		ok := false
		if om.intFlat != nil {
			if om.intFlat.bits != nil {
				for wi, w := range om.intFlat.bits {
					if w != 0 {
						k = om.intFlat.base + int64(wi<<6) + int64(bits.TrailingZeros64(w))
						ok = true
						break
					}
				}
			} else if len(om.intFlat.keys) == 1 {
				k = om.intFlat.keys[0]
				if om.intFlat.vals != nil {
					v = om.intFlat.vals[0]
				}
				ok = true
			}
		} else if om.intOA != nil {
			for i := range om.intOA.slots {
				if om.intOA.slots[i].used == 1 {
					k, v, ok = om.intOA.slots[i].key, om.intOA.slots[i].val, true
					break
				}
			}
		} else if om.intRoot != nil && om.intRoot.leaf {
			k, v, ok = om.intRoot.keys[0], om.intRoot.vals[0], true
		} else if om.valRoot != nil && om.valRoot.leaf && om.valRoot.items[0].Key.Type == TypeInt {
			k, v, ok = om.valRoot.items[0].Key.IntVal, om.valRoot.items[0].Val, true
		}
		if ok {
			if isOrdUnitVal(v) && uint64(k) < 1024 {
				var b OrdMapIntTx
				b.mode = ordIntTxSmallBits
				b.unitVal = v
				b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
				b.size = 1
				return b
			}
			return OrdMapIntTx{
				mode:    ordIntTxAsc,
				ascKeys: []int64{k},
				ascVals: []Value{v},
				size:    1,
			}
		}
	}
	if om.intFlat != nil {
		if om.intFlat.bits != nil && om.intFlat.base == 0 && len(om.intFlat.bits) <= 16 {
			var b OrdMapIntTx
			b.mode = ordIntTxSmallBits
			copy(b.smallBits[:], om.intFlat.bits)
			b.size = om.size
			return b
		}
		if om.intFlat.vals != nil && len(om.intFlat.keys) > 0 && len(om.intFlat.keys) == len(om.intFlat.vals) {
			vals := make([]Value, len(om.intFlat.vals))
			copy(vals, om.intFlat.vals)
			if om.intFlat.dense {
				return OrdMapIntTx{
					mode:      ordIntTxDense,
					denseBase: om.intFlat.base,
					ascKeys:   om.intFlat.keys,
					ascVals:   vals,
					size:      om.size,
				}
			}
			return OrdMapIntTx{
				mode:    ordIntTxFlat,
				ascKeys: om.intFlat.keys,
				ascVals: vals,
				size:    om.size,
			}
		}
		tx := nextOrdMapTx()
		return OrdMapIntTx{
			mode:    ordIntTxTree,
			intRoot: om.materializeIntRoot(tx),
			size:    om.size,
			tx:      tx,
		}
	}
	if om.intOA != nil {
		tx := nextOrdMapTx()
		return OrdMapIntTx{
			mode:    ordIntTxTree,
			intRoot: om.materializeIntRoot(tx),
			size:    om.size,
			tx:      tx,
		}
	}
	return OrdMapIntTx{
		mode:    ordIntTxTree,
		intRoot: om.intRoot,
		valRoot: om.valRoot,
		size:    om.size,
		tx:      nextOrdMapTx(),
	}
}

func (b *OrdMapIntTx) Size() int {
	return b.size
}

func (b *OrdMapIntTx) spillToTree() {
	tx := nextOrdMapTx()
	var root *ordIntNode
	sz := 0
	switch b.mode {
	case ordIntTxSmallBits:
		ks := make([]int64, 0, b.size)
		for wi, w := range b.smallBits {
			base := int64(wi) << 6
			for w != 0 {
				tz := bits.TrailingZeros64(w)
				ks = append(ks, base+int64(tz))
				w &= w - 1
			}
		}
		if len(ks) > 0 {
			var vs []Value
			if b.unitVal != (Value{}) {
				vs = make([]Value, len(ks))
				for i := range vs {
					vs[i] = b.unitVal
				}
			}
			root = ordIntBulkLoad(ks, vs).intRoot
			sz = len(ks)
		}
		b.smallBits = [16]uint64{}
	case ordIntTxAsc, ordIntTxFlat:
		if len(b.ascKeys) > 0 {
			root = ordIntBulkLoad(b.ascKeys, b.ascVals).intRoot
			sz = len(b.ascKeys)
		}
		b.ascKeys = nil
		b.ascVals = nil
	case ordIntTxDense:
		n := len(b.ascVals)
		if n > 0 {
			ks := b.ascKeys
			if len(ks) != n {
				ks = make([]int64, n)
				for i := range ks {
					ks[i] = b.denseBase + int64(i)
				}
			}
			root = ordIntBulkLoad(ks, b.ascVals).intRoot
			sz = n
		}
		b.ascKeys = nil
		b.ascVals = nil
	}
	b.intRoot = root
	b.size = sz
	b.tx = tx
	b.mode = ordIntTxTree
}

func (b *OrdMapIntTx) LookupFast(k int64) (Value, bool, bool) {
	if b.mode == ordIntTxDense {
		if i := uint64(k - b.denseBase); i < uint64(len(b.ascVals)) {
			return b.ascVals[i], true, true
		}
		return Value{}, false, true
	}
	return Value{}, false, false
}

func (b *OrdMapIntTx) Lookup(k int64) (Value, bool) {
	if i := uint64(k - b.denseBase); b.mode == ordIntTxDense && i < uint64(len(b.ascVals)) {
		return b.ascVals[i], true
	}
	return b.lookupSlow(k)
}

//go:noinline
func (b *OrdMapIntTx) lookupSlow(k int64) (Value, bool) {
	if b.size == 0 || b.mode == ordIntTxDense {
		return Value{}, false
	}
	switch b.mode {
	case ordIntTxSmallBits:
		if uint64(k) < 1024 {
			if (b.smallBits[uint64(k)>>6]>>(uint64(k)&63))&1 != 0 {
				return b.unitVal, true
			}
		}
		return Value{}, false
	case ordIntTxAsc, ordIntTxFlat:
		ks := b.ascKeys
		lo, hi := 0, len(ks)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if ks[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < len(ks) && ks[lo] == k {
			return b.ascVals[lo], true
		}
		return Value{}, false
	default:
		if b.valRoot != nil {
			return b.valRoot.lookupCmp(Int(k), ordIntCmp)
		}
		if b.intRoot != nil {
			return b.intRoot.lookup(k)
		}
		return Value{}, false
	}
}

func (b *OrdMapIntTx) MemberFast(k int64) (bool, bool) {
	if b.mode == ordIntTxSmallBits && uint64(k) < 1024 {
		return (b.smallBits[uint64(k)>>6]>>(uint64(k)&63))&1 != 0, true
	}
	return false, false
}

func (b *OrdMapIntTx) Member(k int64) bool {
	if u := uint64(k); b.mode == ordIntTxSmallBits {
		return u < 1024 && (b.smallBits[u>>6]>>(u&63))&1 != 0
	}
	return b.memberSlow(k)
}

//go:noinline
func (b *OrdMapIntTx) memberSlow(k int64) bool {
	_, ok := b.Lookup(k)
	return ok
}

func (b *OrdMapIntTx) InsertDenseFast(k int64, v Value) bool {
	if i := uint64(k - b.denseBase); b.mode == ordIntTxDense && i < uint64(len(b.ascVals)) {
		b.ascVals[i] = v
		return true
	}
	return false
}

func (b *OrdMapIntTx) InsertSmallBitsFast(k int64, v Value) bool {
	if u := uint64(k); b.mode == ordIntTxSmallBits && u < 1024 && v == b.unitVal {
		w := b.smallBits[u>>6]
		b.size += int((^w >> (u & 63)) & 1)
		b.smallBits[u>>6] = w | (uint64(1) << (u & 63))
		return true
	}
	return false
}

func (b *OrdMapIntTx) Insert(k int64, v Value) {
	switch b.mode {
	case ordIntTxEmpty:
		if isOrdUnitVal(v) && uint64(k) < 1024 {
			b.mode = ordIntTxSmallBits
			b.unitVal = v
			b.smallBits[uint64(k)>>6] = uint64(1) << (uint64(k) & 63)
			b.size = 1
			return
		}
		b.mode = ordIntTxAsc
		b.ascKeys = append(b.ascKeys, k)
		b.ascVals = append(b.ascVals, v)
		b.size = 1
	case ordIntTxSmallBits:
		if uint64(k) < 1024 && (v == b.unitVal || isOrdUnitVal(v)) {
			wi := uint64(k) >> 6
			bit := uint64(1) << (uint64(k) & 63)
			if b.smallBits[wi]&bit == 0 {
				b.smallBits[wi] |= bit
				b.size++
			}
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxAsc:
		last := len(b.ascKeys) - 1
		if k > b.ascKeys[last] {
			b.ascKeys = append(b.ascKeys, k)
			b.ascVals = append(b.ascVals, v)
			b.size++
			return
		}
		if k == b.ascKeys[last] {
			b.ascVals[last] = v
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxDense:
		idx := uint64(k) - uint64(b.denseBase)
		if idx < uint64(len(b.ascVals)) {
			b.ascVals[idx] = v
			return
		}
		n := len(b.ascVals)
		if idx == uint64(n) && n > 0 && k > b.denseBase+int64(n-1) {
			b.ascVals = append(b.ascVals, v)
			b.ascKeys = nil
			b.size++
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	case ordIntTxFlat:
		ks := b.ascKeys
		lo, hi := 0, len(ks)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if ks[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < len(ks) && ks[lo] == k {
			b.ascVals[lo] = v
			return
		}
		b.spillToTree()
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	default:
		if b.valRoot != nil {
			b.valRoot, b.size = ordValRootInsertCmp(b.valRoot, b.size, Int(k), v, ordIntCmp, false, b.tx)
			return
		}
		b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, v, b.tx)
	}
}

func (b *OrdMapIntTx) Delete(k int64) {
	if b.size == 0 {
		return
	}
	switch b.mode {
	case ordIntTxSmallBits:
		if uint64(k) < 1024 {
			wi := uint64(k) >> 6
			bit := uint64(1) << (uint64(k) & 63)
			if b.smallBits[wi]&bit != 0 {
				b.smallBits[wi] &^= bit
				b.size--
			}
		}
	case ordIntTxDense:
		if uint64(k)-uint64(b.denseBase) >= uint64(len(b.ascVals)) {
			return
		}
		b.spillToTree()
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	case ordIntTxAsc, ordIntTxFlat:
		b.spillToTree()
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	default:
		if b.valRoot != nil {
			b.valRoot, b.size, _ = ordValRootDeleteCmp(b.valRoot, b.size, Int(k), ordIntCmp, b.tx)
			return
		}
		b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
	}
}

func (b *OrdMapIntTx) Alter(k int64, f func(Value, bool) (Value, bool)) {
	if b.mode == ordIntTxTree && b.intRoot != nil && b.valRoot == nil {
		cur := b.intRoot
		for cur != nil {
			i, found := cur.find(k)
			if found {
				nv, keep := f(cur.vals[i], true)
				if keep {
					if cur.owner == b.tx {
						cur.vals[i] = nv
					} else {
						b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, nv, b.tx)
					}
				} else {
					b.intRoot, b.size, _ = ordIntRootDelete(b.intRoot, b.size, k, b.tx)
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
			b.intRoot, b.size = ordIntRootInsert(b.intRoot, b.size, k, nv, b.tx)
		}
		return
	}
	oldV, ok := b.Lookup(k)
	nv, keep := f(oldV, ok)
	if keep {
		b.Insert(k, nv)
	} else if ok {
		b.Delete(k)
	}
}

func (b *OrdMapIntTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	switch b.mode {
	case ordIntTxSmallBits:
		hi := 15
		for hi > 0 && b.smallBits[hi] == 0 {
			hi--
		}
		words := make([]uint64, hi+1)
		copy(words, b.smallBits[:hi+1])
		return OrdMapVal(&OrdMap{
			intFlat: &ordIntFlat{bits: words, base: 0},
			size:    b.size,
			setOnly: true,
		})
	case ordIntTxDense:
		n := len(b.ascVals)
		ks := b.ascKeys
		if len(ks) != n {
			ks = make([]int64, n)
			for i := range ks {
				ks[i] = b.denseBase + int64(i)
			}
		}
		return OrdMapVal(&OrdMap{
			intFlat: &ordIntFlat{keys: ks, vals: b.ascVals, base: b.denseBase, dense: true},
			size:    n,
		})
	case ordIntTxAsc, ordIntTxFlat:
		return OrdMapVal(ordIntFlatFromSorted(b.ascKeys, b.ascVals))
	default:
		return OrdMapVal(&OrdMap{intRoot: b.intRoot, valRoot: b.valRoot, size: b.size})
	}
}

func OrdMapAlterInt(k int64, m Value, f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupInt(k, m)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertInt(k, nv, m)
	}
	if ok {
		return OrdMapDeleteInt(k, m)
	}
	return m
}

// --- Public String-keyed OrdMap API ---

func OrdMapLookupStr(k string, m Value) (Value, bool) {
	if m.Type == TypeOrdMapTinyStrInt {
		return ordStrTinyIntLookup(m, k)
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.strShort != nil {
			return om.strShort.lookup(k)
		}
		if om.strOA != nil {
			return om.strOA.lookup(k)
		}
		if om.typedOA != nil {
			return om.typedOA.lookupStr(k)
		}
		if om.size == 0 {
			return Value{}, false
		}
		if om.valRoot != nil {
			return om.valRoot.lookupStr(k)
		}
		return Value{}, false
	}
	return ordMapLookupStrSlow(k, m)
}

//go:noinline
func ordMapLookupStrSlow(k string, m Value) (Value, bool) {
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.strOA != nil {
		return om.strOA.lookup(k)
	}
	if om.valRoot != nil {
		return om.valRoot.lookupStr(k)
	}
	return Value{}, false
}

type ordMapSmallStr1 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [1]ordStrEntry
}

type ordMapSmallStr2 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [2]ordStrEntry
}

type ordMapSmallStr4 struct {
	m       OrdMap
	oa      ordStrOAMap
	entries [4]ordStrEntry
}

func makeOrdMapSmallStr(entries []ordStrEntry) Value {
	n := len(entries)
	switch n {
	case 1:
		box := new(ordMapSmallStr1)
		box.entries[0] = entries[0]
		box.oa.entries = box.entries[:1]
		box.oa.size = 1
		box.m.strOA = &box.oa
		box.m.size = 1
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	case 2:
		box := new(ordMapSmallStr2)
		box.entries[0] = entries[0]
		box.entries[1] = entries[1]
		box.oa.entries = box.entries[:2]
		box.oa.size = 2
		box.m.strOA = &box.oa
		box.m.size = 2
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	default:
		box := new(ordMapSmallStr4)
		copy(box.entries[:n], entries)
		box.oa.entries = box.entries[:n]
		box.oa.size = n
		box.m.strOA = &box.oa
		box.m.size = n
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	}
}

func OrdMapInsertStrIfAbsent(k string, v Value, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.strShort != nil && len(k) <= 7 {
			if om.strShort.insertIfAbsent(k, v) {
				om.size = om.strShort.size
				om.setOnly = om.strShort.valKind == ordStrShortValUnit
				return m, true
			}
			return m, false
		}
	}
	return ordMapInsertStrIfAbsentSlow(k, v, m)
}

//go:noinline
func (m *ordStrShortMap) insertPackedIntGrow(om *OrdMap, pk uint64, v int64) {
	nextCap := len(m.intSlots) << 1
	if len(m.intSlots) < 256 {
		nextCap = len(m.intSlots) << 2
	}
	m.rehash(nextCap)
	slots := m.intSlots
	mask := m.mask
	idx := (pk * 0x9e3779b97f4a7c15) >> m.shift
	for slots[idx].pk != 0 {
		idx = (idx + 1) & mask
	}
	slots[idx] = ordStrShortIntSlot{pk: pk, val: v}
	m.size++
	om.size = m.size
	om.setOnly = false
}

//go:noinline
func ordMapInsertPackedStrIntIfAbsentSlow(pk uint64, v int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if ss := om.strShort; om.tx != 0 && ss != nil && ss.intSlots != nil {
			slots := ss.intSlots
			mask := ss.mask
			idx := (pk * 0x9e3779b97f4a7c15) >> ss.shift
			for {
				sl := &slots[idx]
				if sl.pk == pk {
					return m, false
				}
				if sl.pk == 0 {
					ss.insertPackedIntGrow(om, pk, v)
					return m, true
				}
				idx = (idx + 1) & mask
			}
		}
	}
	return ordMapInsertStrIfAbsentSlow(unpackStr7(pk), Int(v), m)
}

func OrdMapInsertPackedStrIntIfAbsent(pk uint64, v int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if ss := om.strShort; om.tx != 0 && ss != nil && ss.intSlots != nil && (ss.size+1)*2 <= len(ss.intSlots) {
			base := unsafe.Pointer(unsafe.SliceData(ss.intSlots))
			mask := ss.mask
			for idx := ((pk * 0x9e3779b97f4a7c15) >> ss.shift) & mask; ; idx = (idx + 1) & mask {
				sl := (*ordStrShortIntSlot)(unsafe.Add(base, idx<<4))
				if sl.pk == pk {
					return m, false
				}
				if sl.pk == 0 {
					sl.pk = pk
					sl.val = v
					ss.size++
					om.size = ss.size
					om.setOnly = false
					return m, true
				}
			}
		}
	}
	return ordMapInsertPackedStrIntIfAbsentSlow(pk, v, m)
}

func OrdMapInsertStrIntIfAbsent(k string, v int64, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.strShort != nil && om.strShort.intSlots != nil && len(k) <= 7 {
			ss := om.strShort
			pk := packStr7(k)
			slots := ss.intSlots
			mask := ss.mask
			idx := (pk * 0x9e3779b97f4a7c15) >> ss.shift
			for {
				sl := &slots[idx]
				if sl.pk == pk {
					return m, false
				}
				if sl.pk == 0 {
					if (ss.size+1)*2 > len(slots) {
						ss.insertPackedIntGrow(om, pk, v)
						return m, true
					}
					sl.pk = pk
					sl.val = v
					ss.size++
					om.size = ss.size
					om.setOnly = false
					return m, true
				}
				idx = (idx + 1) & mask
			}
		}
	}
	return ordMapInsertStrIfAbsentSlow(k, Int(v), m)
}

//go:noinline
func ordMapInsertStrIfAbsentSlow(k string, v Value, m Value) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.strShort != nil {
				if om.strShort.has(k) {
					return m, false
				}
				om.strShort.materializeInto(om)
				om.strShort = nil
			}
			if om.strOA != nil {
				if om.strOA.putIfAbsent(k, v) {
					if om.strOA.sorted.Load() != nil {
						om.strOA.sorted.Store(nil)
					}
					om.size = om.strOA.size
					om.setOnly = false
					return m, true
				}
				return m, false
			}
			if om.size == 0 && om.typedOA == nil {
				if len(k) <= 7 {
					vk := ordStrShortValBoxed
					if isOrdUnitVal(v) {
						vk = ordStrShortValUnit
					} else if v.Type == TypeInt {
						vk = ordStrShortValInt
					}
					ss := newOrdStrShortMap(16, vk)
					ss.insert(k, v)
					om.strShort = ss
					om.strOA = nil
					om.intRoot = nil
					om.valRoot = nil
					om.tupleIIRoot = nil
					om.intFlat = nil
					om.intOA = nil
					om.intIntOA = nil
					om.intIntDense = nil
					om.tupleIIOA = nil
					om.tupleIS = nil
					om.size = 1
					om.setOnly = vk == ordStrShortValUnit
					return m, true
				}
				oa := newOrdStrOAMap(16)
				oa.putIfAbsent(k, v)
				om.strOA = oa
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.intIntOA = nil
					om.intIntDense = nil
				om.tupleIIOA = nil
				om.tupleIS = nil
				om.size = oa.size
				om.setOnly = false
				return m, true
			}
		}
	}
	if OrdMapMemberStr(k, m) {
		return m, false
	}
	return OrdMapInsertStr(k, v, m), true
}

func OrdMapInsertStr(k string, v Value, m Value) Value {
	if m.Type == TypeOrdMapTinyStrInt {
		return ordStrTinyIntInsert(m, k, v)
	}
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 && om.strShort != nil && len(k) <= 7 {
			if om.strShort.insert(k, v) {
				om.size = om.strShort.size
			}
			om.setOnly = om.strShort.valKind == ordStrShortValUnit
			return m
		}
		if om.tx == 0 && om.size == 0 && len(k) <= 7 && v.Type == TypeInt {
			return Value{Type: TypeOrdMapTinyStrInt, IntVal: 1, UnsafePtr: unsafe.Pointer(&ordStrTinyInt{pk: packStr7(k), val: v.IntVal})}
		}
	}
	return ordMapInsertStrSlow(k, v, m)
}

//go:noinline
func ordMapInsertStrSlow(k string, v Value, m Value) Value {
	om := AsOrdMap(m)
	if om.tx != 0 {
		if om.strOA != nil {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			if om.strOA.sorted.Load() != nil {
				om.strOA.sorted.Store(nil)
			}
			om.strOA.putRaw(k, v, ordStrHash32(k))
			om.size = om.strOA.size
			om.setOnly = false
			return m
		}
		if om.size == 0 {
			if len(k) <= 7 {
				vk := ordStrShortValBoxed
				if isOrdUnitVal(v) {
					vk = ordStrShortValUnit
				} else if v.Type == TypeInt {
					vk = ordStrShortValInt
				}
				ss := newOrdStrShortMap(16, vk)
				ss.insert(k, v)
				om.strShort = ss
				om.strOA = nil
				om.intRoot = nil
				om.valRoot = nil
				om.tupleIIRoot = nil
				om.intFlat = nil
				om.intOA = nil
				om.intIntOA = nil
					om.intIntDense = nil
				om.tupleIIOA = nil
				om.tupleIS = nil
				om.size = 1
				om.setOnly = vk == ordStrShortValUnit
				return m
			}
			oa := newOrdStrOAMap(16)
			oa.putRaw(k, v, ordStrHash32(k))
			om.strOA = oa
			om.intRoot = nil
			om.valRoot = nil
			om.tupleIIRoot = nil
			om.intFlat = nil
			om.intOA = nil
			om.intIntOA = nil
					om.intIntDense = nil
			om.tupleIIOA = nil
			om.tupleIS = nil
			om.size = oa.size
			om.setOnly = false
			return m
		}
		if om.valRoot != nil {
			om.valRoot, om.size = ordValRootInsertStr(om.valRoot, om.size, k, Str(k), v, om.tx)
			om.setOnly = false
			return m
		}
		oa := newOrdStrOAMap(16)
		oa.putRaw(k, v, ordStrHash32(k))
		om.strOA = oa
		om.size = oa.size
		om.setOnly = false
		return m
	}
	if om.size == 0 {
		box := new(ordMapSmallStr1)
		box.entries[0] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
		box.oa.entries = box.entries[:1]
		box.oa.size = 1
		box.m.strOA = &box.oa
		box.m.size = 1
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&box.m)}
	}
	if om.strOA != nil {
		if om.strOA.slots == nil && om.size < 4 {
			src := om.strOA.entries
			var tmp [4]ordStrEntry
			copy(tmp[:], src)
			for i := range src {
				if src[i].key == k {
					tmp[i].val = v
					return makeOrdMapSmallStr(tmp[:len(src)])
				}
			}
			tmp[len(src)] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
			return makeOrdMapSmallStr(tmp[:len(src)+1])
		}
		root := om.materializeValRoot()
		nr, ns := ordValRootInsertStr(root, om.size, k, Str(k), v, 0)
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	if om.valRoot != nil && om.valRoot.leaf && int(om.valRoot.n) < 4 {
		vr := om.valRoot
		cnt := int(vr.n)
		allStr := true
		for i := 0; i < cnt; i++ {
			if vr.items[i].Key.Type != TypeString {
				allStr = false
				break
			}
		}
		if allStr {
			var tmp [4]ordStrEntry
			n := 0
			replaced := false
			for i := 0; i < cnt; i++ {
				ik := ordValStrKey(vr.items[i].Key)
				if ik == k {
					tmp[n] = ordStrEntry{hash: ordStrHash32(ik), key: ik, val: v}
					replaced = true
				} else {
					tmp[n] = ordStrEntry{hash: ordStrHash32(ik), key: ik, val: vr.items[i].Val}
				}
				n++
			}
			if !replaced {
				tmp[n] = ordStrEntry{hash: ordStrHash32(k), key: k, val: v}
				n++
			}
			return makeOrdMapSmallStr(tmp[:n])
		}
	}
	nr, ns := ordValRootInsertStr(om.valRoot, om.size, k, Str(k), v, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteStr(k string, m Value) Value {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tx != 0 {
			if om.strShort != nil {
				if om.strShort.del(k) {
					om.size--
				}
				return m
			}
			if om.typedOA != nil {
				if om.typedOA.delStr(k) {
					om.size--
				}
				return m
			}
		}
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tx != 0 {
		if om.strOA != nil {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			if om.strOA.sorted.Load() != nil {
				om.strOA.sorted.Store(nil)
			}
			om.strOA.deleteKey(k)
			om.size = om.strOA.size
			return m
		}
		if om.valRoot != nil {
			nr, ns, del := ordValRootDeleteStr(om.valRoot, om.size, k, om.tx)
			if del {
				om.valRoot = nr
				om.size = ns
			}
			return m
		}
		return m
	}
	if om.strOA != nil {
		if _, ok := om.strOA.lookup(k); !ok {
			return m
		}
		root := om.materializeValRoot()
		nr, ns, del := ordValRootDeleteStr(root, om.size, k, 0)
		if !del {
			return m
		}
		return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
	}
	if om.valRoot == nil {
		return m
	}
	nr, ns, del := ordValRootDeleteStr(om.valRoot, om.size, k, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

type OrdMapStrTx struct {
	oa   *ordStrOAMap
	root *ordValNode
	size int
	tx   uint64
}

func OrdMapBeginStr(m Value) OrdMapStrTx {
	return OrdMapBeginStrCap(m, 16, false)
}

func OrdMapBeginStrCap(m Value, capHint int, take bool) OrdMapStrTx {
	om := AsOrdMap(m)
	if om.size == 0 {
		if capHint > 512 {
			capHint = 512
		}
		return OrdMapStrTx{oa: newOrdStrOAMap(capHint)}
	}
	if om.strOA != nil {
		if take {
			if om.strOA.slots == nil {
				om.strOA.grow()
			}
			om.strOA.sorted.Store(nil)
			return OrdMapStrTx{oa: om.strOA, size: om.size}
		}
		return OrdMapStrTx{oa: om.strOA.clone(), size: om.size}
	}
	return OrdMapStrTx{root: om.valRoot, size: om.size, tx: nextOrdMapTx()}
}

func (b *OrdMapStrTx) Lookup(k string) (Value, bool) {
	if b.size == 0 {
		return Value{}, false
	}
	if b.oa != nil {
		return b.oa.lookup(k)
	}
	if b.root == nil {
		return Value{}, false
	}
	return b.root.lookupStr(k)
}

func (b *OrdMapStrTx) Insert(k string, v Value) {
	if b.oa != nil {
		b.oa.putRaw(k, v, ordStrHash32(k))
		b.size = b.oa.size
		return
	}
	b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), v, b.tx)
}

func (b *OrdMapStrTx) Delete(k string) {
	if b.size == 0 {
		return
	}
	if b.oa != nil {
		b.oa.deleteKey(k)
		b.size = b.oa.size
		return
	}
	b.root, b.size, _ = ordValRootDeleteStr(b.root, b.size, k, b.tx)
}

func (b *OrdMapStrTx) Alter(k string, f func(Value, bool) (Value, bool)) {
	if b.oa != nil {
		oldV, ok := b.oa.lookup(k)
		nv, keep := f(oldV, ok)
		if keep {
			b.oa.putRaw(k, nv, ordStrHash32(k))
		} else if ok {
			b.oa.deleteKey(k)
		}
		b.size = b.oa.size
		return
	}
	cur := b.root
	for cur != nil {
		i, found := cur.findStr(k)
		if found {
			nv, keep := f(cur.items[i].Val, true)
			if keep {
				if cur.owner == b.tx {
					cur.items[i].Val = nv
				} else {
					b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), nv, b.tx)
				}
			} else {
				b.root, b.size, _ = ordValRootDeleteStr(b.root, b.size, k, b.tx)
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
		b.root, b.size = ordValRootInsertStr(b.root, b.size, k, Str(k), nv, b.tx)
	}
}

func (b *OrdMapStrTx) Finish() Value {
	if b.size == 0 {
		return OrdMapEmptyVal
	}
	if b.oa != nil {
		return OrdMapVal(&OrdMap{strOA: b.oa, size: b.size})
	}
	return OrdMapVal(&OrdMap{valRoot: b.root, size: b.size})
}

func ordValStrKey(v Value) string {
	if v.Type == TypeString && v.UnsafePtr != nil {
		return unsafe.String((*byte)(v.UnsafePtr), int(v.IntVal))
	}
	return v.StrVal()
}

func (m *ordStrOAMap) putValNodeCombine(n *ordValNode, combine func(Value, Value) Value) {
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			it := &n.items[i]
			k := ordValStrKey(it.Key)
			m.putCombine(k, it.Val, ordStrHash32(k), combine, false)
		}
		return
	}
	for i := 0; i < cnt; i++ {
		m.putValNodeCombine(n.children[i], combine)
		it := &n.items[i]
		k := ordValStrKey(it.Key)
		m.putCombine(k, it.Val, ordStrHash32(k), combine, false)
	}
	m.putValNodeCombine(n.children[cnt], combine)
}

func (b *OrdMapStrTx) UnionStr(otherVal Value) {
	if otherVal.UnsafePtr == nil || (otherVal.Type != TypeOrdMap && otherVal.Type != TypeOrdMapTinyStrInt) {
		return
	}
	if otherVal.Type == TypeOrdMapTinyStrInt {
		if oa := b.oa; oa != nil && oa.slots != nil {
			for p := (*ordStrTinyInt)(otherVal.UnsafePtr); p != nil; p = p.parent {
				k := unpackStr7(p.pk)
				oa.putCombine(k, Int(p.val), ordStrHash32(k), nil, false)
			}
			b.size = oa.size
			return
		}
	}
	other := AsOrdMap(otherVal)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombine(k, it.Val, ordStrHash32(k), nil, false)
			}
			b.size = oa.size
			return
		}
		if other.strOA != nil {
			entries := other.strOA.entries
			for i := range entries {
				if h := entries[i].hash; h != 0 {
					oa.putCombine(entries[i].key, entries[i].val, h, nil, false)
				}
			}
		} else if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, nil)
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, nil, false, false, b.tx)
}

func (b *OrdMapStrTx) UnionWithStr(otherVal Value, combine func(Value, Value) Value) {
	if otherVal.UnsafePtr == nil || (otherVal.Type != TypeOrdMap && otherVal.Type != TypeOrdMapTinyStrInt) {
		return
	}
	if otherVal.Type == TypeOrdMapTinyStrInt {
		if oa := b.oa; oa != nil && oa.slots != nil {
			for p := (*ordStrTinyInt)(otherVal.UnsafePtr); p != nil; p = p.parent {
				k := unpackStr7(p.pk)
				oa.putCombine(k, Int(p.val), ordStrHash32(k), combine, false)
			}
			b.size = oa.size
			return
		}
	}
	other := AsOrdMap(otherVal)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombine(k, it.Val, ordStrHash32(k), combine, false)
			}
			b.size = oa.size
			return
		}
		if other.strOA != nil {
			entries := other.strOA.entries
			for i := range entries {
				if h := entries[i].hash; h != 0 {
					oa.putCombine(entries[i].key, entries[i].val, h, combine, false)
				}
			}
		} else if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, combine)
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, combine, false, true, b.tx)
}

func (b *OrdMapStrTx) UnionWithStrIntAdd(otherVal Value) {
	if otherVal.UnsafePtr == nil || (otherVal.Type != TypeOrdMap && otherVal.Type != TypeOrdMapTinyStrInt) {
		return
	}
	if otherVal.Type == TypeOrdMapTinyStrInt {
		if oa := b.oa; oa != nil && oa.slots != nil {
			slots := oa.slots
			mask := oa.mask
			entries := oa.entries
			var buf [8]byte
			for p := (*ordStrTinyInt)(otherVal.UnsafePtr); p != nil; p = p.parent {
				kn := unpackStr7Buf(p.pk, &buf)
				var h uint32
				if kn >= 4 {
					h = ordStrHash32_4to8(buf[:kn])
				} else {
					h = ordStrHash32(unsafe.String(&buf[0], kn))
				}
				htag := uint64(h) << 32
				kp := &buf[0]
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						if len(entries)*2 >= len(slots) {
							oa.grow()
							slots = oa.slots
							mask = oa.mask
							entries = oa.entries
							idx = h & mask
							for slots[idx] != 0 {
								idx = (idx + 1) & mask
							}
						}
						k := string(buf[:kn])
						entries = append(entries, ordStrEntry{hash: h, key: k, val: Int(p.val)})
						oa.entries = entries
						slots[idx] = htag | uint64(len(entries))
						oa.size++
						break
					}
					if (sl & 0xffffffff00000000) == htag {
						e := &entries[uint32(sl)-1]
						ek := e.key
						eq := len(ek) == kn
						if eq && kn > 0 {
							ep := unsafe.StringData(ek)
							if kn >= 4 {
								p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
								off := uintptr(kn - 4)
								eq = *(*uint32)(p1) == *(*uint32)(p2) &&
									*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
							} else {
								ba := unsafe.Slice(ep, kn)
								for j := 0; j < kn; j++ {
									if ba[j] != buf[j] {
										eq = false
										break
									}
								}
							}
						}
						if eq {
							e.val = Int(IntAdd(e.val.IntVal, p.val))
							break
						}
					}
					idx = (idx + 1) & mask
				}
			}
			b.size = oa.size
			return
		}
	}
	other := AsOrdMap(otherVal)
	if other.size == 0 {
		return
	}
	if oa := b.oa; oa != nil {
		if other.strOA != nil {
			src := other.strOA.entries
			slots := oa.slots
			mask := oa.mask
			entries := oa.entries
			for i := range src {
				h := src[i].hash
				if h == 0 {
					continue
				}
				k := src[i].key
				v := src[i].val
				htag := uint64(h) << 32
				kn := len(k)
				kp := unsafe.StringData(k)
				idx := h & mask
				for {
					sl := slots[idx]
					if sl == 0 {
						if len(entries)*2 >= len(slots) {
							oa.grow()
							slots = oa.slots
							mask = oa.mask
							entries = oa.entries
							idx = h & mask
							for slots[idx] != 0 {
								idx = (idx + 1) & mask
							}
						}
						entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
						oa.entries = entries
						slots[idx] = htag | uint64(len(entries))
						oa.size++
						break
					}
					if (sl & 0xffffffff00000000) == htag {
						e := &entries[uint32(sl)-1]
						ek := e.key
						eq := len(ek) == kn
						if eq && kn > 0 {
							ep := unsafe.StringData(ek)
							if ep != kp {
								if kn <= 8 {
									if kn >= 4 {
										p1, p2 := unsafe.Pointer(ep), unsafe.Pointer(kp)
										off := uintptr(kn - 4)
										eq = *(*uint32)(p1) == *(*uint32)(p2) &&
											*(*uint32)(unsafe.Add(p1, off)) == *(*uint32)(unsafe.Add(p2, off))
									} else {
										ba := unsafe.Slice(ep, kn)
										bb := unsafe.Slice(kp, kn)
										eq = ba[0] == bb[0] && ba[kn>>1] == bb[kn>>1] && ba[kn-1] == bb[kn-1]
									}
								} else {
									eq = ek == k
								}
							}
						}
						if eq {
							e.val.Type = TypeInt
							e.val.IntVal = int64(int32(e.val.IntVal + v.IntVal))
							e.val.UnsafePtr = nil
							break
						}
					}
					idx = (idx + 1) & mask
				}
			}
			b.size = oa.size
			return
		}
		if vr := other.valRoot; vr != nil && vr.leaf {
			cnt := int(vr.n)
			for i := 0; i < cnt; i++ {
				it := &vr.items[i]
				k := ordValStrKey(it.Key)
				oa.putCombineIntAdd(k, it.Val, ordStrHash32(k))
			}
			b.size = oa.size
			return
		}
		if other.valRoot != nil {
			oa.putValNodeCombine(other.valRoot, func(a, b Value) Value {
				return Int(IntAdd(a.IntVal, b.IntVal))
			})
		}
		b.size = oa.size
		return
	}
	b.root, b.size = ordValRootInsertOrdMapStr(b.root, b.size, other, func(a, b Value) Value {
		return Int(IntAdd(a.IntVal, b.IntVal))
	}, false, true, b.tx)
}

func OrdMapAlterStr(k string, m Value, f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupStr(k, m)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertStr(k, nv, m)
	}
	if ok {
		return OrdMapDeleteStr(k, m)
	}
	return m
}

// --- Public Tuple (Int, String)-keyed OrdMap API (canonical ordTuple ordInt ordString) ---

func ordTupleIntStrCmp(a, b Value, extract func(Value) (int64, string)) int {
	a0, a1 := extract(a)
	b0, b1 := extract(b)
	if a0 < b0 {
		return -1
	}
	if a0 > b0 {
		return 1
	}
	if a1 < b1 {
		return -1
	}
	if a1 > b1 {
		return 1
	}
	return 0
}

func (m *OrdMap) lookupTupleIntStrSlow(k0 int64, k1 string, extract func(Value) (int64, string)) (Value, bool) {
	if m.valRoot == nil {
		return Value{}, false
	}
	cur := m.valRoot
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			m0, m1 := extract(cur.items[mid].Key)
			if k0 > m0 || (k0 == m0 && k1 > m1) {
				lo = mid + 1
			} else if k0 < m0 || k1 < m1 {
				hi = mid
			} else {
				return cur.items[mid].Val, true
			}
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func OrdMapLookupTupleIntStr(k0 int64, k1 string, m Value, extract func(Value) (int64, string)) (Value, bool) {
	if m.Type == TypeOrdMap && m.UnsafePtr != nil {
		om := (*OrdMap)(m.UnsafePtr)
		if om.tupleIS != nil {
			return om.tupleIS.lookup(k0, k1)
		}
		if om.size == 0 {
			return Value{}, false
		}
		return om.lookupTupleIntStrSlow(k0, k1, extract)
	}
	om := AsOrdMap(m)
	if om.size == 0 {
		return Value{}, false
	}
	if om.tupleIS != nil {
		return om.tupleIS.lookup(k0, k1)
	}
	return om.lookupTupleIntStrSlow(k0, k1, extract)
}

func OrdMapMemberTupleIntStr(k0 int64, k1 string, m Value, extract func(Value) (int64, string)) bool {
	_, ok := OrdMapLookupTupleIntStr(k0, k1, m, extract)
	return ok
}

func OrdMapInsertTupleIntStr(k0 int64, k1 string, keyVal, v, m Value, extract func(Value) (int64, string)) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		oa := newOrdTupleISOAMap(8)
		oa.put(k0, k1, keyVal, v)
		return OrdMapVal(&OrdMap{tupleIS: oa, size: 1})
	}
	if om.tupleIS != nil && om.size <= 32 {
		oa := om.tupleIS.clone()
		oa.put(k0, k1, keyVal, v)
		return OrdMapVal(&OrdMap{tupleIS: oa, size: oa.size})
	}
	root := om.materializeValRoot()
	cmp := func(a, b Value) int { return ordTupleIntStrCmp(a, b, extract) }
	nr, ns := ordValRootInsertCmp(root, om.size, keyVal, v, cmp, false, 0)
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapDeleteTupleIntStr(k0 int64, k1 string, keyVal, m Value, extract func(Value) (int64, string)) Value {
	om := AsOrdMap(m)
	if om.size == 0 {
		return m
	}
	if om.tupleIS != nil {
		if _, ok := om.tupleIS.lookup(k0, k1); !ok {
			return m
		}
		if om.size <= 32 {
			oa := om.tupleIS.clone()
			oa.deleteKey(k0, k1)
			return OrdMapVal(&OrdMap{tupleIS: oa, size: oa.size})
		}
	}
	root := om.materializeValRoot()
	cmp := func(a, b Value) int { return ordTupleIntStrCmp(a, b, extract) }
	nr, ns, del := ordValRootDeleteCmp(root, om.size, keyVal, cmp, 0)
	if !del {
		return m
	}
	return OrdMapVal(&OrdMap{valRoot: nr, size: ns})
}

func OrdMapAlterTupleIntStr(k0 int64, k1 string, keyVal, m Value, extract func(Value) (int64, string), f func(Value, bool) (Value, bool)) Value {
	oldV, ok := OrdMapLookupTupleIntStr(k0, k1, m, extract)
	nv, keep := f(oldV, ok)
	if keep {
		return OrdMapInsertTupleIntStr(k0, k1, keyVal, nv, m, extract)
	}
	if ok {
		return OrdMapDeleteTupleIntStr(k0, k1, keyVal, m, extract)
	}
	return m
}
