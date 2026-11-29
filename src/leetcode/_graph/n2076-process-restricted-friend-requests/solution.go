package n2076_process_restricted_friend_requests

func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
	deny := make([][]bool, n)
	for i := range n {
		deny[i] = make([]bool, n)
	}
	for _, r := range restrictions {
		u, v := r[0], r[1]
		deny[u][v] = true
		deny[v][u] = true
	}
	uf := NewUnionFind(n)
	m := len(requests)
	res := make([]bool, m)
	for i, r := range requests {
		u, v := r[0], r[1]
		u = uf.Find(u)
		v = uf.Find(v)
		if u == v {
			res[i] = true
			continue
		}
		if deny[u][v] || deny[v][u] {
			continue
		}
		if uf.Union(u, v) != u {
			u, v = v, u
		}
		for j := range n {
			deny[u][j] = deny[u][j] || deny[v][j]
			deny[j][u] = deny[u][j]
		}
		res[i] = true
	}
	return res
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
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) int {
	x = uf.Find(x)
	y = uf.Find(y)
	if x != y {
		if uf.size[x] < uf.size[y] {
			x, y = y, x
		}
		uf.parent[y] = x
		uf.size[x] += uf.size[y]
	}
	return x
}
