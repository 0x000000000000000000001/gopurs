package gopurs_runtime

import (
	"encoding/binary"
	"math/bits"
	"slices"
	"sync/atomic"
	"unsafe"
)

// ordStrHash32_4to8 hashes 4..8 byte buffers inline (leaf, Go inline cost < 80).
func ordStrHash32_4to8(b []byte) uint32 {
	n := len(b)
	w := uint64(binary.LittleEndian.Uint32(b)) | uint64(binary.LittleEndian.Uint32(b[n-4:]))<<32
	h := ((uint64(0x9e3779b97f4a7c15) ^ uint64(n)) ^ w) * 0x9e3779b185ebca87
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	if r := uint32(h ^ (h >> 33)); r != 0 {
		return r
	}
	return 1
}

// ordStrHash32_1to3 hashes 1..3 byte buffers inline (leaf, Go inline cost < 80).
func ordStrHash32_1to3(b []byte) uint32 {
	n := len(b)
	w := uint64(b[0]) | uint64(b[n>>1])<<8 | uint64(b[n-1])<<16
	h := ((uint64(0x9e3779b97f4a7c15) ^ uint64(n)) ^ w) * 0x9e3779b185ebca87
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	if r := uint32(h ^ (h >> 33)); r != 0 {
		return r
	}
	return 1
}

const ordStrHash32Empty uint32 = 0x3702a9e6 // ordStrHash32("")

// ordStrEq4to8 compares a string against a 4..8 byte buffer inline without
// calling runtime.memequal (checkptr/race-clean via binary.LittleEndian).
func ordStrEq4to8(a string, b []byte) bool {
	n := len(b)
	if len(a) != n {
		return false
	}
	ba := unsafe.Slice(unsafe.StringData(a), n)
	return binary.LittleEndian.Uint32(ba) == binary.LittleEndian.Uint32(b) &&
		binary.LittleEndian.Uint32(ba[n-4:]) == binary.LittleEndian.Uint32(b[n-4:])
}

// ordStrEq1to3 compares a string against a 1..3 byte buffer inline.
func ordStrEq1to3(a string, b []byte) bool {
	n := len(b)
	if len(a) != n {
		return false
	}
	return a[0] == b[0] && a[n>>1] == b[n>>1] && a[n-1] == b[n-1]
}

