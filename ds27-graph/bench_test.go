package ds27

import "testing"

//go:noinline
func opaque(x int) int { return x }

//go:noinline
func scanMatrix(m []int8) int {
	s := 0
	for _, v := range m {
		s += int(v)
	}
	return s
}

//go:noinline
func scanAdj(adj [][]int) int {
	s := 0
	for i := range adj {
		for range adj[i] {
			s++
		}
	}
	return s
}

// 固定稀疏度：m = 2n 条无向边（弧数 = 4n）
func makeSparse(n int) (*Graph, []int8) {
	g := NewGraph(n, false)
	mat := make([]int8, n*n)
	for i := 0; i < 2*n; i++ {
		u := (i * 7919) % n
		v := (u + 1 + i%7) % n
		g.AddEdge(u, v)
		mat[u*n+v] = 1
		mat[v*n+u] = 1
	}
	return g, mat
}

func BenchmarkScanMatrix(b *testing.B) {
	for _, n := range []int{100, 1000, 3000} {
		b.Run(fmtN(n), func(b *testing.B) {
			_, mat := makeSparse(n)
			b.ReportAllocs()
			b.ResetTimer()
			s := 0
			for i := 0; i < b.N; i++ {
				s += opaque(scanMatrix(mat))
			}
			if s == 0 {
				b.Fatal("unexpected zero")
			}
		})
	}
}

func BenchmarkScanAdj(b *testing.B) {
	for _, n := range []int{100, 1000, 3000} {
		b.Run(fmtN(n), func(b *testing.B) {
			g, _ := makeSparse(n)
			b.ReportAllocs()
			b.ResetTimer()
			s := 0
			for i := 0; i < b.N; i++ {
				s += opaque(scanAdj(g.Adj))
			}
			if s == 0 {
				b.Fatal("unexpected zero")
			}
		})
	}
}

// 构建阶段的真实内存分配（B/op 即单次构建的堆字节数）
func BenchmarkBuildMatrix(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmtN(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				mat := make([]int8, n*n)
				mat[0] = 1
				_ = opaque(int(mat[0]))
			}
		})
	}
}

func BenchmarkBuildAdj(b *testing.B) {
	for _, n := range []int{1000, 10000} {
		b.Run(fmtN(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				g := NewGraph(n, false)
				for j := 0; j < 2*n; j++ {
					u := (j * 7919) % n
					v := (u + 1 + j%7) % n
					g.AddEdge(u, v)
				}
				_ = opaque(g.ArcCount())
			}
		})
	}
}

func fmtN(n int) string {
	switch n {
	case 100:
		return "n100"
	case 1000:
		return "n1000"
	case 3000:
		return "n3000"
	case 10000:
		return "n10000"
	default:
		return "n"
	}
}
