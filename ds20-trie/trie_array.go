package trie

// ArrayNode 用定长数组 [26]*ArrayNode 代替 map[byte]*Node。
// 只有小写英文字母时：查找省掉哈希计算，代价是每个节点固定 26 个指针——空槽也占内存。
type ArrayNode struct {
	Next [26]*ArrayNode
	End  bool
}

type ArrayTrie struct {
	Root *ArrayNode
}

func NewArray() *ArrayTrie {
	return &ArrayTrie{Root: &ArrayNode{}}
}

func (t *ArrayTrie) Insert(word string) {
	cur := t.Root
	for i := 0; i < len(word); i++ {
		c := word[i] - 'a'
		if cur.Next[c] == nil {
			cur.Next[c] = &ArrayNode{}
		}
		cur = cur.Next[c]
	}
	cur.End = true
}

func (t *ArrayTrie) Search(word string) bool {
	cur := t.Root
	for i := 0; i < len(word); i++ {
		c := word[i] - 'a'
		if cur.Next[c] == nil {
			return false
		}
		cur = cur.Next[c]
	}
	return cur.End
}

// CountNodes 统计节点数（含根）——与 map 版应当一致，用于交叉校验。
func (t *ArrayTrie) CountNodes() int {
	n := 0
	var dfs func(*ArrayNode)
	dfs = func(x *ArrayNode) {
		n++
		for _, ch := range x.Next {
			if ch != nil {
				dfs(ch)
			}
		}
	}
	dfs(t.Root)
	return n
}
