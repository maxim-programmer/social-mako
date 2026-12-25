This file is a merged representation of the entire codebase, combined into a single document by Repomix.

# File Summary

## Purpose
This file contains a packed representation of the entire repository's contents.
It is designed to be easily consumable by AI systems for analysis, code review,
or other automated processes.

## File Format
The content is organized as follows:
1. This summary section
2. Repository information
3. Directory structure
4. Repository files (if enabled)
5. Multiple file entries, each consisting of:
  a. A header with the file path (## File: path/to/file)
  b. The full contents of the file in a code block

## Usage Guidelines
- This file should be treated as read-only. Any changes should be made to the
  original repository files, not this packed version.
- When processing this file, use the file path to distinguish
  between different files in the repository.
- Be aware that this file may contain sensitive information. Handle it with
  the same level of security as you would the original repository.

## Notes
- Some files may have been excluded based on .gitignore rules and Repomix's configuration
- Binary files are not included in this packed representation. Please refer to the Repository Structure section for a complete list of file paths, including binary files
- Files matching patterns in .gitignore are excluded
- Files matching default ignore patterns are excluded
- Files are sorted by Git change count (files with more changes are at the bottom)

# Directory Structure
```
experiments/
  helpers.go
  task01.go
  task02.go
  task03.go
  task04.go
  task05.go
  task06.go
  task07.go
  task08.go
  task09.go
  task10.go
  task11.go
  task12.go
  task13.go
rangequery/
  fenwick.go
  naive.go
  prefix.go
  segment_stats.go
  segment.go
tree/
  avl.go
  bst.go
  node.go
go.mod
main.go
```

# Files

## File: experiments/helpers.go
```go
package experiments

import "tree-range-lab/tree"

func buildTree(values []int) *tree.Node {
	var root *tree.Node
	for _, value := range values {
		root = tree.Insert(root, value)
	}
	return root
}
```

## File: experiments/task01.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task01() {
	root := &tree.Node{Key: 8}

	root.Left = &tree.Node{Key: 4}
	root.Right = &tree.Node{Key: 12}

	root.Left.Left = &tree.Node{Key: 2}
	root.Left.Right = &tree.Node{Key: 6}

	root.Right.Left = &tree.Node{Key: 10}
	root.Right.Right = &tree.Node{Key: 14}

	fmt.Println("Корень:", root.Key)
	fmt.Println("Левый потомок корня:", root.Left.Key)
	fmt.Println("Правый потомок корня:", root.Right.Key)
	fmt.Println("Один из листьев:", root.Left.Left.Key)
}
```

## File: experiments/task02.go
```go
package experiments

import (
	"fmt"

	"tree-range-lab/tree"
)

func Task02() {
	var root *tree.Node

	values := []int{8, 4, 12, 2, 6, 10, 14}

	root = buildTree(values)

	fmt.Println("Корень:", root.Key)
	fmt.Println("Левый потомок:", root.Left.Key)
	fmt.Println("Правый потомок:", root.Right.Key)
	fmt.Println("Лист:", root.Left.Left.Key)
}
```

## File: experiments/task03.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task03() {
	var root *tree.Node

	values := []int{8, 4, 12, 2, 6, 10, 14}
	
	root = buildTree(values)

	tests := []int{6, 14, 5}

	for _, key := range tests {
		node, visited := tree.Search(root, key)

		if node != nil {
			fmt.Printf("Ключ %d найден, посещено узлов: %d\n", key, visited)
		} else {
			fmt.Printf("Ключ %d не найден, посещено узлов: %d\n", key, visited)
		}
	}
}
```

