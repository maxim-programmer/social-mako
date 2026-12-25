package ant

import (
	"lab7/tsp"
	"math"
	"math/rand"
)

type Config struct {
	AntCount    int
	Iterations  int
	Alpha       float64
	Beta        float64
	Evaporation float64
	Deposit     float64
}

type Result struct {
	BestRoute   []int
	BestLength  float64
	BestHistory []float64
	Evaluations int
}

func Run(
	distances [][]float64,
	config Config,
	rng *rand.Rand,
) Result {
	n := len(distances)

	pheromone := initializePheromone(n)

	result := Result{
		BestLength: math.Inf(1),
	}

	for iteration := 0; iteration < config.Iterations; iteration++ {
		routes := make([][]int, config.AntCount)
		lengths := make([]float64, config.AntCount)

		for i := 0; i < config.AntCount; i++ {
			route := BuildRoute(
				distances,
				pheromone,
				config.Alpha,
				config.Beta,
				rng,
			)

			length := tsp.RouteLength(route, distances)

			routes[i] = route
			lengths[i] = length

			result.Evaluations++

			if length < result.BestLength {
				result.BestLength = length
				result.BestRoute = cloneRoute(route)
			}
		}

		evaporatePheromone(pheromone, config.Evaporation)

		for i := 0; i < config.AntCount; i++ {
			depositPheromone(
				pheromone,
				routes[i],
				config.Deposit/lengths[i],
			)
		}

		result.BestHistory = append(
			result.BestHistory,
			result.BestLength,
		)
	}

	return result
}

func BuildRoute(
	distances [][]float64,
	pheromone [][]float64,
	alpha float64,
	beta float64,
	rng *rand.Rand,
) []int {
	n := len(distances)

	route := make([]int, 0, n)
	visited := make([]bool, n)

	current := rng.Intn(n)

	route = append(route, current)
	visited[current] = true

	for len(route) < n {
		candidates := make([]int, 0, n)
		weights := make([]float64, 0, n)

		for city := 0; city < n; city++ {
			if visited[city] {
				continue
			}

			weight := math.Pow(pheromone[current][city], alpha) /
				math.Pow(distances[current][city], beta)

			candidates = append(candidates, city)
			weights = append(weights, weight)
		}

		next := weightedChoice(candidates, weights, rng)

		route = append(route, next)
		visited[next] = true

		current = next
	}

	return route
}

func initializePheromone(n int) [][]float64 {
	pheromone := make([][]float64, n)

	for i := 0; i < n; i++ {
		pheromone[i] = make([]float64, n)

		for j := 0; j < n; j++ {
			if i != j {
				pheromone[i][j] = 1
			}
		}
	}

	return pheromone
}

func weightedChoice(
	candidates []int,
	weights []float64,
	rng *rand.Rand,
) int {
	var total float64

	for _, weight := range weights {
		total += weight
	}

	target := rng.Float64() * total

	var cumulative float64

	for i, weight := range weights {
		cumulative += weight

		if target < cumulative {
			return candidates[i]
		}
	}

	return candidates[len(candidates)-1]
}

func evaporatePheromone(pheromone [][]float64, evaporation float64) {
	n := len(pheromone)

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}

			pheromone[i][j] *= 1 - evaporation
		}
	}
}

func depositPheromone(
	pheromone [][]float64,
	route []int,
	amount float64,
) {
	n := len(route)

	for i := 0; i < n; i++ {
		from := route[i]
		to := route[(i+1)%n]

		pheromone[from][to] += amount
		pheromone[to][from] += amount
	}
}

func cloneRoute(route []int) []int {
	cloned := make([]int, len(route))
	copy(cloned, route)

	return cloned
}
