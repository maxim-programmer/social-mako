package graph

type Edge struct {
	From   int
	To     int
	Weight int
}

var Vertices = []string{
	"A", "B", "C", "D", "E", "F", "G",
}

var Edges = []Edge{
	{From: 0, To: 1, Weight: 4},
	{From: 0, To: 2, Weight: 3},
	{From: 1, To: 2, Weight: 1},
	{From: 1, To: 3, Weight: 2},
	{From: 2, To: 3, Weight: 4},
	{From: 2, To: 4, Weight: 2},
	{From: 3, To: 4, Weight: 3},
	{From: 3, To: 5, Weight: 2},
	{From: 4, To: 5, Weight: 3},
	{From: 4, To: 6, Weight: 6},
	{From: 5, To: 6, Weight: 1},
}
