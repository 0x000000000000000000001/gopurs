package gopurs_runtime

// --- ordValNode methods ---

func (n *ordValNode) writable(tx uint64) *ordValNode {
	if tx != 0 && n.owner == tx {
		return n
	}
	c := *n
	c.owner = tx
	return &c
}

func (n *ordValNode) findCmp(k Value, cmp func(Value, Value) int) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		c := cmp(k, n.items[mid].Key)
		if c > 0 {
			lo = mid + 1
		} else if c < 0 {
			hi = mid
		} else {
			return mid, true
		}
	}
	return lo, false
}

func (n *ordValNode) findStr(k string) (int, bool) {
	lo, hi := 0, int(n.n)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		mk := StrValue(n.items[mid].Key)
		if mk < k {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo < int(n.n) && StrValue(n.items[lo].Key) == k {
		return lo, true
	}
	return lo, false
}

func (n *ordValNode) lookupCmp(k Value, cmp func(Value, Value) int) (Value, bool) {
	cur := n
	for cur != nil {
		i, found := cur.findCmp(k, cmp)
		if found {
			return cur.items[i].Val, true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[i]
	}
	return Value{}, false
}

func (n *ordValNode) lookupStr(k string) (Value, bool) {
	cur := n
	for cur != nil {
		i, found := cur.findStr(k)
		if found {
			return cur.items[i].Val, true
		}
		if cur.leaf {
			return Value{}, false
		}
		cur = cur.children[i]
	}
	return Value{}, false
}

func (n *ordValNode) insertCmp(k, v Value, cmp func(Value, Value) int, replaceKey bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	nn := n.writable(tx)
	if found {
		if replaceKey {
			nn.items[i].Key = k
		}
		nn.items[i].Val = v
		return nn, OrdMapItem{}, nil, true
	}
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if nn.leaf {
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: k, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = nn.children[i].insertCmp(k, v, cmp, replaceKey, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func (n *ordValNode) insertStr(k string, kv, v Value, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findStr(k)
	nn := n.writable(tx)
	if found {
		nn.items[i].Val = v
		return nn, OrdMapItem{}, nil, true
	}
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if nn.leaf {
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: kv, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = nn.children[i].insertStr(k, kv, v, tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func (n *ordValNode) deleteCmp(k Value, cmp func(Value, Value) int, tx uint64) (*ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.items[i:nn.n-1], nn.items[i+1:nn.n])
		nn.n--
		nn.items[nn.n] = OrdMapItem{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predItem := nn.children[i].deleteMax(tx)
		nn.items[i] = predItem
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].deleteCmp(k, cmp, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordValNode) deleteStr(k string, tx uint64) (*ordValNode, bool) {
	i, found := n.findStr(k)
	if n.leaf {
		if !found {
			return n, false
		}
		nn := n.writable(tx)
		copy(nn.items[i:nn.n-1], nn.items[i+1:nn.n])
		nn.n--
		nn.items[nn.n] = OrdMapItem{}
		return nn, true
	}
	if found {
		nn := n.writable(tx)
		predChild, predItem := nn.children[i].deleteMax(tx)
		nn.items[i] = predItem
		nn.children[i] = predChild
		nn.rebalanceChild(i, tx)
		return nn, true
	}
	childNew, deleted := n.children[i].deleteStr(k, tx)
	if !deleted {
		return n, false
	}
	nn := n.writable(tx)
	nn.children[i] = childNew
	nn.rebalanceChild(i, tx)
	return nn, true
}

func (n *ordValNode) deleteMax(tx uint64) (*ordValNode, OrdMapItem) {
	nn := n.writable(tx)
	if nn.leaf {
		last := int(nn.n) - 1
		item := nn.items[last]
		nn.items[last] = OrdMapItem{}
		nn.n--
		return nn, item
	}
	lastChild := int(nn.n)
	childNew, item := nn.children[lastChild].deleteMax(tx)
	nn.children[lastChild] = childNew
	nn.rebalanceChild(lastChild, tx)
	return nn, item
}

func (n *ordValNode) rebalanceChild(i int, tx uint64) {
	child := n.children[i]
	if int(child.n) >= ordMinItems {
		return
	}
	if i > 0 && int(n.children[i-1].n) > ordMinItems {
		left := n.children[i-1].writable(tx)
		c := child.writable(tx)
		copy(c.items[1:c.n+1], c.items[:c.n])
		c.items[0] = n.items[i-1]
		if !left.leaf {
			copy(c.children[1:c.n+2], c.children[:c.n+1])
			c.children[0] = left.children[left.n]
			left.children[left.n] = nil
		}
		c.n++
		leftLast := int(left.n) - 1
		n.items[i-1] = left.items[leftLast]
		left.items[leftLast] = OrdMapItem{}
		left.n--
		n.children[i-1] = left
		n.children[i] = c
		return
	}
	if i < int(n.n) && int(n.children[i+1].n) > ordMinItems {
		right := n.children[i+1].writable(tx)
		c := child.writable(tx)
		c.items[c.n] = n.items[i]
		if !right.leaf {
			c.children[c.n+1] = right.children[0]
			copy(right.children[:right.n], right.children[1:right.n+1])
			right.children[right.n] = nil
		}
		c.n++
		n.items[i] = right.items[0]
		copy(right.items[:right.n-1], right.items[1:right.n])
		right.n--
		right.items[right.n] = OrdMapItem{}
		n.children[i] = c
		n.children[i+1] = right
		return
	}
	if i > 0 {
		left := n.children[i-1].writable(tx)
		ln := int(left.n)
		left.items[ln] = n.items[i-1]
		copy(left.items[ln+1:ln+1+int(child.n)], child.items[:child.n])
		if !child.leaf {
			copy(left.children[ln+1:ln+1+int(child.n)+1], child.children[:child.n+1])
		}
		left.n = uint8(ln + 1 + int(child.n))
		copy(n.items[i-1:n.n-1], n.items[i:n.n])
		copy(n.children[i:n.n], n.children[i+1:n.n+1])
		n.items[n.n-1] = OrdMapItem{}
		n.children[n.n] = nil
		n.n--
		n.children[i-1] = left
	} else {
		c := child.writable(tx)
		right := n.children[1]
		cn := int(c.n)
		c.items[cn] = n.items[0]
		copy(c.items[cn+1:cn+1+int(right.n)], right.items[:right.n])
		if !right.leaf {
			copy(c.children[cn+1:cn+1+int(right.n)+1], right.children[:right.n+1])
		}
		c.n = uint8(cn + 1 + int(right.n))
		copy(n.items[0:n.n-1], n.items[1:n.n])
		copy(n.children[1:n.n], n.children[2:n.n+1])
		n.items[n.n-1] = OrdMapItem{}
		n.children[n.n] = nil
		n.n--
		n.children[0] = c
	}
}

func (n *ordValNode) foldlInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlInt(acc, f)
		acc = f(acc, n.items[i].Val)
	}
	return n.children[n.n].foldlInt(acc, f)
}

func (n *ordValNode) foldlKeysInt(acc int64, f func(int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Key)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlKeysInt(acc, f)
		acc = f(acc, n.items[i].Key)
	}
	return n.children[n.n].foldlKeysInt(acc, f)
}

func (n *ordValNode) foldlWithKeyInt(acc int64, f func(Value, int64, Value) int64) int64 {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(n.items[i].Key, acc, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKeyInt(acc, f)
		acc = f(n.items[i].Key, acc, n.items[i].Val)
	}
	return n.children[n.n].foldlWithKeyInt(acc, f)
}

func (n *ordValNode) foldlWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			acc = f(acc, n.items[i].Key, n.items[i].Val)
		}
		return acc
	}
	for i := 0; i < int(n.n); i++ {
		acc = n.children[i].foldlWithKey(acc, f)
		acc = f(acc, n.items[i].Key, n.items[i].Val)
	}
	return n.children[n.n].foldlWithKey(acc, f)
}

func (n *ordValNode) foldrWithKey(acc Value, f func(Value, Value, Value) Value) Value {
	if n.leaf {
		for i := int(n.n) - 1; i >= 0; i-- {
			acc = f(acc, n.items[i].Key, n.items[i].Val)
		}
		return acc
	}
	acc = n.children[n.n].foldrWithKey(acc, f)
	for i := int(n.n) - 1; i >= 0; i-- {
		acc = f(acc, n.items[i].Key, n.items[i].Val)
		acc = n.children[i].foldrWithKey(acc, f)
	}
	return acc
}

func (n *ordValNode) mapValues(f func(Value) Value) *ordValNode {
	if n == nil {
		return nil
	}
	nn := &ordValNode{n: n.n, leaf: n.leaf}
	for i := 0; i < int(n.n); i++ {
		nn.items[i] = OrdMapItem{Key: n.items[i].Key, Val: f(n.items[i].Val)}
	}
	if !n.leaf {
		for i := 0; i <= int(n.n); i++ {
			nn.children[i] = n.children[i].mapValues(f)
		}
	}
	return nn
}

func ordValRootInsertCmp(root *ordValNode, size int, k, v Value, cmp func(Value, Value) int, replaceKey bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: k, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertCmp(k, v, cmp, replaceKey, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordValRootInsertStr(root *ordValNode, size int, k string, kv, v Value, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: kv, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertStr(k, kv, v, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func visitOrdValNode(n *ordValNode, f func(OrdMapItem)) {
	if n == nil {
		return
	}
	if n.leaf {
		for i := 0; i < int(n.n); i++ {
			f(n.items[i])
		}
		return
	}
	for i := 0; i < int(n.n); i++ {
		visitOrdValNode(n.children[i], f)
		f(n.items[i])
	}
	visitOrdValNode(n.children[n.n], f)
}

func (n *ordValNode) insertWithStr(k string, kv, v Value, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findStr(k)
	if found {
		if combine == nil && !replaceOnFound {
			return n, OrdMapItem{}, nil, true
		}
		nn := n.writable(tx)
		if combine != nil {
			if swapCombine {
				nn.items[i].Val = combine(v, nn.items[i].Val)
			} else {
				nn.items[i].Val = combine(nn.items[i].Val, v)
			}
		} else {
			nn.items[i].Val = v
		}
		return nn, OrdMapItem{}, nil, true
	}
	var nn *ordValNode
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if n.leaf {
		nn = n.writable(tx)
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: kv, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = n.children[i].insertWithStr(k, kv, v, combine, swapCombine, replaceOnFound, tx)
		if childNew == n.children[i] && rightChild == nil {
			return n, OrdMapItem{}, nil, replaced
		}
		nn = n.writable(tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func ordValRootInsertWithStr(root *ordValNode, size int, k string, kv, v Value, combine func(Value, Value) Value, swapCombine, replaceOnFound bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: kv, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertWithStr(k, kv, v, combine, swapCombine, replaceOnFound, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func (n *ordValNode) insertWithCmp(k, v Value, cmp func(Value, Value) int, combine func(Value, Value) Value, swapCombine, replaceKey bool, tx uint64) (*ordValNode, OrdMapItem, *ordValNode, bool) {
	i, found := n.findCmp(k, cmp)
	if found {
		nn := n.writable(tx)
		if replaceKey {
			nn.items[i].Key = k
		}
		if swapCombine {
			nn.items[i].Val = combine(v, nn.items[i].Val)
		} else {
			nn.items[i].Val = combine(nn.items[i].Val, v)
		}
		return nn, OrdMapItem{}, nil, true
	}
	var nn *ordValNode
	var replaced bool
	var splitItem OrdMapItem
	var rightChild *ordValNode
	if n.leaf {
		nn = n.writable(tx)
		copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
		nn.items[i] = OrdMapItem{Key: k, Val: v}
		nn.n++
	} else {
		var childNew *ordValNode
		childNew, splitItem, rightChild, replaced = n.children[i].insertWithCmp(k, v, cmp, combine, swapCombine, replaceKey, tx)
		nn = n.writable(tx)
		nn.children[i] = childNew
		if rightChild != nil {
			copy(nn.items[i+1:nn.n+1], nn.items[i:nn.n])
			copy(nn.children[i+2:nn.n+2], nn.children[i+1:nn.n+1])
			nn.items[i] = splitItem
			nn.children[i+1] = rightChild
			nn.n++
		}
	}
	if int(nn.n) > ordMaxItems {
		up := nn.items[ordSplitMid]
		rn := nn.n - ordSplitMid - 1
		right := &ordValNode{owner: tx, n: rn, leaf: nn.leaf}
		copy(right.items[:rn], nn.items[ordSplitMid+1:nn.n])
		for j := ordSplitMid; j < int(nn.n); j++ {
			nn.items[j] = OrdMapItem{}
		}
		if !nn.leaf {
			copy(right.children[:rn+1], nn.children[ordSplitMid+1:nn.n+1])
			for j := ordSplitMid + 1; j <= int(nn.n); j++ {
				nn.children[j] = nil
			}
		}
		nn.n = ordSplitMid
		return nn, up, right, replaced
	}
	return nn, OrdMapItem{}, nil, replaced
}

func ordValRootInsertWithCmp(root *ordValNode, size int, k, v Value, cmp func(Value, Value) int, combine func(Value, Value) Value, swapCombine, replaceKey bool, tx uint64) (*ordValNode, int) {
	if root == nil {
		r := &ordValNode{owner: tx, n: 1, leaf: true}
		r.items[0] = OrdMapItem{Key: k, Val: v}
		return r, 1
	}
	newRoot, splitItem, rightNode, replaced := root.insertWithCmp(k, v, cmp, combine, swapCombine, replaceKey, tx)
	if !replaced {
		size++
	}
	if rightNode != nil {
		nr := &ordValNode{owner: tx, n: 1, leaf: false}
		nr.items[0] = splitItem
		nr.children[0] = newRoot
		nr.children[1] = rightNode
		return nr, size
	}
	return newRoot, size
}

func ordValRootDeleteCmp(root *ordValNode, size int, k Value, cmp func(Value, Value) int, tx uint64) (*ordValNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.deleteCmp(k, cmp, tx)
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

func ordValRootDeleteStr(root *ordValNode, size int, k string, tx uint64) (*ordValNode, int, bool) {
	if root == nil {
		return nil, 0, false
	}
	newRoot, deleted := root.deleteStr(k, tx)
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
