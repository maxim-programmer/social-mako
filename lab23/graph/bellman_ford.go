package graph

type BellmanFordResult struct {
	Dist          []int
	Parent        []int
	NegativeCycle bool
}

func BellmanFord(g *Graph, edges []Edge, start int) BellmanFordResult {
	n := len(g.Adj)

	const inf = int(^uint(0) >> 1)

	dist := make([]int, n)
	parent := make([]int, n)

	for v := range dist {
		dist[v] = inf
		parent[v] = -1
	}

	dist[start] = 0

	for i := 0; i < n-1; i++ {
		relaxed := false

		for _, edge := range edges {
			if dist[edge.From] == inf {
				continue
			}

			newDist := dist[edge.From] + edge.Weight

			if newDist < dist[edge.To] {
				dist[edge.To] = newDist
				parent[edge.To] = edge.From
				relaxed = true
			}
		}

		if !relaxed {
			break
		}
	}

	for _, edge := range edges {
		if dist[edge.From] == inf {
			continue
		}

		if dist[edge.From]+edge.Weight < dist[edge.To] {
			return BellmanFordResult{
				Dist:          dist,
				Parent:        parent,
				NegativeCycle: true,
			}
		}
	}

	return BellmanFordResult{
		Dist:          dist,
		Parent:        parent,
		NegativeCycle: false,
	}
}
