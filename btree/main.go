package main

import "fmt"

func main() {
	tree := New(4)

	keys := []int{10, 20, 5, 6, 12, 30, 7, 17}
	for _, k := range keys {
		tree.insert(k, k*10)
	}

	for _, k := range keys {
		v, ok := tree.search(k)
		fmt.Printf("search(%d) -> (%d, %v)\n", k, v, ok)
	}

	v, ok := tree.search(999)
	fmt.Printf("search(%d) -> (%d, %v)\n", 999, v, ok)
}