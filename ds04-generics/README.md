# ds04-generics · 第 04 集讲稿代码门禁

本目录是《Go 数据结构与底层原理》第 04 集「泛型写容器，比 interface{} 快在哪」的**讲稿事实核验门禁**。`verify_test.go` 不只测函数输出，还解析 `bench_raw.txt` 与 `size_raw.txt`，断言视频里说的每一个数字都来自这一轮实测。

## 文件

| 文件 | 作用 |
|---|---|
| `stack.go` | 泛型栈 `Stack[T]` 与 `any` 栈 `AnyStack` |
| `bench_test.go` | 6 组 benchmark：int / Pair / string × 泛型 / any |
| `bench_raw.txt` | `-count=5 -benchtime=200ms` 原始记录，视频数字唯一来源 |
| `size_raw.txt` | `go build -ldflags="-s -w"` 的二进制体积实测 |
| `cmd/scale{1,4,16,32}` | 泛型实例化 1/4/16/32 种类型的体积样本 |
| `cmd/anyscale32` | `any` 版存 32 种类型的公平对照样本 |
| `_gen_size_samples.py` / `_gen_anyscale.py` | 体积样本生成脚本 |
| `verify_test.go` | G1 门禁 |

## 实测结论（Go 1.25.14 / Core Ultra 5 338H）

1000 次 push+pop 往返，5 轮中位数：

| 类型 | 泛型 | `any` | 加速 | 分配 |
|---|---|---|---|---|
| int | 1777 ns | 10299 ns | 5.8× | 0 vs 1000 allocs |
| Pair (16B) | 1549 ns | 14078 ns | 9.1× | 0 vs 1000 allocs |
| string | 2325 ns | 18418 ns | 7.9× | 0 vs 1000 allocs |

二进制体积（`go build -ldflags="-s -w"`）：

| 样本 | 字节 |
|---|---|
| `any` 栈，32 种类型 | 1,604,096 |
| 泛型栈，32 种类型 | 1,605,120（+1,024，+0.06%） |
| 泛型栈，1 种类型 | 1,587,200（比 `any` 还小 10,752） |

**诚实结论**：泛型每实例化一种类型约多 578 字节；32 种类型也只多 1KB，远没有「泛型让二进制翻倍」那么夸张。性能收益是实打实的，代价是编译期代码生成，不是运行期。

## 三个 benchmark 陷阱（都已踩过并修掉）

1. **Sink 写成 `any`**：泛型版也会被自己的 Sink 装箱，得出「泛型也 1000 allocs」的假结论。Sink 必须和被测元素同类型。
2. **在 benchmark 里生成字符串**：`fmt.Sprintf` 的成本混进栈操作。字符串要预生成。
3. **用常量测装箱**：`AllocsPerRun` 里 `any(10000)` 会被编译器内联成静态数据，测出 0 allocs。要用全局变量做源，或直接从 benchmark 的 `ReportAllocs` 读数。

另外：`Pair` 必须定义在 `stack.go` 而不是 `bench_test.go`，否则 `go build ./...` 找不到类型。

## 门禁

```bash
go test -v ./...   # 输出 RESULT: ALL PASS
go vet ./...
gofmt -l .         # 必须无输出
go build ./...
```
