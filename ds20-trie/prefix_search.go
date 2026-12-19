package trie

import "strings"

// LinearPrefix 是「哈希/切片」思路的对照：把词都存在切片里，查前缀就全表扫一遍逐个比。
// 精确查一个词时哈希表很快，但「有哪些词以 te 开头」没有 key 可查，只能挨个问。
func LinearPrefix(words []string, prefix string, limit int) []string {
	out := make([]string, 0, limit)
	for _, w := range words {
		if strings.HasPrefix(w, prefix) {
			out = append(out, w)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

// TriePrefix 是 Trie 思路：沿前缀走一遍到节点，再从该节点收词，不碰无关分支。
func TriePrefix(t *Trie, prefix string, limit int) []string {
	return t.WalkPrefix(prefix, limit)
}
