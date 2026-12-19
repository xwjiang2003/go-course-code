package trie

// Filter 用 Trie 一次扫描过滤敏感词：从每个位置出发沿 Trie 走，走到 End 就命中，
// 命中后把这段文字打码，然后跳过整段（敏感词有重叠时按最长优先）。
// 一遍文本 O(文本长度 × 最长词长)，与敏感词个数无关。
func Filter(text string, dict []string, mask string) (string, int) {
	t := New()
	for _, w := range dict {
		t.Insert(w)
	}
	b := []byte(text)
	hits := 0
	for i := 0; i < len(b); {
		cur := t.Root
		end := -1
		for j := i; j < len(b); j++ {
			nxt := cur.Children[b[j]]
			if nxt == nil {
				break
			}
			cur = nxt
			if cur.End {
				end = j
			}
		}
		if end >= 0 {
			for k := i; k <= end; k++ {
				b[k] = mask[0]
			}
			hits++
			i = end + 1
		} else {
			i++
		}
	}
	return string(b), hits
}

// FilterLinear 是对照：每个敏感词都 strings.Contains 全段扫一遍。
// 敏感词有 N 个就把文本扫 N 遍，且返回位置还要再 index 一次。
func FilterLinear(text string, dict []string, mask string) (string, int) {
	b := []byte(text)
	hits := 0
	for i := 0; i < len(b); {
		bestLen := 0
		for _, w := range dict {
			if len(w) > bestLen && i+len(w) <= len(b) && string(b[i:i+len(w)]) == w {
				bestLen = len(w) // 最长优先，与 Filter 一致
			}
		}
		if bestLen > 0 {
			for k := i; k < i+bestLen; k++ {
				b[k] = mask[0]
			}
			hits++
			i += bestLen
		} else {
			i++
		}
	}
	return string(b), hits
}