## File: experiments/task04.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task04() {
	var root *tree.Node

	values := []int{8, 4, 12, 2, 6, 10, 14}
	
	root = buildTree(values)

	fmt.Print("Preorder:  ")
	tree.Preorder(root)
	fmt.Println()

	fmt.Print("Inorder:   ")
	tree.Inorder(root)
	fmt.Println()

	fmt.Print("Postorder: ")
	tree.Postorder(root)
	fmt.Println()
}
```

## File: experiments/task05.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task05() {
	root := buildTree([]int{8, 4, 12, 2, 6, 10, 14})
	root = tree.Delete(root, 2)
	fmt.Print("После удаления листа (2): ")
	tree.Inorder(root)
	fmt.Println()

	root = buildTree([]int{8, 4, 12, 2, 6, 10, 14})
	root = tree.Delete(root, 2)
	root = tree.Delete(root, 4)
	fmt.Print("После удаления узла с одним потомком (4): ")
	tree.Inorder(root)
	fmt.Println()

	root = buildTree([]int{8, 4, 12, 2, 6, 10, 14})
	root = tree.Delete(root, 8)
	fmt.Print("После удаления узла с двумя потомками (8): ")
	tree.Inorder(root)
	fmt.Println()
}
```

## File: experiments/task06.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task06() {
	tree1 := buildTree([]int{8, 4, 12, 2, 6, 10, 14})

	tree2 := buildTree([]int{2, 4, 6, 8, 10, 12, 14})

	_, visited1 := tree.Search(tree1, 14)
	_, visited2 := tree.Search(tree2, 14)

	fmt.Println("Первое дерево:")
	fmt.Println("Высота:", tree.Height(tree1))
	fmt.Println("Посещено узлов при поиске 14:", visited1)

	fmt.Println("\nВторое дерево:")
	fmt.Println("Высота:", tree.Height(tree2))
	fmt.Println("Посещено узлов при поиске 14:", visited2)
}
```

## File: experiments/task07.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/tree"
)

func Task07() {
	ll := buildTree([]int{30, 20, 10})
	ll = tree.RotateRight(ll)
	printAVL("LL: 30, 20, 10", ll)

	rr := buildTree([]int{10, 20, 30})
	rr = tree.RotateLeft(rr)
	printAVL("RR: 10, 20, 30", rr)

	lr := buildTree([]int{30, 10, 20})
	lr.Left = tree.RotateLeft(lr.Left)
	lr = tree.RotateRight(lr)
	printAVL("LR: 30, 10, 20", lr)

	rl := buildTree([]int{10, 30, 20})
	rl.Right = tree.RotateRight(rl.Right)
	rl = tree.RotateLeft(rl)
	printAVL("RL: 10, 30, 20", rl)
}

func printAVL(label string, root *tree.Node) {
	fmt.Println(label)
	fmt.Println("Корень:", root.Key)
	fmt.Println("Левый потомок:", root.Left.Key)
	fmt.Println("Правый потомок:", root.Right.Key)
	fmt.Println("Высота:", tree.Height(root))
	fmt.Println("Баланс-фактор:", tree.BalanceFactor(root))
	fmt.Println()
}
```

## File: experiments/task08.go
```go
package experiments

import (
	"fmt"
	"math/rand"
	"time"
	"tree-range-lab/rangequery"
)

func Task08() {
	const (
		dataSize   = 100_000
		queryCount = 1_000
	)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	data := make([]int, dataSize)
	for i := range data {
		data[i] = rng.Intn(100)
	}

	type Query struct {
		Left  int
		Right int
	}

	queries := make([]Query, queryCount)

	for i := range queries {
		left := rng.Intn(dataSize)
		right := rng.Intn(dataSize)

		if left > right {
			left, right = right, left
		}

		queries[i] = Query{
			Left:  left,
			Right: right,
		}
	}

	start := time.Now()

	totalSum := 0

	for _, query := range queries {
		totalSum += rangequery.RangeSumNaive(
			data,
			query.Left,
			query.Right,
		)
	}

	elapsed := time.Since(start)

	fmt.Println("Размер массива:", dataSize)
	fmt.Println("Количество запросов:", queryCount)
	fmt.Println("Общая сумма результатов:", totalSum)
	fmt.Println("Время выполнения:", elapsed)
}
```

