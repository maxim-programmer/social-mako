package main

import (
	"fmt"
)

func PlanTrip(dist int, tank int, stations []int) (int, []int, bool) {
	stops := []int{}
	count := 0
	currPos := 0
	i := 0
	n := len(stations)

	for currPos+tank < dist {
		lastPos := currPos
		
		for i < n && stations[i] <= currPos+tank {
			i++
		}

		if i == 0 || stations[i-1] <= lastPos {
			return 0, nil, false
		}

		currPos = stations[i-1]
		stops = append(stops, currPos)
		count++
	}

	return count, stops, true
}

func main() {
	totalDist := 10451
	maxRange := 500
	stations := []int{120, 260, 410, 560, 730, 890, 1040, 1190, 1360, 1520, 1680, 1840, 2010, 2170, 2330,
		2480, 2650, 2810, 2970, 3140, 3300, 3460, 3630, 3790, 3950, 4120,
		4280, 4440, 4610, 4770, 4930, 5100, 5260, 5420, 5590, 5750, 5910,
		6080, 6240, 6400, 6570, 6730, 6890, 7060, 7220, 7380, 7550, 7710,
		7870, 8040, 8200, 8360, 8530, 8690, 8850, 9020, 9180, 9340, 9510,
		9670, 9830, 10000, 10160, 10320}

	count, chosen, possible := PlanTrip(totalDist, maxRange, stations)

	if !possible {
		fmt.Println("Маршрут невозможен: расстояние между заправками превышает запас хода.")
		return
	}

	fmt.Printf("Минимальное количество остановок: %d\n", count)
	fmt.Println("Список выбранных заправок (км от старта):")
	for idx, val := range chosen {
		fmt.Printf("Остановка %d: %d км\n", idx+1, val)
	}
	fmt.Printf("Пункт назначения: %d км\n", totalDist)
}