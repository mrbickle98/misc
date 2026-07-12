package main

import (
	"slices"
)

type Node struct {
	keys     []int
	values   []int
	children []*Node
	leaf     bool
}

type BTree struct {
	root  *Node
	order int
	size  int
}

func New(order int) *BTree {
	if order < 3 {
		panic("minimum order must be 3")
	}
	return &BTree{order: order}
}

// search method
// return value associated with the key and
// if the key was found or not
// we cant keep the just an int, becase we cant
// reliably return this information with just one
// key
func (t *BTree) search(key int) (int, bool) {
	if t.root == nil {
		return 0, false
	}
	return searchNode(t.root, key)
}

// use binary search recursively to find the corresponding range
func searchNode(n *Node, key int) (int, bool) {
	idx, found := slices.BinarySearch(n.keys, key)
	if found {
		return n.keys[idx], true
	}

	if n.leaf {
		// if key was not found and we have reached a leaf node,
		// there is no chance that we can further figure it out
		// recursively because a leaf has no children
		return 0, false
	}

	// why idx -> because binary search will always give the position
	// where the key should've existed (if it does not) and if we are reaching here
	// that means the key does not exist
	// if idx == 0, that means the key is less than the left most key
	// if idx is len(n.keys), that means the key is greater than the right most keys
	// else the key should exist between idx-1 and idx
	return searchNode(n.children[idx], key)
}

func (t *BTree) splitChild(parent *Node, idx int) {
	full := parent.children[idx]

	if len(full.keys) < t.order-1 {
		return
	}

	// would always be this because keys are already
	// sorted
	medianIdx := (t.order - 1) / 2

	medianKey := full.keys[medianIdx]
	medianVal := full.values[medianIdx]

	// create the right sibling
	right := &Node{leaf: full.leaf}

	right.keys = append(right.keys, full.keys[medianIdx+1:]...)
	right.values = append(right.values, full.values[medianIdx+1:]...)

	if !full.leaf {
		right.children = append(right.children, full.children[medianIdx+1:]...)
	}

	// create the left sibling
	left := full
	left.keys = left.keys[:medianIdx:medianIdx]
	left.values = left.values[:medianIdx:medianIdx]

	if !left.leaf {
		left.children = left.children[: medianIdx+1 : medianIdx+1]
	}

	// sort out the stuff for parent - insert the median onto parent
	parent.keys = slices.Insert(parent.keys, idx, medianKey)
	parent.values = slices.Insert(parent.values, idx, medianVal)

	parent.children = slices.Insert(parent.children, idx+1, right)
}

func (t *BTree) insertNonFull(n *Node, key int, value int) {
	idx, found := slices.BinarySearch(n.keys, key)

	if n.leaf {
		if found {
			// key already exists, no-op
			return
		}
		n.keys = slices.Insert(n.keys, idx, key)
		n.values = slices.Insert(n.values, idx, value)
		t.size++
		return
	}

	if found {
		// key already exists, no-op
		n.values[idx] = value
		return
	}

	if len(n.children[idx].keys) == t.order-1 {
		t.splitChild(n, idx)

		if key > n.keys[idx] {
			idx++
		}
	}

	t.insertNonFull(n.children[idx], key, value)
}

func (t *BTree) insert(key int, value int) {
	if t.root == nil {
		t.root = &Node{leaf: true}
		t.root.keys = []int{key}
		t.root.values = []int{value}
		t.size = 1
		return
	}

	if len(t.root.keys) == t.order-1 {
		newRoot := &Node{leaf: false}
		newRoot.children = []*Node{t.root}
		t.splitChild(newRoot, 0)
		t.root = newRoot
	}

	t.insertNonFull(t.root, key, value)
}
