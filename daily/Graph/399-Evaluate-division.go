package daily

func calcEquation(equations [][]string, values []float64, queries [][]string) []float64 {
	graph := make(map[string]map[string]float64)

	for index := 0; index < len(values); index++ {
		a, b := equations[index][0], equations[index][1]
		value := values[index]

		if graph[a] == nil {
			graph[a] = make(map[string]float64)
		}
		if graph[b] == nil {
			graph[b] = make(map[string]float64)
		}
		graph[a][b] = value
		graph[b][a] = 1.0 / value
	}

	var dfs func(start, destination string, visited map[string]bool) float64
	dfs = func(start, destination string, visited map[string]bool) float64 {
		if _, ok := graph[start]; !ok {
			return -1.0
		}
		if _, ok := graph[destination]; !ok {
			return -1.0
		}
		if start == destination {
			return 1.0
		}
		visited[start] = true
		for neighbor := range graph[start] {
			if !visited[neighbor] {
				weight := graph[start][neighbor]
				sub := dfs(neighbor, destination, visited)
				if sub != -1.0 {
					return weight * sub
				}
			}
		}
		return -1.0
	}

	res := []float64{}
	for i := 0; i < len(queries); i++ {
		visited := make(map[string]bool)
		start, destination := queries[i][0], queries[i][1]
		res = append(res, dfs(start, destination, visited))
	}
	return res
}
