package gopurs_runtime

import (
	"strings"
	"unsafe"
)

// ============================================================================
// Persistent Immutable AVL String -> Value Map Tier (64 B/node, zero header)
// ============================================================================
//
// Stored directly in Value{Type: TypeOrdMapStrTree, IntVal: size, UnsafePtr: unsafe.Pointer(root)}.
// Eliminates both the 152-byte OrdMap wrapper allocation on every persistent
// insert/delete and the 360-byte ordValNode copy on path-copying updates,
// while storing native Go strings without Value boxing and keeping keys in
// canonical sorted order for O(N) zero-sort iteration and folds.
type ordStrTreeNode struct {
	left  *ordStrTreeNode
	right *ordStrTreeNode
	key   string
	val   Value
	h     uint8
}

func ordStrTreeHeight(n *ordStrTreeNode) uint8 {
	if n == nil {
		return 0
	}
	return n.h
}

func ordStrTreeNew(k string, v Value, l, r *ordStrTreeNode) *ordStrTreeNode {
	hl, hr := ordStrTreeHeight(l), ordStrTreeHeight(r)
	h := hl
	if hr > h {
		h = hr
	}
	return &ordStrTreeNode{left: l, right: r, key: k, val: v, h: h + 1}
}

func ordStrTreeBalance(k string, v Value, l, r *ordStrTreeNode) *ordStrTreeNode {
	hl, hr := ordStrTreeHeight(l), ordStrTreeHeight(r)
	if hl > hr+1 {
		if ordStrTreeHeight(l.left) >= ordStrTreeHeight(l.right) {
			return ordStrTreeNew(l.key, l.val, l.left, ordStrTreeNew(k, v, l.right, r))
		}
		lr := l.right
		return ordStrTreeNew(lr.key, lr.val,
			ordStrTreeNew(l.key, l.val, l.left, lr.left),
			ordStrTreeNew(k, v, lr.right, r))
	}
	if hr > hl+1 {
		if ordStrTreeHeight(r.right) >= ordStrTreeHeight(r.left) {
			return ordStrTreeNew(r.key, r.val, ordStrTreeNew(k, v, l, r.left), r.right)
		}
		rl := r.left
		return ordStrTreeNew(rl.key, rl.val,
			ordStrTreeNew(k, v, l, rl.left),
			ordStrTreeNew(r.key, r.val, rl.right, r.right))
	}
	return ordStrTreeNew(k, v, l, r)
}

func ordStrTreeLookup(n *ordStrTreeNode, k string) (Value, bool) {
	for n != nil {
		c := strings.Compare(k, n.key)
		if c < 0 {
			n = n.left
		} else if c > 0 {
			n = n.right
		} else {
			return n.val, true
		}
	}
	return Value{}, false
}

func (n *ordStrTreeNode) insert(k string, v Value) (*ordStrTreeNode, bool) {
	if n == nil {
		return &ordStrTreeNode{key: k, val: v, h: 1}, true
	}
	c := strings.Compare(k, n.key)
	if c < 0 {
		nl, inserted := n.left.insert(k, v)
		if !inserted {
			return &ordStrTreeNode{left: nl, right: n.right, key: n.key, val: n.val, h: n.h}, false
		}
		return ordStrTreeBalance(n.key, n.val, nl, n.right), true
	}
	if c > 0 {
		nr, inserted := n.right.insert(k, v)
		if !inserted {
			return &ordStrTreeNode{left: n.left, right: nr, key: n.key, val: n.val, h: n.h}, false
		}
		return ordStrTreeBalance(n.key, n.val, n.left, nr), true
	}
	return &ordStrTreeNode{left: n.left, right: n.right, key: n.key, val: v, h: n.h}, false
}

func (n *ordStrTreeNode) deleteMin() (*ordStrTreeNode, string, Value) {
	if n.left == nil {
		return n.right, n.key, n.val
	}
	nl, mk, mv := n.left.deleteMin()
	return ordStrTreeBalance(n.key, n.val, nl, n.right), mk, mv
}

func (n *ordStrTreeNode) delete(k string) (*ordStrTreeNode, bool) {
	if n == nil {
		return nil, false
	}
	c := strings.Compare(k, n.key)
	if c < 0 {
		nl, deleted := n.left.delete(k)
		if !deleted {
			return n, false
		}
		return ordStrTreeBalance(n.key, n.val, nl, n.right), true
	}
	if c > 0 {
		nr, deleted := n.right.delete(k)
		if !deleted {
			return n, false
		}
		return ordStrTreeBalance(n.key, n.val, n.left, nr), true
	}
	if n.left == nil {
		return n.right, true
	}
	if n.right == nil {
		return n.left, true
	}
	nr, mk, mv := n.right.deleteMin()
	return ordStrTreeBalance(mk, mv, n.left, nr), true
}

