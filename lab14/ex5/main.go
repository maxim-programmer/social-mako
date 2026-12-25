package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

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
	const N = 100000
	const K = 2000 

	data := make([]int, N)
	for i := 0; i < N; i++ {
		data[i] = i * 2
	}

	targets := make([]int, K)
	for i := 0; i < K; i++ {
		targets[i] = data[rand.Intn(N)]
	}

	fmt.Printf("%-30s | %-15s\n", "Способ поиска", "Время")
	fmt.Println("---------------------------------------------------------")

	startManual := time.Now()
	for _, t := range targets {
		BinarySearch(data, t)
	}
	fmt.Printf("%-30s | %-15v\n", "Manual Binary Search", time.Since(startManual))

	startLib := time.Now()
	for _, t := range targets {
		idx := sort.SearchInts(data, t)
		if idx < len(data) && data[idx] == t {
			_ = idx
		}
	}
	fmt.Printf("%-30s | %-15v\n", "Standard sort.SearchInts", time.Since(startLib))

	startRange := time.Now()
	for _, t := range targets {
		for _, v := range data {
			if v == t {
				break
			}
		}
	}
	fmt.Printf("%-30s | %-15v\n", "Manual Range (Linear)", time.Since(startRange))
}