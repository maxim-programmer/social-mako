package experiments

import (
	"fmt"
	"lab4/pathfinding"
)

func PrintAStarResult(name string,
	path []pathfinding.Position,
	processed int,
	found bool,
) {
	fmt.Println("Эвристика:", name)

	if !found {
		fmt.Println("Путь не найден.")
		fmt.Println("Обработано состояний:", processed)
		return
	}

	fmt.Println()
	fmt.Println("Найденный путь:")

	for i, pos := range path {
		fmt.Printf("(%d, %d)", pos.Row, pos.Col)

		if i < len(path)-1 {
			fmt.Print(" -> ")
		}
	}

	steps := len(path) - 1

	fmt.Println()
	fmt.Println("Количество шагов:", steps)
	fmt.Println("Количество обработанных клеток:", processed)
}

func Task5() {
	grid := pathfinding.LoadGrid()

	start, goal := pathfinding.FindMarkers(grid)

	manhattanHeuristic := func(a, b pathfinding.Position) float64 {
		return float64(pathfinding.Manhattan(a, b))
	}

	manhattanPath, manhattanProcessed, manhattanFound := pathfinding.AStar(
		grid,
		start,
		goal,
		manhattanHeuristic,
	)

	PrintAStarResult("Manhattan", manhattanPath, manhattanProcessed, manhattanFound)

	fmt.Println()

	euclideanPath, euclideanProcessed, euclideanFound := pathfinding.AStar(
		grid,
		start,
		goal,
		pathfinding.Euclidean,
	)

	PrintAStarResult("Euclidean", euclideanPath, euclideanProcessed, euclideanFound)
}
