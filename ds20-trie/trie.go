package trie

// Node 是 Trie 的一个节点：children 存「下一个字符 → 子节点」，end 标记「有词在这里结束」。
// 公共前缀只存一次——这是 Trie 区别于「把整词塞进 map」的根本。
type Node struct {
	Children map[byte]*Node
	End      bool
}

type Trie struct {
	Root *Node
}

func New() *Trie {
	return &Trie{Root: &Node{Children: map[byte]*Node{}}}
}

// Insert 沿字符一个接一个建节点，最后一个节点打上 End 标记。
func (t *Trie) Insert(word string) {
	cur := t.Root
	for i := 0; i < len(word); i++ {
		c := word[i]
		nxt := cur.Children[c]
		if nxt == nil {
			nxt = &Node{Children: map[byte]*Node{}}
			cur.Children[c] = nxt
		}
		cur = nxt
	}
	cur.End = true
}

// Search 精确查一个词：逐字符走，走完还要求终点打了 End 标记。
func (t *Trie) Search(word string) bool {
	cur := t.Root
	for i := 0; i < len(word); i++ {
		nxt := cur.Children[word[i]]
		if nxt == nil {
			return false
		}
		cur = nxt
	}
	return cur.End
}

// HasPrefix 只问「有没有这个词作前缀」，不要求终点是完整词——自动补全第一步。
func (t *Trie) HasPrefix(prefix string) bool {
	cur := t.Root
	for i := 0; i < len(prefix); i++ {
		nxt := cur.Children[prefix[i]]
		if nxt == nil {
			return false
		}
		cur = nxt
	}
	return true
}

// WalkPrefix 从前缀节点往下 DFS，收集所有以 prefix 开头的完整词——哈希做不了这一步。
func (t *Trie) WalkPrefix(prefix string, limit int) []string {
	cur := t.Root
	for i := 0; i < len(prefix); i++ {
		nxt := cur.Children[prefix[i]]
		if nxt == nil {
			return nil
		}
		cur = nxt
	}
	out := make([]string, 0, limit)
	buf := make([]byte, 0, 32)
	var dfs func(*Node)
	dfs = func(n *Node) {
		if len(out) >= limit {
			return
		}
		if n.End {
			full := make([]byte, 0, len(prefix)+len(buf))
			full = append(full, prefix...)
			full = append(full, buf...)
			out = append(out, string(full))
		}
		for c := byte('a'); c <= 'z'; c++ {
			if ch := n.Children[c]; ch != nil {
				buf = append(buf, c)
				dfs(ch)
				buf = buf[:len(buf)-1]
			}
		}
	}
	dfs(cur)
	return out
}

// CountNodes 统计节点数（含根），用于压缩 Trie 对照。
func (t *Trie) CountNodes() int {
	n := 0
	var dfs func(*Node)
	dfs = func(x *Node) {
		n++
		for _, ch := range x.Children {
			dfs(ch)
		}
	}
	dfs(t.Root)
	return n
}
