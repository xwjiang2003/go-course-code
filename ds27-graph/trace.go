package ds27

import (
	"encoding/json"
	"os"
)

// TraceBundle 把本集所有真实算法回放步骤一次性输出给 Remotion，
// 画面不再用 JS 重实现算法，只按帧插值。
type TraceBundle struct {
	N               int          `json:"n"`
	Edges           []Edge       `json:"edges"`
	DAGEdges        []Edge       `json:"dagEdges"`
	Matrix          [][]int      `json:"matrix"`
	Adj             [][]int      `json:"adj"`
	BFS             []BFSStep    `json:"bfs"`
	DFS             []DFSStep    `json:"dfs"`
	CycleUndirected []CycleCheck `json:"cycleUndirected"`
	CycleDAG        []CycleCheck `json:"cycleDAG"`
	CycleDirected   []CycleCheck `json:"cycleDirected"`
}

// BuildTraceBundle 生成并断言所有回放步骤。
func BuildTraceBundle() TraceBundle {
	g := DemoGraph()
	dag := DemoDAG()
	cyclic := NewGraph(6, true)
	for _, e := range DemoDAGEdges {
		cyclic.AddEdge(e.U, e.V)
	}
	cyclic.AddEdge(5, 2) // 加回边形成环
	cyclic.SortAdj()

	bfs := BFSTrace(g, 0)
	dfs := DFSTrace(g, 0)
	cu := CycleUndirectedTrace(g, 0)
	cdag := CycleDirectedTrace(dag, 0)
	cdir := CycleDirectedTrace(cyclic, 2)

	if len(bfs) != g.N+1 || len(dfs) != g.N*2 {
		panic("unexpected bfs/dfs step count")
	}
	if len(cu) == 0 || cu[len(cu)-1].Result != "backedge" {
		panic("undirected cycle not detected")
	}
	if len(cdag) == 0 || cdag[len(cdag)-1].Result == "backedge" {
		panic("DAG should be acyclic")
	}
	if len(cdir) == 0 || cdir[len(cdir)-1].Result != "backedge" {
		panic("directed cycle not detected")
	}
	return TraceBundle{
		N: g.N, Edges: DemoEdges, DAGEdges: DemoDAGEdges,
		Matrix: g.MatrixCells(), Adj: g.Adj,
		BFS: bfs, DFS: dfs,
		CycleUndirected: cu, CycleDAG: cdag, CycleDirected: cdir,
	}
}

// WriteTraceBundle 写 JSON 到指定路径。
func WriteTraceBundle(path string, b TraceBundle) error {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
