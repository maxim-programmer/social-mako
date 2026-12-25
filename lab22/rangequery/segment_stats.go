package rangequery

type SegmentNode struct {
	Sum int
	Min int
	Max int
}

type SegmentTreeStats struct {
	tree []SegmentNode
	size int
	data []int
}

func NewSegmentTreeStats(data []int) *SegmentTreeStats {
	st := &SegmentTreeStats{
		tree: make([]SegmentNode, 4*len(data)),
		size: len(data),
		data: append([]int(nil), data...),
	}

	if st.size > 0 {
		st.buildStats(1, 0, st.size-1)
	}

	return st
}

func mergeStats(a, b SegmentNode) SegmentNode {
	return SegmentNode{
		Sum: a.Sum + b.Sum,
		Min: min(a.Min, b.Min),
		Max: max(a.Max, b.Max),
	}
}

func (st *SegmentTreeStats) buildStats(node, left, right int) {
	if left == right {
		value := st.data[left]
		st.tree[node] = SegmentNode{
			Sum: value,
			Min: value,
			Max: value,
		}
		return
	}

	mid := (left + right) / 2

	st.buildStats(node*2, left, mid)
	st.buildStats(node*2+1, mid+1, right)

	st.tree[node] = mergeStats(
		st.tree[node*2],
		st.tree[node*2+1],
	)
}

func (st *SegmentTreeStats) Query(left, right int) SegmentNode {
	if left < 0 || right >= st.size || left > right {
		return SegmentNode{}
	}

	return st.queryStats(1, 0, st.size-1, left, right)
}

func (st *SegmentTreeStats) queryStats(
	node, segLeft, segRight, left, right int,
) SegmentNode {
	if left <= segLeft && segRight <= right {
		return st.tree[node]
	}

	if segRight < left || right < segLeft {
		return SegmentNode{
			Sum: 0,
			Min: int(^uint(0) >> 1),
			Max: -int(^uint(0)>>1) - 1,
		}
	}

	mid := (segLeft + segRight) / 2

	a := st.queryStats(node*2, segLeft, mid, left, right)
	b := st.queryStats(node*2+1, mid+1, segRight, left, right)

	return mergeStats(a, b)
}

func (st *SegmentTreeStats) Update(index, value int) {
	if index < 0 || index >= st.size {
		return
	}

	st.data[index] = value
	st.updateStats(1, 0, st.size-1, index, value)
}

func (st *SegmentTreeStats) updateStats(
	node, left, right, index, value int,
) {
	if left == right {
		st.tree[node] = SegmentNode{
			Sum: value,
			Min: value,
			Max: value,
		}
		return
	}

	mid := (left + right) / 2

	if index <= mid {
		st.updateStats(node*2, left, mid, index, value)
	} else {
		st.updateStats(node*2+1, mid+1, right, index, value)
	}

	st.tree[node] = mergeStats(
		st.tree[node*2],
		st.tree[node*2+1],
	)
}