## File: experiments/task09.go
```go
package experiments

import (
	"fmt"
	"math/rand"
	"time"
	"tree-range-lab/rangequery"
)

func Task09() {
	const (
		dataSize   = 100_000
		queryCount = 1_000
	)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	data := make([]int, dataSize)
	for i := range data {
		data[i] = rng.Intn(100)
	}

	type Query struct {
		Left  int
		Right int
	}

	queries := make([]Query, queryCount)

	for i := range queries {
		left := rng.Intn(dataSize)
		right := rng.Intn(dataSize)

		if left > right {
			left, right = right, left
		}

		queries[i] = Query{Left: left, Right: right}
	}

	startBuild := time.Now()
	prefix := rangequery.BuildPrefix(data)
	buildTime := time.Since(startBuild)

	startPrefix := time.Now()

	prefixTotal := 0
	for _, query := range queries {
		prefixTotal += rangequery.RangeSumPrefix(
			prefix,
			query.Left,
			query.Right,
		)
	}

	prefixTime := time.Since(startPrefix)

	startNaive := time.Now()

	naiveTotal := 0
	for _, query := range queries {
		naiveTotal += rangequery.RangeSumNaive(
			data,
			query.Left,
			query.Right,
		)
	}

	naiveTime := time.Since(startNaive)

	fmt.Println("Размер массива:", dataSize)
	fmt.Println("Количество запросов:", queryCount)
	fmt.Println()

	fmt.Println("Время построения prefix:", buildTime)
	fmt.Println("Время запросов prefix:", prefixTime)
	fmt.Println("Время наивных запросов:", naiveTime)
	fmt.Println()

	fmt.Println("Сумма результатов prefix:", prefixTotal)
	fmt.Println("Сумма результатов naive:", naiveTotal)
	fmt.Println("Результаты совпадают:", prefixTotal == naiveTotal)
}
```

## File: experiments/task10.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
)

func Task10() {
	data := []int{4, 2, 7, 1, 8, 3, 6}

	ft := rangequery.NewFenwickTree(data)

	queries := [][2]int{
		{0, 2},
		{1, 4},
		{2, 5},
		{0, 6},
	}

	for _, query := range queries {
		left, right := query[0], query[1]

		got := ft.RangeSum(left, right)
		expected := sum(data, left, right)

		fmt.Printf(
			"Диапазон [%d, %d]: FenwickTree = %d, sum() = %d\n",
			left, right, got, expected,
		)
	}

	ft.Update(2, 3)
	data[2] += 3

	fmt.Println("\nПосле изменения data[2] с 7 на 10:")
	fmt.Println("Сумма [0, 2]:", ft.RangeSum(0, 2))
	fmt.Println("Обычная сумма [0, 2]:", sum(data, 0, 2))
}

func sum(data []int, left, right int) int {
	result := 0

	for i := left; i <= right; i++ {
		result += data[i]
	}

	return result
}
```

## File: experiments/task11.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
)

func Task11() {
	data := []int{4, 2, 7, 1, 8, 3, 6}

	st := rangequery.NewSegmentTree(data)

	queries := [][2]int{
		{0, 2},
		{1, 4},
		{2, 5},
		{0, 6},
		{3, 3},
	}

	fmt.Println("Проверка дерева отрезков:")

	for _, q := range queries {
		left, right := q[0], q[1]

		got := st.Query(left, right)
		expected := ordinarySum(data, left, right)

		fmt.Printf(
			"[%d, %d]: SegmentTree = %d, обычная сумма = %d, совпадение = %t\n",
			left, right, got, expected, got == expected,
		)
	}

	fmt.Println("\nИзменяем элемент с индексом 2: 7 -> 10")
	st.Update(2, 10)
	data[2] = 10

	left, right := 0, 2
	got := st.Query(left, right)
	expected := ordinarySum(data, left, right)

	fmt.Printf(
		"[%d, %d]: SegmentTree = %d, обычная сумма = %d, совпадение = %t\n",
		left, right, got, expected, got == expected,
	)
}

func ordinarySum(data []int, left, right int) int {
	sum := 0

	for i := left; i <= right; i++ {
		sum += data[i]
	}

	return sum
}
```

