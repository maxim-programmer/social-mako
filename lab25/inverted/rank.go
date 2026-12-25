package inverted

import (
	"lab5/data"
	"math"
	"sort"
)

type TermStat struct {
	Word string
	TF   int
	DF   int
	IDF  float64
}

type RankedDocument struct {
	DocID int
	Score float64
	Stats []TermStat
}

func (idx *Index) TermFrequency(word string, docID int) int {
	return len(idx.index[word][docID])
}

func (idx *Index) DocumentFrequency(word string) int {
	return len(idx.index[word])
}

func (idx *Index) Score(docID int, query string) float64 {
	words := data.Tokenize(query)

	uniqueWords := make(map[string]struct{})

	var score float64

	for _, word := range words {
		if _, exists := uniqueWords[word]; exists {
			continue
		}

		uniqueWords[word] = struct{}{}

		tf := idx.TermFrequency(word, docID)
		df := idx.DocumentFrequency(word)

		if tf == 0 || df == 0 {
			continue
		}

		idf := math.Log(float64(idx.documentCount) / float64(df))

		score += float64(tf) * idf
	}

	return score
}

func (idx *Index) Rank(query string, limit int) []RankedDocument {
	words := data.Tokenize(query)

	uniqueWords := make(map[string]struct{})

	for _, word := range words {
		uniqueWords[word] = struct{}{}
	}

	var results []RankedDocument

	for docID := 0; docID < idx.documentCount; docID++ {
		document := RankedDocument{
			DocID: docID,
		}

		for word := range uniqueWords {
			tf := idx.TermFrequency(word, docID)
			df := idx.DocumentFrequency(word)

			if tf == 0 || df == 0 {
				continue
			}

			idf := math.Log(float64(idx.documentCount) / float64(df))

			document.Score += float64(tf) * idf

			document.Stats = append(document.Stats, TermStat{
				Word: word,
				TF:   tf,
				DF:   df,
				IDF:  idf,
			})
		}

		if len(document.Stats) > 0 {
			results = append(results, document)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score == results[j].Score {
			return results[i].DocID < results[j].DocID
		}

		return results[i].Score > results[j].Score
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	return results
}
