package main

import (
	"container/heap"
	"fast_data_access/competition"
	"fast_data_access/hashtable"
	myheap "fast_data_access/heap"
	"fmt"
	"hash/fnv"
	"math/rand"
	"sort"
	"time"
)

func linearSearch(numbers []int, target int) int {
	for i, v := range numbers {
		if v == target {
			return i
		}
	}
	return -1
}

func measureLinearSearch(numbers []int, target int, runs int) time.Duration {
	total := time.Duration(0)
	for i := 0; i < runs; i++ {
		start := time.Now()
		linearSearch(numbers, target)
		total += time.Since(start)
	}
	return total / time.Duration(runs)
}

type Record struct {
	ID    int
	Value string
}

func searchInList(records []Record, id int) (Record, bool) {
	for _, r := range records {
		if r.ID == id {
			return r, true
		}
	}
	return Record{}, false
}

func searchInMap(m map[int]string, id int) (string, bool) {
	value, found := m[id]
	return value, found
}

func hashKey(key string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(key))
	return h.Sum64()
}

func bucketIndex(key string, tableSize int) int {
	h := hashKey(key)
	return int(h % uint64(tableSize))
}

func topKBySort(numbers []int, k int) []int {
	sorted := make([]int, len(numbers))
	copy(sorted, numbers)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] > sorted[j]
	})

	if k > len(sorted) {
		k = len(sorted)
	}
	return sorted[:k]
}

func demoTopKFullSort() {
	fmt.Println()
	fmt.Println("Top-K с полной сортировкой")

	const size = 100000
	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = rand.Intn(1000000)
	}

	fmt.Printf("\nСформирован список из %d случайных чисел\n", size)

	kValues := []int{10, 100, 1000}

	for _, k := range kValues {
		start := time.Now()
		topK := topKBySort(numbers, k)
		elapsed := time.Since(start)

		fmt.Printf("\n--- K = %d ---\n", k)
		fmt.Printf("Время выполнения (полная сортировка): %v\n", elapsed)

		previewCount := k
		if previewCount > 10 {
			previewCount = 10
		}
		fmt.Printf("Первые %d значений из top-%d: %v\n", previewCount, k, topK[:previewCount])
		fmt.Printf("Наименьшее значение среди top-%d: %d\n", k, topK[k-1])
	}
}

type IntMinHeap []int

func (h IntMinHeap) Len() int            { return len(h) }
func (h IntMinHeap) Less(i, j int) bool  { return h[i] < h[j] }
func (h IntMinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *IntMinHeap) Push(x interface{}) { *h = append(*h, x.(int)) }
func (h *IntMinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	val := old[n-1]
	*h = old[:n-1]
	return val
}

func topKHeap(data []int, k int) []int {
	h := &IntMinHeap{}
	heap.Init(h)

	for _, v := range data {
		if h.Len() < k {
			heap.Push(h, v)
		} else if v > (*h)[0] {

			heap.Pop(h)
			heap.Push(h, v)
		}
	}

	result := make([]int, h.Len())
	copy(result, *h)
	sort.Sort(sort.Reverse(sort.IntSlice(result)))
	return result
}

func demoTopKHeap() {
	fmt.Println()
	fmt.Println("Задание 12: Top-K с помощью кучи")

	sizes := []int{100000, 1000000}
	kValues := []int{10, 100, 1000}

	for _, n := range sizes {
		numbers := make([]int, n)
		for i := 0; i < n; i++ {
			numbers[i] = rand.Intn(10000000)
		}

		fmt.Printf("\n=== n = %d ===\n", n)

		for _, k := range kValues {

			startHeap := time.Now()
			topHeap := topKHeap(numbers, k)
			elapsedHeap := time.Since(startHeap)

			startSort := time.Now()
			topSort := topKBySort(numbers, k)
			elapsedSort := time.Since(startSort)

			same := equalSlices(topHeap, topSort)

			fmt.Printf("\n--- K = %d ---\n", k)
			fmt.Printf("Куча:            %v (совпадает с сортировкой: %v)\n", elapsedHeap, same)
			fmt.Printf("Полная сортировка: %v\n", elapsedSort)
			fmt.Printf("Куча быстрее в %.2f раз\n", float64(elapsedSort)/float64(elapsedHeap))
		}
	}
}

