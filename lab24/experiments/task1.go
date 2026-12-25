package experiments

import (
	"fmt"
	"lab4/graph"
)

func Task1() {
	mst, totalWeight, ok := graph.Kruskal(len(graph.Vertices), graph.Edges)

	if !ok {
		fmt.Println("Граф несвязный. MST не существует.")
		return
	}

	fmt.Println("Минимальное остовное дерево:")
	fmt.Println()

	for _, edge := range mst {
		from := graph.Vertices[edge.From]
		to := graph.Vertices[edge.To]

		fmt.Printf("%s -- %s: %d\n", from, to, edge.Weight)
	}

	fmt.Println()
	fmt.Println("Суммарный вес MST:", totalWeight)
}
