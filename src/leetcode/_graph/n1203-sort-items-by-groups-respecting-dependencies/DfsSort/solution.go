package DfsSort

import "slices"

func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	itemGraph := make([][]int, n)
	groupCount := m
	for i := range n {
		if group[i] == -1 {
			group[i] = groupCount
			groupCount++
		}
	}

	groupGraph := make([][]int, groupCount)
	for i := range n {
		for _, before := range beforeItems[i] {
			itemGraph[before] = append(itemGraph[before], i)
			if group[before] != group[i] {
				groupGraph[group[before]] = append(groupGraph[group[before]], group[i])
			}
		}
	}

	sortedItems := newTopologicalSorter(itemGraph).sort()
	sortedGroups := newTopologicalSorter(groupGraph).sort()
	if sortedItems == nil || sortedGroups == nil {
		return []int{}
	}

	sortedItemsInGroup := make([][]int, groupCount)
	for _, item := range sortedItems {
		g := group[item]
		sortedItemsInGroup[g] = append(sortedItemsInGroup[g], item)
	}

	result := make([]int, 0, n)
	for _, g := range sortedGroups {
		result = append(result, sortedItemsInGroup[g]...)
	}
	return result
}

type topologicalSorter struct {
	graph   [][]int
	visited []int
	result  []int
}

func newTopologicalSorter(graph [][]int) *topologicalSorter {
	return &topologicalSorter{
		graph: graph,
	}
}

func (ts *topologicalSorter) sort() []int {
	n := len(ts.graph)
	ts.result = make([]int, 0, n)
	ts.visited = make([]int, n)
	for i := range n {
		if ts.visited[i] == 0 && !ts.dfs(i) {
			return nil
		}
	}
	slices.Reverse(ts.result)
	return ts.result
}

func (ts *topologicalSorter) dfs(from int) bool {
	ts.visited[from] = 1
	for _, next := range ts.graph[from] {
		if ts.visited[next] == 1 || (ts.visited[next] == 0 && !ts.dfs(next)) {
			return false
		}
	}
	ts.result = append(ts.result, from)
	ts.visited[from] = 2
	return true
}
