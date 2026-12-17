package unionfind

// Edge 是一条无向边。
type Edge struct{ U, V int }

// CountComponentsUF 用并查集数 n 个节点、edges 条边下的连通分量数。
func CountComponentsUF(n int, edges []Edge, mode Mode) int {
	uf := New(n, mode)
	for _, e := range edges {
		uf.Union(e.U, e.V)
	}
	return uf.CountRoots()
}

// CountComponentsBFS 用邻接表 BFS 数连通分量，作为并查集结果的独立基准。
func CountComponentsBFS(n int, edges []Edge) int {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e.U] = append(adj[e.U], e.V)
		adj[e.V] = append(adj[e.V], e.U)
	}
	seen := make([]bool, n)
	count := 0
	for s := 0; s < n; s++ {
		if seen[s] {
			continue
		}
		count++
		queue := []int{s}
		seen[s] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, nb := range adj[cur] {
				if !seen[nb] {
					seen[nb] = true
					queue = append(queue, nb)
				}
			}
		}
	}
	return count
}
