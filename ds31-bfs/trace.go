package ds31

import (
	"encoding/json"
	"os"
)

// Trace 是断言后直接交给 Remotion 的真实算法回放数据，画面不重实现算法。
type Trace struct {
	Words             []string            `json:"words"`
	Start             string              `json:"start"`
	Target            string              `json:"target"`
	Adj               map[string][]string `json:"adj"`
	PairCompares      int                 `json:"pairCompares"`
	WildCompares      int                 `json:"wildCompares"`
	Buckets           int                 `json:"buckets"`
	BucketOf          map[string][]string `json:"bucketOf"`
	BFS               BFSTraceResult      `json:"bfs"`
	Bi                BiBFSResult         `json:"bi"`
	LargeN            int                 `json:"largeN"`
	LargePairCompares int                 `json:"largePairCompares"`
	LargeWildCompares int                 `json:"largeWildCompares"`
	LargeBFSDist      int                 `json:"largeBFSDist"`
	LargeBiDist       int                 `json:"largeBiDist"`
	LargeBFSExpanded  int                 `json:"largeBFSExpanded"`
	LargeBiExpanded   int                 `json:"largeBiExpanded"`
}

func BuildTrace() Trace {
	pb := PairBuild(DemoWords)
	wb := WildcardBuild(DemoWords)
	bfs := BFSTrace(wb.Adj, DemoStart, DemoTarget)
	bi := BiBFSTrace(wb.Adj, DemoStart, DemoTarget)
	large := All3Letters()
	lp := PairBuild(large)
	lw := WildcardBuild(large)
	lb := BFSTrace(lw.Adj, DemoStart, DemoTarget)
	lbi := BiBFSTrace(lw.Adj, DemoStart, DemoTarget)
	return Trace{
		Words: DemoWords, Start: DemoStart, Target: DemoTarget,
		Adj: wb.Adj, PairCompares: pb.Compares, WildCompares: wb.Compares,
		Buckets: wb.Buckets, BucketOf: wb.BucketOf,
		BFS: bfs, Bi: bi,
		LargeN: len(large), LargePairCompares: lp.Compares, LargeWildCompares: lw.Compares,
		LargeBFSDist: bfsLevel(lb), LargeBiDist: len(lbi.Path) - 1,
		LargeBFSExpanded: lb.Expanded, LargeBiExpanded: lbi.Expanded,
	}
}

func bfsLevel(r BFSTraceResult) int {
	if !r.Found {
		return -1
	}
	return r.Level
}

func WriteTrace(path string) error {
	b, err := json.Marshal(BuildTrace())
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
