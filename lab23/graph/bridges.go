package graph

type BridgeResult struct {
	Tin          []int
	Low          []int
	Bridges      [][2]int
	Articulation []int
}

func FindBridgesAndArticulationPoints(g *Graph) BridgeResult {
	tin := make([]int, len(g.Adj))
	low := make([]int, len(g.Adj))
	visited := make([]bool, len(g.Adj))
	isArticulation := make([]bool, len(g.Adj))
	timer := 0
	bridges := make([][2]int, 0)

	var dfs func(int, int)
	dfs = func(v, parent int) {
		visited[v] = true
		tin[v], low[v] = timer, timer
		timer++

		children := 0

		for _, neighbor := range g.Adj[v] {
			to := neighbor.To

			if to == parent {
				continue
			}

			if visited[to] {
				if tin[to] < low[v] {
					low[v] = tin[to]
				}
			} else {
				dfs(to, v)
				children++

				if low[to] < low[v] {
					low[v] = low[to]
				}

				if low[to] > tin[v] {
					bridges = append(bridges, [2]int{v, to})
				}

				if parent != -1 && low[to] >= tin[v] {
					isArticulation[v] = true
				}
			}
		}

		if parent == -1 && children > 1 {
			isArticulation[v] = true
		}
	}

	for v := 0; v < len(g.Adj); v++ {
		if !visited[v] {
			dfs(v, -1)
		}
	}

	articulationPoints := make([]int, 0)
	for v, isArticulationVertex := range isArticulation {
		if isArticulationVertex {
			articulationPoints = append(articulationPoints, v)
		}
	}

	return BridgeResult{
		Tin:          tin,
		Low:          low,
		Bridges:      bridges,
		Articulation: articulationPoints,
	}
}