//go:noinline
func ordStrHash32Long(s string) uint32 {
	n := len(s)
	h := uint64(0x9e3779b97f4a7c15) ^ uint64(n)
	b := unsafe.Slice(unsafe.StringData(s), n)
	i := 0
	for ; i+8 <= n; i += 8 {
		h = (h ^ binary.LittleEndian.Uint64(b[i:])) * 0x9e3779b185ebca87
	}
	if i < n {
		h = (h ^ binary.LittleEndian.Uint64(b[n-8:])) * 0x9e3779b185ebca87
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	r := uint32(h)
	if r == 0 {
		return 1
	}
	return r
}

func ordStrHash32(s string) uint32 {
	n := len(s)
	if n >= 4 && n <= 8 {
		return ordStrHash32_4to8(unsafe.Slice(unsafe.StringData(s), n))
	}
	if n > 0 && n < 4 {
		return ordStrHash32_1to3(unsafe.Slice(unsafe.StringData(s), n))
	}
	if n == 0 {
		return ordStrHash32Empty
	}
	return ordStrHash32Long(s)
}

func ordStrPrefix8(s string) uint64 {
	n := len(s)
	if n == 0 {
		return 0
	}
	b := unsafe.Slice(unsafe.StringData(s), n)
	if n >= 8 {
		return binary.BigEndian.Uint64(b)
	}
	if n >= 4 {
		p := uint64(binary.BigEndian.Uint32(b)) << 32
		if n >= 6 {
			p |= uint64(binary.BigEndian.Uint16(b[4:])) << 16
			if n == 7 {
				p |= uint64(b[6]) << 8
			}
		} else if n == 5 {
			p |= uint64(b[4]) << 24
		}
		return p
	}
	var p uint64
	for i := 0; i < n; i++ {
		p |= uint64(b[i]) << uint(56-i*8)
	}
	return p
}

// Compact AoS Open-Addressed IndexMap for String keys (immutable once published;
// entries[i].hash == 0 marks a deleted tombstone). Each slot packs
// (uint64(hash)<<32 | uint64(entryIdx+1)) so hash mismatches avoid touching
// entries, while hits read key and val in a single cache line.
// Lazy sortedIdx is race-safe via sync.Once.
type ordStrEntry struct {
	hash uint32
	key  string
	val  Value
}

type ordStrOAMap struct {
	entries []ordStrEntry
	slots   []uint64 // 0 = empty, else (uint64(hash)<<32 | uint64(idx+1))
	mask    uint32
	size    int
	sorted  atomic.Pointer[[]uint32]
}

func ordStrBuildFromEntries(entries []ordStrEntry) *ordStrOAMap {
	sz := ordPow2Slots(len(entries))
	slots := make([]uint64, sz)
	mask := uint32(sz - 1)
	for i := range entries {
		h := entries[i].hash
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint64(h)<<32 | uint64(i+1)
	}
	return &ordStrOAMap{
		entries: entries,
		slots:   slots,
		mask:    mask,
		size:    len(entries),
	}
}

func (m *ordStrOAMap) clone() *ordStrOAMap {
	if m.slots == nil {
		return ordStrBuildFromEntries(append([]ordStrEntry(nil), m.entries...))
	}
	return &ordStrOAMap{
		entries: append([]ordStrEntry(nil), m.entries...),
		slots:   append([]uint64(nil), m.slots...),
		mask:    m.mask,
		size:    m.size,
	}
}

func (m *ordStrOAMap) cloneForOwned() *ordStrOAMap {
	if m.slots == nil {
		capEnt := 16
		if len(m.entries) > capEnt {
			capEnt = len(m.entries)
		}
		entries := make([]ordStrEntry, len(m.entries), capEnt)
		copy(entries, m.entries)
		sz := ordPow2Slots(capEnt)
		slots := make([]uint64, sz)
		mask := uint32(sz - 1)
		for i := range entries {
			h := entries[i].hash
			idx := h & mask
			for slots[idx] != 0 {
				idx = (idx + 1) & mask
			}
			slots[idx] = uint64(h)<<32 | uint64(i+1)
		}
		return &ordStrOAMap{
			entries: entries,
			slots:   slots,
			mask:    mask,
			size:    len(entries),
		}
	}
	entries := make([]ordStrEntry, len(m.entries), cap(m.entries))
	copy(entries, m.entries)
	slots := make([]uint64, len(m.slots))
	copy(slots, m.slots)
	return &ordStrOAMap{
		entries: entries,
		slots:   slots,
		mask:    m.mask,
		size:    m.size,
	}
}

func (m *ordStrOAMap) grow() {
	nsz := len(m.slots)
	if m.size*2 >= nsz {
		nsz <<= 1
		if nsz < 16 {
			nsz = 16
		}
	}
	// Compact tombstones and grow entries capacity in lockstep with slots
	// so append does not trigger extra intermediate slice reallocations.
	wantCap := nsz >> 1
	if wantCap < m.size+8 {
		wantCap = m.size + 8
	}
	if m.size < len(m.entries) {
		ne := make([]ordStrEntry, 0, wantCap)
		for i := range m.entries {
			if m.entries[i].hash != 0 {
				ne = append(ne, m.entries[i])
			}
		}
		m.entries = ne
	} else if cap(m.entries) < wantCap {
		ne := make([]ordStrEntry, len(m.entries), wantCap)
		copy(ne, m.entries)
		m.entries = ne
	}
	slots := make([]uint64, nsz)
	mask := uint32(nsz - 1)
	for i := range m.entries {
		h := m.entries[i].hash
		idx := h & mask
		for slots[idx] != 0 {
			idx = (idx + 1) & mask
		}
		slots[idx] = uint64(h)<<32 | uint64(i+1)
	}
	m.slots = slots
	m.mask = mask
}

func (m *ordStrOAMap) lookup(k string) (Value, bool) {
	if m.slots == nil {
		for i := range m.entries {
			if m.entries[i].hash != 0 && m.entries[i].key == k {
				return m.entries[i].val, true
			}
		}
		return Value{}, false
	}
	n := len(k)
	var h uint32
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h = ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		entries := m.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				return Value{}, false
			}
			if (sl & 0xffffffff00000000) == htag {
				e := &entries[uint32(sl)-1]
				if ordStrEq4to8(e.key, kb) {
					return e.val, true
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h = ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return Value{}, false
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				return e.val, true
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putRaw(k string, v Value, h uint32) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				if e.val.UnsafePtr == nil && v.UnsafePtr == nil {
					e.val.Type = v.Type
					e.val.IntVal = v.IntVal
				} else {
					e.val = v
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putIfAbsent(k string, v Value) bool {
	if m.slots == nil {
		m.grow()
	}
	n := len(k)
	var h uint32
	if n >= 4 && n <= 8 {
		kb := unsafe.Slice(unsafe.StringData(k), n)
		h = ordStrHash32_4to8(kb)
		htag := uint64(h) << 32
		slots := m.slots
		mask := m.mask
		entries := m.entries
		idx := h & mask
		for {
			sl := slots[idx]
			if sl == 0 {
				if len(entries)*2 >= len(slots) {
					m.grow()
					slots = m.slots
					mask = m.mask
					entries = m.entries
					idx = h & mask
					for slots[idx] != 0 {
						idx = (idx + 1) & mask
					}
				}
				m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
				slots[idx] = htag | uint64(len(m.entries))
				m.size++
				return true
			}
			if (sl & 0xffffffff00000000) == htag {
				if ordStrEq4to8(entries[uint32(sl)-1].key, kb) {
					return false
				}
			}
			idx = (idx + 1) & mask
		}
	}
	h = ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return true
		}
		if (sl & 0xffffffff00000000) == htag {
			if entries[uint32(sl)-1].key == k {
				return false
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putCombine(k string, v Value, h uint32, combine func(Value, Value) Value, newFirst bool) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	kn := len(k)
	kp := unsafe.StringData(k)
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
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
				var nv Value
				if combine == nil {
					if !newFirst {
						return
					}
					nv = v
				} else if newFirst {
					nv = combine(v, e.val)
				} else {
					nv = combine(e.val, v)
				}
				if e.val.UnsafePtr == nil && nv.UnsafePtr == nil {
					e.val.Type = nv.Type
					e.val.IntVal = nv.IntVal
				} else {
					e.val = nv
				}
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) putCombineIntAdd(k string, v Value, h uint32) {
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	kn := len(k)
	kp := unsafe.StringData(k)
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			if len(entries)*2 >= len(slots) {
				m.grow()
				slots = m.slots
				mask = m.mask
				entries = m.entries
				idx = h & mask
				for slots[idx] != 0 {
					idx = (idx + 1) & mask
				}
			}
			m.entries = append(entries, ordStrEntry{hash: h, key: k, val: v})
			slots[idx] = htag | uint64(len(m.entries))
			m.size++
			return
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
				return
			}
		}
		idx = (idx + 1) & mask
	}
}

func (m *ordStrOAMap) deleteKey(k string) bool {
	if m.size == 0 {
		return false
	}
	h := ordStrHash32(k)
	htag := uint64(h) << 32
	slots := m.slots
	mask := m.mask
	entries := m.entries
	idx := h & mask
	for {
		sl := slots[idx]
		if sl == 0 {
			return false
		}
		if (sl & 0xffffffff00000000) == htag {
			e := &entries[uint32(sl)-1]
			if e.key == k {
				e.hash = 0
				e.val = Value{}
				slots[idx] = uint64(uint32(sl)) // clear high hash tag so deleted slot never matches htag
				m.size--
				return true
			}
		}
		idx = (idx + 1) & mask
	}
}

type ordStrPKey struct {
	p uint64
	i uint32
}

func ordStrSortPKeys(pks []ordStrPKey, entries []ordStrEntry, depth int) {
	for len(pks) > 16 {
		if depth <= 0 {
			slices.SortFunc(pks, func(a, b ordStrPKey) int {
				if a.p < b.p {
					return -1
				}
				if a.p > b.p {
					return 1
				}
				ka, kb := entries[a.i].key, entries[b.i].key
				if ka < kb {
					return -1
				}
				if ka > kb {
					return 1
				}
				return 0
			})
			return
		}
		depth--
		mid := len(pks) >> 1
		last := len(pks) - 1
		if pks[mid].p < pks[0].p {
			pks[0], pks[mid] = pks[mid], pks[0]
		}
		if pks[last].p < pks[0].p {
			pks[0], pks[last] = pks[last], pks[0]
		}
		if pks[last].p < pks[mid].p {
			pks[mid], pks[last] = pks[last], pks[mid]
		}
		piv := pks[mid]
		pivKey := entries[piv.i].key
		i, j := 0, last
		for {
			for pks[i].p < piv.p || (pks[i].p == piv.p && entries[pks[i].i].key < pivKey) {
				i++
			}
			for piv.p < pks[j].p || (piv.p == pks[j].p && pivKey < entries[pks[j].i].key) {
				j--
			}
			if i >= j {
				break
			}
			pks[i], pks[j] = pks[j], pks[i]
			i++
			j--
		}
		left := pks[:j+1]
		right := pks[j+1:]
		if len(left) < len(right) {
			ordStrSortPKeys(left, entries, depth)
			pks = right
		} else {
			ordStrSortPKeys(right, entries, depth)
			pks = left
		}
	}
	for i := 1; i < len(pks); i++ {
		cur := pks[i]
		j := i - 1
		for j >= 0 && (cur.p < pks[j].p || (cur.p == pks[j].p && entries[cur.i].key < entries[pks[j].i].key)) {
			pks[j+1] = pks[j]
			j--
		}
		pks[j+1] = cur
	}
}

func (m *ordStrOAMap) ensureSorted() []uint32 {
	if p := m.sorted.Load(); p != nil {
		return *p
	}
	entries := m.entries
	pks := make([]ordStrPKey, 0, m.size)
	for i := range entries {
		if entries[i].hash != 0 {
			pks = append(pks, ordStrPKey{p: ordStrPrefix8(entries[i].key), i: uint32(i)})
		}
	}
	ordStrSortPKeys(pks, entries, 2*bits.Len(uint(len(pks))+1))
	idx := make([]uint32, len(pks))
	for i, pk := range pks {
		idx[i] = pk.i
	}
	m.sorted.Store(&idx)
	return idx
}
