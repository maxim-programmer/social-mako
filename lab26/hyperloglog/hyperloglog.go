package hyperloglog

import (
	"hash/fnv"
	"math"
	"math/bits"
)

type HyperLogLog struct {
	p         uint8
	m         uint64
	registers []uint8
}

func New(p uint8) *HyperLogLog {
	if p < 4 || p > 16 {
		panic("HyperLogLog: p must be between 4 and 16")
	}

	m := uint64(1) << p

	return &HyperLogLog{
		p:         p,
		m:         m,
		registers: make([]uint8, m),
	}
}

func hash64(key string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	return fmix64(h.Sum64())
}

func fmix64(k uint64) uint64 {
	k ^= k >> 33
	k *= 0xff51afd7ed558ccd

	k ^= k >> 33
	k *= 0xc4ceb9fe1a85ec53

	k ^= k >> 33

	return k
}

func (hll *HyperLogLog) Add(key string) {
	hash := hash64(key)

	index := hash >> (64 - hll.p)

	remaining := hash << hll.p

	rho := bits.LeadingZeros64(remaining) + 1

	maxRho := 64 - int(hll.p) + 1
	if rho > maxRho {
		rho = maxRho
	}

	if uint8(rho) > hll.registers[index] {
		hll.registers[index] = uint8(rho)
	}
}

func (hll *HyperLogLog) Count() float64 {
	var sum float64
	emptyRegisters := 0

	for _, register := range hll.registers {
		sum += math.Pow(2, -float64(register))

		if register == 0 {
			emptyRegisters++
		}
	}

	var alpha float64

	switch hll.m {
	case 16:
		alpha = 0.673
	case 32:
		alpha = 0.697
	case 64:
		alpha = 0.709
	default:
		alpha = 0.7213 / (1 + 1.079/float64(hll.m))
	}

	estimate := alpha * float64(hll.m) * float64(hll.m) / sum

	if estimate <= 2.5*float64(hll.m) && emptyRegisters > 0 {
		estimate = float64(hll.m) *
			math.Log(float64(hll.m)/float64(emptyRegisters))
	}

	return estimate
}
