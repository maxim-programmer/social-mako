package experiments

import (
	"fmt"
	"lab4/pathfinding"
)

func Task4() {
	grid := pathfinding.LoadGrid()

	start, goal := pathfinding.FindMarkers(grid)

	path, processed, found := pathfinding.GreedyBestFirstSearch(grid, start, goal)

	if !found {
		fmt.Println("Путь от S до G не найден.")
		fmt.Println("Обработано клеток:", processed)
		return
	}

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

	result := pathfinding.RenderPath(grid, path)

	fmt.Println()
	fmt.Println("Поле с найденным маршрутом:")
	for _, row := range result {
		fmt.Println(string(row))
	}
}
