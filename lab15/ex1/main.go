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

func selectionSort(arr []int) ([]int, int, int, int) {
	a := make([]int, len(arr))
	copy(a, arr)
	comparisons, swaps, passes := 0, 0, 0
	n := len(a)
	for i := 0; i < n-1; i++ {
		passes++
		minIdx := i
		for j := i + 1; j < n; j++ {
			comparisons++
			if a[j] < a[minIdx] {
				minIdx = j
			}
		}
		if minIdx != i {
			a[i], a[minIdx] = a[minIdx], a[i]
			swaps++
		}
	}
	return a, comparisons, swaps, passes
}

func insertionSort(arr []int) ([]int, int, int, int) {
	a := make([]int, len(arr))
	copy(a, arr)
	comparisons, shifts, passes := 0, 0, 0
	n := len(a)
	for i := 1; i < n; i++ {
		passes++
		key := a[i]
		j := i - 1
		for j >= 0 {
			comparisons++
			if a[j] > key {
				a[j+1] = a[j]
				shifts++
				j--
			} else {
				break
			}
		}
		a[j+1] = key
	}
	return a, comparisons, shifts, passes
}

func printResult(name string, original, sorted []int, comparisons, extra, passes int, extraLabel string) {
	fmt.Printf("  Алгоритм: %s\n", name)
	fmt.Printf("  Исходный массив:     %v\n", original)
	fmt.Printf("  Отсортированный:     %v\n", sorted)
	fmt.Printf("  Сравнений:           %d\n", comparisons)
	fmt.Printf("  %s:       %d\n", extraLabel, extra)
	fmt.Printf("  Проходов:            %d\n", passes)
	fmt.Println()
}

func main() {
	datasets := map[string][]int{
		"data_random":        {57, 12, 89, 34, 76, 11, 90, 43, 65, 28, 71, 5, 39, 84, 22},
		"data_sorted":        {5, 11, 12, 22, 28, 34, 39, 43, 57, 65, 71, 76, 84, 89, 90},
		"data_reverse":       {90, 89, 84, 76, 71, 65, 57, 43, 39, 34, 28, 22, 12, 11, 5},
		"data_almost_sorted": {5, 11, 12, 22, 28, 34, 43, 39, 57, 65, 71, 76, 84, 89, 90},
	}

	order := []string{"data_random", "data_sorted", "data_reverse", "data_almost_sorted"}

	for _, name := range order {
		data := datasets[name]
		fmt.Printf("=== Набор данных: %s ===\n\n", name)

		sorted, cmp, swp, passes := bubbleSort(data)
		printResult("Сортировка пузырьком", data, sorted, cmp, swp, passes, "Обменов      ")

		sorted, cmp, swp, passes = selectionSort(data)
		printResult("Сортировка выбором  ", data, sorted, cmp, swp, passes, "Обменов      ")

		sorted, cmp, shifts, passes := insertionSort(data)
		printResult("Сортировка вставками", data, sorted, cmp, shifts, passes, "Сдвигов      ")
	}
}