package main

// Python の random.Random の写し（CPython の _randommodule.c と Lib/random.py に合わせる）。
// 同じ種から、random()・getrandbits()・randrange()・randint()・choice()・choices() が同じ列を出す。

import (
	"crypto/sha512"
	"math/big"
)

const (
	mtN       = 624
	mtM       = 397
	matrixA   = 0x9908b0df
	upperMask = 0x80000000
	lowerMask = 0x7fffffff
)

type PyRandom struct {
	mt  [mtN]uint32
	idx int
}

func (r *PyRandom) initGenrand(s uint32) {
	r.mt[0] = s
	for i := 1; i < mtN; i++ {
		r.mt[i] = 1812433253*(r.mt[i-1]^(r.mt[i-1]>>30)) + uint32(i)
	}
	r.idx = mtN
}

func (r *PyRandom) initByArray(key []uint32) {
	r.initGenrand(19650218)
	i, j := 1, 0
	k := mtN
	if len(key) > k {
		k = len(key)
	}
	for ; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= mtN {
			r.mt[0] = r.mt[mtN-1]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k = mtN - 1; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= mtN {
			r.mt[0] = r.mt[mtN-1]
			i = 1
		}
	}
	r.mt[0] = 0x80000000
}

func (r *PyRandom) genrand() uint32 {
	if r.idx >= mtN {
		var kk int
		for kk = 0; kk < mtN-mtM; kk++ {
			y := (r.mt[kk] & upperMask) | (r.mt[kk+1] & lowerMask)
			r.mt[kk] = r.mt[kk+mtM] ^ (y >> 1) ^ mag01(y)
		}
		for ; kk < mtN-1; kk++ {
			y := (r.mt[kk] & upperMask) | (r.mt[kk+1] & lowerMask)
			r.mt[kk] = r.mt[kk+(mtM-mtN)] ^ (y >> 1) ^ mag01(y)
		}
		y := (r.mt[mtN-1] & upperMask) | (r.mt[0] & lowerMask)
		r.mt[mtN-1] = r.mt[mtM-1] ^ (y >> 1) ^ mag01(y)
		r.idx = 0
	}
	y := r.mt[r.idx]
	r.idx++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

func mag01(y uint32) uint32 {
	if y&1 != 0 {
		return matrixA
	}
	return 0
}

// seedBig は整数の種（絶対値を 32 ビットずつ下から key にする）。
func (r *PyRandom) seedBig(n *big.Int) {
	a := new(big.Int).Abs(n)
	if a.Sign() == 0 {
		r.initByArray([]uint32{0})
		return
	}
	words := (a.BitLen()-1)/32 + 1
	key := make([]uint32, words)
	m := new(big.Int).Set(a)
	mask := big.NewInt(0xffffffff)
	for i := 0; i < words; i++ {
		key[i] = uint32(new(big.Int).And(m, mask).Uint64())
		m.Rsh(m, 32)
	}
	r.initByArray(key)
}

// NewPyRandomInt は random.Random(n)（n は int）。
func NewPyRandomInt(n int64) *PyRandom {
	r := &PyRandom{}
	if n >= 0 && n <= 0xffffffff {
		if n == 0 {
			r.initByArray([]uint32{0})
		} else {
			r.initByArray([]uint32{uint32(n)})
		}
		return r
	}
	r.seedBig(big.NewInt(n))
	return r
}

// NewPyRandomV は random.Random(n)（n は Python の int。int64 に収まらなくてもよい）。
func NewPyRandomV(v V) *PyRandom {
	if n, ok := v.(int64); ok {
		return NewPyRandomInt(n)
	}
	r := &PyRandom{}
	r.seedBig(toBig(v))
	return r
}

// NewPyRandomStr は random.Random(s)（s は str。version 2: s の UTF-8 に sha512 を足した大きな整数）。
func NewPyRandomStr(s string) *PyRandom {
	b := []byte(s)
	h := sha512.Sum512(b)
	all := append(append([]byte(nil), b...), h[:]...)
	r := &PyRandom{}
	r.seedBig(new(big.Int).SetBytes(all))
	return r
}

// Random は random()。[0, 1) の 53 ビットの小数。
func (r *PyRandom) Random() float64 {
	a := r.genrand() >> 5
	b := r.genrand() >> 6
	return float64(float64(float64(a)*67108864.0)+float64(b)) * (1.0 / 9007199254740992.0)
}

// getrandbits は k ≤ 32 のときだけ使う（この版の呼び出しでは足りる）。
func (r *PyRandom) getrandbits(k int) uint32 {
	if k == 0 {
		return 0
	}
	return r.genrand() >> uint(32-k)
}

func bitLen(n int) int {
	k := 0
	for n > 0 {
		k++
		n >>= 1
	}
	return k
}

// randbelow は _randbelow_with_getrandbits(n)（0 < n < 2**32）。
func (r *PyRandom) randbelow(n int) int {
	k := bitLen(n)
	x := r.getrandbits(k)
	for int(x) >= n {
		x = r.getrandbits(k)
	}
	return int(x)
}

// Randrange は randrange(start, stop)。
func (r *PyRandom) Randrange(start, stop int) int {
	w := stop - start
	if w <= 0 {
		raise("ValueError", "empty range in randrange()")
	}
	return start + r.randbelow(w)
}

// Randint は randint(a, b)。
func (r *PyRandom) Randint(a, b int) int { return r.Randrange(a, b+1) }

// ChoiceIdx は choice(seq) が選ぶ添字。
func (r *PyRandom) ChoiceIdx(n int) int {
	if n == 0 {
		raise("IndexError", "Cannot choose from an empty sequence")
	}
	return r.randbelow(n)
}

// ChoicesIdx は choices(pop, weights=w)[0] が選ぶ添字（重みは整数）。
func (r *PyRandom) ChoicesIdx(weights []int) int {
	cum := make([]int, len(weights))
	s := 0
	for i, w := range weights {
		s += w
		cum[i] = s
	}
	total := float64(cum[len(cum)-1])
	x := float64(r.Random() * total)
	// bisect_right(cum, x, 0, hi=n-1)
	lo, hi := 0, len(cum)-1
	for lo < hi {
		mid := (lo + hi) / 2
		if x < float64(cum[mid]) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}
