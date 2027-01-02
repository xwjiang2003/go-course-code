package ds32

import "sort"

// Item 0-1 背包物品。
type Item struct {
	Name   string  `json:"name"`
	Weight int     `json:"weight"`
	Value  int     `json:"value"`
	Ratio  float64 `json:"ratio"`
}

// KnapResult 贪心 vs 动态规划的对照结果。
type KnapResult struct {
	Capacity   int      `json:"capacity"`
	Items      []Item   `json:"items"`
	Table      [][]int  `json:"table"` // table[i][w] = 前 i 个物品、容量 w 的最大价值
	GreedyPick []string `json:"greedyPick"`
	GreedyVal  int      `json:"greedyVal"`
	DPPick     []string `json:"dpPick"`
	DPVal      int      `json:"dpVal"`
	Gap        int      `json:"gap"`
}

// MainKnapsack 是「按价值重量比选」翻车的确定性反例。
func MainKnapsack() KnapResult {
	return knapSolve(10, []Item{
		{Name: "X", Weight: 6, Value: 12},
		{Name: "Y", Weight: 5, Value: 9},
		{Name: "Z", Weight: 5, Value: 9},
	})
}

func knapSolve(cap int, items []Item) KnapResult {
	res := KnapResult{Capacity: cap}
	res.Items = make([]Item, len(items))
	copy(res.Items, items)
	for i := range res.Items {
		res.Items[i].Ratio = float64(res.Items[i].Value) / float64(res.Items[i].Weight)
	}
	byRatio := append([]Item(nil), res.Items...)
	sort.Slice(byRatio, func(i, j int) bool {
		if byRatio[i].Ratio != byRatio[j].Ratio {
			return byRatio[i].Ratio > byRatio[j].Ratio
		}
		return byRatio[i].Name < byRatio[j].Name
	})
	left := cap
	for _, it := range byRatio {
		if it.Weight <= left {
			res.GreedyPick = append(res.GreedyPick, it.Name)
			res.GreedyVal += it.Value
			left -= it.Weight
		}
	}
	// 0-1 背包二维 DP 表：table[i][w] = 前 i 个物品、容量 w 的最大价值
	n := len(items)
	table := make([][]int, n+1)
	for i := range table {
		table[i] = make([]int, cap+1)
	}
	for i, it := range items {
		for w := 0; w <= cap; w++ {
			table[i+1][w] = table[i][w]
			if w >= it.Weight && table[i][w-it.Weight]+it.Value > table[i+1][w] {
				table[i+1][w] = table[i][w-it.Weight] + it.Value
			}
		}
	}
	res.Table = table
	res.DPVal = table[n][cap]
	w := cap
	for i := n; i >= 1; i-- {
		if table[i][w] != table[i-1][w] {
			res.DPPick = append(res.DPPick, items[i-1].Name)
			w -= items[i-1].Weight
		}
	}
	sort.Strings(res.DPPick)
	res.Gap = res.DPVal - res.GreedyVal
	return res
}

// CoinResult 找零钱贪心 vs DP 对照。
type CoinResult struct {
	Denoms    []int `json:"denoms"`
	Target    int   `json:"target"`
	Greedy    []int `json:"greedy"`
	GreedyCnt int   `json:"greedyCnt"`
	DPCnt     int   `json:"dpCnt"`
}

// MainCoin 是非标准面额下的反例：面额 1/3/4 凑 6。
func MainCoin() CoinResult {
	denoms := []int{1, 3, 4}
	target := 6
	desc := append([]int(nil), denoms...)
	sort.Sort(sort.Reverse(sort.IntSlice(desc)))
	res := CoinResult{Denoms: denoms, Target: target}
	left := target
	for _, d := range desc {
		for left >= d {
			res.Greedy = append(res.Greedy, d)
			left -= d
		}
	}
	res.GreedyCnt = len(res.Greedy)
	dp := make([]int, target+1)
	for i := 1; i <= target; i++ {
		dp[i] = 1 << 30
		for _, d := range denoms {
			if i >= d && dp[i-d]+1 < dp[i] {
				dp[i] = dp[i-d] + 1
			}
		}
	}
	res.DPCnt = dp[target]
	return res
}
