// Package greedy 贪心：区间调度、Huffman 编码与失效反例。
// 所有样例、每步决策与金标准对照均由真实算法跑出，画面只读 trace.json。
package ds32

import "sort"

// Interval 半开区间 [Start, End)，Name 为时间条标签。
type Interval struct {
	Name  string `json:"name"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

func (i Interval) Len() int { return i.End - i.Start }

// MainIntervals 是 8 个会议申请，程序化搜索确认：
// 按结束时间选 4 场（= DP 最优），按最短时长 3 场，按开始最早 2 场。
func MainIntervals() []Interval {
	return []Interval{
		{Name: "A", Start: 1, End: 4},
		{Name: "B", Start: 4, End: 7},
		{Name: "C", Start: 7, End: 9},
		{Name: "D", Start: 6, End: 12},
		{Name: "E", Start: 0, End: 6},
		{Name: "F", Start: 9, End: 11},
		{Name: "G", Start: 7, End: 12},
		{Name: "H", Start: 3, End: 5},
	}
}

// SortByEnd 按结束时间升序，平手按开始时间。
func SortByEnd(a []Interval) []Interval {
	out := append([]Interval(nil), a...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].End != out[j].End {
			return out[i].End < out[j].End
		}
		return out[i].Start < out[j].Start
	})
	return out
}

// SortByLen 按时长升序，平手按开始时间。
func SortByLen(a []Interval) []Interval {
	out := append([]Interval(nil), a...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Len() != out[j].Len() {
			return out[i].Len() < out[j].Len()
		}
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].End < out[j].End
	})
	return out
}

// SortByStart 按开始时间升序，平手按结束时间。
func SortByStart(a []Interval) []Interval {
	out := append([]Interval(nil), a...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].End < out[j].End
	})
	return out
}

// IntervalStep 记录一次「考虑某个区间」的决策快照。
type IntervalStep struct {
	Idx      int      `json:"idx"` // 排序后下标
	Name     string   `json:"name"`
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Chosen   bool     `json:"chosen"`
	LastEnd  int      `json:"lastEnd"`  // 决策后的已占用结束线
	Selected []string `json:"selected"` // 决策后的已选集合
}

// IntervalResult 一种贪心策略的完整回放。
type IntervalResult struct {
	Strategy string         `json:"strategy"`
	Order    []Interval     `json:"order"`
	Steps    []IntervalStep `json:"steps"`
	Selected []string       `json:"selected"`
	Count    int            `json:"count"`
}

// Compatible 半开区间不重叠：新区间完全在已选区间左侧或右侧。
func Compatible(picked []Interval, cand Interval) bool {
	for _, p := range picked {
		if !(cand.End <= p.Start || p.End <= cand.Start) {
			return false
		}
	}
	return true
}

// GreedyInterval 按给定顺序扫描、与所有已选区间不冲突就选入（三种策略同一判定口径）。
func GreedyInterval(ordered []Interval, strategy string) IntervalResult {
	res := IntervalResult{Strategy: strategy, Order: append([]Interval(nil), ordered...)}
	var picked []Interval
	lastEnd := 0
	for i, e := range ordered {
		ok := Compatible(picked, e)
		if ok {
			picked = append(picked, e)
			if len(picked) == 1 || e.End > lastEnd {
				lastEnd = e.End
			}
		}
		names := make([]string, 0, len(picked))
		for _, p := range picked {
			names = append(names, p.Name)
		}
		res.Steps = append(res.Steps, IntervalStep{
			Idx: i, Name: e.Name, Start: e.Start, End: e.End,
			Chosen: ok, LastEnd: lastEnd, Selected: names,
		})
	}
	res.Selected = make([]string, 0, len(picked))
	for _, p := range picked {
		res.Selected = append(res.Selected, p.Name)
	}
	res.Count = len(picked)
	return res
}

// IntervalDP 加权区间调度的动态规划金标准（本题权重全为 1）。
// 先按结束时间升序，dp[i] = 前 i 个区间的最大兼容数。
func IntervalDP(a []Interval) int {
	ev := SortByEnd(a)
	n := len(ev)
	dp := make([]int, n+1)
	for i := 1; i <= n; i++ {
		e := ev[i-1]
		// 找最后一个结束时间 <= e.Start 的下标 j（前 j 个可用）
		j := sort.Search(i-1, func(k int) bool { return ev[k].End > e.Start })
		dp[i] = max(dp[i-1], dp[j]+1)
	}
	return dp[n]
}
