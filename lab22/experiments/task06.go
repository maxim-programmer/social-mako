package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task06() {
	tree1 := buildTree([]int{8, 4, 12, 2, 6, 10, 14})

	tree2 := buildTree([]int{2, 4, 6, 8, 10, 12, 14})

	_, visited1 := tree.Search(tree1, 14)
	_, visited2 := tree.Search(tree2, 14)

	fmt.Println("Первое дерево:")
	fmt.Println("Высота:", tree.Height(tree1))
	fmt.Println("Посещено узлов при поиске 14:", visited1)

	fmt.Println("\nВторое дерево:")
	fmt.Println("Высота:", tree.Height(tree2))
	fmt.Println("Посещено узлов при поиске 14:", visited2)
}
