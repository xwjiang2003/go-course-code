package ds05array

import (
	"fmt"
	"math/rand"
	"testing"
)

// SinkInt 必须与被测元素同类型，否则会人为制造装箱，污染结果。
var SinkInt int

// ---- 实验一：顺序访问 vs 随机访问（cache locality）----

const walkN = 1 << 16 // 64K 个 int = 512KB，超过典型 L2、落入 L3 区间

func makeWalkData() []int {
	d := make([]int, walkN)
	for i := range d {
		d[i] = i
	}
	return d
}

func BenchmarkSequential(b *testing.B) {
	d := makeWalkData()
	b.ReportAllocs()
	b.ResetTimer()
	sum := 0
	for i := 0; i < b.N; i++ {
		for j := 0; j < walkN; j++ {
			sum += d[j]
		}
	}
	SinkInt = sum
}

func BenchmarkRandom(b *testing.B) {
	d := makeWalkData()
	idx := make([]int, walkN)
	r := rand.New(rand.NewSource(1))
	for i := range idx {
		idx[i] = r.Intn(walkN)
	}
	b.ReportAllocs()
	b.ResetTimer()
	sum := 0
	for i := 0; i < b.N; i++ {
		for j := 0; j < walkN; j++ {
			sum += d[idx[j]]
		}
	}
	SinkInt = sum
}

// ---- 实验二：小数组按值传 vs 传切片 ----

type SmallArray [4]int

//go:noinline
func passSmallArray(a SmallArray) int { return a[0] + a[3] }

//go:noinline
func passSmallSlice(s []int) int { return s[0] + s[3] }

func BenchmarkSmallArrayByValue(b *testing.B) {
	a := SmallArray{1, 2, 3, 4}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		SinkInt = passSmallArray(a)
	}
}

func BenchmarkSmallSlice(b *testing.B) {
	s := []int{1, 2, 3, 4}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		SinkInt = passSmallSlice(s)
	}
}

// ---- 实验三：大数组赋值 vs 切片赋值 ----

var bigSrc BigArray
var bigSink BigArray
var sliceSink []int

func BenchmarkBigArrayAssign(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		bigSink = bigSrc
	}
}

func BenchmarkSliceAssign(b *testing.B) {
	s := make([]int, BigLen)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sliceSink = s
	}
}

// ---- 实验四：slicing 本身 ----

func BenchmarkReslice(b *testing.B) {
	s := make([]int, 1024)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sliceSink = s[1:3]
	}
}

// ---- 基准测试可读性：把参数打进名字，便于 raw 记录 ----

func BenchmarkWalkSizes(b *testing.B) {
	for _, n := range []int{1 << 10, 1 << 14, 1 << 18} {
		n := n
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			d := make([]int, n)
			for i := range d {
				d[i] = i
			}
			b.ReportAllocs()
			sum := 0
			for i := 0; i < b.N; i++ {
				for j := 0; j < n; j++ {
					sum += d[j]
				}
			}
			SinkInt = sum
		})
	}
}
