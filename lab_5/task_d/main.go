package main

import (
	"bufio"
	"os"
)

type Student struct {
	ISU    int
	Points int
}

type Group struct {
	students map[int]int
	sum      int64
	count    int
	heap     []Student
}

func NewGroup() *Group {
	return &Group{students: make(map[int]int)}
}

func (g *Group) Add(isu, points int) {
	g.students[isu] = points
	g.sum += int64(points)
	g.count++
	g.pushMax(Student{ISU: isu, Points: points})
}

func (g *Group) Remove(isu int) {
	points := g.students[isu]
	delete(g.students, isu)
	g.sum -= int64(points)
	g.count--
}

func (g *Group) Average() int64 {
	if g.count == 0 {
		return 0
	}
	return g.sum / int64(g.count)
}

func (g *Group) Max() int {
	for len(g.heap) > 0 {
		top := g.heap[0]
		if pts, ok := g.students[top.ISU]; ok && pts == top.Points {
			return top.Points
		}
		g.popMax()
	}
	return 0
}

func (g *Group) pushMax(s Student) {
	g.heap = append(g.heap, s)
	i := len(g.heap) - 1
	for i > 0 {
		p := (i - 1) / 2
		if g.heap[p].Points >= g.heap[i].Points {
			break
		}
		g.heap[p], g.heap[i] = g.heap[i], g.heap[p]
		i = p
	}
}

func (g *Group) popMax() Student {
	n := len(g.heap)
	top := g.heap[0]
	g.heap[0] = g.heap[n-1]
	g.heap = g.heap[:n-1]
	n--
	i := 0
	for {
		l, r := 2*i+1, 2*i+2
		largest := i
		if l < n && g.heap[l].Points > g.heap[largest].Points {
			largest = l
		}
		if r < n && g.heap[r].Points > g.heap[largest].Points {
			largest = r
		}
		if largest == i {
			break
		}
		g.heap[i], g.heap[largest] = g.heap[largest], g.heap[i]
		i = largest
	}
	return top
}

type System struct {
	groups []*Group
}

func NewSystem(m int) *System {
	groups := make([]*Group, m+1)
	for i := 1; i <= m; i++ {
		groups[i] = NewGroup()
	}
	return &System{groups: groups}
}

type fastScanner struct {
	r *bufio.Reader
}

func (s *fastScanner) nextByte() (byte, bool) {
	b, err := s.r.ReadByte()
	if err != nil {
		return 0, false
	}
	return b, true
}

func (s *fastScanner) nextInt() (int, bool) {
	var (
		sign = 1
		x    int
		b    byte
		ok   bool
	)
	for {
		b, ok = s.nextByte()
		if !ok {
			return 0, false
		}
		if b > ' ' {
			break
		}
	}
	if b == '-' {
		sign = -1
		b, ok = s.nextByte()
		if !ok {
			return 0, false
		}
	}
	for b >= '0' && b <= '9' {
		x = x*10 + int(b-'0')
		b, ok = s.nextByte()
		if !ok {
			return sign * x, true
		}
	}
	return sign * x, true
}

func (s *fastScanner) nextOp() (byte, bool) {
	var b byte
	var ok bool
	for {
		b, ok = s.nextByte()
		if !ok {
			return 0, false
		}
		if b > ' ' {
			return b, true
		}
	}
}

func main() {
	in := &fastScanner{r: bufio.NewReaderSize(os.Stdin, 1<<20)}
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	m, ok := in.nextInt()
	if !ok {
		return
	}
	q, ok := in.nextInt()
	if !ok {
		return
	}

	sys := NewSystem(m)
	buf := make([]byte, 0, 32)

	writeInt := func(x int64) {
		buf = buf[:0]
		if x == 0 {
			out.WriteByte('0')
			out.WriteByte('\n')
			return
		}
		neg := x < 0
		if neg {
			x = -x
		}
		for x > 0 {
			buf = append(buf, byte('0'+x%10))
			x /= 10
		}
		if neg {
			out.WriteByte('-')
		}
		for i := len(buf) - 1; i >= 0; i-- {
			out.WriteByte(buf[i])
		}
		out.WriteByte('\n')
	}

	for i := 0; i < q; i++ {
		op, ok := in.nextOp()
		if !ok {
			return
		}
		switch op {
		case 'a':
			group, _ := in.nextInt()
			writeInt(sys.groups[group].Average())
		case 'm':
			group, _ := in.nextInt()
			writeInt(int64(sys.groups[group].Max()))
		case '+':
			group, _ := in.nextInt()
			isu, _ := in.nextInt()
			points, _ := in.nextInt()
			sys.groups[group].Add(isu, points)
		case '-':
			group, _ := in.nextInt()
			isu, _ := in.nextInt()
			sys.groups[group].Remove(isu)
		}
	}
}
