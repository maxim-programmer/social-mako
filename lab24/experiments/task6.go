package experiments

import (
	"fmt"
	"lab4/pathfinding"
)

type SearchResult struct {
	Name      string
	Cost      int
	Steps     int
	Processed int
	Found     bool
}

func makeResult(
	name string,
	path []pathfinding.Position,
	processed int,
	found bool,
	entryCost func(pathfinding.Position) int,
) SearchResult {
	if !found {
		return SearchResult{
			Name:      name,
			Processed: processed,
			Found:     found,
		}
	}

	return SearchResult{
		Name:      name,
		Cost:      pathfinding.PathCost(path, entryCost),
		Steps:     len(path) - 1,
		Processed: processed,
		Found:     found,
	}
}

func printTable(title string, results []SearchResult) {
	fmt.Println(title)

	fmt.Printf("%-22s %-12s %-12s %-15s\n", "Алгоритм", "Стоимость", "Длина", "Обработано")

	fmt.Println("----------------------------------------------------------------")

	for _, result := range results {
		if !result.Found {
			fmt.Printf("%-22s %-12s %-12s %-15d\n",
				result.Name,
				"-",
				"-",
				result.Processed,
			)

			continue
		}

		fmt.Printf("%-22s %-12d %-12d %-15d\n",
			result.Name,
			result.Cost,
			result.Steps,
			result.Processed,
		)
	}
}

func Task6() {
	grid := pathfinding.LoadGrid()
	start, goal := pathfinding.FindMarkers(grid)

	manhattan := func(a, b pathfinding.Position) float64 {
		return float64(pathfinding.Manhattan(a, b))
	}

	bfsPath, bfsProcessed, bfsFound := pathfinding.BFS(grid,
		start,
		goal,
	)

	dijkstraPath, dijkstraProcessed, dijkstraFound := pathfinding.Dijkstra(
		grid,
		start,
		goal,
		pathfinding.UnitCost,
	)

	greedyPath, greedyProcessed, greedyFound := pathfinding.GreedyBestFirstSearch(
		grid,
		start,
		goal,
	)

	astarManhattanPath, astarManhattanProcessed, astarManhattanFound := pathfinding.AStar(
		grid,
		start,
		goal,
		manhattan,
	)

	astarEuclideanPath, astarEuclideanProcessed, astarEuclideanFound := pathfinding.AStar(
		grid,
		start,
		goal,
		pathfinding.Euclidean,
	)

	unitResults := []SearchResult{
		makeResult(
			"BFS",
			bfsPath,
			bfsProcessed,
			bfsFound,
			pathfinding.UnitCost,
		),
		makeResult(
			"Dijkstra",
			dijkstraPath,
			dijkstraProcessed,
			dijkstraFound,
			pathfinding.UnitCost,
		),
		makeResult(
			"Greedy",
			greedyPath,
			greedyProcessed,
			greedyFound,
			pathfinding.UnitCost,
		),
		makeResult(
			"A* Manhattan",
			astarManhattanPath,
			astarManhattanProcessed,
			astarManhattanFound,
			pathfinding.UnitCost,
		),
		makeResult(
			"A* Euclidean",
			astarEuclideanPath,
			astarEuclideanProcessed,
			astarEuclideanFound,
			pathfinding.UnitCost,
		),
	}

	printTable("ИСХОДНОЕ ПОЛЕ (ЕДИНИЧНЫЕ СТОИМОСТИ)", unitResults)

	weightedBFSPath, weightedBFSProcessed, weightedBFSFound := pathfinding.BFS(
		grid,
		start,
		goal,
	)

	weightedDijkstraPath, weightedDijkstraProcessed, weightedDijkstraFound := pathfinding.Dijkstra(
		grid,
		start,
		goal,
		pathfinding.WeightedCost,
	)

	weightedAStarPath, weightedAStarProcessed, weightedAStarFound := pathfinding.AStarWithCost(
		grid,
		start,
		goal,
		manhattan,
		pathfinding.WeightedCost,
	)

	weightedResults := []SearchResult{
		makeResult(
			"BFS",
			weightedBFSPath,
			weightedBFSProcessed,
			weightedBFSFound,
			pathfinding.WeightedCost,
		),
		makeResult(
			"Dijkstra",
			weightedDijkstraPath,
			weightedDijkstraProcessed,
			weightedDijkstraFound,
			pathfinding.WeightedCost,
		),
		makeResult(
			"A* Manhattan",
			weightedAStarPath,
			weightedAStarProcessed,
			weightedAStarFound,
			pathfinding.WeightedCost,
		),
	}

	fmt.Println()
	printTable("ВЗВЕШЕННОЕ ПОЛЕ", weightedResults)
}
