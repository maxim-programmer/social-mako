package main

import (
	"fmt"
	"sort"
)

type Record struct {
	id  string
	key int
}

func bubbleSort(arr []Record) []Record {
	a := make([]Record, len(arr))
	copy(a, arr)
	n := len(a)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if a[j].key > a[j+1].key {
				a[j], a[j+1] = a[j+1], a[j]
			}
		}
	}
	return a
}

func insertionSort(arr []Record) []Record {
	a := make([]Record, len(arr))
	copy(a, arr)
	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1
		for j >= 0 && a[j].key > key.key {
			a[j+1] = a[j]
			j--
		}
		a[j+1] = key
	}
	return a
}

func selectionSort(arr []Record) []Record {
	a := make([]Record, len(arr))
	copy(a, arr)
	n := len(a)
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if a[j].key < a[minIdx].key {
				minIdx = j
			}
		}
		if minIdx != i {
			a[i], a[minIdx] = a[minIdx], a[i]
		}
	}
	return a
}

func partition(arr []Record, left, right int) int {
	pivot := arr[right].key
	i := left - 1
	for j := left; j < right; j++ {
		if arr[j].key <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[right] = arr[right], arr[i+1]
	return i + 1
}

func quickSortHelper(arr []Record, left, right int) {
	if left >= right {
		return
	}
	p := partition(arr, left, right)
	quickSortHelper(arr, left, p-1)
	quickSortHelper(arr, p+1, right)
}

func quickSort(arr []Record) []Record {
	a := make([]Record, len(arr))
	copy(a, arr)
	quickSortHelper(a, 0, len(a)-1)
	return a
}

func isStable(original, sorted []Record) bool {
	groups := make(map[int][]string)
	for _, r := range original {
		groups[r.key] = append(groups[r.key], r.id)
	}
	sortedGroups := make(map[int][]string)
	for _, r := range sorted {
		sortedGroups[r.key] = append(sortedGroups[r.key], r.id)
	}
	for key, ids := range groups {
		sids := sortedGroups[key]
		if len(ids) != len(sids) {
			return false
		}
		for i := range ids {
			if ids[i] != sids[i] {
				return false
			}
		}
	}
	return true
}

func printRecords(records []Record) {
	for _, r := range records {
		fmt.Printf("(%s,%d) ", r.id, r.key)
	}
	fmt.Println()
}

func sortByID(arr []Record) []Record {
	a := make([]Record, len(arr))
	copy(a, arr)
	sort.SliceStable(a, func(i, j int) bool {
		return a[i].id < a[j].id
	})
	return a
}

func runDataset(name string, records []Record) {
	fmt.Printf("=== Набор данных: %s ===\n\n", name)
	fmt.Printf("Исходная последовательность:\n")
	printRecords(records)
	fmt.Println()

	algos := []struct {
		name string
		fn   func([]Record) []Record
	}{
		{"Пузырьком  ", bubbleSort},
		{"Вставками  ", insertionSort},
		{"Выбором    ", selectionSort},
		{"Быстрая    ", quickSort},
	}

	for _, algo := range algos {
		sorted := algo.fn(records)
		stable := isStable(records, sorted)
		stableStr := "ДА"
		if !stable {
			stableStr = "НЕТ"
		}
		fmt.Printf("  %s: ", algo.name)
		printRecords(sorted)
		fmt.Printf("             Относительный порядок сохранён: %s => Алгоритм устойчив: %s\n\n", stableStr, stableStr)
	}

	fmt.Println("--- Многокритериальная сортировка ---")
	sortedByID := sortByID(records)
	fmt.Printf("После сортировки по ID:\n")
	printRecords(sortedByID)
	fmt.Println()

	stableResult := insertionSort(sortedByID)
	unstableResult := selectionSort(sortedByID)

	fmt.Printf("Устойчивая (вставками) -> сортировка по ключу:\n")
	printRecords(stableResult)
	fmt.Printf("  Порядок из первой сортировки сохранён: %s\n\n", func() string {
		if isStable(sortedByID, stableResult) {
			return "ДА"
		}
		return "НЕТ"
	}())

	fmt.Printf("Неустойчивая (выбором) -> сортировка по ключу:\n")
	printRecords(unstableResult)
	fmt.Printf("  Порядок из первой сортировки сохранён: %s\n\n", func() string {
		if isStable(sortedByID, unstableResult) {
			return "ДА"
		}
		return "НЕТ"
	}())
}

func main() {
	records1 := []Record{
		{"A1", 4}, {"A2", 2}, {"A3", 4}, {"A4", 1}, {"A5", 3},
		{"A6", 2}, {"A7", 4}, {"A8", 1}, {"A9", 3}, {"A10", 2},
	}
	records2 := []Record{
		{"B1", 5}, {"B2", 5}, {"B3", 5}, {"B4", 2}, {"B5", 2},
		{"B6", 3}, {"B7", 3}, {"B8", 3}, {"B9", 1}, {"B10", 1},
	}
	records3 := []Record{
		{"C1", 3}, {"C2", 1}, {"C3", 3}, {"C4", 2}, {"C5", 3},
		{"C6", 1}, {"C7", 2}, {"C8", 3}, {"C9", 1}, {"C10", 2},
		{"C11", 3}, {"C12", 1},
	}

	runDataset("records1", records1)
	runDataset("records2", records2)
	runDataset("records3", records3)
}