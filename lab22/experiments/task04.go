package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task04() {
	var root *tree.Node

	values := []int{8, 4, 12, 2, 6, 10, 14}
	
	root = buildTree(values)

	fmt.Print("Preorder:  ")
	tree.Preorder(root)
	fmt.Println()

	fmt.Print("Inorder:   ")
	tree.Inorder(root)
	fmt.Println()

	fmt.Print("Postorder: ")
	tree.Postorder(root)
	fmt.Println()
}
