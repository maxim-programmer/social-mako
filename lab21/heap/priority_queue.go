package heap

import (
	"container/heap"
)

type Task struct {
	Priority    int
	Description string
	order       int
}

type PriorityQueue []*Task

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].Priority == pq[j].Priority {
		return pq[i].order < pq[j].order
	}
	return pq[i].Priority < pq[j].Priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	task := x.(*Task)
	*pq = append(*pq, task)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	task := old[n-1]
	*pq = old[:n-1]
	return task
}

func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{}
	heap.Init(pq)
	return pq
}

func (pq *PriorityQueue) AddTask(priority int, description string, order int) {
	task := &Task{Priority: priority, Description: description, order: order}
	heap.Push(pq, task)
}

func (pq *PriorityQueue) PopTask() *Task {
	if pq.Len() == 0 {
		return nil
	}
	return heap.Pop(pq).(*Task)
}
