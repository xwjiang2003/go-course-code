package unionfind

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

// 造一条长链：parent[i] = i-1，find(n-1) 要走 n 步（最坏情况）。
func chainUF(n int, mode Mode) *UF {
	u := New(n, mode)
	for i := 1; i < n; i++ {
		u.Parent[i] = i - 1
	}
	return u
}

func median(d []time.Duration) time.Duration {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2]
}

// BenchmarkFindChain 对一条 1 万长链反复 find(末端)：朴素每次走 1 万步；
// 压缩第一次走完后续都接近 O(1)；按秩对单链无加成但压缩仍生效。
func BenchmarkFindChain(b *testing.B) {
	const n = 10_000
	for _, tc := range []struct {
		name string
		mode Mode
	}{
		{"naive", Naive},
		{"compress", Compress},
		{"byrank", ByRank},
	} {
		b.Run(tc.name, func(b *testing.B) {
			u := chainUF(n, tc.mode)
			target := n - 1
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				u.Find(target)
			}
		})
	}
}

// TestBenchRaw 输出可复核的中位数耗时到 bench_raw.txt（go test -run TestBenchRaw -v）。
func TestBenchRaw(t *testing.T) {
	const n = 20_000
	const rounds = 5
	results := make(map[string][]time.Duration)
	for _, tc := range []struct {
		name string
		mode Mode
	}{
		{"naive", Naive},
		{"compress", Compress},
		{"byrank", ByRank},
	} {
		for r := 0; r < rounds; r++ {
			u := chainUF(n, tc.mode)
			start := time.Now()
			for k := 0; k < n; k++ {
				u.Find(n - 1)
			}
			results[tc.name] = append(results[tc.name], time.Since(start))
		}
	}
	med := map[string]time.Duration{}
	for k, v := range results {
		med[k] = median(v)
	}
	line := fmt.Sprintf("链长=%d，每轮 find 末端 %d 次，count=%d 取中位数\n", n, n, rounds)
	line += fmt.Sprintf("朴素=%v  路径压缩=%v  压缩+按秩=%v\n",
		med["naive"], med["compress"], med["byrank"])
	line += fmt.Sprintf("朴素/压缩=%.2f 倍  朴素/(压缩+按秩)=%.2f 倍\n",
		float64(med["naive"])/float64(med["compress"]),
		float64(med["naive"])/float64(med["byrank"]))
	t.Log("\n" + line)
}
