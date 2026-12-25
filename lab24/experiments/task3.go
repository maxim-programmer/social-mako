package experiments

import (
	"fmt"
	"lab4/pathfinding"
)

func Task3() {
	goal := pathfinding.Position{
		Row: 11,
		Col: 10,
	}

	positions := []pathfinding.Position{
		{Row: 0, Col: 0},
		{Row: 6, Col: 0},
		{Row: 6, Col: 6},
		{Row: 7, Col: 9},
		{Row: 11, Col: 9},
	}

	fmt.Println("Цель G:", goal)
	fmt.Println()

	fmt.Printf("%-12s %-15s %-15s\n", "Клетка", "Manhattan", "Euclidean")

	for _, pos := range positions {
		manhattan := pathfinding.Manhattan(pos, goal)
		euclidean := pathfinding.Euclidean(pos, goal)

		fmt.Printf("(%2d, %2d)     %-15d %-15.3f\n", pos.Row, pos.Col, manhattan, euclidean)
	}
}
