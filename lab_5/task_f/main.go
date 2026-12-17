package main

import (
	"bufio"
	"fmt"
	"os"
)

const MaxKick = 500

type Slot struct {
	key  string
	mask uint8
	used bool
}

type CuckooMap struct {
	t1, t2 []Slot
	cap    int
	size   int
	seed1  uint64
	seed2  uint64
	rng    uint64
}

func nextPow2(x int) int {
	if x < 8 {
		return 8
	}
	p := 1
	for p < x {
		p <<= 1
	}
	return p
}

func NewCuckooMap(expected int) *CuckooMap {
	cap := nextPow2(expected * 2)
	return &CuckooMap{
		t1:    make([]Slot, cap),
		t2:    make([]Slot, cap),
		cap:   cap,
		seed1: 0x9e3779b97f4a7c15,
		seed2: 0xbf58476d1ce4e5b9,
		rng:   0x123456789abcdef,
	}
}

func hash(s string, seed uint64) uint64 {
	h := seed
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 0x100000001b3
	}
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return h
}

func (m *CuckooMap) pos1(key string) int {
	return int(hash(key, m.seed1) & uint64(m.cap-1))
}

func (m *CuckooMap) pos2(key string) int {
	return int(hash(key, m.seed2) & uint64(m.cap-1))
}

func (m *CuckooMap) Lookup(key string) (mask uint8, table int, idx int, ok bool) {
	i1 := m.pos1(key)
	if m.t1[i1].used && m.t1[i1].key == key {
		return m.t1[i1].mask, 1, i1, true
	}
	i2 := m.pos2(key)
	if m.t2[i2].used && m.t2[i2].key == key {
		return m.t2[i2].mask, 2, i2, true
	}
	return 0, 0, 0, false
}

func (m *CuckooMap) InsertOr(key string, studentMask uint8) {
	if mask, table, idx, ok := m.Lookup(key); ok {
		newMask := mask | studentMask
		if table == 1 {
			m.t1[idx].mask = newMask
		} else {
			m.t2[idx].mask = newMask
		}
		return
	}
	for {
		if m.kickInsert(key, studentMask) {
			return
		}
		m.rehashGrow()
	}
}

func (m *CuckooMap) kickInsert(key string, mask uint8) bool {
	curKey, curMask := key, mask
	table := 0
	for kick := 0; kick < MaxKick; kick++ {
		if table == 0 {
			i := m.pos1(curKey)
			if !m.t1[i].used {
				m.t1[i] = Slot{key: curKey, mask: curMask, used: true}
				m.size++
				return true
			}
			m.t1[i].key, curKey = curKey, m.t1[i].key
			m.t1[i].mask, curMask = curMask, m.t1[i].mask
			table = 1
		} else {
			i := m.pos2(curKey)
			if !m.t2[i].used {
				m.t2[i] = Slot{key: curKey, mask: curMask, used: true}
				m.size++
				return true
			}
			m.t2[i].key, curKey = curKey, m.t2[i].key
			m.t2[i].mask, curMask = curMask, m.t2[i].mask
			table = 0
		}
	}
	return false
}

func (m *CuckooMap) nextSeed() uint64 {
	m.rng ^= m.rng << 13
	m.rng ^= m.rng >> 7
	m.rng ^= m.rng << 17
	if m.rng == 0 {
		m.rng = 0xdeadbeefcafebabe
	}
	return m.rng
}

func (m *CuckooMap) collect() []Slot {
	out := make([]Slot, 0, m.size)
	for i := range m.t1 {
		if m.t1[i].used {
			out = append(out, m.t1[i])
		}
	}
	for i := range m.t2 {
		if m.t2[i].used {
			out = append(out, m.t2[i])
		}
	}
	return out
}

func (m *CuckooMap) rehashGrow() {
	items := m.collect()
	for {
		m.cap <<= 1
		m.seed1 = m.nextSeed()
		m.seed2 = m.nextSeed()
		m.t1 = make([]Slot, m.cap)
		m.t2 = make([]Slot, m.cap)
		m.size = 0
		ok := true
		for _, s := range items {
			if !m.kickInsert(s.key, s.mask) {
				ok = false
				break
			}
		}
		if ok {
			return
		}
	}
}

func (m *CuckooMap) ForEach(fn func(key string, mask uint8)) {
	for i := range m.t1 {
		if m.t1[i].used {
			fn(m.t1[i].key, m.t1[i].mask)
		}
	}
	for i := range m.t2 {
		if m.t2[i].used {
			fn(m.t2[i].key, m.t2[i].mask)
		}
	}
}

func scoreFromMask(mask uint8, scores []int) {
	bits := 0
	for i := 0; i < 3; i++ {
		if mask&(1<<i) != 0 {
			bits++
		}
	}
	switch bits {
	case 1:
		for i := 0; i < 3; i++ {
			if mask&(1<<i) != 0 {
				scores[i] += 3
			}
		}
	case 2:
		for i := 0; i < 3; i++ {
			if mask&(1<<i) != 0 {
				scores[i]++
			}
		}
	}
}

func solve(in *bufio.Reader, n int) []int {
	cm := NewCuckooMap(3 * n)
	for student := 0; student < 3; student++ {
		for i := 0; i < n; i++ {
			var name string
			fmt.Fscan(in, &name)
			cm.InsertOr(name, 1<<student)
		}
	}
	scores := []int{0, 0, 0}
	cm.ForEach(func(_ string, mask uint8) {
		scoreFromMask(mask, scores)
	})
	return scores
}

func main() {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	var n int
	if _, err := fmt.Fscan(in, &n); err != nil {
		return
	}

	scores := solve(in, n)
	fmt.Fprintf(out, "%d %d %d\n", scores[0], scores[1], scores[2])
}
