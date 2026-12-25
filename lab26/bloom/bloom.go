package bloom

import (
	"hash/fnv"
)

type BloomFilter struct {
	m    uint64
	k    uint64
	bits []byte
}

func New(m, k uint64) *BloomFilter {
	if m == 0 {
		panic("Bloom Filter: m must be greater than zero")
	}

	if k == 0 {
		panic("Bloom Filter: k must be greater than zero")
	}

	size := (m + 7) / 8

	return &BloomFilter{
		m:    m,
		k:    k,
		bits: make([]byte, size),
	}
}

func hash64(text string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(text))

	return h.Sum64()
}

func (bf *BloomFilter) positions(key string) []uint64 {
	h1 := hash64("bloom:h1:" + key)
	h2 := hash64("bloom:h2:"+key) | 1

	positions := make([]uint64, bf.k)

	for i := uint64(0); i < bf.k; i++ {
		positions[i] = (h1 + i*h2) % bf.m
	}

	return positions
}

func (bf *BloomFilter) Add(key string) {
	for _, position := range bf.positions(key) {
		byteIndex := position / 8
		bitIndex := position % 8

		bf.bits[byteIndex] |= 1 << bitIndex
	}
}

func (bf *BloomFilter) Contains(key string) bool {
	for _, position := range bf.positions(key) {
		byteIndex := position / 8
		bitIndex := position % 8

		if bf.bits[byteIndex]&(1<<bitIndex) == 0 {
			return false
		}
	}

	return true
}

func (bf *BloomFilter) SizeBytes() int {
	return len(bf.bits)
}
