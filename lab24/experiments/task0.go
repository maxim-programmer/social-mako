package experiments

import (
	"fmt"
	"lab4/graph"
)

func Task0() {
	primMST, primWeight, primOK := graph.Prim(
		len(graph.Vertices),
		graph.Edges,
	)

	if primOK {
		for _, edge := range primMST {
			fmt.Printf(
				"%s - %s: %d\n",
				graph.Vertices[edge.From],
				graph.Vertices[edge.To],
				edge.Weight,
			)
		}

		fmt.Printf("Общий вес MST: %d\n", primWeight)
	} else {
		fmt.Println("Остовное дерево не существует.")
	}
}
