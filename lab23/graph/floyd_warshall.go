package graph

func FloydWarshall(g *Graph) [][]int {
	n := len(g.Adj)
	const inf = int(^uint(0) >> 1)

	dist := make([][]int, n)

	for i := range dist {
		dist[i] = make([]int, n)

		for j := range dist[i] {
			dist[i][j] = inf
		}

		dist[i][i] = 0
	}

	for from, neighbors := range g.Adj {
		for _, neighbor := range neighbors {
			if neighbor.Weight < dist[from][neighbor.To] {
				dist[from][neighbor.To] = neighbor.Weight
			}
		}
	}

	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if dist[i][k] == inf {
				continue
			}

			for j := 0; j < n; j++ {
				if dist[k][j] == inf {
					continue
				}

				newDist := dist[i][k] + dist[k][j]

				if newDist < dist[i][j] {
					dist[i][j] = newDist
				}
			}
		}
	}

	return dist
}
