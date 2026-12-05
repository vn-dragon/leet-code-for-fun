from collections import defaultdict

class Solution:
    def minReorder(self, n: int, connections: list[list[int]]) -> int:
        adj = defaultdict(dict)
        for a, b in connections:
            adj[a][b] = 1
            adj[b][a] = 0
        
        self.count = 0
        def dfs(node, parent, adj):
            for neighbor, sign in adj[node].items():
                if neighbor != parent:
                    self.count += sign
                    dfs(neighbor, node, adj)
        dfs(0, -1, adj)
        return self.count