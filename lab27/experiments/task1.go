package experiments

import (
	"fmt"
	"lab7/tsp"
)

func Task1() {
	fmt.Println("=== Task 1: Data preparation and brute force ===")

	cities := tsp.Cities8
	n := len(cities)

	fmt.Printf("Number of cities: %d\n\n", n)

	distances := tsp.BuildDistanceMatrix(cities)

	sampleRoute := []int{0, 1, 2, 3, 4, 5, 6, 7}

	fmt.Println("=== Route validation ===")
	fmt.Printf("Sample route: %v\n", sampleRoute)
	fmt.Printf("Valid: %t\n", tsp.ValidateRoute(sampleRoute, n))
	fmt.Printf("Length: %.6f\n\n", tsp.RouteLength(sampleRoute, distances))

	randomRoute := tsp.GenerateRoute(n)

	fmt.Println("=== Random route generation ===")
	fmt.Printf("Random route: %v\n", randomRoute)
	fmt.Printf("Valid: %t\n\n", tsp.ValidateRoute(randomRoute, n))

	fmt.Println("=== Brute force ===")

	bestRoute, bestLength, checked := tsp.BruteForce(distances)

	fmt.Printf("Checked routes: %d\n", checked)
	fmt.Printf("Best route: %v\n", bestRoute)
	fmt.Printf("Best length: %.6f\n", bestLength)
}
