package experiments

import (
	"fmt"
	"lab5/data"
	"lab5/search"
	"slices"
	"strings"
)

func Task1() {
	fmt.Println("ЗАДАНИЕ 1. НАИВНЫЙ ПОИСК И КМП")
	fmt.Println()

	text := "абабаба"
	pattern := "аба"

	naiveResult := search.NaiveSearch(text, pattern)
	kmpResult := search.KMPSearch(text, pattern)

	fmt.Println("Тестовая строка:")
	fmt.Printf("Текст:   %s\n", text)
	fmt.Printf("Образец: %s\n", pattern)
	fmt.Printf("Наивный поиск: %v\n", naiveResult)
	fmt.Printf("КМП:           %v\n", kmpResult)
	fmt.Printf("Результаты совпадают: %t\n", slices.Equal(naiveResult, kmpResult))
	fmt.Println()

	fmt.Println("Префикс-функция:")
	fmt.Printf("Образец: %s\n", pattern)
	fmt.Printf("Результат: %v\n", search.PrefixFunction(pattern))
	fmt.Println()

	fmt.Println("Поиск слова «доставка» в отзывах:")

	reviewPattern := "доставка"

	for id, review := range data.Reviews {
		lowerReview := strings.ToLower(review)

		naivePositions := search.NaiveSearch(lowerReview, reviewPattern)
		kmpPositions := search.KMPSearch(lowerReview, reviewPattern)

		fmt.Printf("Документ %d: %v\n", id, naivePositions)

		if !slices.Equal(naivePositions, kmpPositions) {
			fmt.Printf("ОШИБКА: результаты алгоритмов не совпадают в документе %d\n", id)
		}
	}
}
