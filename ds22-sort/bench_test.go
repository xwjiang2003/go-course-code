package sortlib

import (
	"math/rand"
	"sort"
	"testing"
)

func benchArr(n int) []int {
	r := rand.New(rand.NewSource(7))
	a := make([]int, n)
	for i := range a {
		a[i] = r.Intn(1 << 20)
	}
	return a
}

// 小规模：插入排序 vs 标准库 sort.Ints，看插入是否在小区间反超。
func BenchmarkSmallN(b *testing.B) {
	for _, n := range []int{8, 16, 32, 64, 128, 1024} {
		src := benchArr(n)
		b.Run("insert_n"+itoa(n), func(b *testing.B) {
			a := make([]int, n)
			for i := 0; i < b.N; i++ {
				copy(a, src)
				InsertionSort(a)
			}
		})
		b.Run("stdsort_n"+itoa(n), func(b *testing.B) {
			a := make([]int, n)
			for i := 0; i < b.N; i++ {
				copy(a, src)
				sort.Ints(a)
			}
		})
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
