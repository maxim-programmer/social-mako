package experiments

import (
	"fmt"
	"graph_lab/graph"
)

func Task2() {
	directedGraph := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		true,
	)
	
	components := graph.StronglyConnectedComponents(directedGraph)

	fmt.Println("Задание 2")
	fmt.Println()

	for i, component := range components {
		fmt.Printf("Компонента %d: %v\n", i + 1, component)
	}

	fmt.Println("\nКоличество компонент:", len(components))
}
