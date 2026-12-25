package graph

type DSU struct {
	parent []int
	size   []int
}

func NewDSU(n int) *DSU {
	dsu := &DSU{
		parent: make([]int, n),
		size:   make([]int, n),
	}

	for i := 0; i < n; i++ {
		dsu.parent[i] = i
		dsu.size[i] = 1
	}

	return dsu
}

func (dsu *DSU) Find(v int) int {
	if dsu.parent[v] != v {
		dsu.parent[v] = dsu.Find(dsu.parent[v])
	}

	return dsu.parent[v]
}

func (dsu *DSU) Union(a, b int) bool {
	a = dsu.Find(a)
	b = dsu.Find(b)

	if a == b {
		return false
	}

	if dsu.size[a] < dsu.size[b] {
		a, b = b, a
	}

	dsu.parent[b] = a
	dsu.size[a] += dsu.size[b]

	return true
}
