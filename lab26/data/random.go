package data

import "math/bits"

const (
	mtSize = 624
	mtM    = 397
)

type random struct {
	state [mtSize]uint32
	index int
}

func newRandom(seed uint32) *random {
	r := &random{}
	r.initGenRand(seed)

	key := []uint32{seed}

	i, j := 1, 0
	k := mtSize
	if len(key) > k {
		k = len(key)
	}

	for ; k > 0; k-- {
		prev := r.state[i-1]
		r.state[i] = (r.state[i] ^ ((prev ^ (prev >> 30)) * 1664525)) + key[j] + uint32(j)

		i++
		j++

		if i >= mtSize {
			r.state[0] = r.state[mtSize-1]
			i = 1
		}

		if j >= len(key) {
			j = 0
		}
	}

	for k = mtSize - 1; k > 0; k-- {
		prev := r.state[i-1]
		r.state[i] = (r.state[i] ^ ((prev ^ (prev >> 30)) * 1566083941)) - uint32(i)

		i++

		if i >= mtSize {
			r.state[0] = r.state[mtSize-1]
			i = 1
		}
	}

	r.state[0] = 0x80000000
	r.index = mtSize

	return r
}

func (r *random) initGenRand(seed uint32) {
	r.state[0] = seed

	for i := 1; i < mtSize; i++ {
		prev := r.state[i-1]
		r.state[i] = 1812433253*(prev^(prev>>30)) + uint32(i)
	}

	r.index = mtSize
}

func (r *random) nextUint32() uint32 {
	if r.index >= mtSize {
		r.twist()
	}

	y := r.state[r.index]
	r.index++

	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18

	return y
}

func (r *random) twist() {
	for i := 0; i < mtSize; i++ {
		y := (r.state[i] & 0x80000000) |
			(r.state[(i+1)%mtSize] & 0x7fffffff)

		r.state[i] = r.state[(i+mtM)%mtSize] ^ (y >> 1)

		if y&1 != 0 {
			r.state[i] ^= 0x9908b0df
		}
	}

	r.index = 0
}

func (r *random) random() float64 {
	a := uint64(r.nextUint32() >> 5)
	b := uint64(r.nextUint32() >> 6)

	return float64((a<<26)+b) / 9007199254740992.0
}

func (r *random) getrandbits(k uint32) uint32 {
	if k == 0 {
		return 0
	}

	return r.nextUint32() >> (32 - k)
}

func (r *random) randBelow(n uint32) uint32 {
	k := uint32(bits.Len32(n))

	for {
		value := r.getrandbits(k)
		if value < n {
			return value
		}
	}
}

func (r *random) randrange(n uint32) uint32 {
	return r.randBelow(n)
}

func (r *random) randint(a, b int) int {
	return a + int(r.randBelow(uint32(b-a+1)))
}

func (r *random) choice(values []string) string {
	return values[r.randrange(uint32(len(values)))]
}
