package pathfinding

func BFS(grid [][]rune, start, goal Position) ([]Position, int, bool) {
	queue := []Position{start}

	visited := make(map[Position]bool)

	parent := make(map[Position]Position)

	visited[start] = true

	processed := 0

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		processed++

		if current == goal {
			break
		}

		neighbors := GetNeighbors(current, grid)

		for _, neighbor := range neighbors {
			if visited[neighbor] {
				continue
			}

			visited[neighbor] = true

			parent[neighbor] = current

			queue = append(queue, neighbor)
		}
	}

	if !visited[goal] {
		return nil, processed, false
	}

	var path []Position

	current := goal

	for current != start {
		path = append(path, current)
		current = parent[current]
	}

	path = append(path, start)

	for left, right := 0, len(path)-1; left < right; left, right = left+1, right-1 {
		path[left], path[right] = path[right], path[left]
	}

	return path, processed, true
}
