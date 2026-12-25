package experiments

import (
	"fmt"
	"lab5/data"
	"lab5/inverted"
)

func Task4() {
	fmt.Println("ЗАДАНИЕ 4. РАНЖИРОВАНИЕ РЕЗУЛЬТАТОВ")
	fmt.Println()

	idx := inverted.New(data.Reviews)

	query := "быстрая доставка"

	fmt.Printf("Запрос: %q\n", query)
	fmt.Println()

	fmt.Println("Статистика слов запроса:")

	words := data.Tokenize(query)

	for _, word := range words {
		fmt.Printf(
			"Слово: %-12s DF: %d\n",
			word,
			idx.DocumentFrequency(word),
		)
	}

	fmt.Println()

	results := idx.Rank(query, 3)

	fmt.Println("Топ-3 наиболее релевантных отзыва:")

	for position, result := range results {
		fmt.Printf(
			"%d. Документ %d | Оценка: %.6f\n",
			position+1,
			result.DocID,
			result.Score,
		)

		fmt.Printf("   Отзыв: %s\n", data.Reviews[result.DocID])

		for _, stat := range result.Stats {
			fmt.Printf(
				"   Слово: %-12s TF: %d DF: %d IDF: %.6f\n",
				stat.Word,
				stat.TF,
				stat.DF,
				stat.IDF,
			)
		}

		fmt.Println()
	}
}
