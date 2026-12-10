package gopurs_runtime

// --- ordIntNode methods ---

func (n *ordIntNode) writable(tx uint64) *ordIntNode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordIntNode) find(k int64) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if n.keys[mid] < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && n.keys[lo] == k {
		return lo, true
	}
	return lo, false
}

func (n *ordIntNode) lookup(k int64) (Value, bool) {
	cur := n
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			if cur.keys[mid] < k {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(cur.n) && cur.keys[lo] == k {
			return cur.vals[lo], true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (n *ordIntNode) insert(k int64, v Value, tx uint64) (*ordIntNode, int64, Value, *ordIntNode, bool) {
	i, found := n.find(k)
	nn := n.writable(tx)
	if found {
		nn.vals[i] = v
		return nn, 0, Value{}, nil, true
	}
	var replaced bool
	var splitK int64
	var splitV Value
	var rightChild *ordIntNode
	if nn.leaf {
		copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
		copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
		nn.keys[i] = k
		nn.vals[i] = v
		nn.n++
	} else {
		var childNew *ordIntNode
		childNew, splitK, splitV, rightChild, replaced = nn.children[i].insert(k, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
			copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.keys[i] = splitK
			nn.vals[i] = splitV
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		upK := nn.keys[ordSplitMid]
		upV := nn.vals[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordIntNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.keys[:rn], nn.keys[ordSplitMid+1:nn.n])
		copy(right.vals[:rn], nn.vals[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.vals[j] = Value{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, upK, upV, right, replaced
	}
	return nn, 0, Value{}, nil, replaced
}

func (n *ordIntNode) delete(k int64, tx uint64) (*ordIntNode, bool) {
	i, found := n.find(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.keys[i:nn.n-1], nn.keys[i+1:nn.n])
		copy(nn.vals[i:nn.n-1], nn.vals[i+1:nn.n])
		nn.n--
		nn.vals[nn.n] = Value{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predK, predV := nn.children[i].deleteMax(tx)
		nn.keys[i] = predK
		nn.vals[i] = predV
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].delete(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordIntNode) deleteMax(tx uint64) (*ordIntNode, int64, Value) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		k, v := nn.keys[last], nn.vals[last]
		nn.vals[last] = Value{}
		nn.n--
		return nn, k, v
	}
	lastChild := int(nn.n)
	childNew, k, v := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, k, v
}

func (n *ordIntNode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.keys[1:c.n+1], c.keys[:c.n])
		copy(c.vals[1:c.n+1], c.vals[:c.n])
		c.keys[0] = n.keys[i-1]
		c.vals[0] = n.vals[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.keys[i-1] = left.keys[leftLast]
		n.vals[i-1] = left.vals[leftLast]
		left.vals[leftLast] = Value{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.keys[c.n] = n.keys[i]
		c.vals[c.n] = n.vals[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.keys[i] = right.keys[0]
		n.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		right.n--
		right.vals[right.n] = Value{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.keys[ln] = n.keys[i-1]
		left.vals[ln] = n.vals[i-1]
		copy(left.keys[ln+1:ln+1+int(child.n)], child.keys[:child.n])
		copy(left.vals[ln+1:ln+1+int(child.n)], child.vals[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.keys[i-1:n.n-1], n.keys[i:n.n])
		copy(n.vals[i-1:n.n-1], n.vals[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.keys[cn] = n.keys[0]
		c.vals[cn] = n.vals[0]
		copy(c.keys[cn+1:cn+1+int(right.n)], right.keys[:right.n])
		copy(c.vals[cn+1:cn+1+int(right.n)], right.vals[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.keys[0:n.n-1], n.keys[1:n.n])
		copy(n.vals[0:n.n-1], n.vals[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func (n *ordIntNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.vals[i])
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordIntNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, Int(n.keys[i]))
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, f)
		acc = f(acc, Int(n.keys[i]))
	}
	return n.children[n.n].foldlKeysInt(acc, f)
}

func (n *ordIntNode) foldlIntKeysRaw(acc int64, f func(int64, int64) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.keys[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlIntKeysRaw(acc, f)
		acc = f(acc, n.keys[i])
	}
	return n.children[n.n].foldlIntKeysRaw(acc, f)
}

func (n *ordIntNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(Int(n.keys[i]), acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, f)
		acc = f(Int(n.keys[i]), acc, n.vals[i])
	}
	return n.children[n.n].foldlWithKeyInt(acc, f)
}

func (n *ordIntNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, Int(n.keys[i]), n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, f)
		acc = f(acc, Int(n.keys[i]), n.vals[i])
	}
	return n.children[n.n].foldlWithKey(acc, f)
}

func (n *ordIntNode) foldrWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, Int(n.keys[i]), n.vals[i])
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, Int(n.keys[i]), n.vals[i])
		acc = n.children[i].foldrWithKey(acc, f)
	}
	return acc
}

func (n *ordIntNode) mapValues(f func(Value) Value) *ordIntNode {
	if n == nil {
		return nil
	}
	nn := &ordIntNode{n: n.n, leaf: n.leaf}
	copy(nn.keys[:n.n], n.keys[:n.n])
	for i := 0; i < int(n.n); i++ {
		nn.vals[i] = f(n.vals[i])
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

func (n *ordTupleIINode) writable(tx uint64) *ordTupleIINode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordTupleIINode) find(k ordTupleIIKey) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		mk := n.keys[mid]
		if mk.k0 < k.k0 || (mk.k0 == k.k0 && mk.k1 < k.k1) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && n.keys[lo] == k {
		return lo, true
	}
	return lo, false
}

func (n *ordTupleIINode) lookup(k ordTupleIIKey) (Value, bool) {
	cur := n
	for cur != nil {
		lo, hi := 0, int(cur.n)
		for lo < hi {
			mid := int(uint(lo+hi) >> 1)
			mk := cur.keys[mid]
			if mk.k0 < k.k0 || (mk.k0 == k.k0 && mk.k1 < k.k1) {
				lo = mid + 1
			} else {
				hi = mid
			}
		}
		if lo < int(cur.n) && cur.keys[lo] == k {
			return cur.vals[lo], true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[lo]
	}
	return Value{}, false
}

func (n *ordTupleIINode) insert(k ordTupleIIKey, origKey, v Value, tx uint64) (*ordTupleIINode, ordTupleIIKey, Value, Value, *ordTupleIINode, bool) {
	i, found := n.find(k)
	nn := n.writable(tx)
	if found {
		if origKey.Type != 0 {
			nn.origKeys[i] = origKey
		}
		nn.vals[i] = v
		return nn, ordTupleIIKey{}, Value{}, Value{}, nil, true
	}
	var replaced bool
	var splitK ordTupleIIKey
	var splitOrig, splitV Value
	var rightChild *ordTupleIINode
	if nn.leaf {
		copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
		copy(nn.origKeys[i+1:nn.n+1], nn.origKeys[i:nn.n])
		copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
		nn.keys[i] = k
		nn.origKeys[i] = origKey
		nn.vals[i] = v
		nn.n++
	} else {
		var childNew *ordTupleIINode
		childNew, splitK, splitOrig, splitV, rightChild, replaced = nn.children[i].insert(k, origKey, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.keys[i+1:nn.n+1], nn.keys[i:nn.n])
			copy(nn.origKeys[i+1:nn.n+1], nn.origKeys[i:nn.n])
			copy(nn.vals[i+1:nn.n+1], nn.vals[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.keys[i] = splitK
			nn.origKeys[i] = splitOrig
			nn.vals[i] = splitV
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		upK := nn.keys[ordSplitMid]
		upOrig := nn.origKeys[ordSplitMid]
		upV := nn.vals[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordTupleIINode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.keys[:rn], nn.keys[ordSplitMid+1:nn.n])
		copy(right.origKeys[:rn], nn.origKeys[ordSplitMid+1:nn.n])
		copy(right.vals[:rn], nn.vals[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.origKeys[j] = Value{}
			nn.vals[j] = Value{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, upK, upOrig, upV, right, replaced
	}
	return nn, ordTupleIIKey{}, Value{}, Value{}, nil, replaced
}

func (n *ordTupleIINode) delete(k ordTupleIIKey, tx uint64) (*ordTupleIINode, bool) {
	i, found := n.find(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.keys[i:nn.n-1], nn.keys[i+1:nn.n])
		copy(nn.origKeys[i:nn.n-1], nn.origKeys[i+1:nn.n])
		copy(nn.vals[i:nn.n-1], nn.vals[i+1:nn.n])
		nn.n--
		nn.origKeys[nn.n] = Value{}
		nn.vals[nn.n] = Value{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predK, predOrig, predV := nn.children[i].deleteMax(tx)
		nn.keys[i] = predK
		nn.origKeys[i] = predOrig
		nn.vals[i] = predV
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].delete(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordTupleIINode) deleteMax(tx uint64) (*ordTupleIINode, ordTupleIIKey, Value, Value) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		k, orig, v := nn.keys[last], nn.origKeys[last], nn.vals[last]
		nn.origKeys[last] = Value{}
		nn.vals[last] = Value{}
		nn.n--
		return nn, k, orig, v
	}
	lastChild := int(nn.n)
	childNew, k, orig, v := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, k, orig, v
}

func (n *ordTupleIINode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.keys[1:c.n+1], c.keys[:c.n])
		copy(c.origKeys[1:c.n+1], c.origKeys[:c.n])
		copy(c.vals[1:c.n+1], c.vals[:c.n])
		c.keys[0] = n.keys[i-1]
		c.origKeys[0] = n.origKeys[i-1]
		c.vals[0] = n.vals[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.keys[i-1] = left.keys[leftLast]
		n.origKeys[i-1] = left.origKeys[leftLast]
		n.vals[i-1] = left.vals[leftLast]
		left.origKeys[leftLast] = Value{}
		left.vals[leftLast] = Value{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.keys[c.n] = n.keys[i]
		c.origKeys[c.n] = n.origKeys[i]
		c.vals[c.n] = n.vals[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.keys[i] = right.keys[0]
		n.origKeys[i] = right.origKeys[0]
		n.vals[i] = right.vals[0]
		copy(right.keys[:right.n-1], right.keys[1:right.n])
		copy(right.origKeys[:right.n-1], right.origKeys[1:right.n])
		copy(right.vals[:right.n-1], right.vals[1:right.n])
		right.n--
		right.origKeys[right.n] = Value{}
		right.vals[right.n] = Value{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.keys[ln] = n.keys[i-1]
		left.origKeys[ln] = n.origKeys[i-1]
		left.vals[ln] = n.vals[i-1]
		copy(left.keys[ln+1:ln+1+int(child.n)], child.keys[:child.n])
		copy(left.origKeys[ln+1:ln+1+int(child.n)], child.origKeys[:child.n])
		copy(left.vals[ln+1:ln+1+int(child.n)], child.vals[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.keys[i-1:n.n-1], n.keys[i:n.n])
		copy(n.origKeys[i-1:n.n-1], n.origKeys[i:n.n])
		copy(n.vals[i-1:n.n-1], n.vals[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.origKeys[n.n-1] = Value{}
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.keys[cn] = n.keys[0]
		c.origKeys[cn] = n.origKeys[0]
		c.vals[cn] = n.vals[0]
		copy(c.keys[cn+1:cn+1+int(right.n)], right.keys[:right.n])
		copy(c.origKeys[cn+1:cn+1+int(right.n)], right.origKeys[:right.n])
		copy(c.vals[cn+1:cn+1+int(right.n)], right.vals[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.keys[0:n.n-1], n.keys[1:n.n])
		copy(n.origKeys[0:n.n-1], n.origKeys[1:n.n])
		copy(n.vals[0:n.n-1], n.vals[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.origKeys[n.n-1] = Value{}
		n.vals[n.n-1] = Value{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func ordTupleIIRootInsert(root *ordTupleIINode, size int, k ordTupleIIKey, origKey, v Value, tx uint64) (*ordTupleIINode, int) {
	if root == nil {
		r := &ordTupleIINode{owner: tx, n: 1, leaf: true}
		r.keys[0] = k
		r.origKeys[0] = origKey
		r.vals[0] = v
		return r, 1
	}
	newRoot, splitK, splitOrig, splitV, rightNode, replaced := root.insert(k, origKey, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordTupleIINode{owner: tx, n: 1, leaf: false}
		nr.keys[0] = splitK
		nr.origKeys[0] = splitOrig
		nr.vals[0] = splitV
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordTupleIIRootDelete(root *ordTupleIINode, size int, k ordTupleIIKey, tx uint64) (*ordTupleIINode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.delete(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}

func (n *ordTupleIINode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.vals[i])
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordTupleIINode) foldlKeysInt(acc int64, box func(int64, int64) Value, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, box, f)
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
	}
	return n.children[n.n].foldlKeysInt(acc, box, f)
}

func (n *ordTupleIINode) foldlWithKeyInt(acc int64, box func(int64, int64) Value, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), acc, n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, box, f)
		acc = f(ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), acc, n.vals[i])
	}
	return n.children[n.n].foldlWithKeyInt(acc, box, f)
}

func (n *ordTupleIINode) foldlWithKey(acc Value, box func(int64, int64) Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, box, f)
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
	}
	return n.children[n.n].foldlWithKey(acc, box, f)
}

func (n *ordTupleIINode) foldrWithKey(acc Value, box func(int64, int64) Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, box, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), n.vals[i])
		acc = n.children[i].foldrWithKey(acc, box, f)
	}
	return acc
}

func (n *ordTupleIINode) mapValues(f func(Value) Value) *ordTupleIINode {
	if n == nil {
		return nil
	}
	nn := &ordTupleIINode{n: n.n, leaf: n.leaf}
	copy(nn.keys[:n.n], n.keys[:n.n])
	copy(nn.origKeys[:n.n], n.origKeys[:n.n])
	for i := 0; i < int(n.n); i++ {
		nn.vals[i] = f(n.vals[i])
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

func collectOrdTupleIIItems(n *ordTupleIINode, box func(int64, int64) Value, items *[]OrdMapItem) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*items = append(*items, OrdMapItem{Key: ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), Val: n.vals[i]})
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIItems(n.children[i], box, items)
		*items = append(*items, OrdMapItem{Key: ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box), Val: n.vals[i]})
	}
	collectOrdTupleIIItems(n.children[cnt], box, items)
}

func collectOrdTupleIIValues(n *ordTupleIINode, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		*out = append(*out, n.vals[:cnt]...)
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIValues(n.children[i], out)
		*out = append(*out, n.vals[i])
	}
	collectOrdTupleIIValues(n.children[cnt], out)
}

func collectOrdTupleIIKeys(n *ordTupleIINode, box func(int64, int64) Value, out *[]Value) {
	if n == nil {
		return
	}
	cnt := int(n.n)
	if n.leaf {
		for i := 0; i < cnt; i++ {
			*out = append(*out, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
		}
		return
	}
	for i := 0; i < cnt; i++ {
		collectOrdTupleIIKeys(n.children[i], box, out)
		*out = append(*out, ordTupleIIKeyVal(n.origKeys[i], n.keys[i], box))
	}
	collectOrdTupleIIKeys(n.children[cnt], box, out)
}

// --- High-level persistent & transient OrdMap operations ---

func ordIntRootInsert(root *ordIntNode, size int, k int64, v Value, tx uint64) (*ordIntNode, int) {
	if root == nil {
		r := &ordIntNode{owner: tx, n: 1, leaf: true}
		r.keys[0] = k
		r.vals[0] = v
		return r, 1
	}
	newRoot, splitK, splitV, rightNode, replaced := root.insert(k, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordIntNode{owner: tx, n: 1, leaf: false}
		nr.keys[0] = splitK
		nr.vals[0] = splitV
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordIntRootDelete(root *ordIntNode, size int, k int64, tx uint64) (*ordIntNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.delete(k, tx)
	if !deleted {
		return root, size, false
	}
	if newRoot.n == 0 {
		if !newRoot.leaf {
			newRoot = newRoot.children[0]
		} else {
			newRoot = nil
		}
	}
	return newRoot, size - 1, true
}
