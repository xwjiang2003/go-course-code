package ds11map

import "unsafe"

// hmap 是 Go 经典 map 运行时头部（Go 1.24 以前 / GOEXPERIMENT=noswissmap）。
// 字段顺序照抄 runtime/map.go，用 unsafe 只读地把任意 map 的头interpret出来。
type Hmap struct {
	Count      int
	Flags      uint8
	B          uint8
	Noverflow  uint16
	Hash0      uint32
	Buckets    unsafe.Pointer
	Oldbuckets unsafe.Pointer
	Nevacuate  uintptr
	Extra      unsafe.Pointer
}

// HmapOf 把任意 map 的头指针取出来（底层 map 变量本身就是 *hmap）。
func HmapOf[M ~map[K]V, K comparable, V any](m M) *Hmap {
	return (*Hmap)(unsafe.Pointer(*(*unsafe.Pointer)(unsafe.Pointer(&m))))
}

// BucketSize 是 map[string]int 的 bmap 大小：
// tophash[8] + keys[8]*16 + values[8]*8 + overflow*8 = 208。
const BucketSize = 8 + 8*16 + 8*8 + 8

const (
	offTophash  = 0
	offKeys     = 8
	offValues   = 8 + 8*16
	offOverflow = 8 + 8*16 + 8*8
	// tophash 特殊值
	emptyRest  = 0
	evacuatedX = 2 // 已搬到新数组的低位桶（同一 index）
	evacuatedY = 3 // 已搬到新数组的高位桶（index + 2^(oldB)）
)

// BucketAt 返回 buckets 数组第 i 个桶的地址。
func BucketAt(base unsafe.Pointer, i int) unsafe.Pointer {
	return unsafe.Pointer(uintptr(base) + uintptr(i)*BucketSize)
}

// TophashOf 返回桶的 8 个 tophash。
func TophashOf(bp unsafe.Pointer) [8]uint8 {
	return *(*[8]uint8)(unsafe.Pointer(uintptr(bp) + offTophash))
}

// KeyAt 返回桶第 j 个 key（只在前缀匹配时有效）。
func KeyAt(bp unsafe.Pointer, j int) string {
	return *(*string)(unsafe.Pointer(uintptr(bp) + offKeys + uintptr(j)*16))
}

// ValueAt 返回桶第 j 个 value。
func ValueAt(bp unsafe.Pointer, j int) int {
	return *(*int)(unsafe.Pointer(uintptr(bp) + offValues + uintptr(j)*8))
}

// OverflowOf 返回桶的溢出桶指针（nil 表示没有链）。
func OverflowOf(bp unsafe.Pointer) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(uintptr(bp) + offOverflow))
}

// BucketCount 返回 2^B。
func BucketCount(B uint8) int { return 1 << B }

// FindSlot 在指定桶数组里查 key，返回桶号与槽号；找不到返回 (-1,-1)。
// old=true 时查 oldbuckets，桶数按 2^(B-1) 计。
func FindSlot(m map[string]int, key string, old bool) (int, int) {
	h := HmapOf(m)
	base, nb := h.Buckets, BucketCount(h.B)
	if old {
		if h.Oldbuckets == nil {
			return -1, -1
		}
		base, nb = h.Oldbuckets, BucketCount(h.B-1)
	}
	for i := 0; i < nb; i++ {
		bp := BucketAt(base, i)
		// 沿溢出链找
		for bp != nil {
			tops := TophashOf(bp)
			for j := 0; j < 8; j++ {
				if tops[j] >= 5 && KeyAt(bp, j) == key {
					return i, j
				}
			}
			bp = OverflowOf(bp)
		}
	}
	return -1, -1
}
