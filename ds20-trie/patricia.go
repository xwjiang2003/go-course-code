package trie

import "strings"

// PNode 是压缩 Trie（radix/Patricia）的节点：Label 是一整段字符，不是单个字符。
// 单子节点链被压成一条带字符串的边——节点数少，但插入要处理公共前缀分裂。
type PNode struct {
	Label    string
	Children map[byte]*PNode
	End      bool
}

type Patricia struct {
	Root *PNode
}

func NewPatricia() *Patricia {
	return &Patricia{Root: &PNode{Children: map[byte]*PNode{}}}
}

func commonPrefix(a, b string) int {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	i := 0
	for i < n && a[i] == b[i] {
		i++
	}
	return i
}

// Insert 插入一个词：沿首字符找到分支，按公共前缀决定「深入 / 分裂 / 新建」。
func (p *Patricia) Insert(word string) {
	cur := p.Root
	for len(word) > 0 {
		child := cur.Children[word[0]]
		if child == nil {
			cur.Children[word[0]] = &PNode{Label: word, Children: map[byte]*PNode{}, End: true}
			return
		}
		lcp := commonPrefix(child.Label, word)
		if lcp == len(child.Label) {
			// 整段边都匹配，深入一层
			cur = child
			word = word[lcp:]
			if len(word) == 0 {
				cur.End = true
			}
			continue
		}
		// 部分匹配：在 lcp 处分裂出中间节点
		mid := &PNode{Label: child.Label[:lcp], Children: map[byte]*PNode{}, End: lcp == len(word)}
		child.Label = child.Label[lcp:]
		mid.Children[child.Label[0]] = child
		cur.Children[mid.Label[0]] = mid
		if lcp < len(word) {
			rest := word[lcp:]
			mid.Children[rest[0]] = &PNode{Label: rest, Children: map[byte]*PNode{}, End: true}
		}
		return
	}
	cur.End = true
}

func (p *Patricia) Search(word string) bool {
	cur := p.Root
	for len(word) > 0 {
		child := cur.Children[word[0]]
		if child == nil || !strings.HasPrefix(word, child.Label) {
			return false
		}
		word = word[len(child.Label):]
		cur = child
	}
	return cur.End
}

func (p *Patricia) HasPrefix(prefix string) bool {
	cur := p.Root
	for len(prefix) > 0 {
		child := cur.Children[prefix[0]]
		if child == nil {
			return false
		}
		if len(prefix) <= len(child.Label) {
			return strings.HasPrefix(child.Label, prefix)
		}
		if !strings.HasPrefix(child.Label, prefix[:len(child.Label)]) {
			return false
		}
		prefix = prefix[len(child.Label):]
		cur = child
	}
	return true
}

func (p *Patricia) CountNodes() int {
	n := 0
	var dfs func(*PNode)
	dfs = func(x *PNode) {
		n++
		for _, ch := range x.Children {
			dfs(ch)
		}
	}
	dfs(p.Root)
	return n
}
