package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

func main() {
	n := []int{1000, 2000, 5000, 10000}

	for _, v := range n {
		var sum1 time.Duration
		var sum2 time.Duration

		for i := 0; i < 5; i++ {
			slice1 := make([]int, v)

			for j := 0; j < v; j++ {
				slice1[j] = rand.Intn(v)
			}

			slice2 := slice1

			timeNow := time.Now()
			bubbleSort(slice1)
			sum1 += time.Since(timeNow)

			timeNow = time.Now()
			sort.Ints(slice2)
			sum2 += time.Since(timeNow)
		}

		average1 := sum1 / 5

		fmt.Println("bubble", v, "=", average1)

		average2 := sum2 / 5

		fmt.Println("sort", v, "=", average2)
	}
}

func bubbleSort(slice []int) {
	n := len(slice)

	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if slice[j] > slice[j+1] {
				slice[j], slice[j+1] = slice[j+1], slice[j]
			}
		}
	}
}
