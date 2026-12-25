package main

import (
	"fmt"
)

type Node struct {
	value int
	next  *Node
}

type Stack struct {
	head *Node
	size int
}

func (s *Stack) Push(value int) {
	newNode := &Node{value: value, next: s.head}
	s.head = newNode
	s.size++
}

func (s *Stack) Pop() (int, bool) {
	if s.head == nil {
		return 0, false
	}
	val := s.head.value
	s.head = s.head.next
	s.size--
	return val, true
}

func (s *Stack) Peek() (int, bool) {
	if s.head == nil {
		return 0, false
	}
	return s.head.value, true
}

func (s *Stack) Size() int {
	return s.size
}

func main() {
	stack := &Stack{}

	elements := []int{5, 0, 1, 7, 9}
	for _, v := range elements {
		stack.Push(v)
	}

	if val, ok := stack.Peek(); ok {
		fmt.Printf("Top element (peek): %d\n", val)
	}

	stack.Pop()
	stack.Pop()

	if val, ok := stack.Peek(); ok {
		fmt.Printf("Top element after pops: %d\n", val)
	}

	fmt.Printf("Final size: %d\n", stack.Size())
}