package ds30

import (
	"encoding/json"
	"os"
)

// Trace 是断言后直接交给 Remotion 的真实算法回放数据，画面不重实现算法。
type Trace struct {
	N                int         `json:"n"`
	MainEdges        []Edge      `json:"mainEdges"`
	CycleEdge        Edge        `json:"cycleEdge"`
	Kahn             KahnResult  `json:"kahn"`
	CyclicKahn       KahnResult  `json:"cyclicKahn"`
	DFS              DFSResult   `json:"dfs"`
	Cycle            CycleResult `json:"cycle"`
	VisitedOnlyDAG   int         `json:"visitedOnlyDAG"`
	VisitedOnlyCycle int         `json:"visitedOnlyCycle"`
}

func BuildTrace() Trace {
	edges := MainEdges()
	cedges := EdgesWithCycle()
	return Trace{
		N:                MainN,
		MainEdges:        edges,
		CycleEdge:        CycleEdge,
		Kahn:             KahnTrace(MainN, edges),
		CyclicKahn:       KahnTrace(MainN, cedges),
		DFS:              DFSTopoTrace(MainN, edges),
		Cycle:            DetectCycle(MainN, cedges),
		VisitedOnlyDAG:   VisitedOnlyReach(MainN, edges),
		VisitedOnlyCycle: VisitedOnlyReach(MainN, cedges),
	}
}

func WriteTrace(path string) error {
	b, err := json.Marshal(BuildTrace())
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
