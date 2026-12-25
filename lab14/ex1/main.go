package main

import (
	"fmt"
)

func LinearSearchWithSentinel(arr []int, target int) int {
	n := len(arr)
	if n == 0 {
		return -1
	}

	last := arr[n-1]
	arr[n-1] = target

	i := 0
	for arr[i] != target {
		i++
	}

	arr[n-1] = last

	if i < n-1 || last == target {
		return i
	}
	return -1
}

func BinarySearch(arr []int, target int) int {
	low, high := 0, len(arr)-1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			return mid
		} else if arr[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

func InterpolationSearch(arr []int, target int) int {
	low, high := 0, len(arr)-1

	for low <= high && target >= arr[low] && target <= arr[high] {
		if low == high {
			if arr[low] == target {
				return low
			}
			return -1
		}

		pos := low + int(float64(high-low)/float64(arr[high]-arr[low])*float64(target-arr[low]))

		if arr[pos] == target {
			return pos
		}
		if arr[pos] < target {
			low = pos + 1
		} else {
			high = pos - 1
		}
	}
	return -1
}

func ExponentialSearch(arr []int, target int) int {
	n := len(arr)
	if n == 0 {
		return -1
	}
	if arr[0] == target {
		return 0
	}

	i := 1
	for i < n && arr[i] <= target {
		i *= 2
	}

	left := i / 2
	right := i
	if right >= n {
		right = n - 1
	}

	for left <= right {
		mid := left + (right-left)/2
		if arr[mid] == target {
			return mid
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

func main() {
	data := []int{10, 22, 35, 40, 45, 50, 80, 82, 85, 90, 100}
	target := 85

	fmt.Printf("Массив: %v\n", data)
	fmt.Printf("Цель поиска: %d\n\n", target)

	idx1 := LinearSearchWithSentinel(data, target)
	fmt.Printf("Линейный поиск с барьером: индекс %d\n", idx1)

	idx2 := BinarySearch(data, target)
	fmt.Printf("Бинарный поиск: индекс %d\n", idx2)

	idx3 := InterpolationSearch(data, target)
	fmt.Printf("Интерполяционный поиск: индекс %d\n", idx3)

	idx4 := ExponentialSearch(data, target)
	fmt.Printf("Экспоненциальный поиск: индекс %d\n", idx4)
}
