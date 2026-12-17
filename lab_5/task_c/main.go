package main

import (
	"bufio"
	"os"
	"sort"
)

func elementHash(x int64) uint64 {
	z := uint64(x) + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func uniqueSorted(a []int64) []int64 {
	if len(a) == 0 {
		return a
	}
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
	w := 1
	for i := 1; i < len(a); i++ {
		if a[i] != a[w-1] {
			a[w] = a[i]
			w++
		}
	}
	return a[:w]
}

func setHashXOR(unique []int64) uint64 {
	var h uint64
	for _, x := range unique {
		h ^= elementHash(x)
	}
	return h
}

func setsEqual(a, b []int64) bool {
	a = uniqueSorted(a)
	b = uniqueSorted(b)
	if len(a) != len(b) {
		return false
	}
	if setHashXOR(a) != setHashXOR(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type fastScanner struct {
	r *bufio.Reader
}

func (s *fastScanner) nextInt64() (int64, bool) {
	var (
		sign int64 = 1
		x    int64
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
		x = x*10 + int64(b-'0')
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

	n64, ok := in.nextInt64()
	if !ok {
		return
	}
	n := int(n64)

	a := make([]int64, n)
	for i := 0; i < n; i++ {
		a[i], ok = in.nextInt64()
		if !ok {
			return
		}
	}
	b := make([]int64, n)
	for i := 0; i < n; i++ {
		b[i], ok = in.nextInt64()
		if !ok {
			return
		}
	}

	if setsEqual(a, b) {
		out.WriteString("YES\n")
	} else {
		out.WriteString("NO\n")
	}
}
