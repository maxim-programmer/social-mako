package experiments

import (
	"fmt"
	"lab7/annealing"
	"lab7/ant"
	"lab7/genetic"
	"lab7/tsp"
	"lab7/visualization"
	"math/rand"
	"time"
)

const task5RunCount = 10

type task5RunResult struct {
	Route       []int
	Length      float64
	Duration    float64
	Evaluations int
}

type task5Statistics struct {
	Best    float64
	Average float64
	Worst   float64
	Time    float64
}

func Task5() {
	fmt.Println("=== Task 5: Algorithm Comparison ===")

	gaConfig := genetic.Config{
		PopulationSize: 40,
		Generations:    100,
		CrossoverProb:  0.9,
		MutationProb:   0.2,
		TournamentSize: 3,
		EliteCount:     2,
	}

	antConfig := ant.Config{
		AntCount:    20,
		Iterations:  200,
		Alpha:       1,
		Beta:        2,
		Evaporation: 0.3,
		Deposit:     100,
	}

	saConfig := annealing.Config{
		InitialTemperature: 50,
		CoolingRate:        0.998,
		Attempts:           3999,
	}

	distances8 := tsp.BuildDistanceMatrix(tsp.Cities8)
	distances20 := tsp.BuildDistanceMatrix(tsp.Cities20)

	fmt.Println("\n=== Exact solution for 8 cities ===")

	exactRoute, exactLength, checked := tsp.BruteForce(distances8)

	fmt.Printf("Optimal route: %v\n", exactRoute)
	fmt.Printf("Optimal length: %.10f\n", exactLength)
	fmt.Printf("Checked routes: %d\n", checked)

	fmt.Println("\n=== Running algorithms for 8 cities ===")

	brute8 := task5RunTen(
		8,
		2520,
		func(seed int64) ([]int, float64, int) {
			route, length, evaluations := tsp.BruteForce(distances8)
			return route, length, evaluations
		},
	)

	ga8 := task5RunTen(
		8,
		4000,
		func(seed int64) ([]int, float64, int) {
			rng := rand.New(rand.NewSource(seed))
			result := genetic.Run(distances8, gaConfig, rng)

			return result.BestRoute, result.BestLength, result.Evaluations
		},
	)

	ant8 := task5RunTen(
		8,
		4000,
		func(seed int64) ([]int, float64, int) {
			rng := rand.New(rand.NewSource(seed))
			result := ant.Run(distances8, antConfig, rng)

			return result.BestRoute, result.BestLength, result.Evaluations
		},
	)

	sa8 := task5RunTen(
		8,
		4000,
		func(seed int64) ([]int, float64, int) {
			rng := rand.New(rand.NewSource(seed))
			result := annealing.Run(distances8, saConfig, rng)

			return result.BestRoute, result.BestLength, result.Evaluations
		},
	)

	fmt.Println("\n=== Table 5: Results for 8 cities ===")
	fmt.Printf(
		"%-18s %12s %12s %12s %14s %12s\n",
		"Algorithm",
		"Best",
		"Average",
		"Worst",
		"Time (s)",
		"Mean Epsilon",
	)

	task5PrintStatistics("Brute force", brute8, exactLength)
	task5PrintStatistics("Genetic", ga8, exactLength)
	task5PrintStatistics("Ant System", ant8, exactLength)
	task5PrintStatistics("Annealing", sa8, exactLength)

	fmt.Println("\n=== Running algorithms for 20 cities ===")

	ga20 := task5RunTen(
		20,
		4000,
		func(seed int64) ([]int, float64, int) {
			rng := rand.New(rand.NewSource(seed))
			result := genetic.Run(distances20, gaConfig, rng)

			return result.BestRoute, result.BestLength, result.Evaluations
		},
	)

	ant20 := task5RunTen(
		20,
		4000,
		func(seed int64) ([]int, float64, int) {
			rng := rand.New(rand.NewSource(seed))
			result := ant.Run(distances20, antConfig, rng)

			return result.BestRoute, result.BestLength, result.Evaluations
		},
	)

	sa20 := task5RunTen(
		20,
		4000,
		func(seed int64) ([]int, float64, int) {
			rng := rand.New(rand.NewSource(seed))
			result := annealing.Run(distances20, saConfig, rng)

			return result.BestRoute, result.BestLength, result.Evaluations
		},
	)

	fmt.Println("\n=== Table 6: Results for 20 cities ===")
	fmt.Printf(
		"%-18s %12s %12s %12s %14s\n",
		"Algorithm",
		"Best",
		"Average",
		"Worst",
		"Time (s)",
	)

	task5PrintStatistics20("Genetic", ga20)
	task5PrintStatistics20("Ant System", ant20)
	task5PrintStatistics20("Annealing", sa20)

	bestGA := task5BestRun(ga20)
	bestAnt := task5BestRun(ant20)
	bestSA := task5BestRun(sa20)

	fmt.Println("\n=== Best routes for 20 cities ===")

	fmt.Printf("Genetic:   %.6f %v\n", bestGA.Length, bestGA.Route)
	fmt.Printf("Ant System: %.6f %v\n", bestAnt.Length, bestAnt.Route)
	fmt.Printf("Annealing: %.6f %v\n", bestSA.Length, bestSA.Route)

	err := visualization.SaveRouteComparison(
		"task5_routes_cities20.svg",
		tsp.Cities20,
		[][]int{
			bestGA.Route,
			bestAnt.Route,
			bestSA.Route,
		},
		[]string{
			"Genetic",
			"Ant System",
			"Annealing",
		},
	)

	if err != nil {
		fmt.Printf("\nMap error: %v\n", err)
	} else {
		fmt.Println("\nMap saved: task5_routes_cities20.svg")
	}

	fmt.Println("\n=== Evaluation budgets ===")
	fmt.Println("Genetic algorithm: 4000 evaluations per run")
	fmt.Println("Ant System:         4000 evaluations per run")
	fmt.Println("Simulated Annealing: 4000 evaluations per run")
	fmt.Println("Brute force:        2520 routes per run")
}

