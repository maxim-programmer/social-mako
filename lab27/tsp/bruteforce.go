package tsp

func BruteForce(distances [][]float64) ([]int, float64, int) {
	n := len(distances)

	if n == 0 {
		return nil, 0, 0
	}

	route := make([]int, n)
	used := make([]bool, n)

	route[0] = 0
	used[0] = true

	bestRoute := make([]int, n)
	bestLength := 0.0
	firstRoute := true

	checked := 0

	var generate func(position int)

	generate = func(position int) {
		if position == n {
			if route[1] >= route[n-1] {
				return
			}

			length := RouteLength(route, distances)
			checked++

			if firstRoute || length < bestLength {
				bestLength = length
				copy(bestRoute, route)
				firstRoute = false
			}

			return
		}

		for city := 1; city < n; city++ {
			if used[city] {
				continue
			}

			route[position] = city
			used[city] = true

			generate(position + 1)

			used[city] = false
		}
	}

	if n == 1 {
		return []int{0}, 0, 1
	}

	generate(1)

	return bestRoute, bestLength, checked
}