func ordStrTreeDelete(m Value, k string) Value {
	root := (*ordStrTreeNode)(m.UnsafePtr)
	if root == nil || m.IntVal <= 0 {
		return m
	}
	nr, deleted := root.delete(k)
	if !deleted {
		return m
	}
	ns := m.IntVal - 1
	if ns == 0 || nr == nil {
		return OrdMapEmptyVal
	}
	return Value{Type: TypeOrdMapStrTree, IntVal: ns, UnsafePtr: unsafe.Pointer(nr)}
}

//go:noinline
func ordStrTreeFromTinyIntAndInsert(m Value, k string, v Value) Value {
	var root *ordStrTreeNode
	var sz int64
	for p := (*ordStrTinyInt)(m.UnsafePtr); p != nil; p = p.parent {
		var ins bool
		root, ins = root.insert(unpackStr7(p.pk), Int(p.val))
		if ins {
			sz++
		}
	}
	var ins bool
	root, ins = root.insert(k, v)
	if ins {
		sz++
	}
	return Value{Type: TypeOrdMapStrTree, IntVal: sz, UnsafePtr: unsafe.Pointer(root)}
}

func ordStrTreeCollectItems(n *ordStrTreeNode, out *[]OrdMapItem) {
	if n == nil {
		return
	}
	ordStrTreeCollectItems(n.left, out)
	*out = append(*out, OrdMapItem{Key: Str(n.key), Val: n.val})
	ordStrTreeCollectItems(n.right, out)
}

func ordStrTreeCollectStrValItems(n *ordStrTreeNode, out *[]OrdMapTypedStrItem[Value]) {
	if n == nil {
		return
	}
	ordStrTreeCollectStrValItems(n.left, out)
	*out = append(*out, OrdMapTypedStrItem[Value]{Key: n.key, Val: n.val})
	ordStrTreeCollectStrValItems(n.right, out)
}

func ordStrTreeFillItems(n *ordStrTreeNode, dst []OrdMapItem, idx int) int {
	if n == nil {
		return idx
	}
	idx = ordStrTreeFillItems(n.left, dst, idx)
	dst[idx] = OrdMapItem{Key: Str(n.key), Val: n.val}
	idx++
	return ordStrTreeFillItems(n.right, dst, idx)
}

func ordStrTreeFillStrValItems(n *ordStrTreeNode, dst []OrdMapTypedStrItem[Value], idx int) int {
	if n == nil {
		return idx
	}
	idx = ordStrTreeFillStrValItems(n.left, dst, idx)
	dst[idx] = OrdMapTypedStrItem[Value]{Key: n.key, Val: n.val}
	idx++
	return ordStrTreeFillStrValItems(n.right, dst, idx)
}

func ordStrTreeCollectKeys(n *ordStrTreeNode, out *[]Value) {
	if n == nil {
		return
	}
	ordStrTreeCollectKeys(n.left, out)
	*out = append(*out, Str(n.key))
	ordStrTreeCollectKeys(n.right, out)
}

func ordStrTreeCollectValues(n *ordStrTreeNode, out *[]Value) {
	if n == nil {
		return
	}
	ordStrTreeCollectValues(n.left, out)
	*out = append(*out, n.val)
	ordStrTreeCollectValues(n.right, out)
}

func (n *ordStrTreeNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n == nil {
		return acc
	}
	acc = n.left.foldlInt(acc, f)
	acc = f(acc, n.val)
	return n.right.foldlInt(acc, f)
}

func (n *ordStrTreeNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n == nil {
		return acc
	}
	acc = n.left.foldlKeysInt(acc, f)
	acc = f(acc, Str(n.key))
	return n.right.foldlKeysInt(acc, f)
}

func (n *ordStrTreeNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n == nil {
		return acc
	}
	acc = n.left.foldlWithKeyInt(acc, f)
	acc = f(Str(n.key), acc, n.val)
	return n.right.foldlWithKeyInt(acc, f)
}

func (n *ordStrTreeNode) foldlWithKeyStrInt(acc int64, f func(string, int64, Value) int64) int64 {
	if n == nil {
		return acc
	}
	acc = n.left.foldlWithKeyStrInt(acc, f)
	acc = f(n.key, acc, n.val)
	return n.right.foldlWithKeyStrInt(acc, f)
}

func (n *ordStrTreeNode) foldlVal(acc Value, f func(Value, Value) Value) Value {
	if n == nil {
		return acc
	}
	acc = n.left.foldlVal(acc, f)
	acc = f(acc, n.val)
	return n.right.foldlVal(acc, f)
}

func (n *ordStrTreeNode) foldlKeysVal(acc Value, f func(Value, Value) Value) Value {
	if n == nil {
		return acc
	}
	acc = n.left.foldlKeysVal(acc, f)
	acc = f(acc, Str(n.key))
	return n.right.foldlKeysVal(acc, f)
}

func (n *ordStrTreeNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n == nil {
		return acc
	}
	acc = n.left.foldlWithKey(acc, f)
	acc = f(acc, Str(n.key), n.val)
	return n.right.foldlWithKey(acc, f)
}

