class Solution:
    def validPath(self, n: int, edges: list[list[int]], source: int, destination: int) -> bool:
        abj = defaultdict(list)
        for a,b in edges:
            abj[a].append(b)
            abj[b].append(a)
        visited = [False] * n
        def dfs(node):
            if node == destination:
                return True
            visited[node] = True
            for nb in abj[node]:
                if not visited[nb] and dfs(nb):
                    return True
            return False
        return dfs(source)