package main

import (
	"fmt"
)

var recursiveComparisons int
var maxDepth int

func merge(left, right []int) ([]int, int) {
	result := make([]int, 0, len(left)+len(right))
	i, j := 0, 0
	cmp := 0
	for i < len(left) && j < len(right) {
		cmp++
		if left[i] <= right[j] {
			result = append(result, left[i])
			i++
		} else {
			result = append(result, right[j])
			j++
		}
	}
	result = append(result, left[i:]...)
	result = append(result, right[j:]...)
	return result, cmp
}

func mergeSortRecursive(arr []int, depth int) []int {
	if depth > maxDepth {
		maxDepth = depth
	}
	if len(arr) <= 1 {
		return arr
	}
	mid := len(arr) / 2
	left := mergeSortRecursive(arr[:mid], depth+1)
	right := mergeSortRecursive(arr[mid:], depth+1)
	merged, cmp := merge(left, right)
	recursiveComparisons += cmp
	return merged
}

func mergeSortIterative(arr []int) ([]int, int, int) {
	a := make([]int, len(arr))
	copy(a, arr)
	n := len(a)
	comparisons := 0
	passes := 0

	for size := 1; size < n; size *= 2 {
		passes++
		for left := 0; left < n; left += 2 * size {
			mid := left + size
			right := left + 2*size
			if mid > n {
				mid = n
			}
			if right > n {
				right = n
			}
			merged, cmp := merge(a[left:mid], a[mid:right])
			comparisons += cmp
			copy(a[left:right], merged)
		}
	}
	return a, comparisons, passes
}

func main() {
	cargoPriority := []int{
		42, 17, 93, 58, 11, 76, 24, 65, 39, 88, 5, 71, 30, 54, 19, 93, 7, 80, 80, 48,
		77, 98, 97, 56, 27, 94, 73, 74, 72, 47, 95, 70, 96, 93, 84, 53, 38, 90, 94, 85,
		34, 88, 56, 29, 65, 84, 72, 60, 63, 59, 61, 61, 14, 42, 89, 97, 62, 27, 19, 36,
		18, 89, 3, 64, 99, 38, 26, 99, 55, 40, 32, 99, 86, 44, 1, 100, 53, 74, 78, 68,
		21, 24, 85, 32, 99, 68, 85, 12, 4, 18, 69, 46, 46, 50, 64, 7, 68, 27, 98, 77,
		41, 76, 12, 12, 62, 75, 29, 52, 12, 91, 73, 14, 22, 47, 47, 16, 25, 64, 54, 66,
		89, 20, 68, 82, 4, 7, 58, 42, 13, 3, 60, 10, 52, 25, 98, 64, 86, 48, 44, 38,
		2, 33, 14, 28, 29, 40, 23, 83, 47, 35,
	}

	fmt.Println("=== Сортировка слиянием: рекурсивный вариант ===\n")
	fmt.Printf("Исходный массив (%d элементов):\n%v\n\n", len(cargoPriority), cargoPriority)

	input1 := make([]int, len(cargoPriority))
	copy(input1, cargoPriority)
	recursiveComparisons = 0
	maxDepth = 0
	sorted1 := mergeSortRecursive(input1, 0)

	fmt.Printf("Отсортированный массив:\n%v\n\n", sorted1)
	fmt.Printf("Сравнений:             %d\n", recursiveComparisons)
	fmt.Printf("Максимальная глубина:  %d\n\n", maxDepth)

	fmt.Println("=== Сортировка слиянием: итерационный вариант ===\n")

	sorted2, iterCmp, passes := mergeSortIterative(cargoPriority)

	fmt.Printf("Отсортированный массив:\n%v\n\n", sorted2)
	fmt.Printf("Сравнений:   %d\n", iterCmp)
	fmt.Printf("Проходов:    %d\n", passes)
}