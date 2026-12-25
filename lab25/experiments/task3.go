package experiments

import (
	"fmt"
	"lab5/data"
	"lab5/inverted"
)

func Task3() {
	fmt.Println("ЗАДАНИЕ 3. ИНВЕРТИРОВАННЫЙ И ПОЗИЦИОННЫЙ ИНДЕКС")
	fmt.Println()

	idx := inverted.New(data.Reviews)

	fmt.Println("Поиск документов по логическому AND:")

	query := "доставка поддержка"
	documents := idx.SearchAll(query)

	fmt.Printf("Запрос: %q\n", query)
	fmt.Printf("Найденные документы: %v\n", documents)
	fmt.Println()

	fmt.Println("Поиск точных фраз:")

	phrase1 := "быстрая доставка"
	result1 := idx.PhraseSearch(phrase1)

	fmt.Printf("Запрос: %q\n", phrase1)
	fmt.Printf("Найденные документы: %v\n", result1)

	phrase2 := "поиск товаров"
	result2 := idx.PhraseSearch(phrase2)

	fmt.Printf("Запрос: %q\n", phrase2)
	fmt.Printf("Найденные документы: %v\n", result2)

	fmt.Println()
}
