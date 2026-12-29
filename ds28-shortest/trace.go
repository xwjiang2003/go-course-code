package ds28

import (
	"encoding/json"
	"os"
)

// Trace 是断言后直接交给 Remotion 的真实算法回放数据，画面不重实现算法。
type Trace struct {
	MainEdges  []Edge             `json:"mainEdges"`
	MainDijk   DijkResult         `json:"mainDijk"`
	MainHeap   DijkstraHeapResult `json:"mainHeap"`
	NegEdges   []Edge             `json:"negEdges"`
	NegDijk    DijkResult         `json:"negDijk"`
	NegBF      BFResult           `json:"negBF"`
	CycleEdges []Edge             `json:"cycleEdges"`
	CycleBF    BFResult           `json:"cycleBF"`
	Path       []int              `json:"path"`
}

// BuildTrace 真跑全部算法并打包结果。
func BuildTrace() Trace {
	mg := MainGraph()
	ng := NegGraph()
	cg := NegCycleGraph()
	md := DijkstraNaiveTrace(mg, 0)
	mh := DijkstraHeapTrace(mg, 0)
	nd := DijkstraNaiveTrace(ng, 0)
	nb := BellmanFordTrace(ng, 0)
	cb := BellmanFordTrace(cg, 0)
	return Trace{
		MainEdges:  MainEdges(),
		MainDijk:   md,
		MainHeap:   mh,
		NegEdges:   NegEdges(),
		NegDijk:    nd,
		NegBF:      nb,
		CycleEdges: NegCycleEdges(),
		CycleBF:    cb,
		Path:       RestorePath(mh.Prev, 0, 5),
	}
}

// WriteTrace 写出 JSON 文件。
func WriteTrace(path string) error {
	b, err := json.Marshal(BuildTrace())
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
