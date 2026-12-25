package main

import (
	"fmt"
)

func bubbleSort(arr []int) ([]int, int, int, int) {
	a := make([]int, len(arr))
	copy(a, arr)
	comparisons, swaps, passes := 0, 0, 0
	n := len(a)
	for i := 0; i < n-1; i++ {
		passes++
		for j := 0; j < n-1-i; j++ {
			comparisons++
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
				swaps++
			}
		}
	}
	return a, comparisons, swaps, passes
}

func shakerSort(arr []int) ([]int, int, int, int) {
	a := make([]int, len(arr))
	copy(a, arr)
	comparisons, swaps, passes := 0, 0, 0
	left, right := 0, len(a)-1
	for left < right {
		passes++
		for i := left; i < right; i++ {
			comparisons++
			if a[i] > a[i+1] {
				a[i], a[i+1] = a[i+1], a[i]
				swaps++
			}
		}
		right--
		for i := right; i > left; i-- {
			comparisons++
			if a[i] < a[i-1] {
				a[i], a[i-1] = a[i-1], a[i]
				swaps++
			}
		}
		left++
	}
	return a, comparisons, swaps, passes
}

func gnomeSort(arr []int) ([]int, int, int, int) {
	a := make([]int, len(arr))
	copy(a, arr)
	comparisons, swaps, steps := 0, 0, 0
	i := 0
	for i < len(a) {
		steps++
		if i == 0 {
			i++
		} else {
			comparisons++
			if a[i] >= a[i-1] {
				i++
			} else {
				a[i], a[i-1] = a[i-1], a[i]
				swaps++
				i--
			}
		}
	}
	return a, comparisons, swaps, steps
}

func main() {
	datasets := []struct {
		name string
		data []int
	}{
		{"data1", []int{1, 2, 3, 4, 6, 5, 7, 8, 9, 10}},
		{"data2", []int{2, 1, 3, 4, 5, 6, 7, 8, 10, 9}},
		{"data3", []int{1, 3, 2, 4, 5, 7, 6, 8, 10, 9}},
		{"data4", []int{10, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
	}

	for _, ds := range datasets {
		fmt.Printf("=== Набор данных: %s = %v ===\n\n", ds.name, ds.data)

		bSorted, bCmp, bSwp, bPasses := bubbleSort(ds.data)
		fmt.Printf("  Пузырьковая сортировка:\n")
		fmt.Printf("  Результат:    %v\n", bSorted)
		fmt.Printf("  Сравнений:    %d | Перестановок: %d | Проходов: %d\n\n", bCmp, bSwp, bPasses)

		shSorted, shCmp, shSwp, shPasses := shakerSort(ds.data)
		fmt.Printf("  Сортировка перемешиванием:\n")
		fmt.Printf("  Результат:    %v\n", shSorted)
		fmt.Printf("  Сравнений:    %d | Перестановок: %d | Проходов: %d\n\n", shCmp, shSwp, shPasses)

		gSorted, gCmp, gSwp, gSteps := gnomeSort(ds.data)
		fmt.Printf("  Гномья сортировка:\n")
		fmt.Printf("  Результат:    %v\n", gSorted)
		fmt.Printf("  Сравнений:    %d | Перестановок: %d | Шагов: %d\n\n", gCmp, gSwp, gSteps)
	}
}