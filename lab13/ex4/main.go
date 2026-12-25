package main

import (
	"fmt"
)

func FindMinPath(grid [][]int) (int, [][2]int) {
	size := len(grid)
	dp := make([][]int, size)
	for i := range dp {
		dp[i] = make([]int, size)
	}

	dp[0][0] = grid[0][0]

	for j := 1; j < size; j++ {
		dp[0][j] = dp[0][j-1] + grid[0][j]
	}
	for i := 1; i < size; i++ {
		dp[i][0] = dp[i-1][0] + grid[i][0]
	}

	for i := 1; i < size; i++ {
		for j := 1; j < size; j++ {
			if dp[i-1][j] < dp[i][j-1] {
				dp[i][j] = dp[i-1][j] + grid[i][j]
			} else {
				dp[i][j] = dp[i][j-1] + grid[i][j]
			}
		}
	}

	path := make([][2]int, 0, 2*size)
	currI, currJ := size-1, size-1
	for currI > 0 || currJ > 0 {
		path = append(path, [2]int{currI, currJ})
		if currI == 0 {
			currJ--
		} else if currJ == 0 {
			currI--
		} else {
			if dp[currI-1][currJ] < dp[currI][currJ-1] {
				currI--
			} else {
				currJ--
			}
		}
	}
	path = append(path, [2]int{0, 0})

	for l, r := 0, len(path)-1; l < r; l, r = l+1, r-1 {
		path[l], path[r] = path[r], path[l]
	}

	return dp[size-1][size-1], path
}

func main() {
	const size = 128
	grid := make([][]int, size)
	for i := 0; i < size; i++ {
		grid[i] = make([]int, size)
		for j := 0; j < size; j++ {
			grid[i][j] = ((i*13 + j*19 + 5) % 7) + 1
		}
	}

	for i := 40; i < 90; i++ {
		for j := 50; j < 55; j++ {
			grid[i][j] = 20
		}
	}
	for i := 70; i < 100; i++ {
		for j := 80; j < 120; j++ {
			grid[i][j] = 15
		}
	}

	minCost, path := FindMinPath(grid)

	fmt.Printf("Минимальная стоимость пути: %d\n", minCost)
	fmt.Printf("Длина маршрута: %d шагов\n", len(path))
	
	fmt.Println("Первые 10 координат маршрута:")
	for k := 0; k < 10 && k < len(path); k++ {
		fmt.Printf("  (%d, %d)\n", path[k][0], path[k][1])
	}
	
	fmt.Println("...")
	
	fmt.Println("Последние 10 координат маршрута:")
	startIndex := len(path) - 10
	if startIndex < 0 {
		startIndex = 0
	}
	for k := startIndex; k < len(path); k++ {
		fmt.Printf("  (%d, %d)\n", path[k][0], path[k][1])
	}
}