package experiments

import (
	"fmt"
	"lab7/ant"
	"lab7/tsp"
	"lab7/visualization"
	"math/rand"
)

func Task3() {
	config := ant.Config{
		AntCount:    20,
		Iterations:  200,
		Alpha:       1,
		Beta:        2,
		Evaporation: 0.3,
		Deposit:     100,
	}

	fmt.Println("=== Task 3: Ant System ===")

	runAntExperiment(
		"Cities 8",
		tsp.Cities8,
		config,
		42,
		"task3_cities8.svg",
	)

	runAntExperiment(
		"Cities 20",
		tsp.Cities20,
		config,
		43,
		"task3_cities20.svg",
	)
}

func runAntExperiment(
	name string,
	cities []tsp.City,
	config ant.Config,
	seed int64,
	plotFilename string,
) {
	fmt.Printf("\n=== %s ===\n", name)

	distances := tsp.BuildDistanceMatrix(cities)

	rng := rand.New(rand.NewSource(seed))

	result := ant.Run(distances, config, rng)

	valid := tsp.ValidateRoute(result.BestRoute, len(cities))

	fmt.Printf("Cities: %d\n", len(cities))
	fmt.Printf("Ants: %d\n", config.AntCount)
	fmt.Printf("Iterations: %d\n", config.Iterations)
	fmt.Printf("Evaluations: %d\n", result.Evaluations)

	fmt.Printf("Best route: %v\n", result.BestRoute)
	fmt.Printf("Best length: %.6f\n", result.BestLength)
	fmt.Printf("Route valid: %t\n", valid)

	fmt.Printf("Final pheromone-based record: %.6f\n",
		result.BestHistory[len(result.BestHistory)-1],
	)

	err := visualization.SaveHistory(
		plotFilename,
		name+" - Ant System",
		result.BestHistory,
	)

	if err != nil {
		fmt.Printf("Plot error: %v\n", err)
	} else {
		fmt.Printf("Plot saved: %s\n", plotFilename)
	}
}
