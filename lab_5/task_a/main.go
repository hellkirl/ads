package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
)

const golden = 0x9E3779B97F4A7C15

type OpenHashMap struct {
	keys  []int64
	vals  []int32
	used  []bool
	mask  int
	shift uint
	size  int
	live  int
}

func newOpenHashMap(expected int) *OpenHashMap {
	c, shift := 1, uint(64)
	for c < 2*expected+2 {
		c <<= 1
		shift--
	}
	return &OpenHashMap{
		keys:  make([]int64, c),
		vals:  make([]int32, c),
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

func (h *OpenHashMap) Inc(key int64, delta int32) {
	i := h.hash(key)
	for {
		if !h.used[i] {
			if delta <= 0 {
				return
			}
			h.used[i] = true
			h.keys[i] = key
			h.vals[i] = delta
			h.size++
			h.live++
			if h.size*2 > len(h.keys) {
				h.grow()
			}
			return
		}
		if h.keys[i] == key {
			old := h.vals[i]
			nv := old + delta
			if nv < 0 {
				nv = 0
			}
			h.vals[i] = nv
			if old > 0 && nv == 0 {
				h.live--
			} else if old == 0 && nv > 0 {
				h.live++
			}
			return
		}
		i = (i + 1) & h.mask
	}
}

func (h *OpenHashMap) grow() {
	oldK, oldV, oldU := h.keys, h.vals, h.used
	n := newOpenHashMap(len(oldK))
	for i := range oldK {
		if oldU[i] && oldV[i] > 0 {
			n.Inc(oldK[i], oldV[i])
		}
	}
	*h = *n
}

func (h *OpenHashMap) Distinct() int { return h.live }

type Point struct{ X, Y int64 }

func distinctAtMost(pts []Point, useX bool, limit int) bool {
	m := newOpenHashMap(len(pts))
	for _, p := range pts {
		if useX {
			m.Inc(p.X, 1)
		} else {
			m.Inc(p.Y, 1)
		}
	}
	return m.Distinct() <= limit
}

func oneAndTwo(points []Point, groupByY bool) bool {
	n := len(points)
	pts := append([]Point(nil), points...)
	g := func(p Point) int64 {
		if groupByY {
			return p.Y
		}
		return p.X
	}
	o := func(p Point) int64 {
		if groupByY {
			return p.X
		}
		return p.Y
	}
	sort.Slice(pts, func(i, j int) bool { return g(pts[i]) < g(pts[j]) })

	m := newOpenHashMap(n)
	for _, p := range pts {
		m.Inc(o(p), 1)
	}
	for i := 0; i < n; {
		j := i
		for j < n && g(pts[j]) == g(pts[i]) {
			j++
		}
		for k := i; k < j; k++ {
			m.Inc(o(pts[k]), -1)
		}
		ok := m.Distinct() <= 2
		for k := i; k < j; k++ {
			m.Inc(o(pts[k]), 1)
		}
		if ok {
			return true
		}
		i = j
	}
	return false
}

func canCover(pts []Point) bool {
	if len(pts) <= 3 {
		return true
	}
	return distinctAtMost(pts, true, 3) || distinctAtMost(pts, false, 3) ||
		oneAndTwo(pts, true) || oneAndTwo(pts, false)
}

func parseCoord(s string) int64 {
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		return v
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	if f == math.Trunc(f) && math.Abs(f) < 9e15 {
		return int64(f)
	}
	return int64(math.Float64bits(f))
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	sc.Split(bufio.ScanWords)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	next := func() (string, bool) {
		if sc.Scan() {
			return sc.Text(), true
		}
		return "", false
	}

	tok, ok := next()
	if !ok {
		fmt.Fprintln(w, "YES")
		return
	}
	n, _ := strconv.Atoi(tok)
	pts := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		a, ok1 := next()
		b, ok2 := next()
		if !ok1 || !ok2 {
			break
		}
		pts = append(pts, Point{parseCoord(a), parseCoord(b)})
	}

	if canCover(pts) {
		fmt.Fprintln(w, "YES")
	} else {
		fmt.Fprintln(w, "NO")
	}
}
