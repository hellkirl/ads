package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"math/bits"
	"os"
)

type u128 struct{ hi, lo uint64 }

func add(a, b u128) u128 {
	lo, c := bits.Add64(a.lo, b.lo, 0)
	hi, _ := bits.Add64(a.hi, b.hi, c)
	return u128{hi, lo}
}

func less(a, b u128) bool {
	return a.hi < b.hi || (a.hi == b.hi && a.lo < b.lo)
}

var in = bufio.NewReader(os.Stdin)

func next() u128 {
	b, err := in.ReadByte()
	for err == nil && b <= ' ' {
		b, err = in.ReadByte()
	}
	var x u128
	for err == nil && b >= '0' && b <= '9' {
		hi, lo := bits.Mul64(x.lo, 10)
		x = add(u128{x.hi*10 + hi, lo}, u128{0, uint64(b - '0')})
		b, err = in.ReadByte()
	}
	return x
}

type edge struct {
	to int
	w  u128
}

type item struct {
	v int
	d u128
}

type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return less(h[i].d, h[j].d) }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
func main() {
	n := int(next().lo)
	m := int(next().lo)

	inf := u128{^uint64(0), ^uint64(0)}
	d := make([][]u128, n)
	for i := range d {
		d[i] = make([]u128, n)
		for j := range d[i] {
			if i != j {
				d[i][j] = inf
			}
		}
	}
	for i := 0; i < m; i++ {
		x := int(next().lo) - 1
		y := int(next().lo) - 1
		l := next()
		if less(l, d[x][y]) {
			d[x][y] = l
			d[y][x] = l
		}
	}

	g := make([][]edge, n)
	count := 0
	for i := range d {
		for j, w := range d[i] {
			if i != j && w != inf {
				g[i] = append(g[i], edge{j, w})
				count++
			}
		}
	}

	if count <= 4000 {
		h := &minHeap{}
		for s := 0; s < n; s++ {
			dist := d[s]
			for i := range dist {
				dist[i] = inf
			}
			dist[s] = u128{}
			heap.Push(h, item{s, u128{}})
			for h.Len() > 0 {
				cur := heap.Pop(h).(item)
				if cur.d != dist[cur.v] {
					continue
				}
				for _, e := range g[cur.v] {
					if nd := add(cur.d, e.w); less(nd, dist[e.to]) {
						dist[e.to] = nd
						heap.Push(h, item{e.to, nd})
					}
				}
			}
		}
	} else {
		for k := 0; k < n; k++ {
			dk := d[k]
			for i := 0; i < n; i++ {
				di := d[i]
				a := di[k]
				if a == inf {
					continue
				}
				for j, b := range dk {
					if b == inf {
						continue
					}
					if nd := add(a, b); less(nd, di[j]) {
						di[j] = nd
					}
				}
			}
		}
	}

	best, bestSum := 0, inf
	for v := 0; v < n; v++ {
		var sum u128
		for _, x := range d[v] {
			sum = add(sum, x)
		}
		if less(sum, bestSum) {
			best, bestSum = v, sum
		}
	}
	fmt.Println(best + 1)
}
