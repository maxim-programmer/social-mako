package graph

func Transpose(g *Graph) *Graph {
	transposed := &Graph{
		Adj: make([][]Neighbor, len(g.Adj)),
	}

	for from, neighbors := range g.Adj {
		for _, neighbor := range neighbors {
			transposed.Adj[neighbor.To] = append(
				transposed.Adj[neighbor.To],
				Neighbor{
					To:     from,
					Weight: neighbor.Weight,
				},
			)
		}
	}

	return transposed
}

func StronglyConnectedComponents(g *Graph) [][]int {
	order := DFSFinishOrder(g)
	transposed := Transpose(g)

	visited := make([]bool, len(g.Adj))
	components := make([][]int, 0)

	for i := len(order) - 1; i >= 0; i-- {
		v := order[i]

		if visited[v] {
			continue
		}

		component := make([]int, 0)

		var dfs func(int)
		dfs = func(v int) {
			visited[v] = true
			component = append(component, v)

			for _, neighbor := range transposed.Adj[v] {
				if !visited[neighbor.To] {
					dfs(neighbor.To)
				}
			}
		}

		dfs(v)
		components = append(components, component)
	}

	return components
}
