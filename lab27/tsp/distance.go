package tsp

import "math"

func BuildDistanceMatrix(cities []City) [][]float64 {
	n := len(cities)

	distances := make([][]float64, n)

	for i := 0; i < n; i++ {
		distances[i] = make([]float64, n)

		for j := 0; j < n; j++ {
			dx := cities[i].X - cities[j].X
			dy := cities[i].Y - cities[j].Y

			distances[i][j] = math.Sqrt(dx*dx + dy*dy)
		}
	}

	return distances
}
