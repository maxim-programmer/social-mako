package genetic

import (
	"lab7/tsp"
	"math/rand"
	"sort"
)

type Config struct {
	PopulationSize int
	Generations    int
	CrossoverProb  float64
	MutationProb   float64
	TournamentSize int
	EliteCount     int
}

type Individual struct {
	Route  []int
	Length float64
}

type Result struct {
	BestRoute      []int
	BestLength     float64
	BestHistory    []float64
	AverageHistory []float64
	Evaluations    int
}

func Run(distances [][]float64, config Config, rng *rand.Rand) Result {
	n := len(distances)

	population := make([]Individual, config.PopulationSize)

	result := Result{
		BestLength: 0,
	}

	firstEvaluation := true

	for i := range population {
		route := tsp.GenerateRoute(n)

		population[i] = Individual{
			Route:  route,
			Length: tsp.RouteLength(route, distances),
		}

		result.Evaluations++

		if firstEvaluation || population[i].Length < result.BestLength {
			result.BestLength = population[i].Length
			result.BestRoute = cloneRoute(route)
			firstEvaluation = false
		}
	}

	recordStatistics(&result, population)

	for generation := 1; generation < config.Generations; generation++ {
		sort.Slice(population, func(i, j int) bool {
			return population[i].Length < population[j].Length
		})

		nextPopulation := make([]Individual, 0, config.PopulationSize)

		for i := 0; i < config.EliteCount; i++ {
			nextPopulation = append(nextPopulation, Individual{
				Route: cloneRoute(population[i].Route),
			})
		}

		for len(nextPopulation) < config.PopulationSize {
			parent1 := tournamentSelection(
				population,
				config.TournamentSize,
				rng,
			)

			parent2 := tournamentSelection(
				population,
				config.TournamentSize,
				rng,
			)

			var child []int

			if rng.Float64() < config.CrossoverProb {
				child = orderCrossover(parent1.Route, parent2.Route, rng)
			} else {
				child = cloneRoute(parent1.Route)
			}

			if rng.Float64() < config.MutationProb {
				mutate(child, rng)
			}

			nextPopulation = append(nextPopulation, Individual{
				Route: child,
			})
		}

		for i := range nextPopulation {
			nextPopulation[i].Length = tsp.RouteLength(
				nextPopulation[i].Route,
				distances,
			)

			result.Evaluations++

			if nextPopulation[i].Length < result.BestLength {
				result.BestLength = nextPopulation[i].Length
				result.BestRoute = cloneRoute(nextPopulation[i].Route)
			}
		}

		population = nextPopulation

		recordStatistics(&result, population)
	}

	return result
}

func cloneRoute(route []int) []int {
	cloned := make([]int, len(route))
	copy(cloned, route)

	return cloned
}

func tournamentSelection(
	population []Individual,
	tournamentSize int,
	rng *rand.Rand,
) Individual {
	indices := rng.Perm(len(population))

	best := population[indices[0]]

	for i := 1; i < tournamentSize; i++ {
		candidate := population[indices[i]]

		if candidate.Length < best.Length {
			best = candidate
		}
	}

	return best
}

func orderCrossover(
	parent1 []int,
	parent2 []int,
	rng *rand.Rand,
) []int {
	n := len(parent1)

	if n < 2 {
		return cloneRoute(parent1)
	}

	a := rng.Intn(n)
	b := rng.Intn(n - 1)

	if b >= a {
		b++
	}

	if a > b {
		a, b = b, a
	}

	child := make([]int, n)

	for i := range child {
		child[i] = -1
	}

	used := make([]bool, n)

	for i := a; i <= b; i++ {
		child[i] = parent1[i]
		used[parent1[i]] = true
	}

	readPosition := (b + 1) % n
	writePosition := (b + 1) % n

	for count := 0; count < n; count++ {
		city := parent2[readPosition]

		if !used[city] {
			for child[writePosition] != -1 {
				writePosition = (writePosition + 1) % n
			}

			child[writePosition] = city
			used[city] = true
		}

		readPosition = (readPosition + 1) % n
	}

	return child
}

func mutate(route []int, rng *rand.Rand) {
	n := len(route)

	if n < 2 {
		return
	}

	first := rng.Intn(n)
	second := rng.Intn(n - 1)

	if second >= first {
		second++
	}

	route[first], route[second] = route[second], route[first]
}

func recordStatistics(result *Result, population []Individual) {
	best := population[0].Length
	var total float64

	for _, individual := range population {
		if individual.Length < best {
			best = individual.Length
		}

		total += individual.Length
	}

	result.BestHistory = append(result.BestHistory, best)
	result.AverageHistory = append(
		result.AverageHistory,
		total/float64(len(population)),
	)
}
