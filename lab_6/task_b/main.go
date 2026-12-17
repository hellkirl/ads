package main

import (
	"bufio"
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

func main() {
	in := &fastScanner{r: bufio.NewReaderSize(os.Stdin, 1<<20)}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	n, ok := in.nextInt()
	if !ok {
		return
	}
	m, _ := in.nextInt()
	k, _ := in.nextInt()

	if n == 0 {
		out.WriteString("NO\n")
		return
	}

	g := make([][]int, n+1)
	for i := 0; i < m; i++ {
		u, _ := in.nextInt()
		v, _ := in.nextInt()
		g[u] = append(g[u], v)
		g[v] = append(g[v], u)
	}

	dist := make([]int, n+1)
	for i := range dist {
		dist[i] = -1
	}

	queue := make([]int, 0, n)
	dist[1] = 0
	queue = append(queue, 1)

	for head := 0; head < len(queue); head++ {
		u := queue[head]
		du := dist[u]
		if du == k {
			continue
		}
		for _, v := range g[u] {
			if dist[v] != -1 {
				continue
			}
			dist[v] = du + 1
			queue = append(queue, v)
		}
	}

	found := false
	for v := 1; v <= n; v++ {
		if dist[v] == k {
			found = true
			out.WriteString(strconv.Itoa(v))
			out.WriteByte('\n')
		}
	}
	if !found {
		out.WriteString("NO\n")
	}
}
