package ds24

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"sort"
	"testing"
)

var (
	sinkInt  int
	sinkBool bool
	sinkSwap func(int, int)
	sinkPair []Pair
)

const benchN = 1000

func benchIntAPI(b *testing.B, n int, fn func([]int)) {
	base := MakeRandom(n, 42)
	data := make([]int, n)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		copy(data, base)
		b.StartTimer()
		fn(data)
	}
}

func BenchmarkAPIInt(b *testing.B) {
	for _, n := range []int{2000, 100000} {
		tag := fmt.Sprintf("n%d", n)
		b.Run("Ints/"+tag, func(b *testing.B) {
			benchIntAPI(b, n, func(a []int) { sort.Ints(a) })
		})
		b.Run("SlicesSort/"+tag, func(b *testing.B) {
			benchIntAPI(b, n, func(a []int) { slices.Sort(a) })
		})
		b.Run("Slice/"+tag, func(b *testing.B) {
			benchIntAPI(b, n, func(a []int) {
				sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
			})
		})
		b.Run("SortInterface/"+tag, func(b *testing.B) {
			benchIntAPI(b, n, func(a []int) { sort.Sort(intSlice(a)) })
		})
	}
}

func benchPairAPI(b *testing.B, n int, fn func([]Pair)) {
	base := MakePairs(n, 10)
	// 打乱 key，避免输入已按 key 有序
	r := MakeRandom(n, 7)
	for i := range base {
		base[i].Key = r[i] % 10
	}
	data := make([]Pair, n)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		copy(data, base)
		b.StartTimer()
		fn(data)
	}
}

func BenchmarkAPIPair(b *testing.B) {
	for _, n := range []int{2000, 100000} {
		tag := fmt.Sprintf("n%d", n)
		b.Run("Slice/"+tag, func(b *testing.B) {
			benchPairAPI(b, n, func(p []Pair) {
				sort.Slice(p, func(i, j int) bool { return p[i].Key < p[j].Key })
			})
		})
		b.Run("SliceStable/"+tag, func(b *testing.B) {
			benchPairAPI(b, n, func(p []Pair) {
				sort.SliceStable(p, func(i, j int) bool { return p[i].Key < p[j].Key })
			})
		})
		b.Run("Stable/"+tag, func(b *testing.B) {
			benchPairAPI(b, n, func(p []Pair) { sort.Stable(byKey(p)) })
		})
		b.Run("SlicesSortStableFunc/"+tag, func(b *testing.B) {
			benchPairAPI(b, n, func(p []Pair) {
				slices.SortStableFunc(p, func(x, y Pair) int { return cmp.Compare(x.Key, y.Key) })
			})
		})
	}
}

//go:noinline
func callLess(less func(i, j int) bool, i, j int) bool { return less(i, j) }

//go:noinline
func callSwap(swap func(i, j int), i, j int) { swap(i, j) }

// 把「入口一次反射」和「每次比较/交换的间接调用」拆开计量（单位 ns/op，注意 ops 含义见注释）。
func BenchmarkLayer(b *testing.B) {
	a := MakeRandom(4096, 42)
	less := func(i, j int) bool { return a[i] < a[j] }
	swap := reflect.Swapper(a) // sort.Slice 入口一次生成，不进入每次交换

	b.Run("DirectLess", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for k := 0; k < benchN; k++ {
				sinkBool = a[k&4095] < a[(k+1)&4095]
			}
		}
	})
	b.Run("ClosureLess", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for k := 0; k < benchN; k++ {
				sinkBool = callLess(less, k&4095, (k+1)&4095)
			}
		}
	})
	b.Run("DirectSwap", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for k := 0; k < benchN; k++ {
				x, y := k&4095, (k+1)&4095
				a[x], a[y] = a[y], a[x]
			}
		}
	})
	b.Run("ClosureSwap", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			for k := 0; k < benchN; k++ {
				callSwap(swap, k&4095, (k+1)&4095)
			}
		}
	})
	// 每次迭代做 1 次反射 Swapper 构造（ops = 次）
	b.Run("ReflectSwapperOnce", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkSwap = reflect.Swapper(a)
		}
	})
	// 每次迭代做 1 次反射 Swapper 构造 + 1 次交换（ops = 次）
	b.Run("ReflectSwapperOnceAndSwap", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkSwap = reflect.Swapper(a)
			sinkSwap(i&4095, (i+1)&4095)
		}
	})
}
