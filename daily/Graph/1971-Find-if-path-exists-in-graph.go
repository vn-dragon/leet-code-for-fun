package daily

func validPath(n int, edges [][]int, source int, destination int) bool {
	abj := make(map[int][]int)
	for _, edge := range edges {
		a, b := edge[0], edge[1]
		abj[a] = append(abj[a], b)
		abj[b] = append(abj[b], a)
	}
	visited := make([]bool, n)
	var dfs func(node int) bool
	dfs = func(node int) bool {
		if node == destination {
			return true
		}
		visited[node] = true
		for _, nb := range abj[node] {
			if !visited[nb] && dfs(nb) {
				return true
			}
		}
		return false
	}
	return dfs(source)
}
