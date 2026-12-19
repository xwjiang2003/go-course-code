package main

import (
	"fmt"
	"os"
	"unsafe"

	trie "ds20-trie"
)

type rng struct{ s uint64 }

func (r *rng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func (r *rng) word(minLen, maxLen int) string {
	n := minLen + int(r.next()%uint64(maxLen-minLen+1))
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a' + byte(r.next()%26)
	}
	return string(b)
}

// mapNodeMem 估算 map 版节点总内存：结构体 + 每个 map 条目（key+value 指针）。
func mapNodeMem(t *trie.Trie) uint64 {
	var dfs func(*trie.Node) uint64
	dfs = func(n *trie.Node) uint64 {
		m := uint64(unsafe.Sizeof(*n)) + 48 // 空 map 头开销
		m += uint64(len(n.Children)) * 16   // byte key + *Node value（含对齐）
		for _, ch := range n.Children {
			m += dfs(ch)
		}
		return m
	}
	return dfs(t.Root)
}

// arrayNodeMem 估算数组版节点总内存：每个节点固定 26 个指针，空槽也占。
func arrayNodeMem(t *trie.ArrayTrie) uint64 {
	var dfs func(*trie.ArrayNode) uint64
	dfs = func(n *trie.ArrayNode) uint64 {
		m := uint64(unsafe.Sizeof(*n)) // 已含 [26]*Node + bool
		for _, ch := range n.Next {
			if ch != nil {
				m += dfs(ch)
			}
		}
		return m
	}
	return dfs(t.Root)
}

func main() {
	f, _ := os.Create("probe_raw.txt")
	defer f.Close()
	p := func(format string, a ...any) {
		fmt.Fprintf(f, format, a...)
		fmt.Printf(format, a...)
	}

	// 1) 内存对照：同批 5 万随机词，map 版 vs 数组版
	const N = 50_000
	r := &rng{s: 0x9E3779B97F4A7C15}
	words := make([]string, N)
	mt, at := trie.New(), trie.NewArray()
	for i := 0; i < N; i++ {
		words[i] = r.word(3, 9)
		mt.Insert(words[i])
		at.Insert(words[i])
	}
	mm, am := mapNodeMem(mt), arrayNodeMem(at)
	p("=== ds20 Trie 内存对照（同批 %d 个随机小写词，xorshift 种子固定）===\n", N)
	p("map[byte]*Node 版 ≈ %d B (%.2f MB)\n", mm, float64(mm)/1048576)
	p("[26]*Node 数组版 ≈ %d B (%.2f MB)\n", am, float64(am)/1048576)
	p("数组版 / map 版 = %.2f 倍\n", float64(am)/float64(mm))
	p("两版节点数：map=%d 数组=%d（应一致）\n\n", mt.CountNodes(), at.CountNodes())

	// 2) 压缩 Trie 节点数对照：长公共前缀的词最容易被压（两棵树都只插这 10 个词，公平对照）
	pt := trie.NewPatricia()
	plain := trie.New()
	longWords := []string{
		"internationalization", "international", "internet", "interview",
		"internal", "interval", "interact", "interfere", "interim", "interior",
	}
	for _, w := range longWords {
		plain.Insert(w)
		pt.Insert(w)
	}
	p("=== 压缩 Trie 节点数（%d 个长公共前缀词，两树同批数据）===\n", len(longWords))
	p("普通 Trie 节点数=%d  压缩 Trie 节点数=%d  压缩省 %.1f%%\n\n",
		plain.CountNodes(), pt.CountNodes(),
		100*(1-float64(pt.CountNodes())/float64(plain.CountNodes())))

	// 3) 敏感词过滤：同段文本，Trie 一次扫描 vs 每词全表扫，命中数应一致
	dict := []string{"bad", "evil", "danger", "hate"}
	text := "this is a bad and evil text with danger inside, not hateful but bad again"
	gotTrie, hitsTrie := trie.Filter(text, dict, "*")
	gotLin, hitsLin := trie.FilterLinear(text, dict, "*")
	p("=== 敏感词过滤一致性 ===\n")
	p("Trie 扫描命中=%d  线性循环命中=%d（应一致）\n", hitsTrie, hitsLin)
	p("Trie 结果=%s\n线性结果=%s\n", gotTrie, gotLin)
	p("结果一致=%v\n\n", gotTrie == gotLin)

	// 4) 前缀查询正确性对照（小样本，WalkPrefix vs 线性）
	small := trie.New()
	for _, w := range []string{"tea", "ted", "ten", "in", "inn", "tension"} {
		small.Insert(w)
	}
	tw := trie.TriePrefix(small, "te", 10)
	lw := trie.LinearPrefix([]string{"tea", "ted", "ten", "in", "inn", "tension"}, "te", 10)
	p("=== 前缀查询正确性 ===\n")
	p("Trie: %v\n线性: %v\n", tw, lw)
}
