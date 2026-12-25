package ds27

import (
	"sort"
	"unsafe"
)

// Edge 是一条带权边（无向图在邻接表中会存两条反向弧）
type Edge struct {
	U int `json:"u"`
	V int `json:"v"`
	W int `json:"w"`
}

// Graph 用邻接表保存图；无向图的 AddEdge 会加两次，有向图只加一次。
type Graph struct {
	N        int
	Directed bool
	Adj      [][]int
}

// NewGraph 创建 n 个节点、0 条边的图。
func NewGraph(n int, directed bool) *Graph {
	adj := make([][]int, n)
	return &Graph{N: n, Directed: directed, Adj: adj}
}

// AddEdge 加一条边：无向图必须加两次（u->v 与 v->u），否则遍历会「走丢」。
func (g *Graph) AddEdge(u, v int) {
	if u < 0 || u >= g.N || v < 0 || v >= g.N {
		panic("edge endpoint out of range")
	}
	g.Adj[u] = append(g.Adj[u], v)
	if !g.Directed {
		g.Adj[v] = append(g.Adj[v], u)
	}
}

// SortAdj 把每个节点的邻接点排序，保证遍历顺序确定可复现。
func (g *Graph) SortAdj() {
	for i := range g.Adj {
		sort.Ints(g.Adj[i])
	}
}

// ArcCount 返回邻接表里的有向弧数量（无向图 = 2 × 边数）。
func (g *Graph) ArcCount() int {
	total := 0
	for i := range g.Adj {
		total += len(g.Adj[i])
	}
	return total
}

// MatrixCells 返回 n×n 邻接矩阵（0/1），无向图关于主对角线对称。
func (g *Graph) MatrixCells() [][]int {
	m := make([][]int, g.N)
	for i := range m {
		m[i] = make([]int, g.N)
		for _, v := range g.Adj[i] {
			m[i][v] = 1
		}
	}
	return m
}

// MatrixUsedCells 返回矩阵中非空格子数（= 有向弧数）。
func (g *Graph) MatrixUsedCells() int {
	return g.ArcCount()
}

// MatrixWasteCells 返回矩阵中空格子数（n² - 弧数）。
func (g *Graph) MatrixWasteCells() int {
	return g.N*g.N - g.ArcCount()
}

// MatrixBytes 邻接矩阵按 1 字节/格（bool/int8）的字节数：n²。
// 注意：n=100000 时为 10,000,000,000 B（10 GB），这里只做公式计算，不真分配。
func MatrixBytes(n int) int64 {
	return int64(n) * int64(n)
}

// MinAdjListBytes 邻接表的最小字节数估算：
// n 个 []int32 切片头（24B/个，64 位）+ arcs 个 int32 目标（4B/个）。
func MinAdjListBytes(n, arcs int) int64 {
	return int64(n)*int64(unsafe.Sizeof([]int32{})) + int64(arcs)*4
}

// DemoEdges 第 27 集贯穿全片的 6 节点 7 条无向边样例。
var DemoEdges = []Edge{
	{0, 1, 4}, {0, 2, 2}, {1, 3, 5}, {2, 3, 1},
	{2, 4, 8}, {3, 5, 3}, {4, 5, 6},
}

// DemoGraph 构造并排序好邻接表的样例图。
func DemoGraph() *Graph {
	g := NewGraph(6, false)
	for _, e := range DemoEdges {
		g.AddEdge(e.U, e.V)
	}
	g.SortAdj()
	return g
}

// DemoDAGEdges 有向无环图 7 条边（用于三色标记演示）。
var DemoDAGEdges = []Edge{
	{0, 1, 1}, {0, 2, 1}, {1, 3, 1}, {2, 3, 1},
	{2, 4, 1}, {3, 5, 1}, {4, 5, 1},
}

// DemoDAG 构造 6 节点有向无环图。
func DemoDAG() *Graph {
	g := NewGraph(6, true)
	for _, e := range DemoDAGEdges {
		g.AddEdge(e.U, e.V)
	}
	g.SortAdj()
	return g
}
