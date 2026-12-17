package main

import (
	"bufio"
	"os"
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

func main() {
	in := &fastScanner{r: bufio.NewReaderSize(os.Stdin, 1<<20)}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	n, ok := in.nextInt()
	if !ok {
		return
	}
	m, _ := in.nextInt()
	q, _ := in.nextInt()

	g := make([][]int, n+1)
	gr := make([][]int, n+1)
	for i := 0; i < m; i++ {
		u, _ := in.nextInt()
		v, _ := in.nextInt()
		g[u] = append(g[u], v)
		gr[v] = append(gr[v], u)
	}

	visited := make([]bool, n+1)
	order := make([]int, 0, n)
	stack := make([]int, 0, n)
	it := make([]int, n+1)

	for start := 1; start <= n; start++ {
		if visited[start] {
			continue
		}
		stack = append(stack[:0], start)
		visited[start] = true
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			if it[u] < len(g[u]) {
				v := g[u][it[u]]
				it[u]++
				if !visited[v] {
					visited[v] = true
					stack = append(stack, v)
				}
				continue
			}
			stack = stack[:len(stack)-1]
			order = append(order, u)
		}
	}

	comp := make([]int, n+1)
	for i := range visited {
		visited[i] = false
		it[i] = 0
	}
	cid := 0
	for i := n - 1; i >= 0; i-- {
		start := order[i]
		if visited[start] {
			continue
		}
		cid++
		stack = append(stack[:0], start)
		visited[start] = true
		comp[start] = cid
		for len(stack) > 0 {
			u := stack[len(stack)-1]
			if it[u] < len(gr[u]) {
				v := gr[u][it[u]]
				it[u]++
				if !visited[v] {
					visited[v] = true
					comp[v] = cid
					stack = append(stack, v)
				}
				continue
			}
			stack = stack[:len(stack)-1]
		}
	}

	yes := []byte("YES\n")
	no := []byte("NO\n")
	for i := 0; i < q; i++ {
		a, _ := in.nextInt()
		b, _ := in.nextInt()
		if comp[a] == comp[b] {
			out.Write(yes)
		} else {
			out.Write(no)
		}
	}
}
