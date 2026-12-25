package experiments

import (
	"fmt"
	"lab5/data"
	"lab5/trie"
)

func Task2() {
	fmt.Println("ЗАДАНИЕ 2. ПРЕФИКСНОЕ ДЕРЕВО TRIE")
	fmt.Println()

	words := data.UniqueWords(data.Reviews)

	fmt.Printf("Количество уникальных слов: %d\n", len(words))
	fmt.Printf("Уникальные слова: %v\n", words)
	fmt.Println()

	trie := trie.New()

	for _, word := range words {
		trie.Insert(word)
	}

	fmt.Println("Проверка поиска:")

	fmt.Printf("Search(\"доставка\"): %t\n", trie.Search("доставка"))
	fmt.Printf("Search(\"достав\"):   %t\n", trie.Search("достав"))
	fmt.Printf("StartsWith(\"дост\"): %t\n", trie.StartsWith("дост"))
	fmt.Println()

	fmt.Println("Подсказки для префикса \"по\":")
	fmt.Println(trie.Suggest("по"))

	fmt.Println()
	fmt.Println("Подсказки для префикса \"дост\":")
	fmt.Println(trie.Suggest("дост"))
	fmt.Println()
}
