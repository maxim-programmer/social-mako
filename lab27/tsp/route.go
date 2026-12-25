package tsp

import "math/rand"

func RouteLength(route []int, distances [][]float64) float64 {
	n := len(route)

	if n == 0 {
		return 0
	}

	var length float64

	for i := 0; i < n; i++ {
		from := route[i]
		to := route[(i+1)%n]

		length += distances[from][to]
	}

	return length
}

func GenerateRoute(n int) []int {
	return rand.Perm(n)
}

func ValidateRoute(route []int, n int) bool {
	if len(route) != n {
		return false
	}

	visited := make([]bool, n)

	for _, city := range route {
		if city < 0 || city >= n {
			return false
		}

		if visited[city] {
			return false
		}

		visited[city] = true
	}

	return true
}
