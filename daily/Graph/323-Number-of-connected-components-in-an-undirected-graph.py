class Solution:
    def countComponents(self, n: int, edges: list[list[int]]) -> int:
        abj = defaultdict(list)
        for a,b in edges:
            abj[a].append(b)
            abj[b].append(a)
        visited = defaultdict(int)
        count = 0
        def dfs(node, visited):
            visited[node] = True
            if node in abj:
                for nb in abj[node]:
                    if not visited[nb]:
                        dfs(nb, visited)

        for node in range(n):
            if not visited[node]:
                dfs(node, visited)
                count += 1
        return count