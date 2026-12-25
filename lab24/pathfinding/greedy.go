package pathfinding

import (
	"container/heap"
)

type Item struct {
	Position Position
	Priority int
	Order    int
}

type PrioriryQueue []Item

func (pq PrioriryQueue) Len() int {
	return len(pq)
}

func (pq PrioriryQueue) Less(i, j int) bool {
	if pq[i].Priority == pq[j].Priority {
		return pq[i].Order < pq[j].Order
	}

	return pq[i].Priority < pq[j].Priority
}

func (pq PrioriryQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PrioriryQueue) Push(x any) {
	item := x.(Item)
	*pq = append(*pq, item)
}

func (pq *PrioriryQueue) Pop() any {
	old := *pq
	n := len(old)

	item := old[n-1]
	*pq = old[:n-1]

	return item
}

func GreedyBestFirstSearch(
	grid [][]rune,
	start,
	goal Position,
) ([]Position, int, bool) {
	pq := &PrioriryQueue{}

	heap.Init(pq)

	order := 0

	heap.Push(pq, Item{
		Position: start,
		Priority: Manhattan(start, goal),
		Order:    order,
	})

	discovered := make(map[Position]bool)
	discovered[start] = true

	parent := make(map[Position]Position)

	processed := 0

	for pq.Len() > 0 {
		item := heap.Pop(pq).(Item)
		current := item.Position

		processed++

		if current == goal {
			break
		}

		neighbors := GetNeighbors(current, grid)

		for _, neighbor := range neighbors {
			if discovered[neighbor] {
				continue
			}

			discovered[neighbor] = true

			parent[neighbor] = current

			order++

			heap.Push(pq, Item{
				Position: neighbor,
				Priority: Manhattan(neighbor, goal),
				Order:    order,
			})
		}
	}

	if !discovered[goal] {
		return nil, processed, false
	}

	var path []Position

	current := goal

	for current != start {
		path = append(path, current)
		current = parent[current]
	}

	path = append(path, start)

	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}

	return path, processed, true
}
