class Solution:
    def calcEquation(self, equations: List[List[str]], values: List[float], queries: List[List[str]]) -> List[float]:
        graph = defaultdict(dict)
        for index in range(len(values)):
            a, b = equations[index][0], equations[index][1]
            value = values[index]
            graph[a][b] = value
            graph[b][a] = 1.0 / value
        
        def dfs(start, destination, visited):
            if start not in graph or destination not in graph:
                return -1.0
            if start == destination:
                return 1
            visited.add(start)
            for neighbor in graph[start]:
                if neighbor not in visited:
                    weight = graph[start][neighbor]
                    sub = dfs(neighbor, destination, visited)
                    if sub != -1.0:
                        return weight * sub
            return -1.0
        res = []
        for i in range(len(queries)):
            visited = set()
            start, destination = queries[i][0], queries[i][1]
            val = dfs(start, destination, visited)
            res.append(val)
        return res