# ds06-append · slice 扩容源码拆解讲稿门禁

本目录是第 06 集的**讲稿事实核验门禁**：讲稿里每个 cap 数字、每句源码结论、每个性能倍率，都必须能在这里跑出来。

## 文件

| 文件 | 用途 |
|---|---|
| `growslice_trace.go` | cap 序列追踪、`NextCapModel`（Go 1.25 `nextslicecap` 的 Go 层等价实现）、地址追踪 |
| `cmd/trace/main.go` | 打印三种元素类型的 cap 序列、批量 append 结果、源码公式对照、地址变化 |
| `trace_raw.txt` | 本机 Go 1.25.14 实测原始输出 |
| `bench_test.go` | 预分配 vs 不预分配（1000 / 10000）、批量 append vs 逐个 append |
| `bench_raw.txt` | `-count=5 -benchtime=200ms` 五轮原始输出 |
| `verify_test.go` | 讲稿全部事实的断言，`RESULT: ALL PASS` 才允许渲染 |

## 关键事实（Go 1.25.14）

### cap 序列（逐个 append 到 1300）

| 元素类型 | cap 序列 |
|---|---|
| `[]int`（8B） | 0,4,8,16,32,64,128,256,512,**848**,1280,1792 |
| `[]byte`（1B） | 0,32,64,128,256,512,**896**,1408 |
| `[]Pair`（16B） | 0,2,4,8,16,32,64,128,256,512,848,1280,1792 |

`runtime/slice.go` 的真实逻辑（**不是**教科书说的"超过 1024 才 1.25 倍"）：

```go
const threshold = 256
if oldCap < threshold { return doublecap }   // 256 之前翻倍
for {
    newcap += (newcap + 3*threshold) >> 2    // 256 之后 ≈1.25 倍 + 192
    if uint(newcap) >= uint(newLen) { break }
}
```

- `oldCap=512` 时公式算出 **832**，但 `roundupsize` 按 8 字节对齐后分配 6784 字节 → 最终 cap = **848**。
- `[]byte` 元素 1 字节，同样的 512 走对齐后落到 **896**——元素大小参与最终落点。
- 批量 `append(s, 1000个)` 到 `cap=8`：判定门① `newLen > 2×oldCap` 直接返回 newLen → newCap = **1024**。

### 性能（5 轮中位数，Core Ultra 5 338H）

| 场景 | 不预分配 | 预分配 | 倍率 |
|---|---|---|---|
| 追加 1000 | 4818 ns / 12 allocs | 364 ns / 0 allocs | **13.2×** |
| 追加 10000 | 53709 ns / 19 allocs | 16012 ns / 1 alloc | **3.4×** |
| 批量 append 1000 vs 逐个 | 2079 ns / 1 alloc | 5674 ns / 8 allocs | **2.7×** |

## 三个坑（已写进 verify）

1. **`unsafe.SliceData(s)` 返回 `*T` 不能直接转 `uintptr`**：Go 1.25 编译器拒绝 `uintptr(unsafe.SliceData(s))`，必须 `uintptr(unsafe.Pointer(unsafe.SliceData(s)))` 中转。
2. **讲稿说"1.25 倍"是错的**：Go 1.25 实际是 `newcap += (newcap+768)>>2`，再加 `roundupsize` 对齐。512→848 这一步，翻倍/1.25 倍/对齐三个解释都不完整。
3. **benchmark 中位数必须先排序**：`bench_raw.txt` 是原始轮次顺序，`v[len(v)/2]` 取的是第 3 轮不是中位数；门禁用 `sort.Float64s` 后再取，才和 `statistics.median` 一致（10000 那组从"未达标 2.97×"变成"达标 3.4×"）。
