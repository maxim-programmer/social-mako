package pathfinding

import "container/heap"

type AStarItem struct {
	Position Position
	G        int
	F        float64
	Order    int
}

type AStarPriorityQueue []AStarItem

func (pq AStarPriorityQueue) Len() int {
	return len(pq)
}

func (pq AStarPriorityQueue) Less(i, j int) bool {
	if pq[i].F == pq[j].F {
		return pq[i].Order < pq[j].Order
	}

	return pq[i].F < pq[j].F
}

func (pq AStarPriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *AStarPriorityQueue) Push(x any) {
	*pq = append(*pq, x.(AStarItem))
}

func (pq *AStarPriorityQueue) Pop() any {
	old := *pq
	n := len(old)

	item := old[n-1]
	*pq = old[:n-1]

	return item
}

func AStar(
	grid [][]rune,
	start Position,
	goal Position,
	heuristic func(Position, Position) float64,
) ([]Position, int, bool) {
	return AStarWithCost(grid, start, goal, heuristic, UnitCost)
}

func AStarWithCost(
	grid [][]rune,
	start Position,
	goal Position,
	heuristic func(Position, Position) float64,
	entryCost func(Position) int,
) ([]Position, int, bool) {
	pq := &AStarPriorityQueue{}
	heap.Init(pq)

	order := 0

	gScore := make(map[Position]int)
	gScore[start] = 0

	parent := make(map[Position]Position)

	heap.Push(pq, AStarItem{
		Position: start,
		G:        0,
		F:        heuristic(start, goal),
		Order:    order,
	})

	processed := 0

	for pq.Len() > 0 {
		item := heap.Pop(pq).(AStarItem)
		current := item.Position

		if item.G != gScore[current] {
			continue
		}

		processed++

		if current == goal {
			break
		}

		neighbors := GetNeighbors(current, grid)

		for _, neighbor := range neighbors {
			tentativeG := gScore[current] + entryCost(neighbor)

			oldG, exists := gScore[neighbor]

			if exists && tentativeG >= oldG {
				continue
			}

			gScore[neighbor] = tentativeG
			parent[neighbor] = current

			h := heuristic(neighbor, goal)
			f := float64(tentativeG) + h

			order++

			heap.Push(pq, AStarItem{
				Position: neighbor,
				G:        tentativeG,
				F:        f,
				Order:    order,
			})
		}
	}

	if _, found := gScore[goal]; !found {
		return nil, processed, false
	}

	return ReconstructPath(parent, start, goal), processed, true
}

func ReconstructPath(
	parent map[Position]Position,
	start Position,
	goal Position,
) []Position {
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

	return path
}
