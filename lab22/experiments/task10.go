package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
)

func Task10() {
	data := []int{4, 2, 7, 1, 8, 3, 6}

	ft := rangequery.NewFenwickTree(data)

	queries := [][2]int{
		{0, 2},
		{1, 4},
		{2, 5},
		{0, 6},
	}

	for _, query := range queries {
		left, right := query[0], query[1]

		got := ft.RangeSum(left, right)
		expected := sum(data, left, right)

		fmt.Printf(
			"Диапазон [%d, %d]: FenwickTree = %d, sum() = %d\n",
			left, right, got, expected,
		)
	}

	ft.Update(2, 3)
	data[2] += 3

	fmt.Println("\nПосле изменения data[2] с 7 на 10:")
	fmt.Println("Сумма [0, 2]:", ft.RangeSum(0, 2))
	fmt.Println("Обычная сумма [0, 2]:", sum(data, 0, 2))
}

func sum(data []int, left, right int) int {
	result := 0

	for i := left; i <= right; i++ {
		result += data[i]
	}

	return result
}
