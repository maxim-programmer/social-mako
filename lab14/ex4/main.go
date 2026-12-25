package main

import (
	"fmt"
)

type Stats struct {
	Iterations  int
	Comparisons int
	Shifts      int
}

func LinearSearchWithSentinel(arr []int, target int) (int, Stats) {
	s := Stats{}
	n := len(arr)
	if n == 0 {
		return -1, s
	}

	last := arr[n-1]
	arr[n-1] = target

	i := 0
	for {
		s.Iterations++
		if arr[i] == target {
			s.Comparisons++
			break
		}
		s.Comparisons++
		i++
		s.Shifts++
	}

	arr[n-1] = last

	if i < n-1 || last == target {
		return i, s
	}
	return -1, s
}

func BinarySearch(arr []int, target int) (int, Stats) {
	s := Stats{}
	low, high := 0, len(arr)-1

	for low <= high {
		s.Iterations++
		mid := low + (high-low)/2
		s.Shifts++

		s.Comparisons++
		if arr[mid] == target {
			return mid, s
		} else if arr[mid] < target {
			low = mid + 1
			s.Shifts++
		} else {
			high = mid - 1
			s.Shifts++
		}
	}
	return -1, s
}

func InterpolationSearch(arr []int, target int) (int, Stats) {
	s := Stats{}
	low, high := 0, len(arr)-1

	for low <= high && target >= arr[low] && target <= arr[high] {
		s.Iterations++
		if low == high {
			s.Comparisons++
			if arr[low] == target {
				return low, s
			}
			return -1, s
		}

		pos := low + int(float64(high-low)/float64(arr[high]-arr[low])*float64(target-arr[low]))
		s.Shifts++

		s.Comparisons++
		if arr[pos] == target {
			return pos, s
		}
		if arr[pos] < target {
			low = pos + 1
			s.Shifts++
		} else {
			high = pos - 1
			s.Shifts++
		}
	}
	return -1, s
}

func ExponentialSearch(arr []int, target int) (int, Stats) {
	s := Stats{}
	n := len(arr)
	if n == 0 {
		return -1, s
	}

	s.Comparisons++
	if arr[0] == target {
		return 0, s
	}

	i := 1
	for i < n && arr[i] <= target {
		s.Iterations++
		s.Comparisons++
		i *= 2
		s.Shifts++
	}

	left := i / 2
	right := i
	if right >= n {
		right = n - 1
	}

	for left <= right {
		s.Iterations++
		mid := left + (right-left)/2
		s.Shifts++

		s.Comparisons++
		if arr[mid] == target {
			return mid, s
		} else if arr[mid] < target {
			left = mid + 1
			s.Shifts++
		} else {
			right = mid - 1
			s.Shifts++
		}
	}
	return -1, s
}

func main() {
	data := make([]int, 10000)
	for i := 0; i < 10000; i++ {
		data[i] = i * 2
	}
	target := 5848

	fmt.Printf("%-20s | %-10s | %-12s | %-10s\n", "Алгоритм", "Итерации", "Сравнения", "Сдвиги")
	fmt.Println("-------------------------------------------------------------------------")

	_, s1 := LinearSearchWithSentinel(data, target)
	fmt.Printf("%-20s | %-10d | %-12d | %-10d\n", "Линейный (барьер)", s1.Iterations, s1.Comparisons, s1.Shifts)

	_, s2 := BinarySearch(data, target)
	fmt.Printf("%-20s | %-10d | %-12d | %-10d\n", "Бинарный", s2.Iterations, s2.Comparisons, s2.Shifts)

	_, s3 := InterpolationSearch(data, target)
	fmt.Printf("%-20s | %-10d | %-12d | %-10d\n", "Интерполяционный", s3.Iterations, s3.Comparisons, s3.Shifts)

	_, s4 := ExponentialSearch(data, target)
	fmt.Printf("%-20s | %-10d | %-12d | %-10d\n", "Экспоненциальный", s4.Iterations, s4.Comparisons, s4.Shifts)
}
