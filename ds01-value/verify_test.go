// ds01《Go 的数据结构观》讲稿事实核验门禁
// 规则：go test -v 必须全部 PASS，否则该集不得进入渲染（对照 C++ 技术文档第七节）
package ds01value

import (
	"fmt"
	"os"
	"sync"
	"testing"
	"unsafe"
)

// ---- 讲稿第 4/5/6 页：示例一，值传递 vs 指针传递 ----
type Point struct{ X, Y int }

func moveByValue(p Point)    { p.X += 100 }
func moveByPointer(p *Point) { p.X += 100 }

func TestExample1_ValueVsPointer(t *testing.T) {
	p := Point{X: 1, Y: 2}
	moveByValue(p)
	if p.X != 1 {
		t.Fatalf("值传递后 p.X=%d，讲稿宣称 1", p.X)
	}
	moveByPointer(&p)
	if p.X != 101 {
		t.Fatalf("指针传递后 p.X=%d，讲稿宣称 101", p.X)
	}
	t.Logf("✓ 值传递后 p.X=1，指针传递后 p.X=101")
}

// ---- 讲稿第 2/7/8/9 页：示例二，切片头共享与扩容断开 ----
func TestExample2_ShareThenDetach(t *testing.T) {
	s := []int{1, 2, 3}
	head := s // 复制切片头，共享底层数组
	head[0] = 99
	if s[0] != 99 {
		t.Fatalf("改 head[0] 后 s[0]=%d，讲稿宣称 99（共享）", s[0])
	}
	head = append(head, 4) // len 3 = cap 3，触发扩容
	if len(s) != 3 || len(head) != 4 {
		t.Fatalf("append 后 len(s)=%d len(head)=%d，讲稿宣称 3 4", len(s), len(head))
	}
	if s[0] != 99 || head[0] != 99 {
		t.Fatalf("扩容拷贝后元素应保留：s[0]=%d head[0]=%d", s[0], head[0])
	}
	// &head[0] == &s[0] 必须为 false（扩容换了底层数组）
	if &head[0] == &s[0] {
		t.Fatal("扩容后 &head[0]==&s[0] 为 true，讲稿宣称 false（已断开）")
	}
	// 讲稿留的练习：cap 8 时 append 不扩容，取地址比较应为 true
	s2 := make([]int, 0, 8)
	s2 = append(s2, 1, 2, 3)
	h2 := s2
	h2 = append(h2, 4)
	if &h2[0] != &s2[0] {
		t.Fatal("cap 足够时 append 不应扩容，&h2[0] 应等于 &s2[0]")
	}
	t.Log("✓ 改元素共享(99)、扩容后 len 3/4 且取地址 false；cap 8 练习为 true")
}

// ---- 讲稿第 7 页：切片头三个机器字 ----
func TestSliceHeader_ThreeWords(t *testing.T) {
	var s []int
	want := uintptr(3 * 8) // amd64 上一个机器字 8 字节
	if unsafe.Sizeof(s) != want {
		t.Fatalf("unsafe.Sizeof([]int)=%d，讲稿宣称 3 个机器字=%d", unsafe.Sizeof(s), want)
	}
	t.Logf("✓ 切片头 = %d 字节 = 指针/len/cap 三字段", unsafe.Sizeof(s))
}

// ---- 讲稿第 10 页：零值可用 ----
func TestZeroValues(t *testing.T) {
	// nil slice 可直接 append
	var s []int
	s = append(s, 1, 2)
	if len(s) != 2 {
		t.Fatalf("nil slice append 后 len=%d，讲稿宣称 2", len(s))
	}

	// nil map 读缺失键返回零值
	var m map[string]int
	if v := m["k"]; v != 0 {
		t.Fatalf("nil map 读缺失键=%d，讲稿宣称 0", v)
	}

	// nil map 写入必须 panic
	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("nil map 写入未 panic，讲稿宣称必 panic")
			}
		}()
		m["k"] = 1
	}()

	// 零值 WaitGroup 直接 Add/Wait
	var wg sync.WaitGroup
	done := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		close(done)
	}()
	wg.Wait()
	<-done
	t.Log("✓ nil slice 可 append；nil map 读返回 0、写 panic；零值 WaitGroup 可用")
}

// ---- 讲稿第 10 页补充：nil channel 永久阻塞（用 select default 验证非就绪，不真阻塞测试） ----
func TestNilChannelNeverReady(t *testing.T) {
	var ch chan int
	select {
	case <-ch:
		t.Fatal("nil channel 竟就绪，讲稿宣称永久阻塞")
	default:
	}
	t.Log("✓ nil channel 既不可读也不可写（select 非就绪）")
}

func TestMain(m *testing.M) {
	code := m.Run()
	if code == 0 {
		fmt.Println("RESULT: ALL PASS —— ds01 讲稿全部代码事实核验通过")
	}
	os.Exit(code)
}
