package experiments

import (
	"fmt"
	"lab7/annealing"
	"lab7/tsp"
	"lab7/visualization"
	"math/rand"
)

func Task4() {
	config := annealing.Config{
		InitialTemperature: 50,
		CoolingRate:        0.998,
		Attempts:           3999,
	}

	fmt.Println("=== Task 4: Simulated Annealing ===")

	runAnnealingExperiment(
		"Cities 8",
		tsp.Cities8,
		config,
		42,
		"task4_cities8.svg",
	)

	runAnnealingExperiment(
		"Cities 20",
		tsp.Cities20,
		config,
		43,
		"task4_cities20.svg",
	)
}

func runAnnealingExperiment(
	name string,
	cities []tsp.City,
	config annealing.Config,
	seed int64,
	plotFilename string,
) {
	fmt.Printf("\n=== %s ===\n", name)

	distances := tsp.BuildDistanceMatrix(cities)
	rng := rand.New(rand.NewSource(seed))

	result := annealing.Run(distances, config, rng)

	valid := tsp.ValidateRoute(result.BestRoute, len(cities))

	fmt.Printf("Cities: %d\n", len(cities))
	fmt.Printf("Initial temperature: %.3f\n", config.InitialTemperature)
	fmt.Printf("Cooling rate: %.3f\n", config.CoolingRate)
	fmt.Printf("Attempts: %d\n", config.Attempts)
	fmt.Printf("Evaluations: %d\n", result.Evaluations)
	fmt.Printf("Best route: %v\n", result.BestRoute)
	fmt.Printf("Best length: %.6f\n", result.BestLength)
	fmt.Printf("Route valid: %t\n", valid)
	fmt.Printf("Final current length: %.6f\n",
		result.CurrentHistory[len(result.CurrentHistory)-1])

	err := visualization.SaveAnnealingHistory(
		plotFilename,
		name+" - Simulated Annealing",
		result.CurrentHistory,
		result.BestHistory,
	)

	if err != nil {
		fmt.Printf("Plot error: %v\n", err)
	} else {
		fmt.Printf("Plot saved: %s\n", plotFilename)
	}

	if len(cities) == 8 {
		_, exactLength, checked := tsp.BruteForce(distances)

		fmt.Printf("Exact length: %.6f\n", exactLength)
		fmt.Printf("Checked exact routes: %d\n", checked)
		fmt.Printf("Difference from exact: %.6f\n",
			result.BestLength-exactLength)
	}
}
