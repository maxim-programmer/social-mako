package experiments

import (
	"fmt"
	"graph_lab/graph"
	"math"
)

func Task7() {
	g := graph.NewGraph(
		graph.VertexCount,
		graph.OriginalEdges(),
		true,
	)

	dist := graph.FloydWarshall(g)

	fmt.Println("Задание 7")

	fmt.Println("\nМатрица кратчайших расстояний:")

	for _, row := range dist {
		for _, value := range row {
			if value == math.MaxInt {
				fmt.Printf("%5s", "∞")
			} else {
				fmt.Printf("%5d", value)
			}
		}
		fmt.Println()
	}

	dijkstraDist, _ := graph.Dijkstra(g, 0)

	fmt.Println("\nРасстояния от вершины 0 по Флойду — Уоршеллу:")
	fmt.Println(dist[0])

	fmt.Println("Расстояния от вершины 0 по Дейкстре:")
	fmt.Println(dijkstraDist)

	equal := true

	for v := range dijkstraDist {
		if dist[0][v] != dijkstraDist[v] {
			equal = false
			break
		}
	}

	if equal {
		fmt.Println("Результаты совпадают.")
	} else {
		fmt.Println("Результаты не совпадают.")
	}
}
