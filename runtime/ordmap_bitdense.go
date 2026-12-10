package gopurs_runtime

import (
	"math/bits"
	"sync"
	"unsafe"
)

// ============================================================================
// Bitset-Indexed Sliding-Window Dense Int Maps (Typed V and Pointer-Free Int)
// ============================================================================
//
// ordIntTypedBitDense[V] and ordIntIntBitDense store owned Int-keyed maps whose
// active key span fits inside a bounded power-of-two window [base, base+cap)
// (starting at 64 slots = 1 uint64 word).
//
// Operations:
//   - lookup / lookupSlot / insert / delete: O(1) direct indexing, zero hashing
//   - findMin / findMax: O(words) via bits.TrailingZeros64 / bits.LeadingZeros64
//   - sorted iteration / foldl: strictly ascending key order with zero sorting
//   - sliding window: monotonic key progressions (e.g. timestamps/ticks) shift
//     base rightward in place with zero allocations once leading words empty
//   - spill: transparently promotes to OA/BTree if the active key span exceeds
//     maxCap, preserving O(N) memory for sparse 64-bit keys.

func alignBitDenseBase(k int64) int64 {
	return k &^ 63
}

func TrailingZeros64(x uint64) int {
	return bits.TrailingZeros64(x)
}

func ordIntTypedBitDenseMaxCap[V any]() int {
	var z V
	sz := unsafe.Sizeof(z)
	if sz <= 16 {
		return 4096
	}
	if sz <= 32 {
		return 2048
	}
	return 512
}

type ordIntTypedBitDense[V any] struct {
	base      int64
	bits      []uint64
	vals      []V
	size      int
	boxV      func(V) Value
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntTypedBitDense[V any](firstKey int64, boxV func(V) Value) *ordIntTypedBitDense[V] {
	return &ordIntTypedBitDense[V]{
		base: alignBitDenseBase(firstKey),
		bits: make([]uint64, 1),
		vals: make([]V, 64),
		boxV: boxV,
	}
}

func (d *ordIntTypedBitDense[V]) cloneTyped() *ordIntTypedBitDense[V] {
	bitsCopy := make([]uint64, len(d.bits))
	copy(bitsCopy, d.bits)
	valsCopy := make([]V, len(d.vals))
	copy(valsCopy, d.vals)
	return &ordIntTypedBitDense[V]{
		base: d.base,
		bits: bitsCopy,
		vals: valsCopy,
		size: d.size,
		boxV: d.boxV,
	}
}

func (d *ordIntTypedBitDense[V]) clone() typedOAOps {
	return d.cloneTyped()
}

func (d *ordIntTypedBitDense[V]) lookupTyped(k int64) (V, bool) {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			if (d.bits[off>>6] & (uint64(1) << (off & 63))) != 0 {
				return d.vals[off], true
			}
		}
	}
	var z V
	return z, false
}

func (d *ordIntTypedBitDense[V]) lookupSlotTyped(k int64) (*V, V, bool) {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			if (d.bits[off>>6] & (uint64(1) << (off & 63))) != 0 {
				return &d.vals[off], d.vals[off], true
			}
		}
	}
	var z V
	return nil, z, false
}

func (d *ordIntTypedBitDense[V]) lookupSlotPtrTyped(k int64) (*V, bool) {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			if (d.bits[off>>6] & (uint64(1) << (off & 63))) != 0 {
				return &d.vals[off], true
			}
		}
	}
	return nil, false
}

func (d *ordIntTypedBitDense[V]) insertTyped(k int64, v V) (inserted bool, spilled bool) {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			w := off >> 6
			bit := uint64(1) << (off & 63)
			existed := (d.bits[w] & bit) != 0
			d.bits[w] |= bit
			d.vals[off] = v
			if !existed {
				d.size++
				return true, false
			}
			return false, false
		}
	}
	return d.insertSlow(k, v)
}

