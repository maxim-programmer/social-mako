package hashtable

import "fmt"

type Entry struct {
	Key   string
	Value interface{}
}

type HashTable struct {
	buckets [][]Entry
	size    int
	count   int
}


func NewHashTable(size int) *HashTable {
	return &HashTable{
		buckets: make([][]Entry, size),
		size:    size,
		count:   0,
	}
}

func (h *HashTable) hash(key string) int {
	var sum uint64 = 0
	for _, ch := range key {
		sum = sum*31 + uint64(ch)
	}
	return int(sum % uint64(h.size))
}


func (h *HashTable) Set(key string, value interface{}) {
	idx := h.hash(key)
	bucket := h.buckets[idx]

	for i, entry := range bucket {
		if entry.Key == key {
			h.buckets[idx][i].Value = value
			return
		}
	}

	h.buckets[idx] = append(h.buckets[idx], Entry{Key: key, Value: value})
	h.count++
}

func (h *HashTable) Get(key string) (interface{}, bool) {
	idx := h.hash(key)
	bucket := h.buckets[idx]

	for _, entry := range bucket {
		if entry.Key == key {
			return entry.Value, true
		}
	}
	return nil, false
}

func (h *HashTable) Remove(key string) bool {
	idx := h.hash(key)
	bucket := h.buckets[idx]

	for i, entry := range bucket {
		if entry.Key == key {

			h.buckets[idx] = append(bucket[:i], bucket[i+1:]...)
			h.count--
			return true
		}
	}
	return false
}

func (h *HashTable) PrintBuckets() {
	for i, bucket := range h.buckets {
		if len(bucket) == 0 {
			fmt.Printf("Корзина %d: (пусто)\n", i)
			continue
		}
		fmt.Printf("Корзина %d (%d элементов): ", i, len(bucket))
		for _, e := range bucket {
			fmt.Printf("[%s: %v] ", e.Key, e.Value)
		}
		fmt.Println()
	}
}

func (h *HashTable) LoadFactor() float64 {
	return float64(h.count) / float64(h.size)
}

func (h *HashTable) CollisionCount() int {
	collisions := 0
	for _, bucket := range h.buckets {
		if len(bucket) > 1 {
			collisions += len(bucket) - 1
		}
	}
	return collisions
}

func (h *HashTable) MaxChainLength() int {
	maxLen := 0
	for _, bucket := range h.buckets {
		if len(bucket) > maxLen {
			maxLen = len(bucket)
		}
	}
	return maxLen
}

func (h *HashTable) Count() int {
	return h.count
}

func (h *HashTable) Size() int {
	return h.size
}
