package graph

import "container/heap"

type PrimItem struct {
	Edge
}

type PrimPriorityQueue []PrimItem

func (pq PrimPriorityQueue) Len() int {
	return len(pq)
}

func (pq PrimPriorityQueue) Less(i, j int) bool {
	return pq[i].Weight < pq[j].Weight
}

func (pq PrimPriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PrimPriorityQueue) Push(x any) {
	item := x.(PrimItem)
	*pq = append(*pq, item)
}

func (pq *PrimPriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func Prim(n int, edges []Edge) ([]Edge, int, bool) {
	adj := make([][]Edge, n)

	for _, edge := range edges {
		adj[edge.From] = append(adj[edge.From], edge)
		adj[edge.To] = append(adj[edge.To], Edge{
			From:   edge.To,
			To:     edge.From,
			Weight: edge.Weight,
		})
	}

	visited := make([]bool, n)

	pq := &PrimPriorityQueue{}
	heap.Init(pq)

	start := 0
	visited[start] = true

	for _, edge := range adj[start] {
		heap.Push(pq, PrimItem{Edge: edge})
	}

	var mst []Edge
	totalWeight := 0

	for pq.Len() > 0 && len(mst) < n-1 {
		item := heap.Pop(pq).(PrimItem)
		edge := item.Edge

		if visited[edge.To] {
			continue
		}

		visited[edge.To] = true
		mst = append(mst, edge)
		totalWeight += edge.Weight

		for _, nextEdge := range adj[edge.To] {
			if !visited[nextEdge.To] {
				heap.Push(pq, PrimItem{Edge: nextEdge})
			}
		}
	}

	if len(mst) != n-1 {
		return nil, 0, false
	}

	return mst, totalWeight, true
}
