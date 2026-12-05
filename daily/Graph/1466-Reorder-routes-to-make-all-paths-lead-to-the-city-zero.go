package daily

func minReorder(n int, connections [][]int) int {
	adj := make([]map[int]int, n)
	for i := range adj {
		adj[i] = make(map[int]int)
	}
	for _, c := range connections {
		a, b := c[0], c[1]
		adj[a][b] = 1
		adj[b][a] = 0
	}

	count := 0
	var dfs func(node, parent int)
	dfs = func(node, parent int) {
		for neighbor, sign := range adj[node] {
			if neighbor != parent {
				count += sign
				dfs(neighbor, node)
			}
		}
	}
	dfs(0, -1)
	return count
}
