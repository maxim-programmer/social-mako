package graph

func DFS(g *Graph, start int) []int {
	visited := make([]bool, len(g.Adj))
	order := make([]int, 0, len(g.Adj))

	var visit func(int)
	visit = func(v int) {
		visited[v] = true
		order = append(order, v)

		for _, neighbor := range g.Adj[v] {
			if !visited[neighbor.To] {
				visit(neighbor.To)
			}
		}
	}

	visit(start)

	return order
}

func DFSFinishOrder(g *Graph) []int {
	visited := make([]bool, len(g.Adj))
	order := make([]int, 0, len(g.Adj))

	var visit func(int)
	visit = func(v int) {
		visited[v] = true

		for _, neighbor := range g.Adj[v] {
			if !visited[neighbor.To] {
				visit(neighbor.To)
			}
		}

		order = append(order, v)
	}

	for v := range g.Adj {
		if !visited[v] {
			visit(v)
		}
	}

	return order
}
