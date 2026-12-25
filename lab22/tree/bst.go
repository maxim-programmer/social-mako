package tree

import "fmt"

func Insert(root *Node, key int) *Node {
	if root == nil {
		return &Node{Key: key}
	}

	if key < root.Key {
		root.Left = Insert(root.Left, key)
	} else if key > root.Key {
		root.Right = Insert(root.Right, key)
	}

	return root
}

func Search(root *Node, key int) (*Node, int) {
	visited := 0

	for root != nil {
		visited++

		if key == root.Key {
			return root, visited
		}

		if key < root.Key {
			root = root.Left
		} else {
			root = root.Right
		}
	}

	return nil, visited
}

func Preorder(root *Node) {
	if root == nil {
		return
	}

	fmt.Print(root.Key, " ")
	Preorder(root.Left)
	Preorder(root.Right)
}

func Inorder(root *Node) {
	if root == nil {
		return
	}

	Inorder(root.Left)
	fmt.Print(root.Key, " ")
	Inorder(root.Right)
}

func Postorder(root *Node) {
	if root == nil {
		return
	}

	Postorder(root.Left)
	Postorder(root.Right)
	fmt.Print(root.Key, " ")
}

func Delete(root *Node, key int) *Node {
	if root == nil {
		return nil
	}

	if key < root.Key {
		root.Left = Delete(root.Left, key)
	} else if key > root.Key {
		root.Right = Delete(root.Right, key)
	} else {
		if root.Left == nil {
			return root.Right
		}
		if root.Right == nil {
			return root.Left
		}

		successor := root.Right
		for successor.Left != nil {
			successor = successor.Left
		}

		root.Key = successor.Key
		root.Right = Delete(root.Right, successor.Key)
	}

	return root
}

func Height(root *Node) int {
	if root == nil {
		return -1
	}

	leftHeight := Height(root.Left)
	rightHeight := Height(root.Right)

	if leftHeight > rightHeight {
		return leftHeight + 1
	}

	return rightHeight + 1
}
