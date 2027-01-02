package ds32

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Trace 打包给 Remotion 的全部真实算法结果。
type Trace struct {
	Intervals   []Interval     `json:"intervals"`
	ByEnd       []Interval     `json:"byEnd"`
	ByLen       []Interval     `json:"byLen"`
	ByStart     []Interval     `json:"byStart"`
	GreedyEnd   IntervalResult `json:"greedyEnd"`
	GreedyLen   IntervalResult `json:"greedyLen"`
	GreedyStart IntervalResult `json:"greedyStart"`
	DPOpt       int            `json:"dpOpt"`
	Huff        HuffResult     `json:"huff"`
	Knap        KnapResult     `json:"knap"`
	Coin        CoinResult     `json:"coin"`
}

// BuildTrace 用真实算法生成全片 trace。
func BuildTrace() Trace {
	iv := MainIntervals()
	byEnd := SortByEnd(iv)
	byLen := SortByLen(iv)
	byStart := SortByStart(iv)
	return Trace{
		Intervals:   iv,
		ByEnd:       byEnd,
		ByLen:       byLen,
		ByStart:     byStart,
		GreedyEnd:   GreedyInterval(byEnd, "end"),
		GreedyLen:   GreedyInterval(byLen, "len"),
		GreedyStart: GreedyInterval(byStart, "start"),
		DPOpt:       IntervalDP(iv),
		Huff:        HuffmanHeap(MainHuffChars()),
		Knap:        MainKnapsack(),
		Coin:        MainCoin(),
	}
}

// WriteTrace 把 trace.json 写到指定路径（默认当前目录）。
func WriteTrace(path string) error {
	if path == "" {
		path = "trace.json"
	}
	dir := filepath.Dir(path)
	if dir != "." {
		_ = os.MkdirAll(dir, 0o755)
	}
	b, err := json.MarshalIndent(BuildTrace(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
