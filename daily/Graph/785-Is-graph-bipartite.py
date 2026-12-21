class Solution:
    def isBipartite(self, graph: list[list[int]]) -> bool:
        n = len(graph)
        colors = [-1] * n

        def dfs(cur_node):
            for neighbor in graph[cur_node]:
                if colors[cur_node] == colors[neighbor]:
                    return False
                elif colors[neighbor] == -1:
                    colors[neighbor] = 1 - colors[cur_node]
                    if not dfs(neighbor):
                        return False
            return True
        for start in range(n):
            if colors[start] == -1:
                colors[start] = 0
                if not dfs(start):
                    return False
        return True
