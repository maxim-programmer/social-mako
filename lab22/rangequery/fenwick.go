package rangequery

type FenwickTree struct {
	tree []int
	size int
}

func NewFenwickTree(data []int) *FenwickTree {
	ft := &FenwickTree{
		tree: make([]int, len(data)+1),
		size: len(data),
	}

	for i, value := range data {
		ft.Update(i, value)
	}

	return ft
}

func (ft *FenwickTree) Update(index, delta int) {
	index++

	for index <= ft.size {
		ft.tree[index] += delta
		index += index & -index
	}
}

func (ft *FenwickTree) PrefixSum(index int) int {
	if index < 0 {
		return 0
	}

	index++

	sum := 0

	for index > 0 {
		sum += ft.tree[index]
		index -= index & -index
	}

	return sum
}

func (ft *FenwickTree) RangeSum(left, right int) int {
	return ft.PrefixSum(right) - ft.PrefixSum(left-1)
}
