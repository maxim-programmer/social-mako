package inverted

import (
	"lab5/data"
	"sort"
)

type Index struct {
	index map[string]map[int][]int
	documentCount int
}

func New(reviews []string) *Index {
	result := &Index{
		index: make(map[string]map[int][]int),
		documentCount: len(reviews),
	}

	result.Build(reviews)

	return result
}

func (idx *Index) Build(reviews []string) {
	for docID, review := range reviews {
		words := data.Tokenize(review)

		for position, word := range words {
			if idx.index[word] == nil {
				idx.index[word] = make(map[int][]int)
			}

			idx.index[word][docID] = append(idx.index[word][docID], position)
		}
	}
}

func (idx *Index) SearchAll(query string) []int {
	words := data.Tokenize(query)

	if len(words) == 0 {
		return nil
	}

	firstWord := words[0]
	documents := make(map[int]bool)

	for docID := range idx.index[firstWord] {
		documents[docID] = true
	}

	for _, word := range words[1:] {
		wordDocuments := idx.index[word]

		for docID := range documents {
			if _, exists := wordDocuments[docID]; !exists {
				delete(documents, docID)
			}
		}
	}

	result := make([]int, 0, len(documents))

	for docID := range documents {
		result = append(result, docID)
	}

	sort.Ints(result)

	return result
}

func (idx *Index) PhraseSearch(query string) []int {
	words := data.Tokenize(query)

	if len(words) == 0 {
		return nil
	}

	documents := idx.SearchAll(query)

	var result []int

	for _, docID := range documents {
		firstPositions := idx.index[words[0]][docID]

		for _, startPosition := range firstPositions {
			match := true

			for i := 1; i < len(words); i++ {
				expectedPositions := startPosition + 1

				if !containsPosition(idx.index[words[i]][docID], expectedPositions) {
					match = false
					break
				}
			}

			if match {
				result = append(result, docID)
				break
			}
		}
	}

	return result
}

func containsPosition(positions []int, target int) bool {
	for _, position := range positions {
		if position == target {
			return true
		}
	}

	return false
}
