package main

import (
	"bufio"
	"container/heap"
	"os"
	"strconv"
)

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

type edge struct {
	to, w int
}

type item struct {
	v int
	d int64
}

type minHeap []item

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].d < h[j].d }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	in := &fastScanner{r: bufio.NewReaderSize(os.Stdin, 1<<20)}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	n, ok := in.nextInt()
	if !ok {
		return
	}
	m, _ := in.nextInt()

	g := make([][]edge, n+1)
	for i := 0; i < m; i++ {
		a, _ := in.nextInt()
		b, _ := in.nextInt()
		t, _ := in.nextInt()
		g[a] = append(g[a], edge{to: b, w: t})
	}

	const inf = int64(1 << 60)
	dist := make([]int64, n+1)
	for i := range dist {
		dist[i] = inf
	}
	dist[1] = 0

	h := &minHeap{{v: 1, d: 0}}
	heap.Init(h)

	for h.Len() > 0 {
		cur := heap.Pop(h).(item)
		u, d := cur.v, cur.d
		if d != dist[u] {
			continue
		}
		if u == n {
			break
		}
		for _, e := range g[u] {
			nd := d + int64(e.w)
			if nd < dist[e.to] {
				dist[e.to] = nd
				heap.Push(h, item{v: e.to, d: nd})
			}
		}
	}

	if dist[n] == inf {
		out.WriteString("-1\n")
		return
	}
	out.WriteString(strconv.FormatInt(dist[n], 10))
	out.WriteByte('\n')
}
