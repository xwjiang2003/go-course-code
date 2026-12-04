# ds08-stack：栈、调用栈与逃逸分析

第 08 集配套实验。环境：Go 1.25.14 / Windows amd64 / Core Ultra 5 338H。
所有数字为 `go test -bench . -benchmem -count=5 -benchtime=200ms` 的**五轮中位数**，原始输出见 `bench_raw.txt`。

## 1. 数组栈 vs 链式栈（各压入/弹出 4096 次）

| 实现 | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `ArrayStack[int]`（预分配 4096） | 8,964 | 0 | **0** |
| `LinkedStack[int]` | 103,978 | 65,536 | **4,096** |

数组栈快 **11.6 倍**。链式栈每一次 push 都要分配一个节点，代价是 `stackN` 次堆分配；
数组栈只要容量够，push/pop 全是切片末尾的指针移动。

> 这不是说链式栈永远差——它不需要预知容量。但在容量可知、元素为小类型时，
> 预分配的数组栈是压倒性的。

## 2. 留栈 vs 逃逸：同一个局部变量，两种命运

| 写法 | ns/op | allocs/op | 编译器 |
|---|---:|---:|---|
| `NoEscapeValue` 只返回值 | 0.43 | 0 | 留在栈上 |
| `EscapeReturnPtr` 返回局部指针 | 11.79 | 1 | `moved to heap: x` |
| `NoEscapeStructOnly` 只读字段 | 0.38 | 0 | 留在栈上 |
| `EscapeStructPtr` 返回局部结构体指针 | 19.38 | 1 | `&Sample{...} escapes to heap` |

标量慢 **27 倍**，结构体慢 **51 倍**。逃逸不是「多一次拷贝」这么便宜——
它把一次栈上的指针移动，变成一次堆分配 + 后续 GC 要扫描的对象。

## 3. 递归压栈

| 深度 | ns/op | allocs/op |
|---:|---:|---:|
| 8 | 14.5 | 0 |
| 64 | 124.6 | 0 |
| 256 | 770.3 | 0 |

压栈本身不产生堆分配。栈帧在 goroutine 自己的可增长栈上，不在堆上。

`trace_raw.txt` 记录的是 `runtime.Stack` 返回的 **traceback 文本长度**
（深度 1 → 128 时 468 → 15,324 字节），它只能作为「调用帧数增长」的间接度量，**不是栈大小**。
Go 新 goroutine 的初始栈为 2KB、按需增长，这是运行时设计值，不从该函数读取。

## 4. 怎么看逃逸

```bash
go build -gcflags='-m -m' ./... 2>&1 | tee escape_raw.txt
```

输出里有两类措辞，含义不同：

- `moved to heap: x` —— 变量 `x` 本身从栈搬到堆（返回局部指针、闭包捕获变量）。
- `v escapes to heap` —— 值逃逸到堆（接口装箱、返回局部切片的底层数组）。

`flow:` 缩进行告诉你「谁把变量递给了谁」：箭头终点是 `~r0`（返回值）或 `{heap}`，就说明它活不过这次调用。

## 5. 门禁

```bash
gofmt -l .            # 必须无输出
go vet ./...
go build ./...
go test -v ./...      # 末尾输出 RESULT: ALL PASS
```

`verify_test.go` 断言：数组栈零分配且至少快 5 倍、链式栈每轮 4096 次分配、
逃逸版本各 1 次分配且慢 10 倍以上、递归零分配、traceback 随深度单调增长、
逃逸输出覆盖 5 类样本。数字变了先跑实验再改讲稿，不要反过来。
