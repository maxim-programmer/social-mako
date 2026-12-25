package rangequery

func BuildPrefix(data []int) []int {
	prefix := make([]int, len(data)+1)

	for i, value := range data {
		prefix[i+1] = prefix[i] + value
	}

	return prefix
}

func RangeSumPrefix(prefix []int, left, right int) int {
	return prefix[right+1] - prefix[left]
}
