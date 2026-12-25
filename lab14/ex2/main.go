package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"time"
)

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

func main() {
	size := 10000
	iterations := 100000

	uniform := make([]int, size)
	quadratic := make([]int, size)
	exponential := make([]int, size)

	for i := 0; i < size; i++ {
		uniform[i] = i * 10
		quadratic[i] = i * i
		exponential[i] = int(math.Pow(1.01, float64(i)))
	}

	skewed := make([]int, size)
	for i := 0; i < size; i++ {
		if i < size/2 {
			skewed[i] = rand.Intn(100) + i
		} else {
			skewed[i] = skewed[i-1] + rand.Intn(1000)
		}
	}
	sort.Ints(skewed)

	datasets := []struct {
		name string
		data []int
	}{
		{"Равномерное", uniform},
		{"Квадратичное", quadratic},
		{"Экспоненциальное", exponential},
		{"С перекосом", skewed},
	}

	fmt.Printf("%-20s | %-15s | %-15s\n", "Распределение", "Interp. Search", "Binary Search")
	fmt.Println("-----------------------------------------------------------------------")

	for _, ds := range datasets {
		startIS := time.Now()
		for i := 0; i < iterations; i++ {
			target := ds.data[rand.Intn(size)]
			InterpolationSearch(ds.data, target)
		}
		durationIS := time.Since(startIS)

		startBS := time.Now()
		for i := 0; i < iterations; i++ {
			target := ds.data[rand.Intn(size)]
			BinarySearch(ds.data, target)
		}
		durationBS := time.Since(startBS)

		fmt.Printf("%-20s | %-15v | %-15v\n", ds.name, durationIS, durationBS)
	}
}