//go:noinline
func (d *ordIntTypedBitDense[V]) insertSlow(k int64, v V) (inserted bool, spilled bool) {
	if d.size == 0 {
		d.base = alignBitDenseBase(k)
		off := uint64(k) - uint64(d.base)
		d.bits[off>>6] = uint64(1) << (off & 63)
		d.vals[off] = v
		d.size = 1
		return true, false
	}
	firstW, lastW := -1, -1
	for wi, w := range d.bits {
		if w != 0 {
			if firstW < 0 {
				firstW = wi
			}
			lastW = wi
		}
	}
	minOff := (firstW << 6) + bits.TrailingZeros64(d.bits[firstW])
	maxOff := (lastW << 6) + (63 - bits.LeadingZeros64(d.bits[lastW]))
	curMin := d.base + int64(minOff)
	curMax := d.base + int64(maxOff)
	newMin, newMax := curMin, curMax
	if k < newMin {
		newMin = k
	}
	if k > newMax {
		newMax = k
	}
	maxCap := ordIntTypedBitDenseMaxCap[V]()
	if uint64(newMax)-uint64(newMin) >= uint64(maxCap) {
		return false, true
	}
	newBase := alignBitDenseBase(newMin)
	if uint64(newMax)-uint64(newBase) >= uint64(maxCap) {
		newBase = newMin
	}
	need := uint64(newMax) - uint64(newBase) + 1
	newCap := len(d.vals)
	for uint64(newCap) < need {
		newCap <<= 1
	}
	if newCap > maxCap {
		newCap = maxCap
	}
	// Fast zero-alloc in-place rightward slide when newCap == len(d.vals) and shift is word-aligned.
	if newCap == len(d.vals) && newBase > d.base {
		shift := uint64(newBase) - uint64(d.base)
		if (shift & 63) == 0 {
			wordShift := int(shift >> 6)
			if wordShift > 0 && wordShift <= firstW {
				activeWords := lastW - wordShift + 1
				copy(d.bits[:activeWords], d.bits[wordShift:lastW+1])
				clear(d.bits[activeWords : lastW+1])
				srcLo := wordShift << 6
				srcHi := (lastW + 1) << 6
				dstHi := activeWords << 6
				copy(d.vals[:dstHi], d.vals[srcLo:srcHi])
				clear(d.vals[dstHi:srcHi])
				d.base = newBase
				off := uint64(k) - uint64(d.base)
				d.bits[off>>6] |= uint64(1) << (off & 63)
				d.vals[off] = v
				d.size++
				return true, false
			}
		}
	}
	newBits := make([]uint64, newCap>>6)
	newVals := make([]V, newCap)
	for wi := firstW; wi <= lastW; wi++ {
		for w := d.bits[wi]; w != 0; w &= w - 1 {
			oldOff := (wi << 6) + bits.TrailingZeros64(w)
			oldKey := d.base + int64(oldOff)
			newOff := uint64(oldKey) - uint64(newBase)
			newBits[newOff>>6] |= uint64(1) << (newOff & 63)
			newVals[newOff] = d.vals[oldOff]
		}
	}
	d.base = newBase
	d.bits = newBits
	d.vals = newVals
	off := uint64(k) - uint64(d.base)
	d.bits[off>>6] |= uint64(1) << (off & 63)
	d.vals[off] = v
	d.size++
	return true, false
}

func (d *ordIntTypedBitDense[V]) delInt(_ *OrdMap, k int64) bool {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			w := off >> 6
			bit := uint64(1) << (off & 63)
			if (d.bits[w] & bit) != 0 {
				d.bits[w] &^= bit
				var z V
				d.vals[off] = z
				d.size--
				return true
			}
		}
	}
	return false
}

func (d *ordIntTypedBitDense[V]) findMin() (int64, V, bool) {
	if d.size == 0 {
		var z V
		return 0, z, false
	}
	for wi, w := range d.bits {
		if w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			return d.base + int64(idx), d.vals[idx], true
		}
	}
	var z V
	return 0, z, false
}

func (d *ordIntTypedBitDense[V]) findMax() (int64, V, bool) {
	if d.size == 0 {
		var z V
		return 0, z, false
	}
	for wi := len(d.bits) - 1; wi >= 0; wi-- {
		if w := d.bits[wi]; w != 0 {
			idx := (wi << 6) + (63 - bits.LeadingZeros64(w))
			return d.base + int64(idx), d.vals[idx], true
		}
	}
	var z V
	return 0, z, false
}

