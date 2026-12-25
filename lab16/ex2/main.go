package main

import (
	"fmt"
)

type Node struct {
	value int
	next  *Node
}

type LinkedList struct {
	head *Node
}

func (l *LinkedList) AddFirst(value int) {
	newNode := &Node{value: value, next: l.head}
	l.head = newNode
}

func (l *LinkedList) AddLast(value int) {
	newNode := &Node{value: value}
	if l.head == nil {
		l.head = newNode
		return
	}
	current := l.head
	for current.next != nil {
		current = current.next
	}
	current.next = newNode
}

func (l *LinkedList) RemoveFirst() {
	if l.head == nil {
		return
	}
	l.head = l.head.next
}

func (l *LinkedList) RemoveLast() {
	if l.head == nil {
		return
	}
	if l.head.next == nil {
		l.head = nil
		return
	}
	current := l.head
	for current.next.next != nil {
		current = current.next
	}
	current.next = nil
}

func (l *LinkedList) Get(index int) (int, bool) {
	if index < 0 {
		return 0, false
	}
	current := l.head
	for i := 0; i < index; i++ {
		if current == nil {
			return 0, false
		}
		current = current.next
	}
	if current == nil {
		return 0, false
	}
	return current.value, true
}

func (l *LinkedList) Size() int {
	count := 0
	current := l.head
	for current != nil {
		count++
		current = current.next
	}
	return count
}

func (l *LinkedList) Print() {
	current := l.head
	for current != nil {
		fmt.Printf("%d ", current.value)
		current = current.next
	}
	fmt.Println()
}

func main() {
	list := &LinkedList{}

	values := []int{5, 3, 5, 20}
	for _, v := range values {
		list.AddLast(v)
	}

	list.AddLast(7)
	list.RemoveFirst()
	list.RemoveLast()

	list.Print()
}