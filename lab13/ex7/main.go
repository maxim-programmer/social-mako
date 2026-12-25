package main

import (
	"fmt"
	"math"
	"sort"
)

func GreedyChange(amount int, coins []int) []int {
	sort.Slice(coins, func(i, j int) bool { return coins[i] > coins[j] })
	var result []int
	for _, coin := range coins {
		for amount >= coin {
			amount -= coin
			result = append(result, coin)
		}
	}
	return result
}

func DPChange(amount int, coins []int) []int {
	dp := make([]int, amount+1)
	prev := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = math.MaxInt32
	}

	for i := 1; i <= amount; i++ {
		for _, coin := range coins {
			if i >= coin && dp[i-coin]+1 < dp[i] {
				dp[i] = dp[i-coin] + 1
				prev[i] = coin
			}
		}
	}

	var result []int
	for amount > 0 {
		result = append(result, prev[amount])
		amount -= prev[amount]
	}
	return result
}

func compare(amount int, coins []int) {
	greedy := GreedyChange(amount, coins)
	dp := DPChange(amount, coins)

	fmt.Printf("Сумма: %d | Номиналы: %v\n", amount, coins)
	fmt.Printf("  Жадный: %v (кол-во: %d)\n", greedy, len(greedy))
	fmt.Printf("  ДП    : %v (кол-во: %d)\n", dp, len(dp))

	match := "ДА"
	if len(greedy) != len(dp) {
		match = "НЕТ"
	}
	fmt.Printf("  Совпали: %s\n\n", match)
}

func main() {
	coins1 := []int{1, 5, 10, 25, 50, 100}
	coins2 := []int{1, 4, 6, 9}
	amounts := []int{23, 37, 58, 74, 12, 10}

	fmt.Println("=== СИСТЕМА 1 (Стандартная) ===")
	for _, a := range amounts {
		compare(a, coins1)
	}

	fmt.Println("=== СИСТЕМА 2 (Нестандартная) ===")
	for _, a := range amounts {
		compare(a, coins2)
	}
}