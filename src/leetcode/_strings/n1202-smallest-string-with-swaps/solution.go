package n1202_smallest_string_with_swaps

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)
	uf := NewUnionFind(n)
	for _, p := range pairs {
		u, v := p[0], p[1]
		uf.Union(u, v)
	}
	groups := make(map[int][]byte)
	for i := range n {
		g := uf.Find(i)
		groups[g] = append(groups[g], s[i])
	}
	res := make([]byte, n)
	for _, v := range groups {
		cntSort(v)
	}
	idx := make([]int, n)
	for i := range n {
		g := uf.Find(i)
		j := idx[g]
		res[i] = groups[g][j]
		idx[g]++
	}
	return string(res)
}

func cntSort(s []byte) {
	cnt := [26]int{}
	for _, c := range s {
		cnt[c-'a']++
	}
	i := 0
	for ch, c := range cnt {
		for ; c > 0; c-- {
			s[i] = byte(ch + 'a')
			i++
		}
	}
}

type UnionFind struct {
	p    []int
	size []int
}

func NewUnionFind(n int) *UnionFind {
	uf := &UnionFind{
		p:    make([]int, n),
		size: make([]int, n),
	}
	for i := range n {
		uf.p[i] = i
		uf.size[i] = 1
	}
	return uf
}

func (uf *UnionFind) Find(x int) int {
	for uf.p[x] != x {
		uf.p[x] = uf.p[uf.p[x]] // Path compression
		x = uf.p[x]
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
	uf.p[y] = x
	uf.size[x] += uf.size[y]
}
