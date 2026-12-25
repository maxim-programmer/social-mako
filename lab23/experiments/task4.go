package experiments

import (
	"fmt"
	"graph_lab/graph"
)

func Task4() {
	original := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		true,
	)

	components := graph.StronglyConnectedComponents(original)

	condensed := graph.Condensation(original, components)

	fmt.Println("Задание 4")
	fmt.Println()

	for id, component := range components {
		fmt.Printf("C%d = %v\n", id, component)
	}

	fmt.Println("\nСписок смежности графа конденсации:")
	for v, neighbors := range condensed.Adj {
		fmt.Printf("C%d -> ", v)

		for i, neighbor := range neighbors {
			if i > 0 {
				fmt.Print(", ")
			}
			fmt.Printf("C%d", neighbor.To)
		}

		fmt.Println()
	}

	order, ok := graph.TopologicalSort(condensed)

	if ok {
		fmt.Println("\nТопологический порядок:")
		for i, componentID := range order {
			if i > 0 {
				fmt.Print(" -> ")
			}
			fmt.Printf("C%d", componentID)
		}
		fmt.Println()
	} else {
		fmt.Println("Топологическая сортировка невозможна: обнаружен цикл.")
	}

	componentOf := make([]int, graph.VertexCount)

	for id, component := range components {
		for _, v := range component {
			componentOf[v] = id
		}
	}

	from := componentOf[7]
	to := componentOf[3]

	modified := &graph.Graph{
		Adj: make([][]graph.Neighbor, len(condensed.Adj)),
	}

	for v, neighbors := range condensed.Adj {
		modified.Adj[v] = append([]graph.Neighbor(nil), neighbors...)
	}

	modified.Adj[from] = append(
		modified.Adj[from],
		graph.Neighbor{To: to, Weight: 1},
	)

	fmt.Printf(
		"\nДобавляем ребро C%d -> C%d (от вершины 7 к вершине 3).\n",
		from, to,
	)

	_, ok = graph.TopologicalSort(modified)

	if !ok {
		fmt.Println("Топологическая сортировка невозможна: обнаружен цикл.")
	} else {
		fmt.Println("Цикл не обнаружен.")
	}
}
