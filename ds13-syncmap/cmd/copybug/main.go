// copybug 演示 sync.Map 复制后的陷阱：零值可用，但复制使用过的 Map 是 bug。
// go vet 的 copylocks 检查会报警——本程序故意保留复制以作证据。
package main

import (
	"fmt"
	"sync"
)

func main() {
	var original sync.Map
	original.Store("k", 1)

	// 错误：复制一个已经用过的 Map。vet copylocks 会报 "assignment copies lock value"。
	copied := original
	copied.Store("k2", 2)

	_, inOriginal := original.Load("k2")
	fmt.Printf("original 里能看到 k2 吗？%v\n", inOriginal)
	fmt.Println("无论结果如何都别依赖：dirty 是 map，浅拷贝后两份可能共享底层，行为未定义。")
	fmt.Println("官方注释：The zero Map is empty and ready for use. A Map must not be copied after first use.")
}