func equalSlices(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func demoCompetitionSystem() {
	fmt.Println()
	fmt.Println("Задание 13: Система обработки результатов соревнования")

	cs := competition.NewCompetitionSystem()

	fmt.Println("\n--- Добавление участников ---")
	participantsData := []struct {
		id    int
		name  string
		score int
	}{
		{1, "Алиса", 87},
		{2, "Борис", 92},
		{3, "Виктор", 65},
		{4, "Галина", 78},
		{5, "Дмитрий", 95},
		{6, "Елена", 55},
		{7, "Жанна", 88},
		{8, "Захар", 71},
	}
	for _, p := range participantsData {
		cs.AddOrUpdateParticipant(p.id, p.name, p.score)
	}

	fmt.Println("\n--- Обновление результата существующего участника ---")
	cs.AddOrUpdateParticipant(3, "Виктор", 99) 

	fmt.Println("\n--- Поиск участника по id ---")
	if p, found := cs.GetParticipant(5); found {
		fmt.Printf("Найден: id=%d, имя=%s, результат=%d\n", p.ID, p.Name, p.Score)
	}

	fmt.Println("\n--- Постановка результатов в очередь проверки ---")
	cs.AddToReviewQueue(5, 1) 
	cs.AddToReviewQueue(2, 3)
	cs.AddToReviewQueue(3, 1) 
	cs.AddToReviewQueue(7, 2)

	fmt.Println("\n--- Обработка очереди проверки (по срочности) ---")
	for {
		task, ok := cs.ProcessNextReview()
		if !ok {
			break
		}
		_ = task
	}

	fmt.Println("\n--- Top-3 участника по результату ---")
	top3 := cs.TopKByScore(3)
	for i, p := range top3 {
		fmt.Printf("%d. %s (id=%d) — %d баллов\n", i+1, p.Name, p.ID, p.Score)
	}
}

func main() {
	const size = 100000

	numbers := make([]int, size)
	for i := 0; i < size; i++ {
		numbers[i] = i
	}

	indexStart := 0
	indexMiddle := size / 2
	indexEnd := size - 1

	start := time.Now()
	valStart := numbers[indexStart]
	elapsedStart := time.Since(start)

	start = time.Now()
	valMiddle := numbers[indexMiddle]
	elapsedMiddle := time.Since(start)

	start = time.Now()
	valEnd := numbers[indexEnd]
	elapsedEnd := time.Since(start)

	fmt.Println("Получение элементов по индексу:")
	fmt.Printf("Начало [%d] = %d, время: %v\n", indexStart, valStart, elapsedStart)
	fmt.Printf("Середина [%d] = %d, время: %v\n", indexMiddle, valMiddle, elapsedMiddle)
	fmt.Printf("Конец [%d] = %d, время: %v\n", indexEnd, valEnd, elapsedEnd)
	fmt.Println()

	targetStart := valStart
	targetMiddle := valMiddle
	targetEnd := valEnd
	targetMissing := -1

	searchCases := []struct {
		name   string
		target int
	}{
		{"Начало", targetStart},
		{"Середина", targetMiddle},
		{"Конец", targetEnd},
		{"Отсутствует", targetMissing},
	}

	fmt.Println("Поиск элементов:")
	for _, c := range searchCases {
		avg := measureLinearSearch(numbers, c.target, 100)
		index := linearSearch(numbers, c.target)
		fmt.Printf("%s элемент %d найден с индексом %d среднее время %v\n", c.name, c.target, index, avg)
	}
	fmt.Println("")

	const recordCount = 10000

	records := make([]Record, recordCount)
	dataMap := make(map[int]string, recordCount)

	for i := 0; i < recordCount; i++ {
		value := fmt.Sprintf("value_%d", i)
		records[i] = Record{ID: i, Value: value}
		dataMap[i] = value
	}

	idCases := []struct {
		name string
		id   int
	}{
		{"Начало", 0},
		{"Середина", recordCount / 2},
		{"Конец", recordCount - 1},
		{"Отсутствует", -1},
	}

	fmt.Println("Одиночный поиск")
	for _, c := range idCases {
		rec, foundList := searchInList(records, c.id)
		val, foundMap := searchInMap(dataMap, c.id)
		fmt.Printf("%s id[%d] список найдено - %v %s словарь найдено - %v %s\n", c.name, c.id, foundList, rec.Value, foundMap, val)
	}
	fmt.Println()

	const requestCount = 10000

	startList := time.Now()
	for i := 0; i < requestCount; i++ {
		id := i % recordCount
		searchInList(records, id)
	}
	elapsedList := time.Since(startList)

	startMap := time.Now()
	for i := 0; i < requestCount; i++ {
		id := i % recordCount
		searchInMap(dataMap, id)
	}
	elapsedMap := time.Since(startMap)

	fmt.Println("Сравнение времени (", requestCount, "запросов подряд):")
	fmt.Printf("Поиск по списку - %v (в среднем %v на запрос)\n", elapsedList, elapsedList/requestCount)
	fmt.Printf("Поиск по словарю - %v (в среднем %v на запрос)\n", elapsedMap, elapsedMap/requestCount)
	fmt.Printf("Словарь быстрее примерно в %.1f раз\n\n", float64(elapsedList)/float64(elapsedMap))

	intKeys := []int{1, 42, 100, 12345}
	stringKeys := []string{"apple", "banana", "hello", "world"}

	fmt.Println("Хеши целых чисел")
	for _, k := range intKeys {
		key := fmt.Sprintf("%d", k)
		fmt.Printf("hash(%d) = %d\n", k, hashKey(key))
	}

	fmt.Println("Хеши строк")
	for _, s := range stringKeys {
		fmt.Printf("hash(%q) = %d\n", s, hashKey(s))
	}

	fmt.Println("Вычисление для одинаковых ключей")
	repeatKey := "hello"
	for i := 0; i < 3; i++ {
		fmt.Printf("Попытка %d: hash(%q) = %d\n", i+1, repeatKey, hashKey(repeatKey))
	}

	repeatInt := 42
	for i := 0; i < 3; i++ {
		key := fmt.Sprintf("%d", repeatInt)
		fmt.Printf("Попытка %d: hash(%d) = %d\n", i+1, repeatInt, hashKey(key))
	}

	const tableSize = 10

	keys := []string{}
	for i := 1; i <= 15; i++ {
		keys = append(keys, fmt.Sprintf("%d", i*7))
	}

	words := []string{
		"apple", "banana", "cherry", "date", "elderberry",
		"fig", "grape", "honeydew", "kiwi", "lemon",
		"mango", "nectarine", "orange", "papaya", "quince",
	}
	keys = append(keys, words...)

	fmt.Printf("Индексы корзин для table_size = %d (%d ключей)\n", tableSize, len(keys))

	buckets := make(map[int][]string)

	for _, k := range keys {
		idx := bucketIndex(k, tableSize)
		buckets[idx] = append(buckets[idx], k)
		fmt.Printf("key=%-12s -> bucket=%d\n", k, idx)
	}

	fmt.Println("Ключи в одной корзине")
	for bucket := 0; bucket < tableSize; bucket++ {
		if len(buckets[bucket]) > 1 {
			fmt.Printf("Корзина %d: %v (коллизия! %d ключей)\n", bucket, buckets[bucket], len(buckets[bucket]))
		} else if len(buckets[bucket]) == 1 {
			fmt.Printf("Корзина %d: %v\n", bucket, buckets[bucket])
		} else {
			fmt.Printf("Корзина %d: (пусто)\n", bucket)
		}
	}

	fmt.Println()

	ht := hashtable.NewHashTable(5)

	pairs := map[string]interface{}{
		"apple":  1,
		"banana": 2,
		"cherry": 3,
		"date":   4,
		"fig":    5,
		"grape":  6,
		"kiwi":   7,
	}

	fmt.Println("\nДобавление пар")
	for k, v := range pairs {
		ht.Set(k, v)
		fmt.Printf("Set(%q, %v)\n", k, v)
	}

	fmt.Println("\nСодержимое корзин (демонстрация коллизий)")
	ht.PrintBuckets()

	fmt.Println("\nПолучение значений")
	testKeys := []string{"apple", "kiwi", "missing_key"}
	for _, k := range testKeys {
		val, found := ht.Get(k)
		if found {
			fmt.Printf("Get(%q) = %v\n", k, val)
		} else {
			fmt.Printf("Get(%q) = не найдено\n", k)
		}
	}

	fmt.Println("\nОбновление существующего ключа")
	ht.Set("apple", 100)
	val, _ := ht.Get("apple")
	fmt.Printf("После Set(\"apple\", 100): Get(\"apple\") = %v\n", val)

	fmt.Println("\nУдаление ключа")
	removed := ht.Remove("banana")
	fmt.Printf("Remove(\"banana\") успешно: %v\n", removed)
	_, found := ht.Get("banana")
	fmt.Printf("Get(\"banana\") после удаления: найдено=%v\n", found)

	fmt.Println("\nИтоговое состояние корзин")
	ht.PrintBuckets()

	fmt.Println()

	tableSizes := []int{10, 100, 1000}
	const keysToInsert = 500

	for _, size := range tableSizes {
		ht := hashtable.NewHashTable(size)

		for i := 0; i < keysToInsert; i++ {
			key := fmt.Sprintf("key_%d", rand.Intn(1000000))
			ht.Set(key, i)
		}

		loadFactor := ht.LoadFactor()
		collisions := ht.CollisionCount()
		maxChain := ht.MaxChainLength()

		fmt.Printf("\n--- Таблица с %d корзинами ---\n", size)
		fmt.Printf("Добавлено элементов (n):      %d\n", ht.Count())
		fmt.Printf("Количество корзин (m):        %d\n", ht.Size())
		fmt.Printf("Коэффициент заполнения (n/m): %.3f\n", loadFactor)
		fmt.Printf("Количество коллизий:          %d\n", collisions)
		fmt.Printf("Максимальная длина цепочки:   %d\n", maxChain)
	}

	fmt.Println()
	// 7

	data := []int{2, 5, 7, 9, 11, 10, 15}
	h := myheap.NewMinHeap(data)

	fmt.Printf("\nМассив: %v\n\n", data)
	h.Describe()

	fmt.Println()

	// 8
	hh := myheap.NewEmptyMinHeap()
	values := []int{10, 4, 7, 1, 9, 3}

	for _, v := range values {
		hh.Push(v)
		fmt.Printf("\nPush(%d) -> data = %v\n", v, hh.Data())
		fmt.Printf("Минимум (корень) = %d\n", hh.Data()[0])
		fmt.Printf("Свойство min-heap соблюдено: %v\n", hh.IsValidMinHeap())
	}

	fmt.Println()
	// 9
	hhh := myheap.NewEmptyMinHeap()
	values1 := []int{10, 4, 7, 1, 9, 3}
	for _, v := range values1 {
		hhh.Push(v)
	}
	fmt.Printf("\nИсходная куча (data): %v\n", hhh.Data())

	fmt.Println("\n--- Последовательное извлечение элементов ---")
	var extracted []int
	for !hhh.IsEmpty() {
		min, _ := hhh.Pop()
		extracted = append(extracted, min)
		fmt.Printf("Pop() -> %d, оставшийся data = %v\n", min, hhh.Data())
	}

	fmt.Printf("\nПорядок извлечения: %v\n", extracted)

	// 10

	fmt.Println()

	pq := myheap.NewPriorityQueue()

	tasks := []struct {
		priority    int
		description string
	}{
		{3, "Написать отчёт"},
		{1, "Устранить критический баг"},
		{5, "Обновить документацию"},
		{2, "Провести код-ревью"},
		{4, "Ответить на письма"},
		{1, "Развернуть хотфикс на проде"},
		{2, "Настроить CI/CD"},
		{3, "Спланировать спринт"},
	}

	fmt.Println("\n--- Добавление задач ---")
	for i, t := range tasks {
		pq.AddTask(t.priority, t.description, i)
		fmt.Printf("Добавлена задача: приоритет=%d, описание=%q\n", t.priority, t.description)
	}

	fmt.Println("\n--- Порядок обработки задач (по приоритету) ---")
	for pq.Len() > 0 {
		task := pq.PopTask()
		fmt.Printf("Приоритет=%d | %s\n", task.Priority, task.Description)
	}

	fmt.Println()
	// 11
	demoTopKFullSort()

	fmt.Println()
	// 12
	demoTopKHeap()

	// 13
	demoCompetitionSystem()
}
