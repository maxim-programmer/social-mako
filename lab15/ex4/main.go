package main

import (
	"fmt"
	"math/rand"
)

type Stats struct {
	comparisons    int
	swaps          int
	partitionCalls int
	maxDepth       int
}

type PivotStrategy string

const (
	PivotFirst  PivotStrategy = "первый"
	PivotMiddle PivotStrategy = "средний"
	PivotRandom PivotStrategy = "случайный"
)

var stepLog []string
var logSteps bool

func choosePivotIndex(arr []int, left, right int, strategy PivotStrategy) int {
	switch strategy {
	case PivotFirst:
		return left
	case PivotMiddle:
		return (left + right) / 2
	default:
		return left + rand.Intn(right-left+1)
	}
}

func partitionHoare(arr []int, left, right int, strategy PivotStrategy, stats *Stats, depth int) int {
	stats.partitionCalls++
	if depth > stats.maxDepth {
		stats.maxDepth = depth
	}
	pivotIdx := choosePivotIndex(arr, left, right, strategy)
	arr[left], arr[pivotIdx] = arr[pivotIdx], arr[left]
	pivot := arr[left]
	i := left - 1
	j := right + 1

	snapshot := make([]int, len(arr))
	copy(snapshot, arr)

	for {
		for {
			i++
			stats.comparisons++
			if arr[i] >= pivot {
				break
			}
		}
		for {
			j--
			stats.comparisons++
			if arr[j] <= pivot {
				break
			}
		}
		if i >= j {
			if logSteps && len(stepLog) < 3 {
				stepLog = append(stepLog, fmt.Sprintf(
					"  Хоара | границы [%d..%d] | опорный=%d | результат=%v | возврат j=%d",
					left, right, pivot, arr[left:right+1], j,
				))
			}
			return j
		}
		arr[i], arr[j] = arr[j], arr[i]
		stats.swaps++
	}
}

func quickSortHoare(arr []int, left, right int, strategy PivotStrategy, stats *Stats, depth int) {
	if left >= right {
		return
	}
	p := partitionHoare(arr, left, right, strategy, stats, depth)
	quickSortHoare(arr, left, p, strategy, stats, depth+1)
	quickSortHoare(arr, p+1, right, strategy, stats, depth+1)
}

func partitionLomuto(arr []int, left, right int, strategy PivotStrategy, stats *Stats, depth int) int {
	stats.partitionCalls++
	if depth > stats.maxDepth {
		stats.maxDepth = depth
	}
	pivotIdx := choosePivotIndex(arr, left, right, strategy)
	arr[pivotIdx], arr[right] = arr[right], arr[pivotIdx]
	pivot := arr[right]
	i := left - 1

	for j := left; j < right; j++ {
		stats.comparisons++
		if arr[j] <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
			stats.swaps++
		}
	}
	arr[i+1], arr[right] = arr[right], arr[i+1]
	stats.swaps++

	if logSteps && len(stepLog) < 3 {
		stepLog = append(stepLog, fmt.Sprintf(
			"  Ломуто | границы [%d..%d] | опорный=%d | результат=%v | возврат i+1=%d",
			left, right, pivot, arr[left:right+1], i+1,
		))
	}
	return i + 1
}

func quickSortLomuto(arr []int, left, right int, strategy PivotStrategy, stats *Stats, depth int) {
	if left >= right {
		return
	}
	p := partitionLomuto(arr, left, right, strategy, stats, depth)
	quickSortLomuto(arr, left, p-1, strategy, stats, depth+1)
	quickSortLomuto(arr, p+1, right, strategy, stats, depth+1)
}

func runSort(name string, original []int, schema string, strategy PivotStrategy) {
	arr := make([]int, len(original))
	copy(arr, original)
	stats := &Stats{}
	stepLog = nil
	logSteps = true

	if schema == "Хоара" {
		quickSortHoare(arr, 0, len(arr)-1, strategy, stats, 0)
	} else {
		quickSortLomuto(arr, 0, len(arr)-1, strategy, stats, 0)
	}
	logSteps = false

	fmt.Printf("  Схема: %-8s | Опорный: %-12s | Сравнений: %4d | Обменов: %4d | Разбиений: %4d | Глубина: %3d\n",
		schema, strategy, stats.comparisons, stats.swaps, stats.partitionCalls, stats.maxDepth)

	fmt.Printf("  Первые разбиения:\n")
	for _, s := range stepLog {
		fmt.Println("   ", s)
	}
	fmt.Println()
}

func main() {
	ordersRandom := []int{
		57, 14, 83, 29, 61, 45, 72, 10, 34, 98, 21, 66, 39, 50, 7, 66, 28, 64, 72, 62,
		66, 26, 8, 29, 89, 35, 15, 32, 27, 55, 3, 59, 100, 21, 56, 85, 36, 23, 75, 18,
		49, 18, 78, 44, 59, 59, 96, 68, 23, 81, 89, 4, 25, 90, 92, 72, 8, 82, 89, 44,
		82, 55, 49, 23, 49, 80, 22, 84, 67, 21, 88, 65, 73, 99, 88, 49, 92, 39, 83, 66,
		83, 26, 53, 75, 56, 94, 59, 89, 71, 37, 64, 99, 96, 73, 83, 30, 79, 78, 29, 7,
	}
	ordersDuplicates := []int{
		5, 3, 5, 2, 5, 1, 5, 4, 5, 0, 5, 3, 5, 2, 5, 1, 9, 7, 0, 10,
		4, 8, 2, 6, 3, 10, 5, 1, 9, 0, 4, 7, 2, 8, 3, 6, 10, 5, 1, 9,
		4, 0, 7, 2, 8, 6, 3, 10, 5, 1, 9, 0, 4, 7, 8, 2, 6, 3, 10, 5,
		1, 9, 0, 4, 7, 2, 8, 6, 3, 10, 5, 1, 9, 0, 4, 7, 2, 8, 6, 3,
		10, 5, 1, 9, 0, 4, 7, 2, 8, 6, 3, 10, 5, 1, 9, 0, 4, 7, 2, 8,
	}

	datasets := []struct {
		name string
		data []int
	}{
		{"orders_random", ordersRandom},
		{"orders_many_duplicates", ordersDuplicates},
	}

	schemas := []string{"Хоара", "Ломуто"}
	strategies := []PivotStrategy{PivotFirst, PivotMiddle, PivotRandom}

	for _, ds := range datasets {
		fmt.Printf("=== Набор: %s (%d элементов) ===\n", ds.name, len(ds.data))
		fmt.Printf("Исходный: %v\n\n", ds.data)

		for _, schema := range schemas {
			for _, strategy := range strategies {
				runSort(schema, ds.data, schema, strategy)
			}
		}
	}
}