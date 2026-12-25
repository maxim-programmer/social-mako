package main

import (
	"fmt"
	"math/rand"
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
		}
		if arr[mid] < target {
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
	left, right := i/2, i
	if right >= n {
		right = n - 1
	}
	for left <= right {
		mid := left + (right-left)/2
		if arr[mid] == target {
			return mid
		}
		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

func main() {
	sizes := []int{1000, 10000, 100000, 1000000}
	const K = 100

	results := make(map[string]plotter.XYs)

	fmt.Printf("%-10s | %-12s | %-12s | %-12s | %-12s\n", "N", "Linear", "Binary", "Interp", "Expon")
	fmt.Println("---------------------------------------------------------------------------")

	for _, N := range sizes {
		data := make([]int, N)
		for i := 0; i < N; i++ {
			data[i] = i * 2
		}

		targets := make([]int, K)
		for i := 0; i < K; i++ {
			targets[i] = data[rand.Intn(N)]
		}

		tLinear := bench(targets, func(t int) { LinearSearch(data, t) })
		tBinary := bench(targets, func(t int) { BinarySearch(data, t) })
		tInterp := bench(targets, func(t int) { InterpolationSearch(data, t) })
		tExpon := bench(targets, func(t int) { ExponentialSearch(data, t) })

		fmt.Printf("%-10d | %-12v | %-12v | %-12v | %-12v\n", N, tLinear, tBinary, tInterp, tExpon)

		results["Linear"] = append(results["Linear"], plotter.XY{X: float64(N), Y: float64(tLinear.Nanoseconds()) / 1000})
		results["Binary"] = append(results["Binary"], plotter.XY{X: float64(N), Y: float64(tBinary.Nanoseconds()) / 1000})
		results["Interp"] = append(results["Interp"], plotter.XY{X: float64(N), Y: float64(tInterp.Nanoseconds()) / 1000})
		results["Expon"] = append(results["Expon"], plotter.XY{X: float64(N), Y: float64(tExpon.Nanoseconds()) / 1000})
	}

	saveComplexityPlot(results)
}

func bench(targets []int, f func(int)) time.Duration {
	start := time.Now()
	for _, t := range targets {
		f(t)
	}
	return time.Since(start) / time.Duration(len(targets))
}

func saveComplexityPlot(res map[string]plotter.XYs) {
	p := plot.New()
	p.Title.Text = "Search Algorithms Complexity"
	p.X.Label.Text = "Array Size (N)"
	p.Y.Label.Text = "Avg Time (µs)"

	plotutil.AddLinePoints(p,
		"Linear", res["Linear"],
		"Binary", res["Binary"],
		"Interp", res["Interp"],
		"Expon", res["Expon"])

	p.Save(10*vg.Inch, 5*vg.Inch, "complexity.png")
}
