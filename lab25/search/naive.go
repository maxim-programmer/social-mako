package search

func NaiveSearch(text, pattern string) []int {
	textRunes := []rune(text)
	patternRunes := []rune(pattern)

	n := len(textRunes)
	m := len(patternRunes)

	var result []int

	if m == 0 {
		for i := 0; i <= n; i++ {
			result = append(result, i)
		}

		return result
	}

	for i := 0; i <= n-m; i++ {
		j := 0

		for j < m && textRunes[i+j] == patternRunes[j] {
			j++
		}

		if j == m {
			result = append(result, i)
		}
	}

	return result
}
