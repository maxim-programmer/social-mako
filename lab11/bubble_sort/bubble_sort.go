package main

import (
	"fmt"
	"math/rand"
	"time"
)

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

func main() {
	n := []int{100, 200, 400, 800, 1600, 3200}

	for _, v := range n {
		var sum time.Duration

		for i := 0; i < 5; i++ {
			slice := make([]int, v)

			for j := 0; j < v; j++ {
				slice[j] = rand.Intn(v)
			}

			timeNow := time.Now()
			bubbleSort(slice)
			sum += time.Since(timeNow)
		}

		average := sum / 5

		fmt.Println(v, "=", average)
	}
}
