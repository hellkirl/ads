package main

import (
	"bufio"
	"os"
)

var in = bufio.NewReaderSize(os.Stdin, 1<<20)

func next() int {
	b, err := in.ReadByte()
	for err == nil && b <= ' ' {
		b, err = in.ReadByte()
	}
	sign, x := 1, 0
	if b == '-' {
		sign = -1
		b, err = in.ReadByte()
	}
	for err == nil && b >= '0' && b <= '9' {
		x = x*10 + int(b-'0')
		b, err = in.ReadByte()
	}
	return sign * x
}

type edge struct{ to, w int }

func scc(g [][]edge) [][]int {
	n := len(g)
	num := make([]int, n)
	low := make([]int, n)
	on := make([]bool, n)
	var st []int
	var comps [][]int
	timer := 0

	var dfs func(int)
	dfs = func(v int) {
		timer++
		num[v], low[v] = timer, timer
		st = append(st, v)
		on[v] = true
		for _, e := range g[v] {
			u := e.to
			if num[u] == 0 {
				dfs(u)
				if low[u] < low[v] {
					low[v] = low[u]
				}
			} else if on[u] && num[u] < low[v] {
				low[v] = num[u]
			}
		}
		if low[v] == num[v] {
			c := make([]int, 0)
			for {
				u := st[len(st)-1]
				st = st[:len(st)-1]
				on[u] = false
				c = append(c, u)
				if u == v {
					break
				}
			}
			comps = append(comps, c)
		}
	}

	for v := 0; v < n; v++ {
		if num[v] == 0 {
			dfs(v)
		}
	}
	return comps
}

func hasNegCycle(verts []int, g [][]edge, compOf []int, cid int, dist []int64) bool {
	for _, v := range verts {
		dist[v] = 0
	}
	sz := len(verts)
	for iter := 0; iter < sz; iter++ {
		upd := false
		for _, v := range verts {
			dv := dist[v]
			for _, e := range g[v] {
				if compOf[e.to] != cid {
					continue
				}
				nd := dv + int64(e.w)
				if nd < dist[e.to] {
					dist[e.to] = nd
					upd = true
				}
			}
		}
		if !upd {
			return false
		}
		if iter == sz-1 {
			return true
		}
	}
	return false
}

func safe(g [][]edge, k int) bool {
	n := len(g)
	if k >= n {
		return true
	}
	comps := scc(g)
	compOf := make([]int, n)
	for i, c := range comps {
		for _, v := range c {
			compOf[v] = i
		}
	}
	dist := make([]int64, n)
	for cid, c := range comps {
		if len(c) <= k {
			continue
		}
		negEdge := false
		for _, v := range c {
			for _, e := range g[v] {
				if e.w < 0 && compOf[e.to] == cid {
					negEdge = true
					break
				}
			}
			if negEdge {
				break
			}
		}
		if !negEdge {
			continue
		}
		if hasNegCycle(c, g, compOf, cid, dist) {
			return false
		}
	}
	return true
}

func main() {
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	t, k := next(), next()
	yes := []byte("YES\n")
	no := []byte("NO\n")
	for ; t > 0; t-- {
		n, m := next(), next()
		g := make([][]edge, n)
		for i := 0; i < m; i++ {
			u, v, h := next()-1, next()-1, next()
			g[u] = append(g[u], edge{v, h})
		}
		if safe(g, k) {
			out.Write(yes)
		} else {
			out.Write(no)
		}
	}
}
