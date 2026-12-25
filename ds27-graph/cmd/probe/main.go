package main

import (
	"fmt"
	"os"
	"strings"

	ds27 "ds27-graph"
)

func main() {
	tracePath := "trace.json"
	if len(os.Args) > 1 {
		tracePath = os.Args[1]
	}
	b := ds27.BuildTraceBundle()
	if err := ds27.WriteTraceBundle(tracePath, b); err != nil {
		panic(err)
	}

	g := ds27.DemoGraph()
	fmt.Printf("DEMO n=%d edges=%d arcs=%d cells=%d used=%d empty=%d waste_pct=%.1f\n",
		g.N, len(ds27.DemoEdges), g.ArcCount(), g.N*g.N, g.MatrixUsedCells(),
		g.MatrixWasteCells(), 100.0*float64(g.MatrixWasteCells())/float64(g.N*g.N))

	adj := make([]string, g.N)
	for i := range g.Adj {
		adj[i] = fmt.Sprintf("%d:%v", i, g.Adj[i])
	}
	fmt.Printf("ADJ %s\n", strings.Join(adj, " "))

	bfs := ds27.BFSTrace(g, 0)
	last := bfs[len(bfs)-1]
	maxDepth := 0
	for _, d := range last.Depth {
		if d > maxDepth {
			maxDepth = d
		}
	}
	fmt.Printf("BFS order=%v steps=%d max_depth=%d\n", ds27.BFSOrder(g, 0), len(bfs), maxDepth)
	dep := make([]string, g.N)
	for i, d := range last.Depth {
		dep[i] = fmt.Sprintf("%d:%d", i, d)
	}
	fmt.Printf("DEPTH %s\n", strings.Join(dep, " "))

	fmt.Printf("DFS order=%v steps=%d\n", ds27.DFSOrder(g, 0), len(ds27.DFSTrace(g, 0)))

	cu := b.CycleUndirected
	cuLast := cu[len(cu)-1]
	fmt.Printf("CYCLE_U checks=%d trigger=%d ring=%v\n", len(cu), cuLast.Round, cuLast.Cycle)

	cdag := b.CycleDAG
	cdagBack := 0
	for _, c := range cdag {
		if c.Result == "backedge" {
			cdagBack++
		}
	}
	fmt.Printf("CYCLE_DAG checks=%d backedges=%d\n", len(cdag), cdagBack)

	cdir := b.CycleDirected
	cdirLast := cdir[len(cdir)-1]
	fmt.Printf("CYCLE_DIR checks=%d trigger=%d edge=%d->%d\n",
		len(cdir), cdirLast.Round, cdirLast.From, cdirLast.To)

	// 10 万节点稀疏图：矩阵按公式 n²×1B 外推，不真分配 10 GB
	const N, M = 100000, 300000
	matBytes := ds27.MatrixBytes(N)
	arcs := 2 * M
	adjBytes := ds27.MinAdjListBytes(N, arcs)
	fmt.Printf("MEM n=%d m=%d matrix_bytes=%d adj_bytes=%d ratio=%.1f\n",
		N, M, matBytes, adjBytes, float64(matBytes)/float64(adjBytes))

	// 1 万节点矩阵真分配 100 MB 并校验对角线，证明公式口径可落地
	const smallN = 10000
	mat := make([]int8, smallN*smallN)
	for i := 0; i < smallN; i++ {
		mat[i*smallN+i] = 1
	}
	ok := 1
	for i := 0; i < smallN; i++ {
		if mat[i*smallN+i] != 1 {
			ok = 0
		}
	}
	fmt.Printf("REALLOC matrix_n=%d matrix_bytes=%d ok=%d\n", smallN, len(mat), ok)

	// 10 万节点邻接表真构建 30 万无向边
	big := ds27.NewGraph(N, false)
	for i := 0; i < M; i++ {
		u := (i * 7919) % N
		v := (u + 1 + i%17) % N
		big.AddEdge(u, v)
	}
	fmt.Printf("REALADJ n=%d m=%d arcs=%d\n", N, M, big.ArcCount())
}
