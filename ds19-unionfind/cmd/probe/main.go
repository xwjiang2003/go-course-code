// probe 输出并查集实测数据（路径压缩拍平、按秩合并树高、find 访问节点数）。
// 用 go build -o bin 后执行，别用 go run（会包装子进程退出码）。
package main

import (
	"fmt"
	"os"

	uf "ds19-unionfind"
)

// xorshift 可复现随机源
type rng struct{ s uint64 }

func (r *rng) next() uint64 {
	x := r.s
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	r.s = x
	return x
}

func main() {
	f, err := os.Create("probe_raw.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	p := func(format string, a ...any) {
		fmt.Printf(format, a...)
		fmt.Fprintf(f, format, a...)
	}

	p("=== ds19 并查集实测（本机 xorshift 可复现）===\n\n")

	// 1) 路径压缩拍平：构造一条 4 层长链 3->2->1->0，find(3) 后看树高
	chain := uf.New(4, uf.Compress)
	chain.Parent[1] = 0
	chain.Parent[2] = 1
	chain.Parent[3] = 2 // 链 3->2->1->0，高度 3
	hBefore := chain.MaxHeight()
	chain.FindCompress(3)
	hAfter := chain.MaxHeight()
	p("[路径压缩拍平]\n链 3->2->1->0 树高 before=%d after=%d\n", hBefore, hAfter)

	// 2) 100 万元素顺序合并后的最大树高（MaxHeight 已改 O(n) + memo）
	// union(i+1, i)：把旧树的根挂到新节点下 → 朴素版长链；
	// union(i, i+1) 每次把新节点挂到根 0，只会得到星形（树高 1）。
	const N = 1_000_000
	naive := uf.New(N, uf.Naive)
	comp := uf.New(N, uf.Compress)
	rank := uf.New(N, uf.ByRank)
	for i := 0; i+1 < N; i++ {
		naive.Union(i+1, i)
		comp.Union(i+1, i)
		rank.Union(i+1, i)
	}
	p("\n[合并 %d 元素后最大树高]\n", N)
	p("朴素(无压缩无秩)=%d  只路径压缩=%d  压缩+按秩=%d\n",
		naive.MaxHeight(), comp.MaxHeight(), rank.MaxHeight())

	// 3) find 访问节点数：朴素链上 find 全元素是 O(n²)，规模收到 2 万。
	const M = 20_000
	naive2 := uf.New(M, uf.Naive)
	comp2 := uf.New(M, uf.Compress)
	rank2 := uf.New(M, uf.ByRank)
	for i := 0; i+1 < M; i++ {
		naive2.Union(i+1, i)
		comp2.Union(i+1, i)
		rank2.Union(i+1, i)
	}
	for _, u := range []*uf.UF{naive2, comp2, rank2} {
		for i := 0; i < M; i++ {
			u.Find(i)
		}
	}
	p("\n[对 %d 个元素各 find 一次，累计访问节点数 Steps]\n", M)
	p("朴素=%d  只路径压缩=%d  压缩+按秩=%d\n",
		naive2.Steps, comp2.Steps, rank2.Steps)
	p("朴素/压缩=%.2f 倍  朴素/(压缩+按秩)=%.2f 倍\n",
		float64(naive2.Steps)/float64(comp2.Steps),
		float64(naive2.Steps)/float64(rank2.Steps))

	// 4) 连通分量计数：顺序 union 后应只剩 1 个分量
	p("\n[连通分量]\n%d 元素顺序 union 后：分量数=%d（应为 1）\n",
		N, rank.CountRoots())
}
