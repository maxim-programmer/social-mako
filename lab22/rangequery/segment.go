package rangequery

type SegmentTree struct {
	tree []int
	size int
	data []int
}

func NewSegmentTree(data []int) *SegmentTree {
	st := &SegmentTree{
		tree: make([]int, 4*len(data)),
		size: len(data),
		data: append([]int(nil), data...),
	}

	if st.size > 0 {
		st.build(1, 0, st.size-1)
	}

	return st
}

func (st *SegmentTree) build(node, left, right int) {
	if left == right {
		st.tree[node] = st.data[left]
		return
	}

	mid := (left + right) / 2

	st.build(node*2, left, mid)
	st.build(node*2+1, mid+1, right)

	st.tree[node] = st.tree[node*2] + st.tree[node*2+1]
}

func (st *SegmentTree) Query(left, right int) int {
	if left < 0 || right >= st.size || left > right {
		return 0
	}

	return st.query(1, 0, st.size-1, left, right)
}

func (st *SegmentTree) query(node, segLeft, segRight, left, right int) int {
	if left <= segLeft && segRight <= right {
		return st.tree[node]
	}

	if segRight < left || right < segLeft {
		return 0
	}

	mid := (segLeft + segRight) / 2

	return st.query(node*2, segLeft, mid, left, right) +
		st.query(node*2+1, mid+1, segRight, left, right)
}

func (st *SegmentTree) Update(index, value int) {
	if index < 0 || index >= st.size {
		return
	}

	st.data[index] = value
	st.update(1, 0, st.size-1, index, value)
}

func (st *SegmentTree) update(node, left, right, index, value int) {
	if left == right {
		st.tree[node] = value
		return
	}

	mid := (left + right) / 2

	if index <= mid {
		st.update(node*2, left, mid, index, value)
	} else {
		st.update(node*2+1, mid+1, right, index, value)
	}

	st.tree[node] = st.tree[node*2] + st.tree[node*2+1]
}
