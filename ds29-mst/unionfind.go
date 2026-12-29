package ds29

// UnionFind 是第 19 集的同款并查集：路径压缩 + 按秩合并。
// 这里额外统计 Find / Union 次数，并把分量编号规范化给画面着色。
type UnionFind struct {
	Parent []int
	Rank   []int
	Comps  int
	Finds  int
	Unions int
}

func NewUF(n int) *UnionFind {
	p := make([]int, n)
	r := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return &UnionFind{Parent: p, Rank: r, Comps: n}
}

func (uf *UnionFind) Find(x int) int {
	uf.Finds++
	if uf.Parent[x] != x {
		uf.Parent[x] = uf.Find(uf.Parent[x])
	}
	return uf.Parent[x]
}

func (uf *UnionFind) Union(a, b int) bool {
	uf.Unions++
	ra, rb := uf.Find(a), uf.Find(b)
	if ra == rb {
		return false
	}
	if uf.Rank[ra] < uf.Rank[rb] {
		ra, rb = rb, ra
	}
	uf.Parent[rb] = ra
	if uf.Rank[ra] == uf.Rank[rb] {
		uf.Rank[ra]++
	}
	uf.Comps--
	return true
}

// Groups 把每个节点的根映射到稳定的 0..k-1 编号，供画面按连通分量着色。
func (uf *UnionFind) Groups() []int {
	n := len(uf.Parent)
	id := make([]int, n)
	for i := range id {
		id[i] = -1
	}
	next := 0
	out := make([]int, n)
	for i := 0; i < n; i++ {
		r := uf.Find(i)
		if id[r] == -1 {
			id[r] = next
			next++
		}
		out[i] = id[r]
	}
	return out
}