## File: experiments/task12.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
)

func Task12() {
	data := []int{4, 2, 7, 1, 8, 3, 6}
	st := rangequery.NewSegmentTreeStats(data)

	queries := [][2]int{
		{0, 2},
		{1, 4},
		{2, 5},
		{0, 6},
		{3, 3},
		{4, 4},
	}

	fmt.Println("Проверка суммы, минимума и максимума:")

	for _, q := range queries {
		left, right := q[0], q[1]

		got := st.Query(left, right)
		sum, minValue, maxValue := ordinaryStats(data, left, right)

		fmt.Printf(
			"[%d, %d]: сумма=%d, минимум=%d, максимум=%d | совпадение=%t\n",
			left, right,
			got.Sum, got.Min, got.Max,
			got.Sum == sum &&
				got.Min == minValue &&
				got.Max == maxValue,
		)
	}
}

func ordinaryStats(data []int, left, right int) (int, int, int) {
	sum := 0
	minValue := data[left]
	maxValue := data[left]

	for i := left; i <= right; i++ {
		sum += data[i]

		if data[i] < minValue {
			minValue = data[i]
		}

		if data[i] > maxValue {
			maxValue = data[i]
		}
	}

	return sum, minValue, maxValue
}
```

## File: experiments/task13.go
```go
package experiments

import (
	"fmt"
	"tree-range-lab/rangequery"
	"tree-range-lab/tree"
)