func (d *ordIntTypedBitDense[V]) toTypedOA() *ordIntTypedOA[V] {
	oa := newOrdIntTypedOA[V](d.size*2+16, d.boxV)
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			oa.insertTyped(d.base+int64(idx), d.vals[idx])
			w &= w - 1
		}
	}
	return oa
}

func (d *ordIntTypedBitDense[V]) toTypedBTree() *ordIntTypedBTree[V] {
	bt := newOrdIntTypedBTree[V](d.boxV)
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			bt.insertTyped(d.base+int64(idx), d.vals[idx])
			w &= w - 1
		}
	}
	return bt
}

func (d *ordIntTypedBitDense[V]) appendItems(dst []OrdMapTypedIntItem[V]) []OrdMapTypedIntItem[V] {
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			dst = append(dst, OrdMapTypedIntItem[V]{Key: d.base + int64(idx), Val: d.vals[idx]})
			w &= w - 1
		}
	}
	return dst
}

func (d *ordIntTypedBitDense[V]) fillItems(dst []OrdMapTypedIntItem[V]) int {
	n := 0
	for wi, w := range d.bits {
		for w != 0 {
			if n >= len(dst) {
				return -1
			}
			idx := (wi << 6) + bits.TrailingZeros64(w)
			dst[n] = OrdMapTypedIntItem[V]{Key: d.base + int64(idx), Val: d.vals[idx]}
			n++
			w &= w - 1
		}
	}
	return n
}

func (d *ordIntTypedBitDense[V]) appendValues(dst []V) []V {
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			dst = append(dst, d.vals[idx])
			w &= w - 1
		}
	}
	return dst
}

func (d *ordIntTypedBitDense[V]) mapInPlace(fn func(V) V) {
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			d.vals[idx] = fn(d.vals[idx])
			w &= w - 1
		}
	}
}

func (d *ordIntTypedBitDense[V]) mapClone(fn func(V) V) *ordIntTypedBitDense[V] {
	bitsCopy := make([]uint64, len(d.bits))
	copy(bitsCopy, d.bits)
	valsCopy := make([]V, len(d.vals))
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			valsCopy[idx] = fn(d.vals[idx])
			w &= w - 1
		}
	}
	return &ordIntTypedBitDense[V]{
		base: d.base,
		bits: bitsCopy,
		vals: valsCopy,
		size: d.size,
		boxV: d.boxV,
	}
}

func (d *ordIntTypedBitDense[V]) lookupInt(k int64) (Value, bool) {
	v, ok := d.lookupTyped(k)
	if !ok {
		return Value{}, false
	}
	return d.boxV(v), true
}

func (d *ordIntTypedBitDense[V]) memberInt(k int64) bool {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			return (d.bits[off>>6] & (uint64(1) << (off & 63))) != 0
		}
	}
	return false
}

func (d *ordIntTypedBitDense[V]) lookupStr(string) (Value, bool)           { return Value{}, false }
func (d *ordIntTypedBitDense[V]) memberStr(string) bool                    { return false }
func (d *ordIntTypedBitDense[V]) delStr(string) bool                       { return false }
func (d *ordIntTypedBitDense[V]) lookupTupleII(int64, int64) (Value, bool) { return Value{}, false }
func (d *ordIntTypedBitDense[V]) memberTupleII(int64, int64) bool          { return false }
func (d *ordIntTypedBitDense[V]) delTupleII(int64, int64) bool             { return false }

func (d *ordIntTypedBitDense[V]) toBoxedFlat() *ordIntFlat {
	keys := make([]int64, 0, d.size)
	vals := make([]Value, 0, d.size)
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			keys = append(keys, d.base+int64(idx))
			vals = append(vals, d.boxV(d.vals[idx]))
			w &= w - 1
		}
	}
	return &ordIntFlat{keys: keys, vals: vals}
}

func (d *ordIntTypedBitDense[V]) materializeInto(om *OrdMap) {
	if d.size == 0 {
		om.size = 0
		return
	}
	om.intFlat = d.toBoxedFlat()
	om.size = d.size
	om.setOnly = false
}

