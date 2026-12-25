package graph

func ConnectedComponents(g *Graph) [][]int {
	visited := make([]bool, len(g.Adj))
	components := make([][]int, 0)

	for v := range g.Adj {
		if visited[v] {
			continue
		}

		component := DFS(g, v)

		for _, vertex := range component {
			visited[vertex] = true
		}

		components = append(components, component)
	}

	return components
}
