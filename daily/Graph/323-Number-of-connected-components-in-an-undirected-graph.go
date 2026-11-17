package daily

func countComponents(n int, edges [][]int) int {
	abj := make(map[int][]int)
	for _, e := range edges {
		a, b := e[0], e[1]
		abj[a] = append(abj[a], b)
		abj[b] = append(abj[b], a)
	}

	visited := make([]bool, n)
	var dfs func(node int)
	dfs = func(node int) {
		visited[node] = true
		for _, nb := range abj[node] {
			if !visited[nb] {
				dfs(nb)
			}
		}
	}
	count := 0
	for node := 0; node < n; node++ {
		if !visited[node] {
			dfs(node)
			count++
		}
	}
	return count
}
