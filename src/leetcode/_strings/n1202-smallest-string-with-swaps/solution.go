package n1202_smallest_string_with_swaps

import (
	"slices"
)

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)
	uf := NewUnionFind(n)
	for _, p := range pairs {
		u, v := p[0], p[1]
		uf.Union(u, v)
	}
	groups := make(map[int][]int)
	for i := range n {
		g := uf.Find(i)
		groups[g] = append(groups[g], i)
	}
	res := make([]byte, n)
	for _, v := range groups {
		slices.SortFunc(v, func(i, j int) int {
			return int(s[i]) - int(s[j])
		})
	}
	idx := make(map[int]int)
	for i := range n {
		g := uf.Find(i)
		j := idx[g]
		res[i] = s[groups[g][j]]
		idx[g]++
	}
	return string(res)
}

type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(n int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, n),
		size:   make([]int, n),
	}
	for i := range n {
		uf.parent[i] = i
		uf.size[i] = 1
	}
	return uf
}

func (uf *UnionFind) Find(x int) int {
	for uf.parent[x] != x {
		uf.parent[x] = uf.parent[uf.parent[x]] // Path compression
		x = uf.parent[x]
	}
	return x
}

func (uf *UnionFind) Union(x, y int) {
	x = uf.Find(x)
	y = uf.Find(y)
	if x == y {
		return
	}
	if uf.size[x] < uf.size[y] {
		x, y = y, x
	}
	uf.parent[y] = x
	uf.size[x] += uf.size[y]
}

func (uf *UnionFind) Connected(x, y int) bool {
	p1 := uf.Find(x)
	p2 := uf.Find(y)
	return p1 == p2
}