func Task13() {
	sensorIDs := []int{205, 101, 512, 310, 404}

	var root *tree.Node

	sensors := make(map[int][]int)

	for _, id := range sensorIDs {
		root = tree.Insert(root, id)

		measurements := make([]int, 1200)

		for i := range measurements {
			measurements[i] = (i*17+id*3)%101 - 20
		}

		sensors[id] = measurements
	}

	fmt.Println("=== Анализ датчиков ===")
	fmt.Println("\nИдентификаторы датчиков в отсортированном порядке:")

	tree.Inorder(root)
	fmt.Println()

	sensorID := 310

	fmt.Printf("\nПоиск датчика с ID %d:\n", sensorID)

	node, visited := tree.Search(root, sensorID)

	if node == nil {
		fmt.Println("Датчик не найден.")
		return
	}

	fmt.Printf("Датчик найден: ID = %d\n", node.Key)
	fmt.Printf("Посещено узлов дерева: %d\n", visited)

	data := sensors[sensorID]

	fmt.Printf("Количество измерений: %d\n", len(data))

	prefix := rangequery.BuildPrefix(data)
	fenwick := rangequery.NewFenwickTree(data)
	segment := rangequery.NewSegmentTree(data)
	segmentStats := rangequery.NewSegmentTreeStats(data)

	left, right := 100, 399

	fmt.Printf("\n=== Запрос [%d, %d] до обновления ===\n", left, right)

	naiveSum := ordinarySum(data, left, right)
	prefixSum := rangequery.RangeSumPrefix(prefix, left, right)
	fenwickSum := fenwick.RangeSum(left, right)
	segmentSum := segment.Query(left, right)

	stats := segmentStats.Query(left, right)

	fmt.Printf("Обычный перебор:       %d\n", naiveSum)
	fmt.Printf("Префиксные суммы:      %d\n", prefixSum)
	fmt.Printf("Дерево Фенвика:        %d\n", fenwickSum)
	fmt.Printf("Дерево отрезков:       %d\n", segmentSum)
	fmt.Printf("Минимум:               %d\n", stats.Min)
	fmt.Printf("Максимум:              %d\n", stats.Max)

	fmt.Printf(
		"Все суммы совпадают: %t\n",
		naiveSum == prefixSum &&
			naiveSum == fenwickSum &&
			naiveSum == segmentSum &&
			naiveSum == stats.Sum,
	)

	index := 250
	oldValue := data[index]
	newValue := oldValue + 50
	delta := newValue - oldValue

	fmt.Printf("\n=== Обновление измерения ===\n")
	fmt.Printf(
		"Датчик %d, индекс %d: %d -> %d\n",
		sensorID, index, oldValue, newValue,
	)

	data[index] = newValue

	prefix = rangequery.BuildPrefix(data)

	fenwick.Update(index, delta)

	segment.Update(index, newValue)
	segmentStats.Update(index, newValue)

	fmt.Printf("\n=== Запрос [%d, %d] после обновления ===\n", left, right)

	naiveSum = ordinarySum(data, left, right)
	prefixSum = rangequery.RangeSumPrefix(prefix, left, right)
	fenwickSum = fenwick.RangeSum(left, right)
	segmentSum = segment.Query(left, right)
	stats = segmentStats.Query(left, right)

	fmt.Printf("Обычный перебор:       %d\n", naiveSum)
	fmt.Printf("Префиксные суммы:      %d\n", prefixSum)
	fmt.Printf("Дерево Фенвика:        %d\n", fenwickSum)
	fmt.Printf("Дерево отрезков:       %d\n", segmentSum)
	fmt.Printf("Минимум:               %d\n", stats.Min)
	fmt.Printf("Максимум:              %d\n", stats.Max)

	fmt.Printf(
		"Все суммы совпадают: %t\n",
		naiveSum == prefixSum &&
			naiveSum == fenwickSum &&
			naiveSum == segmentSum &&
			naiveSum == stats.Sum,
	)

	left, right = 0, len(data)-1
	stats = segmentStats.Query(left, right)

	fmt.Printf("\n=== Весь массив [%d, %d] ===\n", left, right)
	fmt.Printf("Количество измерений: %d\n", len(data))
	fmt.Printf("Сумма:                 %d\n", stats.Sum)
	fmt.Printf("Минимум:               %d\n", stats.Min)
	fmt.Printf("Максимум:              %d\n", stats.Max)
}
```

## File: rangequery/fenwick.go
```go
package rangequery

type FenwickTree struct {
	tree []int
	size int
}

func NewFenwickTree(data []int) *FenwickTree {
	ft := &FenwickTree{
		tree: make([]int, len(data)+1),
		size: len(data),
	}

	for i, value := range data {
		ft.Update(i, value)
	}

	return ft
}

func (ft *FenwickTree) Update(index, delta int) {
	index++

	for index <= ft.size {
		ft.tree[index] += delta
		index += index & -index
	}
}

func (ft *FenwickTree) PrefixSum(index int) int {
	if index < 0 {
		return 0
	}

	index++

	sum := 0

	for index > 0 {
		sum += ft.tree[index]
		index -= index & -index
	}

	return sum
}

func (ft *FenwickTree) RangeSum(left, right int) int {
	return ft.PrefixSum(right) - ft.PrefixSum(left-1)
}
```

## File: rangequery/naive.go
```go
package rangequery

func RangeSumNaive(data []int, left, right int) int {
	sum := 0

	for i := left; i <= right; i++ {
		sum += data[i]
	}

	return sum
}
```

## File: rangequery/prefix.go
```go
package rangequery

func BuildPrefix(data []int) []int {
	prefix := make([]int, len(data)+1)

	for i, value := range data {
		prefix[i+1] = prefix[i] + value
	}

	return prefix
}

func RangeSumPrefix(prefix []int, left, right int) int {
	return prefix[right+1] - prefix[left]
}
```

## File: rangequery/segment_stats.go
```go
package rangequery

type SegmentNode struct {
	Sum int
	Min int
	Max int
}