func task5RunTen(
	cityCount int,
	expectedEvaluations int,
	run func(seed int64) ([]int, float64, int),
) []task5RunResult {
	results := make([]task5RunResult, 0, task5RunCount)

	for seed := int64(0); seed < task5RunCount; seed++ {
		start := time.Now()

		route, length, evaluations := run(seed)

		duration := time.Since(start).Seconds()

		if evaluations != expectedEvaluations {
			panic(fmt.Sprintf(
				"unexpected evaluation count: got %d, want %d",
				evaluations,
				expectedEvaluations,
			))
		}

		if !tsp.ValidateRoute(route, cityCount) {
			panic(fmt.Sprintf(
				"invalid route for seed %d: %v",
				seed,
				route,
			))
		}

		results = append(results, task5RunResult{
			Route:       route,
			Length:      length,
			Duration:    duration,
			Evaluations: evaluations,
		})

		fmt.Printf(
			"Seed: %d | Length: %.6f | Time: %.6f s | Evaluations: %d\n",
			seed,
			length,
			duration,
			evaluations,
		)
	}

	return results
}

func task5CalculateStatistics(
	results []task5RunResult,
) task5Statistics {
	stats := task5Statistics{
		Best:  results[0].Length,
		Worst: results[0].Length,
	}

	for _, result := range results {
		if result.Length < stats.Best {
			stats.Best = result.Length
		}

		if result.Length > stats.Worst {
			stats.Worst = result.Length
		}

		stats.Average += result.Length
		stats.Time += result.Duration
	}

	stats.Average /= float64(len(results))
	stats.Time /= float64(len(results))

	return stats
}

func task5MeanEpsilon(
	results []task5RunResult,
	optimal float64,
) float64 {
	var sum float64

	for _, result := range results {
		epsilon := (result.Length - optimal) / optimal * 100
		sum += epsilon
	}

	return sum / float64(len(results))
}

func task5PrintStatistics(
	name string,
	results []task5RunResult,
	optimal float64,
) {
	stats := task5CalculateStatistics(results)
	epsilon := task5MeanEpsilon(results, optimal)

	fmt.Printf(
		"%-18s %12.6f %12.6f %12.6f %14.6f %12.4f\n",
		name,
		stats.Best,
		stats.Average,
		stats.Worst,
		stats.Time,
		epsilon,
	)
}

func task5PrintStatistics20(
	name string,
	results []task5RunResult,
) {
	stats := task5CalculateStatistics(results)

	fmt.Printf(
		"%-18s %12.6f %12.6f %12.6f %14.6f\n",
		name,
		stats.Best,
		stats.Average,
		stats.Worst,
		stats.Time,
	)
}

func task5BestRun(
	results []task5RunResult,
) task5RunResult {
	best := results[0]

	for _, result := range results[1:] {
		if result.Length < best.Length {
			best = result
		}
	}

	return best
}
