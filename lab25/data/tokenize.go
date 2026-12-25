package data

import (
	"sort"
	"strings"
	"unicode"
)

func Tokenize(text string) []string {
	text = strings.ToLower(text)

	var words []string
	var currentWord []rune

	for _, char := range text {
		if unicode.IsLetter(char) {
			currentWord = append(currentWord, char)
		} else {
			if len(currentWord) > 0 {
				words = append(words, string(currentWord))
				currentWord = nil
			}
		}
	}

	if len(currentWord) > 0 {
		words = append(words, string(currentWord))
	}

	return words
}

func UniqueWords(texts []string) []string {
	unique := make(map[string]struct{})

	for _, text := range texts {
		words := Tokenize(text)

		for _, word := range words {
			unique[word] = struct{}{}
		}
	}

	result := make([]string, 0, len(unique))

	for word := range unique {
		result = append(result, word)
	}

	sort.Strings(result)

	return result
}
