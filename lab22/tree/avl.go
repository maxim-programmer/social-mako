package tree

func BalanceFactor(root *Node) int {
	if root == nil {
		return 0
	}

	return Height(root.Left) - Height(root.Right)
}

func RotateRight(root *Node) *Node {
	if root == nil || root.Left == nil {
		return root
	}

	pivot := root.Left
	root.Left = pivot.Right
	pivot.Right = root

	return pivot
}

func RotateLeft(root *Node) *Node {
	if root == nil || root.Right == nil {
		return root
	}

	pivot := root.Right
	root.Right = pivot.Left
	pivot.Left = root

	return pivot
}
