# ds24-sortpkg · 第 24 集 sort 包源码拆解实测

对应视频：《Go 数据结构与底层原理》第 24 集 · 归并/堆排与 sort 包源码拆解。

## 文件
- `merge.go`：教学版稳定归并（带辅助数组、相等取左、统计比较/写入）、原地堆排（统计比较/交换）、稳定性逆序对统计。
- `sortbench.go`：三条 API 调用链的比较次数计数、稳定性实测、确定性数据生成。
- `cmd/probe/main.go`：输出 `probe_raw.txt`。
- `bench_test.go`：`BenchmarkAPIInt` / `BenchmarkAPIPair` / `BenchmarkLayer`（count=5 取中位数）。
- `calc_median.py`：汇总中位数与关键比值。
- `verify_test.go`：逐位断言讲稿数字与正确性，末尾 `RESULT: ALL PASS`。

## 核心结论（本轮实测）
- `sort.Slice`、`sort.Sort(Interface)`、`slices.SortFunc` 在 n=2000 随机数据上比较次数**完全相同 22467**，证明三条 API 落在同一颗 pdqsort 引擎。
- `sort.Ints` → `slices.Sort` → `pdqsortOrdered`（泛型单态）；`sort.Slice` → `reflectlite.ValueOf`/`Swapper` → `pdqsort_func(lessSwap{less, swap})`。
- n=100000 随机 `[]int`：`sort.Ints` 7.13ms vs `sort.Slice` 10.94ms（1.53×）；n=2000 为 54.7µs vs 160.5µs（2.93×）。
- 分层耗时（单次）：直接 `<` 0.591ns vs 闭包 less 2.760ns（4.67×）；直接 swap 1.407ns vs 闭包 swap 1.890ns；`reflect.Swapper` 入口一次 40.55ns（对 22467 次比较摊薄后可忽略）。**慢的不是每轮反射，而是闭包间接调用不可内联**。
- 稳定性：n=2000 十个键，`sort.Slice` 逆序对 110150，`sort.SliceStable` / `sort.Stable` / `slices.SortStableFunc` / 教学归并全 0；堆排 114003。
- n=100000 `[]Pair`：稳定排序耗时 `slices.SortStableFunc` 10.61ms < `sort.Stable` 14.15ms < `sort.SliceStable` 41.21ms。
