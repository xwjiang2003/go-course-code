// Package ds05array 是第 05 集「数组与切片」的讲稿代码。
// 全片围绕一个隐喻：数组是整条内存带本身，切片是覆盖在带上的窗口卡片。
package ds05array

import "unsafe"

// SliceHeaderShape 展示切片描述符的三个字段：数据指针、长度、容量。
// 讲稿事实：unsafe.Sizeof 一个切片恰好是三个机器字。
type SliceHeaderShape struct {
	Ptr uintptr
	Len int
	Cap int
}

// SliceDesc 返回切片的 ptr/len/cap，供讲稿与门禁共同引用，避免两处重复定义。
func SliceDesc(s []int) (ptr uintptr, length int, capacity int) {
	h := (*SliceHeaderShape)(unsafe.Pointer(&s))
	return h.Ptr, h.Len, h.Cap
}

// Sizes 返回讲稿里出现的三个尺寸事实。
func Sizes() (sliceBytes, arr3Bytes, ptrBytes uintptr) {
	return unsafe.Sizeof([]int{}), unsafe.Sizeof([3]int{}), unsafe.Sizeof(uintptr(0))
}

// AssignArray 演示数组赋值是整块拷贝：改副本不影响原件。
func AssignArray() (orig [3]int, copyArr [3]int) {
	orig = [3]int{1, 2, 3}
	copyArr = orig
	copyArr[0] = 99
	return
}

// AssignSlice 演示切片赋值只拷贝描述符：改副本会影响原件。
func AssignSlice() (orig []int, copySlice []int) {
	orig = []int{1, 2, 3}
	copySlice = orig
	copySlice[0] = 99
	return
}

// Reslice 返回 s[1:3] 的窗口描述，讲稿用它说明 slicing 零拷贝。
func Reslice(s []int) []int {
	return s[1:3]
}

// FullCap 返回 s[:cap(s)]，讲稿用它说明 len 之外的隐藏房间。
func FullCap(s []int) []int {
	return s[:cap(s)]
}

// AppendBeyondCap 返回 append 后的结果；调用方用 SliceDesc 比对 ptr 判断是否搬家。
func AppendBeyondCap(s []int, v int) []int {
	return append(s, v)
}

// Big 用作数组按值传参的载体，1MB 数组 = 131072 个 int（int64 平台）。
const BigLen = 128 * 1024

type BigArray [BigLen]int

// PassArrayByValue 强制数组按值传参，讲稿用它说明复制代价。
func PassArrayByValue(a BigArray) int {
	return a[0]
}

// PassSliceByValue 传切片描述符，讲稿用它说明只复制 24 字节。
func PassSliceByValue(s []int) int {
	return s[0]
}
