package pathfinding

func UnitCost(pos Position) int {
	return 1
}

func WeightedCost(pos Position) int {
	expenciveCells := map[Position]bool{
		{Row: 6, Col: 2}: true,
		{Row: 6, Col: 3}: true,
		{Row: 6, Col: 4}: true,
		{Row: 6, Col: 5}: true,
		{Row: 6, Col: 6}: true,
	}

	if expenciveCells[pos] {
		return 5
	}

	return 1
}

func PathCost(path []Position, entryCost func(Position) int) int {
	total := 0

	for _, pos := range path[1:] {
		total += entryCost(pos)
	}

	return total
}
