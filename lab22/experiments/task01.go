package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task01() {
	root := &tree.Node{Key: 8}

	root.Left = &tree.Node{Key: 4}
	root.Right = &tree.Node{Key: 12}

	root.Left.Left = &tree.Node{Key: 2}
	root.Left.Right = &tree.Node{Key: 6}

	root.Right.Left = &tree.Node{Key: 10}
	root.Right.Right = &tree.Node{Key: 14}

	fmt.Println("Корень:", root.Key)
	fmt.Println("Левый потомок корня:", root.Left.Key)
	fmt.Println("Правый потомок корня:", root.Right.Key)
	fmt.Println("Один из листьев:", root.Left.Left.Key)
}
