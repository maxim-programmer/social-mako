package graph

type Edge struct {
	From   int
	To     int
	Weight int
}

type Neighbor struct {
	To     int
	Weight int
}

type Graph struct {
	Adj [][]Neighbor
}

func NewGraph(vertexCount int, edges []Edge, directed bool) *Graph {
	g := &Graph{
		Adj: make([][]Neighbor, vertexCount),
	}

	seen := make(map[[2]int]bool)

	for _, edge := range edges {
		from, to := edge.From, edge.To

		if !directed {
			if from > to {
				from, to = to, from
			}

			key := [2]int{from, to}

			if seen[key] {
				continue
			}

			seen[key] = true
		}

		g.Adj[from] = append(g.Adj[from], Neighbor{
			To:     to,
			Weight: edge.Weight,
		})

		if !directed {
			g.Adj[to] = append(g.Adj[to], Neighbor{
				To:     from,
				Weight: edge.Weight,
			})
		}
	}

	return g
}

func (g *Graph) WithoutEdge(u, v int) *Graph {
	copyGraph := &Graph{
		Adj: make([][]Neighbor, len(g.Adj)),
	}

	for vertex, neighbors := range g.Adj {
		for _, neighbor := range neighbors {
			if (vertex == u && neighbor.To == v) || (vertex == v && neighbor.To == u) {
				continue
			}

			copyGraph.Adj[vertex] = append(copyGraph.Adj[vertex], neighbor)
		}
	}

	return copyGraph
}
