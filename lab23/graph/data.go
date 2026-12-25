package graph

const VertexCount = 8

func OriginalEdges() []Edge {
	return []Edge{
		{From: 0, To: 1, Weight: 4},
		{From: 0, To: 2, Weight: 8},
		{From: 1, To: 2, Weight: 1},
		{From: 2, To: 0, Weight: 3},
		{From: 2, To: 3, Weight: 2},
		{From: 3, To: 4, Weight: 2},
		{From: 4, To: 5, Weight: 3},
		{From: 5, To: 3, Weight: 1},
		{From: 5, To: 6, Weight: 4},
		{From: 6, To: 7, Weight: 2},
	}
}
