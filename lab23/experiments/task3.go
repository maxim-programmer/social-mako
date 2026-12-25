package experiments

import (
	"fmt"
	"graph_lab/graph"
)

func Task3() {
	g := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		false,
	)

	result := graph.FindBridgesAndArticulationPoints(g)

	fmt.Println("Задание 3")
	fmt.Println()

	fmt.Println("Вершина -> tin -> low")
	for v := range result.Tin {
		fmt.Println(v, "->", result.Tin[v], "->", result.Low[v])
	}

	fmt.Println("\nМосты")
	for _, bridge := range result.Bridges {
		fmt.Println(bridge[0], "->", bridge[1])
	}

	fmt.Println("\nТочки сочленения")
	fmt.Println(result.Articulation)

	if len(result.Bridges) > 0 {
		bridge := result.Bridges[0]

		before := graph.ConnectedComponents(g)
		modifiedGraph := g.WithoutEdge(bridge[0], bridge[1])
		after := graph.ConnectedComponents(modifiedGraph)

		fmt.Println("\nУдаляем мост", bridge[0], "->", bridge[1])
		fmt.Println("Количество компонент до удаления:", len(before))
		fmt.Println("Количество компонент после удаления:", len(after))
	}
}