type SegmentTreeStats struct {
	tree []SegmentNode
	size int
	data []int
}

func NewSegmentTreeStats(data []int) *SegmentTreeStats {
	st := &SegmentTreeStats{
		tree: make([]SegmentNode, 4*len(data)),
		size: len(data),
		data: append([]int(nil), data...),
	}

	if st.size > 0 {
		st.buildStats(1, 0, st.size-1)
	}

	return st
}

func mergeStats(a, b SegmentNode) SegmentNode {
	return SegmentNode{
		Sum: a.Sum + b.Sum,
		Min: min(a.Min, b.Min),
		Max: max(a.Max, b.Max),
	}
}

func (st *SegmentTreeStats) buildStats(node, left, right int) {
	if left == right {
		value := st.data[left]
		st.tree[node] = SegmentNode{
			Sum: value,
			Min: value,
			Max: value,
		}
		return
	}

	mid := (left + right) / 2

	st.buildStats(node*2, left, mid)
	st.buildStats(node*2+1, mid+1, right)

	st.tree[node] = mergeStats(
		st.tree[node*2],
		st.tree[node*2+1],
	)
}

func (st *SegmentTreeStats) Query(left, right int) SegmentNode {
	if left < 0 || right >= st.size || left > right {
		return SegmentNode{}
	}

	return st.queryStats(1, 0, st.size-1, left, right)
}

func (st *SegmentTreeStats) queryStats(
	node, segLeft, segRight, left, right int,
) SegmentNode {
	if left <= segLeft && segRight <= right {
		return st.tree[node]
	}

	if segRight < left || right < segLeft {
		return SegmentNode{
			Sum: 0,
			Min: int(^uint(0) >> 1),
			Max: -int(^uint(0)>>1) - 1,
		}
	}

	mid := (segLeft + segRight) / 2

	a := st.queryStats(node*2, segLeft, mid, left, right)
	b := st.queryStats(node*2+1, mid+1, segRight, left, right)

	return mergeStats(a, b)
}

func (st *SegmentTreeStats) Update(index, value int) {
	if index < 0 || index >= st.size {
		return
	}

	st.data[index] = value
	st.updateStats(1, 0, st.size-1, index, value)
}

func (st *SegmentTreeStats) updateStats(
	node, left, right, index, value int,
) {
	if left == right {
		st.tree[node] = SegmentNode{
			Sum: value,
			Min: value,
			Max: value,
		}
		return
	}

	mid := (left + right) / 2

	if index <= mid {
		st.updateStats(node*2, left, mid, index, value)
	} else {
		st.updateStats(node*2+1, mid+1, right, index, value)
	}

	st.tree[node] = mergeStats(
		st.tree[node*2],
		st.tree[node*2+1],
	)
}
```

## File: rangequery/segment.go
```go
package rangequery

type SegmentTree struct {
	tree []int
	size int
	data []int
}

func NewSegmentTree(data []int) *SegmentTree {
	st := &SegmentTree{
		tree: make([]int, 4*len(data)),
		size: len(data),
		data: append([]int(nil), data...),
	}

	if st.size > 0 {
		st.build(1, 0, st.size-1)
	}

	return st
}

func (st *SegmentTree) build(node, left, right int) {
	if left == right {
		st.tree[node] = st.data[left]
		return
	}

	mid := (left + right) / 2

	st.build(node*2, left, mid)
	st.build(node*2+1, mid+1, right)

	st.tree[node] = st.tree[node*2] + st.tree[node*2+1]
}

func (st *SegmentTree) Query(left, right int) int {
	if left < 0 || right >= st.size || left > right {
		return 0
	}

	return st.query(1, 0, st.size-1, left, right)
}

func (st *SegmentTree) query(node, segLeft, segRight, left, right int) int {
	if left <= segLeft && segRight <= right {
		return st.tree[node]
	}

	if segRight < left || right < segLeft {
		return 0
	}

	mid := (segLeft + segRight) / 2

	return st.query(node*2, segLeft, mid, left, right) +
		st.query(node*2+1, mid+1, segRight, left, right)
}

