package graph

func Condensation(g *Graph, components [][]int) *Graph {
	componentOf := make([]int, len(g.Adj))

	for id, component := range components {
		for _, v := range component {
			componentOf[v] = id
		}
	}

	condensed := &Graph{
		Adj: make([][]Neighbor, len(components)),
	}

	seen := make(map[[2]int]bool)

	for from, neighbors := range g.Adj {
		for _, neighbor := range neighbors {
			u := componentOf[from]
			v := componentOf[neighbor.To]

			if u == v {
				continue
			}

			edge := [2]int{u, v}
			if seen[edge] {
				continue
			}
			seen[edge] = true

			condensed.Adj[u] = append(
				condensed.Adj[u],
				Neighbor{To: v, Weight: 1},
			)
		}
	}

	return condensed
}

func TopologicalSort(g *Graph) ([]int, bool) {
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)

	state := make([]int, len(g.Adj))
	order := make([]int, 0, len(g.Adj))
	hasCycle := false

	var dfs func(int)
	dfs = func(v int) {
		state[v] = visiting

		for _, neighbor := range g.Adj[v] {
			to := neighbor.To

			switch state[to] {
			case unvisited:
				dfs(to)
			case visiting:
				hasCycle = true
			case visited:
			}
		}

		state[v] = visited
		order = append(order, v)
	}

	for v := range g.Adj {
		if state[v] == unvisited {
			dfs(v)
		}
	}

	if hasCycle {
		return nil, false
	}

	for left, right := 0, len(order)-1; left < right; left, right = left+1, right-1 {
		order[left], order[right] = order[right], order[left]
	}

	return order, true
}