func (d *ordIntTypedBitDense[V]) boxedOrdMap() *OrdMap {
	d.boxedOnce.Do(func() {
		if d.size == 0 {
			d.boxedMap = &ordMapEmptyInstance
			return
		}
		d.boxedMap = &OrdMap{intFlat: d.toBoxedFlat(), size: d.size}
	})
	return d.boxedMap
}

func (d *ordIntTypedBitDense[V]) sealOwned() {}

// ============================================================================
// Pointer-Free Sliding-Window Bitset Map for Int -> Int (noscan heap storage)
// ============================================================================

const ordIntIntBitDenseMaxCap = 4096

type ordIntIntBitDense struct {
	base      int64
	bits      []uint64
	vals      []int64
	size      int
	boxedOnce sync.Once
	boxedMap  *OrdMap
}

func newOrdIntIntBitDense(firstKey int64) *ordIntIntBitDense {
	return &ordIntIntBitDense{
		base: alignBitDenseBase(firstKey),
		bits: make([]uint64, 1),
		vals: make([]int64, 64),
	}
}

func (d *ordIntIntBitDense) clone() *ordIntIntBitDense {
	bitsCopy := make([]uint64, len(d.bits))
	copy(bitsCopy, d.bits)
	valsCopy := make([]int64, len(d.vals))
	copy(valsCopy, d.vals)
	return &ordIntIntBitDense{
		base: d.base,
		bits: bitsCopy,
		vals: valsCopy,
		size: d.size,
	}
}

func (d *ordIntIntBitDense) lookup(k int64) (int64, bool) {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			if (d.bits[off>>6] & (uint64(1) << (off & 63))) != 0 {
				return d.vals[off], true
			}
		}
	}
	return 0, false
}

func (d *ordIntIntBitDense) insert(k, v int64) (inserted bool, spilled bool) {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			w := off >> 6
			bit := uint64(1) << (off & 63)
			existed := (d.bits[w] & bit) != 0
			d.bits[w] |= bit
			d.vals[off] = v
			if !existed {
				d.size++
				return true, false
			}
			return false, false
		}
	}
	return d.insertSlow(k, v)
}

//go:noinline
func (d *ordIntIntBitDense) insertSlow(k, v int64) (inserted bool, spilled bool) {
	if d.size == 0 {
		d.base = alignBitDenseBase(k)
		off := uint64(k) - uint64(d.base)
		d.bits[off>>6] = uint64(1) << (off & 63)
		d.vals[off] = v
		d.size = 1
		return true, false
	}
	firstW, lastW := -1, -1
	for wi, w := range d.bits {
		if w != 0 {
			if firstW < 0 {
				firstW = wi
			}
			lastW = wi
		}
	}
	minOff := (firstW << 6) + bits.TrailingZeros64(d.bits[firstW])
	maxOff := (lastW << 6) + (63 - bits.LeadingZeros64(d.bits[lastW]))
	curMin := d.base + int64(minOff)
	curMax := d.base + int64(maxOff)
	newMin, newMax := curMin, curMax
	if k < newMin {
		newMin = k
	}
	if k > newMax {
		newMax = k
	}
	if uint64(newMax)-uint64(newMin) >= ordIntIntBitDenseMaxCap {
		return false, true
	}
	newBase := alignBitDenseBase(newMin)
	if uint64(newMax)-uint64(newBase) >= ordIntIntBitDenseMaxCap {
		newBase = newMin
	}
	need := uint64(newMax) - uint64(newBase) + 1
	newCap := len(d.vals)
	for uint64(newCap) < need {
		newCap <<= 1
	}
	if newCap > ordIntIntBitDenseMaxCap {
		newCap = ordIntIntBitDenseMaxCap
	}
	if newCap == len(d.vals) && newBase > d.base {
		shift := uint64(newBase) - uint64(d.base)
		if (shift & 63) == 0 {
			wordShift := int(shift >> 6)
			if wordShift > 0 && wordShift <= firstW {
				activeWords := lastW - wordShift + 1
				copy(d.bits[:activeWords], d.bits[wordShift:lastW+1])
				clear(d.bits[activeWords : lastW+1])
				srcLo := wordShift << 6
				srcHi := (lastW + 1) << 6
				dstHi := activeWords << 6
				copy(d.vals[:dstHi], d.vals[srcLo:srcHi])
				d.base = newBase
				off := uint64(k) - uint64(d.base)
				d.bits[off>>6] |= uint64(1) << (off & 63)
				d.vals[off] = v
				d.size++
				return true, false
			}
		}
	}
	newBits := make([]uint64, newCap>>6)
	newVals := make([]int64, newCap)
	for wi := firstW; wi <= lastW; wi++ {
		for w := d.bits[wi]; w != 0; w &= w - 1 {
			oldOff := (wi << 6) + bits.TrailingZeros64(w)
			oldKey := d.base + int64(oldOff)
			newOff := uint64(oldKey) - uint64(newBase)
			newBits[newOff>>6] |= uint64(1) << (newOff & 63)
			newVals[newOff] = d.vals[oldOff]
		}
	}
	d.base = newBase
	d.bits = newBits
	d.vals = newVals
	off := uint64(k) - uint64(d.base)
	d.bits[off>>6] |= uint64(1) << (off & 63)
	d.vals[off] = v
	d.size++
	return true, false
}

