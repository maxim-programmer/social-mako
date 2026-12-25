package main

import (
	"fmt"
	"time"
)

type DynamicList struct {
	data     []int
	size     int
	capacity int
}

func NewDynamicList(initialCapacity int) *DynamicList {
	return &DynamicList{
		data:     make([]int, initialCapacity),
		size:     0,
		capacity: initialCapacity,
	}
}

func (l *DynamicList) Add(value int) {
	if l.size == l.capacity {
		l.grow()
	}
	l.data[l.size] = value
	l.size++
}

func (l *DynamicList) grow() {
	if l.capacity == 0 {
		l.capacity = 1
	} else {
		l.capacity *= 2
	}
	newData := make([]int, l.capacity)
	copy(newData, l.data)
	l.data = newData
}

func (l *DynamicList) Remove(index int) {
	if index < 0 || index >= l.size {
		return
	}
	copy(l.data[index:l.size-1], l.data[index+1:l.size])
	l.size--
}

func (l *DynamicList) Get(index int) (int, bool) {
	if index < 0 || index >= l.size {
		return 0, false
	}
	return l.data[index], true
}

func (l *DynamicList) Size() int {
	return l.size
}

type Node struct {
	value int
	next  *Node
}

type LinkedList struct {
	head *Node
	size int
}

func (l *LinkedList) AddLast(value int) {
	newNode := &Node{value: value}

	if l.head == nil {
		l.head = newNode
		l.size++
		return
	}

	current := l.head

	for current.next != nil {
		current = current.next
	}

	current.next = newNode
	l.size++
}

func (l *LinkedList) RemoveFirst() {
	if l.head == nil {
		return
	}

	l.head = l.head.next
	l.size--
}

func (l *LinkedList) Get(index int) (int, bool) {
	if index < 0 || index >= l.size {
		return 0, false
	}

	current := l.head

	for i := 0; i < index; i++ {
		current = current.next
	}

	return current.value, true
}

func (l *LinkedList) Size() int {
	return l.size
}

func benchmark(n int) {
	fmt.Printf("\n========== N = %d ==========\n", n)

	start := time.Now()

	array := NewDynamicList(1)

	for i := 0; i < n; i++ {
		array.Add(i)
	}

	arrayAdd := time.Since(start)

	start = time.Now()

	list := &LinkedList{}

	for i := 0; i < n; i++ {
		list.AddLast(i)
	}

	listAdd := time.Since(start)

	start = time.Now()

	for i := 0; i < n; i++ {
		array.Get(n / 2)
	}

	arrayGet := time.Since(start)

	start = time.Now()

	for i := 0; i < n; i++ {
		list.Get(n / 2)
	}

	listGet := time.Since(start)

	start = time.Now()

	for i := 0; i < n; i++ {
		array.Remove(0)
	}

	arrayRemove := time.Since(start)

	start = time.Now()

	for i := 0; i < n; i++ {
		list.RemoveFirst()
	}

	listRemove := time.Since(start)

	start = time.Now()

	for i := 0; i < n; i++ {
		array.Size()
	}

	arraySize := time.Since(start)

	start = time.Now()

	for i := 0; i < n; i++ {
		list.Size()
	}

	listSize := time.Since(start)

	fmt.Printf("%-20s %-15s %-15s\n", "Operation", "Array", "LinkedList")
	fmt.Printf("%-20s %-15v %-15v\n", "AddLast", arrayAdd, listAdd)
	fmt.Printf("%-20s %-15v %-15v\n", "Get(index)", arrayGet, listGet)
	fmt.Printf("%-20s %-15v %-15v\n", "RemoveFirst", arrayRemove, listRemove)
	fmt.Printf("%-20s %-15v %-15v\n", "Size()", arraySize, listSize)
}

func main() {
	sizes := []int{100, 1000, 10000}

	for _, n := range sizes {
		benchmark(n)
	}
}