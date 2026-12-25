package countsketch

import (
	"encoding/binary"
	"hash/fnv"
	"sort"
)

type CountSketch struct {
	width uint64
	depth uint64
	seed  uint64
	table [][]int64
}

func New(width, depth, seed uint64) *CountSketch {
	if width == 0 {
		panic("CountSketch: width must be greater than zero")
	}

	if depth == 0 {
		panic("CountSketch: depth must be greater than zero")
	}

	table := make([][]int64, depth)

	for i := range table {
		table[i] = make([]int64, width)
	}

	return &CountSketch{
		width: width,
		depth: depth,
		seed:  seed,
		table: table,
	}
}

func (cs *CountSketch) hash(key string, row uint64, domain byte) uint64 {
	h := fnv.New64a()

	var buffer [8]byte

	binary.LittleEndian.PutUint64(buffer[:], cs.seed)
	h.Write(buffer[:])

	binary.LittleEndian.PutUint64(buffer[:], row)
	h.Write(buffer[:])

	h.Write([]byte{domain})
	h.Write([]byte(key))

	return h.Sum64()
}

func (cs *CountSketch) bucket(key string, row uint64) uint64 {
	return cs.hash(key, row, 0) % cs.width
}

func (cs *CountSketch) sign(key string, row uint64) int64 {
	if cs.hash(key, row, 1)&1 == 0 {
		return 1
	}

	return -1
}

func (cs *CountSketch) Add(key string, delta int64) {
	for row := uint64(0); row < cs.depth; row++ {
		bucket := cs.bucket(key, row)
		sign := cs.sign(key, row)

		cs.table[row][bucket] += sign * delta
	}
}

func (cs *CountSketch) Estimate(key string) int64 {
	estimates := make([]int64, cs.depth)

	for row := uint64(0); row < cs.depth; row++ {
		bucket := cs.bucket(key, row)
		sign := cs.sign(key, row)

		estimates[row] = sign * cs.table[row][bucket]
	}

	sort.Slice(estimates, func(i, j int) bool {
		return estimates[i] < estimates[j]
	})

	middle := len(estimates) / 2

	if len(estimates)%2 == 1 {
		return estimates[middle]
	}

	return (estimates[middle-1] + estimates[middle]) / 2
}
