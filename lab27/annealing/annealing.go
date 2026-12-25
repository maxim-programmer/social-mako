package annealing

import (
	"lab7/tsp"
	"math"
	"math/rand"
)

type Config struct {
	InitialTemperature float64
	CoolingRate        float64
	Attempts           int
}

type Result struct {
	BestRoute      []int
	BestLength     float64
	CurrentHistory []float64
	BestHistory    []float64
	Evaluations    int
}

func Run(distances [][]float64, config Config, rng *rand.Rand) Result {
	n := len(distances)

	currentRoute := tsp.GenerateRoute(n)
	currentLength := tsp.RouteLength(currentRoute, distances)

	result := Result{
		BestRoute:  cloneRoute(currentRoute),
		BestLength: currentLength,
	}

	temperature := config.InitialTemperature

	result.CurrentHistory = append(result.CurrentHistory, currentLength)
	result.BestHistory = append(result.BestHistory, result.BestLength)
	result.Evaluations++

	for attempt := 0; attempt < config.Attempts; attempt++ {
		candidate := applyTwoOpt(currentRoute, rng)
		candidateLength := tsp.RouteLength(candidate, distances)
		result.Evaluations++

		delta := candidateLength - currentLength

		if delta <= 0 || rng.Float64() < math.Exp(-delta/temperature) {
			currentRoute = candidate
			currentLength = candidateLength
		}

		if currentLength < result.BestLength {
			result.BestLength = currentLength
			result.BestRoute = cloneRoute(currentRoute)
		}

		result.CurrentHistory = append(result.CurrentHistory, currentLength)
		result.BestHistory = append(result.BestHistory, result.BestLength)

		temperature *= config.CoolingRate
	}

	return result
}

func applyTwoOpt(route []int, rng *rand.Rand) []int {
	n := len(route)

	candidate := cloneRoute(route)

	var a, b int

	for {
		a = rng.Intn(n - 1)
		b = a + 1 + rng.Intn(n-a-1)

		segmentLength := b - a + 1

		if segmentLength != n && segmentLength != n-1 {
			break
		}
	}

	for left, right := a, b; left < right; left, right = left+1, right-1 {
		candidate[left], candidate[right] = candidate[right], candidate[left]
	}

	return candidate
}

func cloneRoute(route []int) []int {
	cloned := make([]int, len(route))
	copy(cloned, route)
	return cloned
}