func (n *ordStrTreeNode) mapValues(f func(Value) Value) *ordStrTreeNode {
	if n == nil {
		return nil
	}
	nl := n.left.mapValues(f)
	nv := f(n.val)
	nr := n.right.mapValues(f)
	return &ordStrTreeNode{left: nl, right: nr, key: n.key, val: nv, h: n.h}
}

func (n *ordStrTreeNode) putIntoOA(oa *ordStrOAMap, combine func(Value, Value) Value) {
	if n == nil {
		return
	}
	n.left.putIntoOA(oa, combine)
	oa.putCombine(n.key, n.val, ordStrHash32(n.key), combine, false)
	n.right.putIntoOA(oa, combine)
}

func (n *ordStrTreeNode) putIntoOAIntAdd(oa *ordStrOAMap) {
	if n == nil {
		return
	}
	n.left.putIntoOAIntAdd(oa)
	oa.putCombineIntAdd(n.key, n.val, ordStrHash32(n.key))
	n.right.putIntoOAIntAdd(oa)
}

//go:noinline
func materializeStrTree(v Value) *OrdMap {
	root := (*ordStrTreeNode)(v.UnsafePtr)
	n := int(v.IntVal)
	if root == nil || n <= 0 {
		return &ordMapEmptyInstance
	}
	items := make([]OrdMapItem, 0, n)
	ordStrTreeCollectItems(root, &items)
	return ordValBulkLoad(items)
}

//go:noinline
func ordStrTreeEnterOwned(m Value, tx uint64) Value {
	root := (*ordStrTreeNode)(m.UnsafePtr)
	n := int(m.IntVal)
	if root == nil || n <= 0 {
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{tx: tx, freshOnly: true})}
	}
	if n < 32 {
		oa := newOrdStrOAMap(n)
		root.putIntoOA(oa, nil)
		return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{strOA: oa, size: oa.size, tx: tx})}
	}
	items := make([]OrdMapItem, 0, n)
	ordStrTreeCollectItems(root, &items)
	vr := ordValBulkLoad(items).valRoot
	return Value{Type: TypeOrdMap, UnsafePtr: unsafe.Pointer(&OrdMap{valRoot: vr, size: n, tx: tx})}
}

func (n *ordStrTreeNode) insertIfAbsent(k string, v Value) (*ordStrTreeNode, bool) {
	if n == nil {
		return &ordStrTreeNode{key: k, val: v, h: 1}, true
	}
	c := strings.Compare(k, n.key)
	if c < 0 {
		nl, inserted := n.left.insertIfAbsent(k, v)
		if !inserted {
			return n, false
		}
		return ordStrTreeBalance(n.key, n.val, nl, n.right), true
	}
	if c > 0 {
		nr, inserted := n.right.insertIfAbsent(k, v)
		if !inserted {
			return n, false
		}
		return ordStrTreeBalance(n.key, n.val, n.left, nr), true
	}
	return n, false
}

func (n *ordStrTreeNode) insertWith(k string, v Value, combine func(Value, Value) Value, swapCombine bool) (*ordStrTreeNode, bool) {
	if n == nil {
		return &ordStrTreeNode{key: k, val: v, h: 1}, true
	}
	c := strings.Compare(k, n.key)
	if c < 0 {
		nl, inserted := n.left.insertWith(k, v, combine, swapCombine)
		if !inserted {
			return &ordStrTreeNode{left: nl, right: n.right, key: n.key, val: n.val, h: n.h}, false
		}
		return ordStrTreeBalance(n.key, n.val, nl, n.right), true
	}
	if c > 0 {
		nr, inserted := n.right.insertWith(k, v, combine, swapCombine)
		if !inserted {
			return &ordStrTreeNode{left: n.left, right: nr, key: n.key, val: n.val, h: n.h}, false
		}
		return ordStrTreeBalance(n.key, n.val, n.left, nr), true
	}
	var nv Value
	if swapCombine {
		nv = combine(v, n.val)
	} else {
		nv = combine(n.val, v)
	}
	return &ordStrTreeNode{left: n.left, right: n.right, key: n.key, val: nv, h: n.h}, false
}

func ordStrTreeInsertTree(dst *ordStrTreeNode, dstSize int64, src *ordStrTreeNode, combine func(Value, Value) Value, swapCombine, replaceOnFound bool) (*ordStrTreeNode, int64) {
	if src == nil {
		return dst, dstSize
	}
	dst, dstSize = ordStrTreeInsertTree(dst, dstSize, src.left, combine, swapCombine, replaceOnFound)
	var inserted bool
	if combine != nil {
		dst, inserted = dst.insertWith(src.key, src.val, combine, swapCombine)
	} else if replaceOnFound {
		dst, inserted = dst.insert(src.key, src.val)
	} else {
		dst, inserted = dst.insertIfAbsent(src.key, src.val)
	}
	if inserted {
		dstSize++
	}
	return ordStrTreeInsertTree(dst, dstSize, src.right, combine, swapCombine, replaceOnFound)
}
