package ds29

// Edge 是无向带权边，约定 U < V。
type Edge struct {
	U int `json:"u"`
	V int `json:"v"`
	W int `json:"w"`
}

// Graph 是无向加权连通图。
type Graph struct {
	N     int
	Edges []Edge
	Adj   [][]Edge
}

func NewGraph(n int, edges []Edge) *Graph {
	g := &Graph{N: n, Edges: append([]Edge(nil), edges...), Adj: make([][]Edge, n)}
	for _, e := range edges {
		u, v := e.U, e.V
		if u > v {
			u, v = v, u
		}
		g.Adj[u] = append(g.Adj[u], Edge{u, v, e.W})
		g.Adj[v] = append(g.Adj[v], Edge{u, v, e.W})
	}
	return g
}

// MainEdges 是贯穿第 29 集全片的固定样例图：6 节点 11 条无向带权边。
// 结构为两个三角形（0-1-2 与 3-4-5）由一座桥 2-3(4) 连接。
func MainEdges() []Edge {
	return []Edge{
		{0, 1, 1}, {0, 2, 3}, {0, 3, 6}, {0, 4, 5},
		{1, 2, 2}, {1, 4, 6},
		{2, 3, 4}, {2, 5, 8},
		{3, 4, 1}, {3, 5, 3},
		{4, 5, 2},
	}
}

func MainGraph() *Graph { return NewGraph(6, MainEdges()) }
