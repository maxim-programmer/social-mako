package heap

import "fmt"

type MinHeap struct {
	data []int
}

func NewMinHeap(data []int) *MinHeap {
	return &MinHeap{data: data}
}

func NewEmptyMinHeap() *MinHeap {
	return &MinHeap{data: []int{}}
}

func ParentIndex(i int) int {
	return (i - 1) / 2
}

func LeftIndex(i int) int {
	return 2*i + 1
}

func RightIndex(i int) int {
	return 2*i + 2
}

func (h *MinHeap) HasParent(i int) bool {
	return ParentIndex(i) >= 0 && i > 0
}

func (h *MinHeap) HasLeft(i int) bool {
	return LeftIndex(i) < len(h.data)
}

func (h *MinHeap) HasRight(i int) bool {
	return RightIndex(i) < len(h.data)
}

func (h *MinHeap) Describe() {
	for i, val := range h.data {
		fmt.Printf("Индекс %d, значение %d: ", i, val)

		if h.HasParent(i) {
			parentIdx := ParentIndex(i)
			fmt.Printf("родитель = %d (индекс %d), ", h.data[parentIdx], parentIdx)
		} else {
			fmt.Printf("родителя нет (корень), ")
		}

		if h.HasLeft(i) {
			leftIdx := LeftIndex(i)
			fmt.Printf("левый потомок = %d (индекс %d), ", h.data[leftIdx], leftIdx)
		} else {
			fmt.Printf("левого потомка нет, ")
		}

		if h.HasRight(i) {
			rightIdx := RightIndex(i)
			fmt.Printf("правый потомок = %d (индекс %d)", h.data[rightIdx], rightIdx)
		} else {
			fmt.Printf("правого потомка нет")
		}

		fmt.Println()
	}
}

func (h *MinHeap) siftUp(index int) {
	for h.HasParent(index) {
		parentIdx := ParentIndex(index)

		if h.data[index] < h.data[parentIdx] {
			h.data[index], h.data[parentIdx] = h.data[parentIdx], h.data[index]
			index = parentIdx
		} else {
			break
		}
	}
}

func (h *MinHeap) Push(value int) {
	h.data = append(h.data, value)
	h.siftUp(len(h.data) - 1)
}

func (h *MinHeap) Data() []int {
	return h.data
}

func (h *MinHeap) IsValidMinHeap() bool {
	for i := range h.data {
		if h.HasLeft(i) && h.data[i] > h.data[LeftIndex(i)] {
			return false
		}
		if h.HasRight(i) && h.data[i] > h.data[RightIndex(i)] {
			return false
		}
	}
	return true
}

func (h *MinHeap) siftDown(index int) {
	for h.HasLeft(index) {
		smallerChildIdx := LeftIndex(index)

		if h.HasRight(index) && h.data[RightIndex(index)] < h.data[LeftIndex(index)] {
			smallerChildIdx = RightIndex(index)
		}

		if h.data[index] < h.data[smallerChildIdx] {
			break
		}

		h.data[index], h.data[smallerChildIdx] = h.data[smallerChildIdx], h.data[index]
		index = smallerChildIdx
	}
}

func (h *MinHeap) Pop() (int, bool) {
	if len(h.data) == 0 {
		return 0, false
	}

	min := h.data[0]
	lastIdx := len(h.data) - 1

	h.data[0] = h.data[lastIdx]
	h.data = h.data[:lastIdx]

	if len(h.data) > 0 {
		h.siftDown(0)
	}

	return min, true
}

func (h *MinHeap) IsEmpty() bool {
	return len(h.data) == 0
}
