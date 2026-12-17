package main

import (
	"bufio"
	"fmt"
	"os"
)

func mix(x int) uint64 {
	z := uint64(uint32(x)) + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

func windowHashes(arr []int, L int) []uint64 {
	n := len(arr)
	if L <= 0 || L > n {
		return nil
	}
	out := make([]uint64, 0, n-L+1)
	var h uint64
	for i := range L {
		h += mix(arr[i])
	}
	out = append(out, h)
	for start := 0; start+L < n; start++ {
		h -= mix(arr[start])
		h += mix(arr[start+L])
		out = append(out, h)
	}
	return out
}

func maxAnagramSubarray(A, B []int) int {
	n, m := len(A), len(B)
	maxL := n
	if m < maxL {
		maxL = m
	}

	for L := maxL; L >= 1; L-- {
		set := make(map[uint64]struct{}, n-L+1)
		for _, h := range windowHashes(A, L) {
			set[h] = struct{}{}
		}
		for _, h := range windowHashes(B, L) {
			if _, ok := set[h]; ok {
				return L
			}
		}
	}
	return 0
}

func readInts(in *bufio.Reader, n int) ([]int, error) {
	a := make([]int, n)
	for i := 0; i < n; i++ {
		if _, err := fmt.Fscan(in, &a[i]); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func main() {
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}
	A, err := readInts(in, n)
	if err != nil {
		return
	}

	var m int
	if _, err := fmt.Fscan(in, &m); err != nil {
		return
	}
	B, err := readInts(in, m)
	if err != nil {
		return
	}

	fmt.Fprintln(out, maxAnagramSubarray(A, B))
}
