package main

import (
	"fmt"
	"math"
	"sort"
)

type DSU struct {
	parent []int
	size   []int
}

func newDSU(n int) *DSU {
	dsu := DSU{
		parent: make([]int, n),
		size:   make([]int, n),
	}

	for i := 0; i < n; i++ {
		dsu.parent[i] = i
		dsu.size[i] = 1
	}

	return &dsu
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

type Edge struct {
	To     int
	From   int
	Weight int
}

func Kruskal(n int, edges []Edge) ([]Edge, int, bool) {
	sortedEdges := append([]Edge(nil), edges...)
	sort.Slice(sortedEdges, func(i, j int) bool {
		return sortedEdges[i].Weight < sortedEdges[j].Weight
	})

	dsu := newDSU(n)

	var mst []Edge
	totalWeight := 0

	for _, edge := range sortedEdges {
		if dsu.Union(edge.From, edge.To) {
			mst = append(mst, edge)
			totalWeight += edge.Weight
		}

		if len(mst) == n-1 {
			break
		}
	}

	if len(mst) != n-1 {
		return nil, 0, false
	}

	return mst, totalWeight, true
}

func main() {
	// dsu := newDSU(5)

	// fmt.Println(dsu.Union(0, 1))
	// fmt.Println(dsu.Union(2, 3))
	// fmt.Println(dsu.Union(1, 3))

	// fmt.Println(dsu.parent, dsu.size)

	// fmt.Println(dsu.Find(0) == dsu.Find(3))
	// fmt.Println(dsu.Find(0) == dsu.Find(4))

	// edges := []Edge{
	// 	{0, 1, 1},
	// 	{1, 2, 2},
	// 	{2, 3, 3},
	// 	{0, 2, 4},
	// 	{1, 3, 5},
	// 	{3, 4, 6},
	// }

	// mst, totalWeight, ok := Kruskal(5, edges)

	// if !ok {
	// 	fmt.Println("Минимальное остовное дерево не существует")
	// 	return
	// }

	// fmt.Println("Ребра минимального остовного дерева:")

	// for _, edge := range mst {
	// 	fmt.Printf("%d -- %d (weight: %d)\n", edge.From, edge.To, edge.Weight)
	// }

	// fmt.Println("Total weight:", totalWeight)

	// grid := [][]rune{
	// 	{'S', '.', '.', '#'},
	// 	{'#', '.', '#', '.'},
	// 	{'.', '.', '.', 'G'},
	// }

	// pos := Position{
	// 	Row: 0,
	// 	Col: 0,
	// }

	// neighbors := GetNeighbors(pos, grid)

	// fmt.Println(neighbors)

	// fmt.Println(Manhattan(Position{Row: 1, Col: 1}, Position{Row: 4, Col: 5}))

	// fmt.Println(Euclidean(Position{Row: 1, Col: 1}, Position{Row: 4, Col: 5}))

	fmt.Println(Hamming("101101", "100001"))
}

type Position struct {
	Row int
	Col int
}

// grid[row][col]

func GetNeighbors(pos Position, grid [][]rune) []Position {
	directions := []Position{
		{-1, 0},
		{1, 0},
		{0, -1},
		{0, 1},
	}

	var neighbors []Position

	for _, dir := range directions {
		next := Position{
			Row: pos.Row + dir.Row,
			Col: pos.Col + dir.Col,
		}

		if next.Row < 0 || next.Row > len(grid) {
			continue
		}

		if next.Col < 0 || next.Col > len(grid[next.Row]) {
			continue
		}

		if grid[next.Row][next.Col] == '#' {
			continue
		}

		neighbors = append(neighbors, next)
	}

	return neighbors
}

func Manhattan(a, b Position) int {
	rowDiff := a.Row - b.Row
	colDiff := a.Col - b.Col

	if rowDiff < 0 {
		rowDiff = -rowDiff
	}

	if colDiff < 0 {
		colDiff = -colDiff
	}

	return rowDiff + colDiff
}

func Euclidean(a, b Position) float64 {
	rowDiff := float64(a.Row - b.Row)
	colDiff := float64(a.Col - b.Col)

	return math.Sqrt(rowDiff*rowDiff + colDiff*colDiff)
}

func Hamming(a, b string) int {
	if len(a) != len(b) {
		return -1
	}

	distance := 0

	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			distance++
		}
	}

	return distance
}
