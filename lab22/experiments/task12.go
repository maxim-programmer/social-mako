package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
)

func Task12() {
	data := []int{4, 2, 7, 1, 8, 3, 6}
	st := rangequery.NewSegmentTreeStats(data)

	queries := [][2]int{
		{0, 2},
		{1, 4},
		{2, 5},
		{0, 6},
		{3, 3},
		{4, 4},
	}

	fmt.Println("Проверка суммы, минимума и максимума:")

	for _, q := range queries {
		left, right := q[0], q[1]

		got := st.Query(left, right)
		sum, minValue, maxValue := ordinaryStats(data, left, right)

		fmt.Printf(
			"[%d, %d]: сумма=%d, минимум=%d, максимум=%d | совпадение=%t\n",
			left, right,
			got.Sum, got.Min, got.Max,
			got.Sum == sum &&
				got.Min == minValue &&
				got.Max == maxValue,
		)
	}
}

func ordinaryStats(data []int, left, right int) (int, int, int) {
	sum := 0
	minValue := data[left]
	maxValue := data[left]

	for i := left; i <= right; i++ {
		sum += data[i]

		if data[i] < minValue {
			minValue = data[i]
		}

		if data[i] > maxValue {
			maxValue = data[i]
		}
	}

	return sum, minValue, maxValue
}
