package graph

import "sort"

func Kruskal(n int, edges []Edge) ([]Edge, int, bool) {
	sortedEdges := append([]Edge(nil), edges...)
	sort.Slice(sortedEdges, func(i, j int) bool {
		return sortedEdges[i].Weight < sortedEdges[j].Weight
	})

	dsu := NewDSU(n)

	mst := make([]Edge, 0)
	totalWeight := 0

	for _, edge := range sortedEdges {
		if dsu.Union(edge.From, edge.To) {
			mst = append(mst, edge)
			totalWeight += edge.Weight
		}

		if len(mst) == n-1 {
			break
		}
	}

	if len(mst) != n-1 {
		return nil, 0, false
	}

	return mst, totalWeight, true
}
