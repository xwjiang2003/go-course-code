package ds28

// INF 是足够大的不可达距离，避免与真实路径相加溢出。
const INF = int(1e15)

// Edge 是一条有向带权边。
type Edge struct {
	From int `json:"from"`
	To   int `json:"to"`
	W    int `json:"w"`
}

// Graph 用邻接表存有向带权图，同时保留原始边序用于 Bellman-Ford 逐轮回放。
type Graph struct {
	N     int
	Edges []Edge
	Adj   [][]Edge
}

// NewGraph 按边序构建邻接表。
func NewGraph(n int, edges []Edge) *Graph {
	g := &Graph{N: n, Edges: append([]Edge(nil), edges...), Adj: make([][]Edge, n)}
	for _, e := range edges {
		g.Adj[e.From] = append(g.Adj[e.From], e)
	}
	return g
}

// MainEdges 是贯穿全片的 6 节点非负权有向图（11 条边）。
func MainEdges() []Edge {
	return []Edge{
		{0, 1, 4}, {0, 2, 2},
		{1, 2, 1}, {1, 3, 5},
		{2, 1, 1}, {2, 3, 8}, {2, 4, 10},
		{3, 4, 2}, {3, 5, 2},
		{4, 3, 3}, {4, 5, 6},
	}
}

// MainGraph 返回主图。
func MainGraph() *Graph { return NewGraph(6, MainEdges()) }

// NegEdges 是 4 节点负权反例图，边序故意不利，让 Bellman-Ford 需要多轮松弛。
func NegEdges() []Edge {
	return []Edge{
		{1, 3, 1},
		{2, 1, -2},
		{0, 2, 3},
		{0, 1, 2},
	}
}

// NegGraph 返回负权反例图。
func NegGraph() *Graph { return NewGraph(4, NegEdges()) }

// NegCycleEdges 含负环 1→2→1（总权重 -2）。
func NegCycleEdges() []Edge {
	return []Edge{
		{0, 1, 1},
		{1, 2, -3},
		{2, 1, 1},
		{2, 3, 2},
	}
}

// NegCycleGraph 返回负环对照图。
func NegCycleGraph() *Graph { return NewGraph(4, NegCycleEdges()) }

// CloneDist 复制距离数组。
func CloneDist(d []int) []int { return append([]int(nil), d...) }

// ClonePrev 复制前驱数组。
func ClonePrev(p []int) []int { return append([]int(nil), p...) }
