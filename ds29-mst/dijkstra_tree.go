package ds29

// DijkstraTree 用第 28 集同款朴素 Dijkstra 求从 src 出发的最短路树，
// 用于开场对照：最短路树也是 n-1 条边、连通、无环，但边权总和并非最小。
func DijkstraTree(g *Graph, src int) (dist, prev []int, tree []Edge, total int) {
	n := g.N
	dist = make([]int, n)
	prev = make([]int, n)
	locked := make([]bool, n)
	inf := int(1e15)
	for i := range dist {
		dist[i] = inf
		prev[i] = -1
	}
	dist[src] = 0
	for round := 0; round < n; round++ {
		u := -1
		for i := 0; i < n; i++ {
			if !locked[i] && (u == -1 || dist[i] < dist[u]) {
				u = i
			}
		}
		if u == -1 || dist[u] == inf {
			break
		}
		locked[u] = true
		for _, e := range g.Adj[u] {
			v := e.U + e.V - u
			if !locked[v] && dist[u]+e.W < dist[v] {
				dist[v] = dist[u] + e.W
				prev[v] = u
			}
		}
	}
	for v := 0; v < n; v++ {
		if prev[v] >= 0 {
			e := Edge{prev[v], v, dist[v] - dist[prev[v]]}
			tree = append(tree, e)
			total += e.W
		}
	}
	return dist, prev, tree, total
}
