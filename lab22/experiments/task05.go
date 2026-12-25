package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task05() {
	root := buildTree([]int{8, 4, 12, 2, 6, 10, 14})
	root = tree.Delete(root, 2)
	fmt.Print("После удаления листа (2): ")
	tree.Inorder(root)
	fmt.Println()

	root = buildTree([]int{8, 4, 12, 2, 6, 10, 14})
	root = tree.Delete(root, 2)
	root = tree.Delete(root, 4)
	fmt.Print("После удаления узла с одним потомком (4): ")
	tree.Inorder(root)
	fmt.Println()

	root = buildTree([]int{8, 4, 12, 2, 6, 10, 14})
	root = tree.Delete(root, 8)
	fmt.Print("После удаления узла с двумя потомками (8): ")
	tree.Inorder(root)
	fmt.Println()
}
