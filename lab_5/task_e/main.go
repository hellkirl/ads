package main

import (
	"bufio"
	"os"
)

const golden = 0x9E3779B97F4A7C15

type OpenHashMap struct {
	keys  []int64
	vals  []int64
	used  []bool
	mask  int
	shift uint
	size  int
}

func newOpenHashMap(expected int) *OpenHashMap {
	c, shift := 1, uint(64)
	for c < 2*expected+2 {
		c <<= 1
		shift--
	}
	return &OpenHashMap{
		keys:  make([]int64, c),
		vals:  make([]int64, c),
		used:  make([]bool, c),
		mask:  c - 1,
		shift: shift,
	}
}

func (h *OpenHashMap) hash(key int64) int {
	if h.shift >= 64 {
		return 0
	}
	return int((uint64(key) * golden) >> h.shift)
}

func (h *OpenHashMap) place(key, val int64) {
	i := h.hash(key)
	for {
		if !h.used[i] {
			h.used[i] = true
			h.keys[i] = key
			h.vals[i] = val
			h.size++
			return
		}
		if h.keys[i] == key {
			h.vals[i] = val
			return
		}
		i = (i + 1) & h.mask
	}
}

func (h *OpenHashMap) getInc(key int64) int64 {
	i := h.hash(key)
	for {
		if !h.used[i] {
			h.used[i] = true
			h.keys[i] = key
			h.vals[i] = 1
			h.size++
			if h.size*2 > len(h.keys) {
				h.grow()
			}
			return 0
		}
		if h.keys[i] == key {
			old := h.vals[i]
			h.vals[i] = old + 1
			return old
		}
		i = (i + 1) & h.mask
	}
}

func (h *OpenHashMap) grow() {
	oldK, oldV, oldU := h.keys, h.vals, h.used
	n := newOpenHashMap(len(oldK))
	for i := range oldK {
		if oldU[i] {
			n.place(oldK[i], oldV[i])
		}
	}
	*h = *n
}

func countChairPairs(s []int) int64 {
	freq := newOpenHashMap(len(s))
	var ans int64
	for i, h := range s {
		ans += freq.getInc(int64(h) - int64(i))
	}
	return ans
}

type fastScanner struct {
	r *bufio.Reader
}

func (s *fastScanner) nextInt() (int, bool) {
	var (
		sign = 1
		x    int
		b    byte
		err  error
	)
	for {
		b, err = s.r.ReadByte()
		if err != nil {
			return 0, false
		}
		if b > ' ' {
			break
		}
	}
	if b == '-' {
		sign = -1
		b, err = s.r.ReadByte()
		if err != nil {
			return 0, false
		}
	}
	for b >= '0' && b <= '9' {
		x = x*10 + int(b-'0')
		b, err = s.r.ReadByte()
		if err != nil {
			return sign * x, true
		}
	}
	return sign * x, true
}

func main() {
	in := &fastScanner{r: bufio.NewReaderSize(os.Stdin, 1<<20)}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	n, ok := in.nextInt()
	if !ok {
		return
	}
	s := make([]int, n)
	for i := 0; i < n; i++ {
		s[i], ok = in.nextInt()
		if !ok {
			return
		}
	}

	ans := countChairPairs(s)
	if ans == 0 {
		out.WriteString("0\n")
		return
	}
	buf := make([]byte, 0, 32)
	x := ans
	for x > 0 {
		buf = append(buf, byte('0'+x%10))
		x /= 10
	}
	for i := len(buf) - 1; i >= 0; i-- {
		out.WriteByte(buf[i])
	}
	out.WriteByte('\n')
}
