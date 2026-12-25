package search

func PrefixFunction(pattern string) []int {
	runes := []rune(pattern)
	n := len(runes)

	pi := make([]int, n)

	for i := 1; i < n; i++ {
		j := pi[i-1]

		for j > 0 && runes[i] != runes[j] {
			j = pi[j-1]
		}

		if runes[i] == runes[j] {
			j++
		}

		pi[i] = j
	}

	return pi
}

func KMPSearch(text, pattern string) []int {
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

	pi := PrefixFunction(pattern)

	j := 0

	for i := 0; i < n; i++ {
		for j > 0 && textRunes[i] != patternRunes[j] {
			j = pi[j-1]
		}

		if textRunes[i] == patternRunes[j] {
			j++
		}

		if j == m {
			result = append(result, i-j+1)
			j = pi[j-1]
		}
	}

	return result
}
