package kll

import (
	"math"
	"math/rand"
	"sort"
)

type KLLSketch struct {
	k      int
	levels [][]float64
	rng    *rand.Rand
}

func New(k int, seed int64) *KLLSketch {
	if k < 8 {
		panic("KLLSketch: k must be at least 8")
	}

	return &KLLSketch{
		k:      k,
		levels: [][]float64{{}},
		rng:    rand.New(rand.NewSource(seed)),
	}
}

func (s *KLLSketch) Add(value float64) {
	s.levels[0] = append(s.levels[0], value)
	s.compact()
}

func (s *KLLSketch) capacity(level, highest int) int {
	capacity := int(math.Floor(
		float64(s.k) * math.Pow(2.0/3.0, float64(highest-level)),
	))

	if capacity < 8 {
		return 8
	}

	return capacity
}

func (s *KLLSketch) compact() {
	for {
		highest := len(s.levels) - 1
		compacted := false

		for level := 0; level <= highest; level++ {
			if len(s.levels[level]) > s.capacity(level, highest) {
				s.compactLevel(level)
				compacted = true
				break
			}
		}

		if !compacted {
			return
		}
	}
}

func (s *KLLSketch) compactLevel(level int) {
	values := s.levels[level]
	sort.Float64s(values)

	var retained []float64

	if len(values)%2 == 1 {
		if s.rng.Intn(2) == 0 {
			retained = append(retained, values[0])
			values = values[1:]
		} else {
			retained = append(retained, values[len(values)-1])
			values = values[:len(values)-1]
		}
	}

	s.levels[level] = retained

	offset := s.rng.Intn(2)

	promoted := make([]float64, 0, len(values)/2)

	for i := offset; i < len(values); i += 2 {
		promoted = append(promoted, values[i])
	}

	if level+1 == len(s.levels) {
		s.levels = append(s.levels, []float64{})
	}

	s.levels[level+1] = append(s.levels[level+1], promoted...)
}

func (s *KLLSketch) Quantile(q float64) float64 {
	if q < 0 || q > 1 {
		panic("KLLSketch: q must be between 0 and 1")
	}

	type weightedValue struct {
		value  float64
		weight uint64
	}

	var values []weightedValue
	var totalWeight uint64

	for level, items := range s.levels {
		weight := uint64(1) << level

		for _, value := range items {
			values = append(values, weightedValue{
				value:  value,
				weight: weight,
			})

			totalWeight += weight
		}
	}

	if totalWeight == 0 {
		return math.NaN()
	}

	sort.Slice(values, func(i, j int) bool {
		return values[i].value < values[j].value
	})

	target := uint64(math.Ceil(q * float64(totalWeight)))

	if target == 0 {
		target = 1
	}

	var cumulative uint64

	for _, item := range values {
		cumulative += item.weight

		if cumulative >= target {
			return item.value
		}
	}

	return values[len(values)-1].value
}

func (s *KLLSketch) StoredCount() int {
	count := 0

	for _, level := range s.levels {
		count += len(level)
	}

	return count
}

func (s *KLLSketch) Mass() uint64 {
	var mass uint64

	for level, items := range s.levels {
		weight := uint64(1) << level
		mass += uint64(len(items)) * weight
	}

	return mass
}
