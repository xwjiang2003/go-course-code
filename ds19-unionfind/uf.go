// Package unionfind 并查集：朴素版 / 路径压缩 / 路径压缩+按秩合并。
// 目的：把「是不是同一个集合」用可复核的数字落地——find 访问节点数、合并后树高、耗时。
package unionfind

// UF 是并查集。parent[i] 存 i 的父节点，根节点的父节点是自己。
// rank 用于按秩合并（树高上界），size 用于按大小合并的可选对照。
type UF struct {
	Parent []int
	Rank   []int
	Mode   Mode  // 决定 Find / Union 走哪种实现
	Steps  int64 // Find 累计访问的节点数（口径：每跳一次父指针 +1，根也算一次）
}

type Mode int

const (
	Naive    Mode = iota // 既不压缩也不按秩
	Compress             // 只做路径压缩
	ByRank               // 路径压缩 + 按秩合并
)

func New(n int, mode Mode) *UF {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	return &UF{Parent: p, Rank: make([]int, n), Mode: mode}
}

// FindNaive 朴素 find：一路问爸爸直到根，不改任何指针。最坏是一条链。
func (u *UF) FindNaive(x int) int {
	for u.Parent[x] != x {
		x = u.Parent[x]
		u.Steps++
	}
	u.Steps++ // 根这一次也算
	return x
}

// FindCompress 路径压缩：find 之后把沿途所有节点直接挂到根下。
func (u *UF) FindCompress(x int) int {
	if u.Parent[x] != x {
		u.Parent[x] = u.FindCompress(u.Parent[x]) // 递归回溯时改指根
		u.Steps++
	}
	return u.Parent[x]
}

// Find 按 Mode 分派。
func (u *UF) Find(x int) int {
	switch u.Mode {
	case Naive:
		return u.FindNaive(x)
	default:
		return u.FindCompress(x)
	}
}

// UnionNaive 朴素 union：把 b 的根直接挂到 a 的根下，不看树高。
func (u *UF) UnionNaive(a, b int) {
	ra, rb := u.Find(a), u.Find(b)
	if ra != rb {
		u.Parent[rb] = ra
	}
}

// UnionByRank 按秩合并：把秩小的根挂到秩大的根下；秩相等才 +1。
func (u *UF) UnionByRank(a, b int) {
	ra, rb := u.Find(a), u.Find(b)
	if ra == rb {
		return
	}
	if u.Rank[ra] < u.Rank[rb] {
		ra, rb = rb, ra
	}
	u.Parent[rb] = ra
	if u.Rank[ra] == u.Rank[rb] {
		u.Rank[ra]++
	}
}

// Union 按 Mode 分派。
func (u *UF) Union(a, b int) {
	if u.Mode == ByRank {
		u.UnionByRank(a, b)
	} else {
		u.UnionNaive(a, b)
	}
}

// Connected 判断 a、b 是否同集合。
func (u *UF) Connected(a, b int) bool { return u.Find(a) == u.Find(b) }

// Height 返回节点 x 所在树到根的深度（沿父指针数层数），用于实测树高。
func (u *UF) Height(x int) int {
	d := 0
	for u.Parent[x] != x {
		x = u.Parent[x]
		d++
	}
	return d
}

// MaxHeight 返回整片森林的最大树高（迭代 + memo，O(n)，避免长链上 O(n²) 与深递归）。
func (u *UF) MaxHeight() int {
	n := len(u.Parent)
	memo := make([]int, n)
	max := 0
	for i := 0; i < n; i++ {
		if memo[i] != 0 {
			continue
		}
		path := []int{}
		x := i
		for u.Parent[x] != x && memo[x] == 0 {
			path = append(path, x)
			x = u.Parent[x]
		}
		base := memo[x] // 走到根时 memo[root]==0，正确
		for k := len(path) - 1; k >= 0; k-- {
			base++
			memo[path[k]] = base
			if base > max {
				max = base
			}
		}
	}
	return max
}

// CountRoots 返回根节点个数（= 连通分量数）。
func (u *UF) CountRoots() int {
	c := 0
	for i := range u.Parent {
		if u.Parent[i] == i {
			c++
		}
	}
	return c
}
