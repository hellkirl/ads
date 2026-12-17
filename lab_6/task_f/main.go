package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
)

type edge struct{ a, b, c int }

var parent [101]int

func find(x int) int {
	for parent[x] != x {
		parent[x] = parent[parent[x]]
		x = parent[x]
	}
	return x
}

func kruskal(n int, e []edge, skip int) (int, []int) {
	for i := 1; i <= n; i++ {
		parent[i] = i
	}
	sum := 0
	var used []int
	for i, x := range e {
		if i == skip {
			continue
		}
		a, b := find(x.a), find(x.b)
		if a != b {
			parent[a] = b
			sum += x.c
			used = append(used, i)
		}
	}
	return sum, used
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var n, m int
	fmt.Fscan(in, &n, &m)
	e := make([]edge, m)
	for i := range e {
		fmt.Fscan(in, &e[i].a, &e[i].b, &e[i].c)
	}
	sort.Slice(e, func(i, j int) bool { return e[i].c < e[j].c })

	s1, tree := kruskal(n, e, -1)
	s2 := 1 << 30
	for _, skip := range tree {
		sum, used := kruskal(n, e, skip)
		if len(used) == n-1 && sum < s2 {
			s2 = sum
		}
	}
	fmt.Println(s1, s2)
}