func (d *ordIntIntBitDense) del(k int64) bool {
	if k >= d.base {
		if off := uint64(k) - uint64(d.base); off < uint64(len(d.vals)) {
			w := off >> 6
			bit := uint64(1) << (off & 63)
			if (d.bits[w] & bit) != 0 {
				d.bits[w] &^= bit
				d.size--
				return true
			}
		}
	}
	return false
}

func (d *ordIntIntBitDense) findMin() (int64, int64, bool) {
	if d.size == 0 {
		return 0, 0, false
	}
	for wi, w := range d.bits {
		if w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			return d.base + int64(idx), d.vals[idx], true
		}
	}
	return 0, 0, false
}

func (d *ordIntIntBitDense) findMax() (int64, int64, bool) {
	if d.size == 0 {
		return 0, 0, false
	}
	for wi := len(d.bits) - 1; wi >= 0; wi-- {
		if w := d.bits[wi]; w != 0 {
			idx := (wi << 6) + (63 - bits.LeadingZeros64(w))
			return d.base + int64(idx), d.vals[idx], true
		}
	}
	return 0, 0, false
}

func (d *ordIntIntBitDense) foldlInt(z int64, f func(int64, Value) int64) int64 {
	acc := z
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			acc = f(acc, Int(d.vals[idx]))
			w &= w - 1
		}
	}
	return acc
}

func (d *ordIntIntBitDense) toIntIntOA() *ordIntIntOAMap {
	oa := newOrdIntIntOAMap(d.size*2 + 16)
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			oa.insert(d.base+int64(idx), d.vals[idx])
			w &= w - 1
		}
	}
	return oa
}

func (d *ordIntIntBitDense) toBoxedFlat() *ordIntFlat {
	keys := make([]int64, 0, d.size)
	vals := make([]Value, 0, d.size)
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			keys = append(keys, d.base+int64(idx))
			vals = append(vals, Int(d.vals[idx]))
			w &= w - 1
		}
	}
	return &ordIntFlat{keys: keys, vals: vals}
}

func (d *ordIntIntBitDense) toBoxedIntOA() *ordIntOAMap {
	oa := newOrdIntOAMap(d.size*2 + 16)
	for wi, w := range d.bits {
		for w != 0 {
			idx := (wi << 6) + bits.TrailingZeros64(w)
			oa.insert(d.base+int64(idx), Int(d.vals[idx]))
			w &= w - 1
		}
	}
	return oa
}

func (d *ordIntIntBitDense) materializeInto(om *OrdMap) {
	if d.size == 0 {
		om.size = 0
		return
	}
	om.intFlat = d.toBoxedFlat()
	om.size = d.size
	om.setOnly = false
}

func (d *ordIntIntBitDense) boxedOrdMap() *OrdMap {
	d.boxedOnce.Do(func() {
		if d.size == 0 {
			d.boxedMap = &ordMapEmptyInstance
			return
		}
		d.boxedMap = &OrdMap{intFlat: d.toBoxedFlat(), size: d.size}
	})
	return d.boxedMap
}
