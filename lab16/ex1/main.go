package main

import (
	"fmt"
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

func (l *DynamicList) Insert(index int, value int) {
	if index < 0 || index > l.size {
		return
	}
	if l.size == l.capacity {
		l.grow()
	}
	copy(l.data[index+1:l.size+1], l.data[index:l.size])
	l.data[index] = value
	l.size++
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

func main() {
	list := NewDynamicList(2)

	elements := []int{5, 0, 1, 7, 9, 4, 6, 2, 1}
	for _, v := range elements {
		list.Add(v)
	}

	list.Insert(7, 8)

	list.Remove(5)

	for i := 0; i < list.Size(); i++ {
		val, _ := list.Get(i)
		fmt.Printf("%d ", val)
	}
	fmt.Printf("\nSize: %d\n", list.Size())
}