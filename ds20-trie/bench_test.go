package trie

import (
	"fmt"
	"sort"
	"testing"
	"time"
)

type benchRng struct{ s uint64 }

func (r *benchRng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func (r *benchRng) word(minLen, maxLen int) string {
	n := minLen + int(r.next()%uint64(maxLen-minLen+1))
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a' + byte(r.next()%26)
	}
	return string(b)
}

func median(d []time.Duration) time.Duration {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2]
}

// TestBenchRaw 输出可复核的中位数耗时到 bench_raw.txt。
// 场景1：5 万词里查前缀（各 2000 次），Trie 沿路径走 vs 全表线性扫描。
// 场景2：固定文本，Trie 一次扫描 vs 每敏感词循环。
func TestBenchRaw(t *testing.T) {
	const N = 50_000
	const Q = 2000
	const rounds = 5
	r := &benchRng{s: 0x9E3779B97F4A7C15}
	words := make([]string, N)
	tr := New()
	for i := 0; i < N; i++ {
		words[i] = r.word(4, 9)
		tr.Insert(words[i])
	}
	queries := make([]string, Q)
	for i := range queries {
		// 4 字符前缀：随机词库里命中极少，线性方案几乎要全表扫完才能确定，Trie 走 4 步就到节点
		queries[i] = words[r.next()%N][:4]
	}

	prefixRes := map[string][]time.Duration{}
	for round := 0; round < rounds; round++ {
		// Trie
		st := time.Now()
		total := 0
		for _, q := range queries {
			total += len(TriePrefix(tr, q, 10))
		}
		prefixRes["trie"] = append(prefixRes["trie"], time.Since(st))
		_ = total
		// 线性
		st = time.Now()
		total = 0
		for _, q := range queries {
			total += len(LinearPrefix(words, q, 10))
		}
		prefixRes["linear"] = append(prefixRes["linear"], time.Since(st))
		_ = total
	}

	// 敏感词过滤
	dict := []string{"bad", "evil", "danger", "hate", "evilword", "terrible", "awful"}
	text := ""
	for i := 0; i < 300; i++ {
		text += r.word(3, 8) + " "
		if i%17 == 0 {
			text += dict[i%len(dict)] + " "
		}
	}
	const REP = 200 // 单次太快，重复 200 次才测得出
	filterRes := map[string][]time.Duration{}
	for round := 0; round < rounds; round++ {
		st := time.Now()
		for k := 0; k < REP; k++ {
			Filter(text, dict, "*")
		}
		filterRes["trie"] = append(filterRes["trie"], time.Since(st))
		st = time.Now()
		for k := 0; k < REP; k++ {
			FilterLinear(text, dict, "*")
		}
		filterRes["linear"] = append(filterRes["linear"], time.Since(st))
	}

	pm, fm := map[string]time.Duration{}, map[string]time.Duration{}
	for k, v := range prefixRes {
		pm[k] = median(v)
	}
	for k, v := range filterRes {
		fm[k] = median(v)
	}

	line := fmt.Sprintf("词库=%d，前缀查询 %d 次，count=%d 取中位数\n", N, Q, rounds)
	line += fmt.Sprintf("[前缀查询] Trie=%v  全表线性=%v  线性/Trie=%.2f 倍\n",
		pm["trie"], pm["linear"], float64(pm["linear"])/float64(pm["trie"]))
	line += fmt.Sprintf("[敏感词过滤] 文本≈%d 字符，词典=%d 词，每轮重复%d次：Trie=%v  逐词循环=%v  循环/Trie=%.2f 倍\n",
		len(text), len(dict), REP, fm["trie"], fm["linear"], float64(fm["linear"])/float64(fm["trie"]))
	t.Log("\n" + line)
}
