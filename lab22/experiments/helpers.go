package experiments

import "tree-range-lab/tree"

func buildTree(values []int) *tree.Node {
	var root *tree.Node
	for _, value := range values {
		root = tree.Insert(root, value)
	}
	return root
}
