package n2097_valid_arrangement_of_pairs

import "slices"

func validArrangement(pairs [][]int) [][]int {
	g := make(map[int][]int)
	inDegree := make(map[int]int)
	outDegree := make(map[int]int)
	for _, p := range pairs {
		u, v := p[0], p[1]
		outDegree[u]++
		inDegree[v]++
		g[u] = append(g[u], v)
	}
	start := pairs[0][0]
	for u, out := range outDegree {
		if out == inDegree[u]+1 {
			start = u
			break
		}
	}

	var eulerianPath []int
	var dfs func(int)
	dfs = func(u int) {
		for len(g[u]) > 0 {
			next := g[u]
			v := next[0]
			g[u] = next[1:]
			dfs(v)
		}
		eulerianPath = append(eulerianPath, u)
	}

	dfs(start)
	slices.Reverse(eulerianPath)

	var res [][]int
	for i := range pairs {
		res = append(res, []int{eulerianPath[i], eulerianPath[i+1]})
	}
	return res
}
