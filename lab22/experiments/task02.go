package experiments

import (
	"fmt"

	"tree-range-lab/tree"
)

func Task02() {
	var root *tree.Node

	values := []int{8, 4, 12, 2, 6, 10, 14}

	root = buildTree(values)

	fmt.Println("Корень:", root.Key)
	fmt.Println("Левый потомок:", root.Left.Key)
	fmt.Println("Правый потомок:", root.Right.Key)
	fmt.Println("Лист:", root.Left.Left.Key)
}