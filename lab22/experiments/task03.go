package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task03() {
	var root *tree.Node

	values := []int{8, 4, 12, 2, 6, 10, 14}
	
	root = buildTree(values)

	tests := []int{6, 14, 5}

	for _, key := range tests {
		node, visited := tree.Search(root, key)

		if node != nil {
			fmt.Printf("Ключ %d найден, посещено узлов: %d\n", key, visited)
		} else {
			fmt.Printf("Ключ %d не найден, посещено узлов: %d\n", key, visited)
		}
	}
}
