package main

import (
	"fmt"
	"math/rand"
	"sort"
	"time"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/plotutil"
	"gonum.org/v1/plot/vg"
)

func LinearSearch(arr []int, target int) int {
	for i, v := range arr {
		if v == target {
			return i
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
	const N = 10000
	kValues := []int{1, 10, 50, 100, 250, 500, 750, 1000, 1500, 2000, 2500, 3000}

	linearPts := make(plotter.XYs, len(kValues))
	sortBinaryPts := make(plotter.XYs, len(kValues))

	fmt.Printf("%-10s | %-20s | %-20s | %-10s\n", "K", "Linear Total (ms)", "Sort+Binary (ms)", "Winner")
	fmt.Println("--------------------------------------------------------------------------------")

	for i, K := range kValues {
		data := make([]int, N)
		for j := 0; j < N; j++ {
			data[j] = rand.Intn(N * 10)
		}

		targets := make([]int, K)
		for j := 0; j < K; j++ {
			targets[j] = data[rand.Intn(N)]
		}

		startLinear := time.Now()
		for _, t := range targets {
			LinearSearch(data, t)
		}
		durationLinear := time.Since(startLinear)
		linearPts[i].X = float64(K)
		linearPts[i].Y = durationLinear.Seconds() * 1000

		startSortBinary := time.Now()
		sortedData := make([]int, N)
		copy(sortedData, data)
		sort.Ints(sortedData)
		for _, t := range targets {
			BinarySearch(sortedData, t)
		}
		durationSortBinary := time.Since(startSortBinary)
		sortBinaryPts[i].X = float64(K)
		sortBinaryPts[i].Y = durationSortBinary.Seconds() * 1000

		winner := "Linear"
		if durationSortBinary < durationLinear {
			winner = "Sort+Bin"
		}

		fmt.Printf("%-10d | %-20.4f | %-20.4f | %-10s\n", K, linearPts[i].Y, sortBinaryPts[i].Y, winner)
	}

	savePlot(linearPts, sortBinaryPts)
}

func savePlot(linear plotter.XYs, sortBin plotter.XYs) {
	p := plot.New()

	p.Title.Text = "Linear Search vs Sort + Binary Search"
	p.X.Label.Text = "Number of queries (K)"
	p.Y.Label.Text = "Total Time (ms)"

	err := plotutil.AddLinePoints(p,
		"Linear Total", linear,
		"Sort + Binary Total", sortBin)
	if err != nil {
		panic(err)
	}

	p.Add(plotter.NewGrid())

	if err := p.Save(8*vg.Inch, 4*vg.Inch, "chart.png"); err != nil {
		panic(err)
	}
	fmt.Println("\nГрафик успешно сохранен в файл chart.png")
}
