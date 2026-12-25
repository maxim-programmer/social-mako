package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task07() {
	ll := buildTree([]int{30, 20, 10})
	ll = tree.RotateRight(ll)
	printAVL("LL: 30, 20, 10", ll)

	rr := buildTree([]int{10, 20, 30})
	rr = tree.RotateLeft(rr)
	printAVL("RR: 10, 20, 30", rr)

	lr := buildTree([]int{30, 10, 20})
	lr.Left = tree.RotateLeft(lr.Left)
	lr = tree.RotateRight(lr)
	printAVL("LR: 30, 10, 20", lr)

	rl := buildTree([]int{10, 30, 20})
	rl.Right = tree.RotateRight(rl.Right)
	rl = tree.RotateLeft(rl)
	printAVL("RL: 10, 30, 20", rl)
}

func printAVL(label string, root *tree.Node) {
	fmt.Println(label)
	fmt.Println("Корень:", root.Key)
	fmt.Println("Левый потомок:", root.Left.Key)
	fmt.Println("Правый потомок:", root.Right.Key)
	fmt.Println("Высота:", tree.Height(root))
	fmt.Println("Баланс-фактор:", tree.BalanceFactor(root))
	fmt.Println()
}
