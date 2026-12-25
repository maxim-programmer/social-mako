package pathfinding

type Position struct {
	Row int
	Col int
}

func LoadGrid() [][]rune {
	rows := []string{
		"S..#........",
		".#.#.######.",
		".#...#......",
		".###.#.####.",
		".....#....#.",
		".#####.##.#.",
		".......##...",
		".#####....#.",
		".#...####.#.",
		".#.#......#.",
		"...#.####...",
		"####......G.",
	}

	grid := make([][]rune, len(rows))

	for i, row := range rows {
		grid[i] = []rune(row)
	}

	return grid
}

func FindMarkers(grid [][]rune) (Position, Position) {
	var start Position
	var goal Position

	for row := range grid {
		for col := range grid[row] {
			switch grid[row][col] {
			case 'S':
				start = Position{Row: row, Col: col}
			case 'G':
				goal = Position{Row: row, Col: col}
			}
		}
	}

	return start, goal
}

func GetNeighbors(pos Position, grid [][]rune) []Position {
	directions := []Position{
		{Row: 1, Col: 0},
		{Row: 0, Col: 1},
		{Row: -1, Col: 0},
		{Row: 0, Col: -1},
	}

	var neighbors []Position

	for _, dir := range directions {
		next := Position{
			Row: pos.Row + dir.Row,
			Col: pos.Col + dir.Col,
		}

		if next.Row < 0 || next.Row >= len(grid) {
			continue
		}

		if next.Col < 0 || next.Col >= len(grid[next.Row]) {
			continue
		}

		if grid[next.Row][next.Col] == '#' {
			continue
		}

		neighbors = append(neighbors, next)
	}

	return neighbors
}

func RenderPath(grid [][]rune, path []Position) [][]rune {
	result := make([][]rune, len(grid))

	for row := range result {
		result[row] = make([]rune, len(grid[row]))
		copy(result[row], grid[row])
	}

	for _, pos := range path {
		if result[pos.Row][pos.Col] == 'S' || result[pos.Row][pos.Col] == 'G' {
			continue
		}

		result[pos.Row][pos.Col] = '*'
	}

	return result
}
