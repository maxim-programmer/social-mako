package experiments

import (
	"fmt"
	"graph_lab/graph"
)

func Task6() {
	edges := append([]graph.Edge(nil), graph.OriginalEdges()...)

	for i := range edges {
		if edges[i].From == 2 && edges[i].To == 3 {
			edges[i].Weight = -2
			break
		}
	}

	g := graph.NewGraph(graph.VertexCount, edges, true)

	fmt.Println("Задание 6")

	fmt.Println("\nЭтап 1: ребро 2 -> 3 имеет вес -2")

	result := graph.BellmanFord(g, edges, 0)

	fmt.Println("Расстояния:", result.Dist)

	if result.NegativeCycle {
		fmt.Println("Обнаружен отрицательный цикл")
	} else {
		fmt.Println("Отрицательный цикл не обнаружен")
	}

	negativeEdges := append([]graph.Edge(nil), edges...)

	for i := range negativeEdges {
		if negativeEdges[i].From == 4 && negativeEdges[i].To == 5 {
			negativeEdges[i].Weight = -4
			break
		}
	}

	negativeGraph := graph.NewGraph(
		graph.VertexCount,
		negativeEdges,
		true,
	)

	fmt.Println()
	fmt.Println("Этап 2: ребро 4 -> 5 дополнительно изменено на -4")

	result = graph.BellmanFord(negativeGraph, negativeEdges, 0)

	if result.NegativeCycle {
		fmt.Println("Обнаружен отрицательный цикл")
	} else {
		fmt.Println("Отрицательный цикл не обнаружен")
	}
}
