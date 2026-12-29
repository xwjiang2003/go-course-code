package ds29

import (
	"encoding/json"
	"os"
)

// Trace 是断言后直接交给 Remotion 的真实算法回放数据，画面不重实现算法。
type Trace struct {
	MainEdges []Edge        `json:"mainEdges"`
	Kruskal   KruskalResult `json:"kruskal"`
	Prim      PrimResult    `json:"prim"`
	DijkDist  []int         `json:"dijkDist"`
	DijkPrev  []int         `json:"dijkPrev"`
	DijkTree  []Edge        `json:"dijkTree"`
	DijkTotal int           `json:"dijkTotal"`
}

func BuildTrace() Trace {
	g := MainGraph()
	kr := KruskalTrace(g)
	pr := PrimTrace(g, 0)
	dd, dp, dt, dtotal := DijkstraTree(g, 0)
	return Trace{
		MainEdges: MainEdges(),
		Kruskal:   kr,
		Prim:      pr,
		DijkDist:  dd,
		DijkPrev:  dp,
		DijkTree:  dt,
		DijkTotal: dtotal,
	}
}

func WriteTrace(path string) error {
	b, err := json.Marshal(BuildTrace())
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
