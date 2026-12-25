package pathfinding

func Dijkstra(
	grid [][]rune,
	start Position,
	goal Position,
	entryCost func(Position) int,
) ([]Position, int, bool) {
	zeroHeuristic := func(a, b Position) float64 {
		return 0
	}

	return AStarWithCost(grid, start, goal, zeroHeuristic, entryCost)
}
