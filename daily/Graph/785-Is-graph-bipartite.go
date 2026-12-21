package daily

func isBipartite(graph [][]int) bool {
	n := len(graph)
	colors := make([]int, n)
	for i := range colors {
		colors[i] = -1
	}

	var dfs func(curNode int) bool
	dfs = func(curNode int) bool {
		for _, neighbor := range graph[curNode] {
			if colors[curNode] == colors[neighbor] {
				return false
			} else if colors[neighbor] == -1 {
				colors[neighbor] = 1 - colors[curNode]
				if !dfs(neighbor) {
					return false
				}
			}
		}
		return true
	}

	for start := 0; start < n; start++ {
		if colors[start] == -1 {
			colors[start] = 0
			if !dfs(start) {
				return false
			}
		}
	}
	return true
}
