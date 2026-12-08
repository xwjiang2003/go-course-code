// crash 是可复现「concurrent map writes / read and map write」的子进程。
// 由 cmd/trace 以独立进程启动，捕获 stderr 与退出码——fatal error 会让整个进程
// 直接 exit(2)，任何 defer/recover 都来不及执行，这正是本集要实证的核心。
package main

import (
	"fmt"
	"os"
	"sync"
)

func main() {
	mode := "write"
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}

	// 顶层 recover：如果 fatal error 能被拦，这句会打印 SURVIVED。
	// 实测不会——fatal error 绕过 panic/recover 机制。
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "RECOVERED: %v\n", r)
		}
	}()

	m := make(map[string]int)
	var wg sync.WaitGroup

	switch mode {
	case "write":
		// 写写并发：两个 goroutine 同时写同一个 map。
		for g := 0; g < 2; g++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for i := 0; i < 20000; i++ {
					m[fmt.Sprintf("key-%d-%d", id, i)] = i
				}
			}(g)
		}
	case "readwrite":
		// 读写并发：一边读一边写，触发 hashWriting 标志检查。
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 20000; i++ {
				m[fmt.Sprintf("key-%d", i)] = i
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 20000; i++ {
				_ = m[fmt.Sprintf("key-%d", i)]
			}
		}()
	default:
		fmt.Fprintln(os.Stderr, "unknown mode:", mode)
		os.Exit(3)
	}

	wg.Wait()
	fmt.Println("SURVIVED") // 只有当没有 fatal error 时才会到达
}
