// cmd/memset 实测 map[int]struct{} 每元素内存并外推到 10 亿元素，
// 同时实测 10 亿 bit 位图的真实占用。讲稿数字只引用本程序输出。
package main

import (
	"fmt"
	"runtime"
)

// heapAlloc 先 GC 再读 HeapAlloc，避免上一轮对象干扰。
func heapAlloc() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func main() {
	fmt.Println("=== map[int]struct{} 逐规模实测（Go " + runtime.Version() + "）===")
	fmt.Println("n\theapDelta(B)\tperElem(B)\textrapolate1e9(GB)")
	for _, n := range []int{1_000_000, 2_000_000, 4_000_000, 8_000_000} {
		base := heapAlloc()
		m := make(map[int]struct{}, n)
		for i := 0; i < n; i++ {
			m[i] = struct{}{}
		}
		cur := heapAlloc()
		runtime.KeepAlive(m)
		delta := cur - base
		per := float64(delta) / float64(n)
		extGB := per * 1e9 / 1e9
		fmt.Printf("%d\t%d\t%.2f\t%.2f\n", n, delta, per, extGB)
	}

	fmt.Println("=== 10 亿 bit 位图实测 ===")
	const N = 1_000_000_000
	base := heapAlloc()
	bits := make([]byte, (N+7)/8)
	cur := heapAlloc()
	runtime.KeepAlive(bits)
	delta := cur - base
	fmt.Printf("bitset 10亿bit: heapDelta=%d B = %.2f MB (十进制) = %.2f MiB\n",
		delta, float64(delta)/1e6, float64(delta)/(1024*1024))
	// 实际写入验证位图可用（第 0 / 第 1 / 第 N-1 位）。
	bits[0] |= 1 << 0
	bits[0] |= 1 << 1
	bits[(N-1)/8] |= 1 << uint((N-1)%8)
	fmt.Printf("set bit0=%v bit1=%v bit(N-1)=%v\n",
		bits[0]&1 != 0, bits[0]&2 != 0, bits[(N-1)/8]&(1<<uint((N-1)%8)) != 0)
}
