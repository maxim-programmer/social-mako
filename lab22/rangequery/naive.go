package rangequery

func RangeSumNaive(data []int, left, right int) int {
	sum := 0

	for i := left; i <= right; i++ {
		sum += data[i]
	}

	return sum
}
