package ds30

// Edge 表示前置约束：From 必须先于 To 完成。
type Edge struct {
	From int `json:"from"`
	To   int `json:"to"`
}

const MainN = 8

// MainEdges 是全片固定的 8 节点 10 条有向边 DAG。
// u→v 表示 u 必须先于 v 执行；对应 8 个内部包的编译前置关系。
func MainEdges() []Edge {
	return []Edge{
		{0, 3}, {0, 5},
		{1, 3}, {1, 6},
		{2, 4}, {2, 5},
		{3, 7},
		{4, 7},
		{5, 6},
		{6, 7},
	}
}

// CycleEdge 是注入的回边：5→0，对应包 f 反过来 import 包 a。
var CycleEdge = Edge{From: 5, To: 0}

func EdgesWithCycle() []Edge {
	return append(MainEdges(), CycleEdge)
}

func BuildAdj(n int, edges []Edge) [][]int {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	return adj
}

func Indegrees(n int, edges []Edge) []int {
	ind := make([]int, n)
	for _, e := range edges {
		ind[e.To]++
	}
	return ind
}
