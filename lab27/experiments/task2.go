package experiments

import (
	"fmt"
	"lab7/genetic"
	"lab7/tsp"
	"lab7/visualization"
	"math/rand"
)

func Task2() {
	config := genetic.Config{
		PopulationSize: 40,
		Generations:    100,
		CrossoverProb:  0.9,
		MutationProb:   0.2,
		TournamentSize: 3,
		EliteCount:     2,
	}

	fmt.Println("=== Task 2: Genetic Algorithm ===")

	runGeneticExperiment(
		"Cities 8",
		tsp.Cities8,
		config,
		42,
		"task2_cities8.svg",
		true,
	)

	runGeneticExperiment(
		"Cities 20",
		tsp.Cities20,
		config,
		43,
		"task2_cities20.svg",
		false,
	)
}

func runGeneticExperiment(
	name string,
	cities []tsp.City,
	config genetic.Config,
	seed int64,
	plotFilename string,
	compareExact bool,
) {
	fmt.Printf("\n=== %s ===\n", name)

	distances := tsp.BuildDistanceMatrix(cities)

	rng := rand.New(rand.NewSource(seed))

	result := genetic.Run(distances, config, rng)

	valid := tsp.ValidateRoute(result.BestRoute, len(cities))

	fmt.Printf("Cities: %d\n", len(cities))
	fmt.Printf("Population size: %d\n", config.PopulationSize)
	fmt.Printf("Generations: %d\n", config.Generations)
	fmt.Printf("Evaluations: %d\n", result.Evaluations)

	fmt.Printf("Best route: %v\n", result.BestRoute)
	fmt.Printf("Best length: %.6f\n", result.BestLength)
	fmt.Printf("Route valid: %t\n", valid)
	fmt.Printf("Final average length: %.6f\n",
		result.AverageHistory[len(result.AverageHistory)-1],
	)

	err := visualization.SaveConvergence(
		plotFilename,
		name+" - Genetic Algorithm",
		result.BestHistory,
		result.AverageHistory,
	)

	if err != nil {
		fmt.Printf("Plot error: %v\n", err)
	} else {
		fmt.Printf("Plot saved: %s\n", plotFilename)
	}

	if compareExact {
		fmt.Println("\n=== Comparison with brute force ===")

		exactRoute, exactLength, checked := tsp.BruteForce(distances)

		difference := result.BestLength - exactLength

		fmt.Printf("Exact route: %v\n", exactRoute)
		fmt.Printf("Exact length: %.6f\n", exactLength)
		fmt.Printf("Genetic algorithm length: %.6f\n", result.BestLength)
		fmt.Printf("Difference: %.6f\n", difference)
		fmt.Printf("Brute force checked routes: %d\n", checked)

		if exactLength > 0 {
			relativeError := difference / exactLength * 100
			fmt.Printf("Relative difference: %.4f%%\n", relativeError)
		}
	}
}
