package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
)

func Task11() {
	data := []int{4, 2, 7, 1, 8, 3, 6}

	st := rangequery.NewSegmentTree(data)

	queries := [][2]int{
		{0, 2},
		{1, 4},
		{2, 5},
		{0, 6},
		{3, 3},
	}

	fmt.Println("Проверка дерева отрезков:")

	for _, q := range queries {
		left, right := q[0], q[1]

		got := st.Query(left, right)
		expected := ordinarySum(data, left, right)

		fmt.Printf(
			"[%d, %d]: SegmentTree = %d, обычная сумма = %d, совпадение = %t\n",
			left, right, got, expected, got == expected,
		)
	}

	fmt.Println("\nИзменяем элемент с индексом 2: 7 -> 10")
	st.Update(2, 10)
	data[2] = 10

	left, right := 0, 2
	got := st.Query(left, right)
	expected := ordinarySum(data, left, right)

	fmt.Printf(
		"[%d, %d]: SegmentTree = %d, обычная сумма = %d, совпадение = %t\n",
		left, right, got, expected, got == expected,
	)
}

func ordinarySum(data []int, left, right int) int {
	sum := 0

	for i := left; i <= right; i++ {
		sum += data[i]
	}

	return sum
}
