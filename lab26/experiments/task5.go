package experiments

import (
	"fmt"
	"lab6/data"
	"lab6/skiplist"
	"math/rand"
)

func Task5(events []data.Event) {
	const inputCount = 2000

	if len(events) < inputCount {
		fmt.Printf("Task5 requires at least %d events\n", inputCount)
		return
	}

	input := append([]data.Event(nil), events[:inputCount]...)

	shuffleRNG := rand.New(rand.NewSource(2027))

	shuffleRNG.Shuffle(len(input), func(i, j int) {
		input[i], input[j] = input[j], input[i]
	})

	fmt.Println("=== Skip List experiment ===")
	fmt.Printf("Input events: %d\n", len(input))

	fmt.Print("First five input keys: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", input[i].Timestamp)
	}
	fmt.Println("\n")

	sl := skiplist.New(2026)

	expected := make(map[int]int, inputCount)

	for _, event := range input {
		sl.Insert(event.Timestamp, event.Duration)
		expected[event.Timestamp] = event.Duration
	}

	fmt.Println("=== Search ===")

	for _, key := range []int{0, 999, 1999} {
		value, found := sl.Search(key)

		if found {
			fmt.Printf("Key %d: duration = %d ms\n", key, value)
		} else {
			fmt.Printf("Key %d: None\n", key)
		}
	}

	missingKey := 2000
	value, found := sl.Search(missingKey)

	if found {
		fmt.Printf("Key %d: duration = %d ms\n", missingKey, value)
	} else {
		fmt.Printf("Key %d: None\n", missingKey)
	}

	itemsBefore := sl.Items()
	fmt.Printf("\nItems count before deletion: %d\n", len(itemsBefore))
	fmt.Printf("Items sorted before deletion: %t\n", itemsSorted(itemsBefore))

	fmt.Println("\n=== Delete ===")

	deleted := sl.Delete(999)
	fmt.Printf("Key 999 deleted: %t\n", deleted)

	_, found = sl.Search(999)
	fmt.Printf("Search key 999 after deletion: %t\n", found)

	itemsAfter := sl.Items()

	unchanged := len(itemsAfter) == inputCount-1
	unchanged = unchanged && itemsSorted(itemsAfter)

	seen := make(map[int]bool, len(itemsAfter))

	for _, item := range itemsAfter {
		expectedValue, exists := expected[item.Key]

		if !exists || expectedValue != item.Value || item.Key == 999 {
			unchanged = false
		}

		if seen[item.Key] {
			unchanged = false
		}

		seen[item.Key] = true
	}

	for key := range expected {
		if key != 999 && !seen[key] {
			unchanged = false
		}
	}

	fmt.Printf("Items count after deletion: %d\n", len(itemsAfter))
	fmt.Printf("Items sorted after deletion: %t\n", itemsSorted(itemsAfter))
	fmt.Printf("Remaining data unchanged: %t\n", unchanged)
}

func itemsSorted(items []skiplist.Item) bool {
	for i := 1; i < len(items); i++ {
		if items[i-1].Key >= items[i].Key {
			return false
		}
	}

	return true
}
