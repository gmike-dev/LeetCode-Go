package KahnSort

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

	sortedItems := topologicalSortKahn(itemGraph)
	sortedGroups := topologicalSortKahn(groupGraph)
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

func topologicalSortKahn(graph [][]int) []int {
	n := len(graph)
	inDegree := make([]int, n)

	for _, neighbors := range graph {
		for _, next := range neighbors {
			inDegree[next]++
		}
	}

	queue := make([]int, 0, n)
	head := 0
	for i := range n {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	result := make([]int, 0, n)
	for head < len(queue) {
		curr := queue[head]
		head++
		result = append(result, curr)

		for _, next := range graph[curr] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}

	if len(result) != n {
		return nil
	}

	return result
}
