package experiments

import (
	"fmt"
	"graph_lab/graph"
)

func Task5() {
	g := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		true,
	)

	dist, parent := graph.Dijkstra(g, 0)

	fmt.Println("Задание 5")

	fmt.Println("\nКратчайшие расстояния от вершины 0:")
	fmt.Println(dist)

	fmt.Println("Предшественники:")
	fmt.Println(parent)

	path := graph.ReconstructPath(parent, 0, 7)

	fmt.Println("Кратчайший маршрут от 0 до 7:")
	fmt.Println(path)
	fmt.Println("Длина маршрута:", dist[7])
}
