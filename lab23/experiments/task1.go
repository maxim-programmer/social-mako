package experiments

import (
	"fmt"
	"graph_lab/graph"
)

func Task1() {
	directedGraph := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		true,
	)
	undirectedGraph := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		false,
	)

	fmt.Println("Задание 1")

	fmt.Println("\nDFS из вершины 0:")
	fmt.Println(graph.DFS(undirectedGraph, 0))

	components := graph.ConnectedComponents(undirectedGraph)
	fmt.Println("\nКомпоненты связности исходного графа:")
	fmt.Println(components)
	fmt.Println("Количество компонент:", len(components))

	modifiedGraph := undirectedGraph.WithoutEdge(5, 6)
	modifiedComponents := graph.ConnectedComponents(modifiedGraph)
	fmt.Println("\nКомпоненты связности после удаления ребра {5, 6}:")
	fmt.Println(modifiedComponents)
	fmt.Println("Количество компонент:", len(modifiedComponents))

	_ = directedGraph
}
