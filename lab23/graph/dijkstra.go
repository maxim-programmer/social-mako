package graph

import "container/heap"

type Item struct {
	Vertex   int
	Distance int
}

type PriorityQueue []Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Distance < pq[j].Distance
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(Item))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func Dijkstra(g *Graph, start int) ([]int, []int) {
	n := len(g.Adj)

	dist := make([]int, n)
	parent := make([]int, n)

	const inf = int(^uint(0) >> 1)

	for v := range dist {
		dist[v] = inf
		parent[v] = -1
	}

	dist[start] = 0

	pq := &PriorityQueue{}
	heap.Init(pq)
	heap.Push(pq, Item{
		Vertex:   start,
		Distance: 0,
	})

	for pq.Len() > 0 {
		item := heap.Pop(pq).(Item)
		v := item.Vertex

		if item.Distance != dist[v] {
			continue
		}

		for _, neighbor := range g.Adj[v] {
			to := neighbor.To
			newDist := dist[v] + neighbor.Weight

			if newDist < dist[to] {
				dist[to] = newDist
				parent[to] = v

				heap.Push(pq, Item{
					Vertex:   to,
					Distance: newDist,
				})
			}
		}
	}

	return dist, parent
}

func ReconstructPath(parent []int, start, target int) []int {
	if start != target && parent[target] == -1 {
		return nil
	}

	path := make([]int, 0)

	for v := target; v != -1; v = parent[v] {
		path = append(path, v)

		if v == start {
			break
		}
	}

	if path[len(path)-1] != start {
		return nil
	}

	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}

	return path
}