func (st *SegmentTree) Update(index, value int) {
	if index < 0 || index >= st.size {
		return
	}

	st.data[index] = value
	st.update(1, 0, st.size-1, index, value)
}

func (st *SegmentTree) update(node, left, right, index, value int) {
	if left == right {
		st.tree[node] = value
		return
	}

	mid := (left + right) / 2

	if index <= mid {
		st.update(node*2, left, mid, index, value)
	} else {
		st.update(node*2+1, mid+1, right, index, value)
	}

	st.tree[node] = st.tree[node*2] + st.tree[node*2+1]
}
```

## File: tree/avl.go
```go
package tree

func BalanceFactor(root *Node) int {
	if root == nil {
		return 0
	}

	return Height(root.Left) - Height(root.Right)
}

func RotateRight(root *Node) *Node {
	if root == nil || root.Left == nil {
		return root
	}

	pivot := root.Left
	root.Left = pivot.Right
	pivot.Right = root

	return pivot
}

func RotateLeft(root *Node) *Node {
	if root == nil || root.Right == nil {
		return root
	}

	pivot := root.Right
	root.Right = pivot.Left
	pivot.Left = root

	return pivot
}
```

## File: tree/bst.go
```go
package tree

import "fmt"

func Insert(root *Node, key int) *Node {
	if root == nil {
		return &Node{Key: key}
	}

	if key < root.Key {
		root.Left = Insert(root.Left, key)
	} else if key > root.Key {
		root.Right = Insert(root.Right, key)
	}

	return root
}

func Search(root *Node, key int) (*Node, int) {
	visited := 0

	for root != nil {
		visited++

		if key == root.Key {
			return root, visited
		}

		if key < root.Key {
			root = root.Left
		} else {
			root = root.Right
		}
	}

	return nil, visited
}

func Preorder(root *Node) {
	if root == nil {
		return
	}

	fmt.Print(root.Key, " ")
	Preorder(root.Left)
	Preorder(root.Right)
}

func Inorder(root *Node) {
	if root == nil {
		return
	}

	Inorder(root.Left)
	fmt.Print(root.Key, " ")
	Inorder(root.Right)
}

func Postorder(root *Node) {
	if root == nil {
		return
	}

	Postorder(root.Left)
	Postorder(root.Right)
	fmt.Print(root.Key, " ")
}

func Delete(root *Node, key int) *Node {
	if root == nil {
		return nil
	}

	if key < root.Key {
		root.Left = Delete(root.Left, key)
	} else if key > root.Key {
		root.Right = Delete(root.Right, key)
	} else {
		if root.Left == nil {
			return root.Right
		}
		if root.Right == nil {
			return root.Left
		}

		successor := root.Right
		for successor.Left != nil {
			successor = successor.Left
		}

		root.Key = successor.Key
		root.Right = Delete(root.Right, successor.Key)
	}

	return root
}

func Height(root *Node) int {
	if root == nil {
		return -1
	}

	leftHeight := Height(root.Left)
	rightHeight := Height(root.Right)

	if leftHeight > rightHeight {
		return leftHeight + 1
	}

	return rightHeight + 1
}
```

## File: tree/node.go
```go
package tree

type Node struct {
	Key   int
	Left  *Node
	Right *Node
}
```

## File: go.mod
```
module tree-range-lab

go 1.27.1
```

## File: main.go
```go
package main

import (
	"tree-range-lab/experiments"
)

func main() {
	experiments.Task01()
	// experiments.Task02()
	// experiments.Task03()
	// experiments.Task04()
	// experiments.Task05()
	// experiments.Task06()
	// experiments.Task07()
	// experiments.Task08()
	// experiments.Task09()
	// experiments.Task10()
	// experiments.Task11()
	// experiments.Task12()
	// experiments.Task13()
}
```
