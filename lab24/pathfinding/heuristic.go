package pathfinding

import "math"

func Manhattan(a, b Position) int {
	dRow := a.Row - b.Row
	dCol := a.Col - b.Col

	if dRow < 0 {
		dRow = -dRow
	}

	if dCol < 0 {
		dCol = -dCol
	}

	return dRow + dCol
}

func Euclidean(a, b Position) float64 {
	dRow := float64(a.Row - b.Row)
	dCol := float64(a.Col - b.Col)

	return math.Sqrt(dRow*dRow + dCol*dCol)
}
