package ds31

import "sort"

// DemoWords 是全片固定的 16 词真实英文词表，起点 hot，终点 dig。
var DemoWords = []string{
	"hot", "dot", "dog", "dig",
	"lot", "log", "cog", "hit",
	"hog", "hop", "top", "bog",
	"big", "bid", "hid", "dim",
}

const DemoStart = "hot"
const DemoTarget = "dig"

// All3Letters 穷举 26^3=17576 个 3 字母串，仅用于规模 benchmark（非英文词典）。
func All3Letters() []string {
	out := make([]string, 0, 26*26*26)
	for a := 'a'; a <= 'z'; a++ {
		for b := 'a'; b <= 'z'; b++ {
			for c := 'a'; c <= 'z'; c++ {
				out = append(out, string([]byte{byte(a), byte(b), byte(c)}))
			}
		}
	}
	return out
}

// Adj 是词阶梯的无向邻接表。
type Adj map[string][]string

func oneDiff(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	d := 0
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			d++
			if d > 1 {
				return false
			}
		}
	}
	return d == 1
}

type PairBuildResult struct {
	Adj      Adj
	Compares int
}

// PairBuild 两两比较建图，O(N^2 * L)。
func PairBuild(words []string) PairBuildResult {
	adj := make(Adj, len(words))
	for _, w := range words {
		adj[w] = []string{}
	}
	cmp := 0
	for i := 0; i < len(words); i++ {
		for j := i + 1; j < len(words); j++ {
			cmp++
			if oneDiff(words[i], words[j]) {
				adj[words[i]] = append(adj[words[i]], words[j])
				adj[words[j]] = append(adj[words[j]], words[i])
			}
		}
	}
	for w := range adj {
		sort.Strings(adj[w])
	}
	return PairBuildResult{Adj: adj, Compares: cmp}
}

type WildBuildResult struct {
	Adj      Adj
	Compares int
	Buckets  int
	BucketOf map[string][]string
}

// WildcardBuild 用通配符模式桶建图：把 w 的第 i 位换成 '*' 当键，
// 同桶的词两两必只差第 i 位，候选对从 O(N^2) 降到 O(N * L^2)。
func WildcardBuild(words []string) WildBuildResult {
	buckets := map[string][]string{}
	for _, w := range words {
		for i := 0; i < len(w); i++ {
			pat := w[:i] + "*" + w[i+1:]
			buckets[pat] = append(buckets[pat], w)
		}
	}
	adj := make(Adj, len(words))
	for _, w := range words {
		adj[w] = []string{}
	}
	seen := map[string]bool{}
	cmp := 0
	for _, group := range buckets {
		for i := 0; i < len(group); i++ {
			for j := i + 1; j < len(group); j++ {
				a, b := group[i], group[j]
				key := a + "|" + b
				if b < a {
					key = b + "|" + a
				}
				if seen[key] {
					continue
				}
				seen[key] = true
				cmp++
				if oneDiff(a, b) {
					adj[a] = append(adj[a], b)
					adj[b] = append(adj[b], a)
				}
			}
		}
	}
	for w := range adj {
		sort.Strings(adj[w])
	}
	return WildBuildResult{Adj: adj, Compares: cmp, Buckets: len(buckets), BucketOf: buckets}
}

func EdgeCount(adj Adj) int {
	total := 0
	for _, ns := range adj {
		total += len(ns)
	}
	return total / 2
}
