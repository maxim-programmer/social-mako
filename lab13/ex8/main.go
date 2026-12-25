package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Item struct {
	Name   string
	Weight int
	Value  int
}

type Choice struct {
	ItemIdx int
	Bag     int
}

func SolveTreasureTask(items []Item, cap1, cap2, cap3 int) (int, [3][]string) {
	dp := make([][][]int, cap1+1)
	for i := range dp {
		dp[i] = make([][]int, cap2+1)
		for j := range dp[i] {
			dp[i][j] = make([]int, cap3+1)
		}
	}

	history := make([][][][]Choice, len(items)+1)
	for i := range history {
		history[i] = make([][][]Choice, cap1+1)
		for j := range history[i] {
			history[i][j] = make([][]Choice, cap2+1)
			for k := range history[i][j] {
				history[i][j][k] = make([]Choice, cap3+1)
			}
		}
	}

	for i, item := range items {
		for w1 := cap1; w1 >= 0; w1-- {
			for w2 := cap2; w2 >= 0; w2-- {
				for w3 := cap3; w3 >= 0; w3-- {
					bestVal := dp[w1][w2][w3]
					bestBag := 0

					if w1 >= item.Weight && dp[w1-item.Weight][w2][w3]+item.Value > bestVal {
						bestVal = dp[w1-item.Weight][w2][w3] + item.Value
						bestBag = 1
					}
					if w2 >= item.Weight && dp[w1][w2-item.Weight][w3]+item.Value > bestVal {
						bestVal = dp[w1][w2-item.Weight][w3] + item.Value
						bestBag = 2
					}
					if w3 >= item.Weight && dp[w1][w2][w3-item.Weight]+item.Value > bestVal {
						bestVal = dp[w1][w2][w3-item.Weight] + item.Value
						bestBag = 3
					}

					dp[w1][w2][w3] = bestVal
					history[i+1][w1][w2][w3] = Choice{i, bestBag}
				}
			}
		}
	}

	resBags := [3][]string{}
	curW1, curW2, curW3 := cap1, cap2, cap3
	for i := len(items); i > 0; i-- {
		c := history[i][curW1][curW2][curW3]
		if c.Bag == 1 {
			resBags[0] = append(resBags[0], items[c.ItemIdx].Name)
			curW1 -= items[c.ItemIdx].Weight
		} else if c.Bag == 2 {
			resBags[1] = append(resBags[1], items[c.ItemIdx].Name)
			curW2 -= items[c.ItemIdx].Weight
		} else if c.Bag == 3 {
			resBags[2] = append(resBags[2], items[c.ItemIdx].Name)
			curW3 -= items[c.ItemIdx].Weight
		}
	}

	return dp[cap1][cap2][cap3], resBags
}

func loadTreasures(path string) ([]Item, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var items []Item
	scanner := bufio.NewScanner(file)
	re := regexp.MustCompile(`"([^"]+)",\s*(\d+),\s*(\d+)`)

	for scanner.Scan() {
		line := scanner.Text()
		match := re.FindStringSubmatch(line)
		if len(match) == 4 {
			w, _ := strconv.Atoi(match[2])
			v, _ := strconv.Atoi(match[3])
			items = append(items, Item{match[1], w, v})
		}
	}
	return items, scanner.Err()
}

func main() {
	items, err := loadTreasures("treasures.txt")
	if err != nil {
		fmt.Printf("Ошибка чтения файла: %v\n", err)
		return
	}

	maxVal, bags := SolveTreasureTask(items, 10, 14, 18)

	fmt.Printf("Максимальная суммарная стоимость: %d\n", maxVal)
	owners := []string{"Пети (10)", "Васи (14)", "Терентия (18)"}
	for i, b := range bags {
		fmt.Printf("\nРюкзак %s: %s", owners[i], strings.Join(b, ", "))
	}
	fmt.Println()
}