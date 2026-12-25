# ds26-search · 第 26 集《查找实战：Top-K、第 K 大与 Two-Sum 工程版》

Go 1.25 本机实测，全部讲稿数字逐位对照 `probe_raw.txt` 与 `bench_raw.txt`（count=5 中位数）。

## 代码
- `topk4.go`：`SortTopK`（`slices.Sort` 全排序）、`HeapTopK`（K 槽小根堆）、`QuickSelectTopK`（三路切分快选）、`CountTopK`（计数桶，值域 > 10,000,000 直接拒绝分配）。
- `kth_largest.go`：`KthLargest` 与带逐轮分区记录的 `QuickSelectTrace`。
- `twosum.go`：`TwoSumNaive`（双层循环）、`TwoSumMap`（一次扫描补数查表）与 `TwoSumMapTrace`。
- `trace.go`：`InsertionSortTrace` / `HeapTopKTrace` / `CountTopKTrace`，供可视化真实回放。
- `cmd/probe/main.go` → `probe_raw.txt` + `trace.json`。
- `bench_test.go` → `bench_raw.txt`；`calc_median.py` 取中位数与比值。
- `verify_test.go` → `verify_result.txt`（`RESULT: ALL PASS`）。

## 核心实测
- 固定数组 `[7,2,9,4,1,8,3,6]`，K=3，MAXVAL=10：四种解法 Top-3 全为 `[9,8,7]`，第 3 大 = 7。
  - 插入排序 7 轮 20 次比较；小根堆 8 步 5 次比较、2 次替换；快选 4 轮（首轮 pivot 4）；计数 11 个桶 8 步。
- Two-Sum `[3,8,11,5,6,13]` target=24：命中下标 `(2,5)`，双层循环 12 次加法比较，map 6 次查表；n=10000 目标在末位时双层 49,995,000 次 vs map 10,000 次。
- 值域断崖：M=1000 可分配；M=100,000,000 时 `CountTopK` 返回 `ErrValueRangeTooWide`，按 int64 计算桶数组需 800,000,008 B（约 800MB）。

### bench 中位数（count=5，k=10）
| 数据 | Sort | Heap | Quick | Count |
|---|---:|---:|---:|---:|
| n=10000, M=1000 | 783,679 ns / 82,016 B | 11,322 ns / 320 B | 91,506 ns / 82,000 B | 12,840 ns / 8,272 B |
| n=100000, M=1000 | 9,954,738 ns / 802,896 B | 116,793 ns / 320 B | 1,942,263 ns / 802,896 B | 107,263 ns / 8,272 B |
| n=1000000, M=1000 | 91,281,000 ns / 8,003,664 B | 1,088,446 ns / 328 B | 9,161,738 ns / 8,003,664 B | 1,170,800 ns / 8,272 B |
| n=1000000, M=1e8 | 185,438,300 ns | 1,142,576 ns | 18,075,183 ns | 4 ns（直接拒绝，非最快） |

- n=1000000、M=1000：Sort/Heap = 83.9×，Sort/Quick = 9.96×；M=1e8：Sort/Heap = 162.3×，Sort/Quick = 10.3×。
- Two-Sum：n=1000 322,496 / 35,061 ns（9.2×）；n=10000 17,228,485 / 227,035 ns（75.9×）；n=100000 86,969,500 / 2,432,963 ns（35.7×）。

## 诚实口径
1. **计数排序的 4ns 是「拒绝分配」，不是最快解法**；值域一大立刻失去资格。
2. **堆在 k 很小时常快于三路快选**：快选需要克隆整份数组（O(n) 内存与拷贝），堆只维护 K 个槽（320–344 B/op）。
3. Two-Sum 的 map 解法在 n=100000 时倍数回落到 35.7×，不是退化，而是 map 开始吃内存（2.36 MB/op、257 allocs/op）；绝对差距仍在扩大。
4. `InsertionSortTrace` 只是「全排序」路线的逐步可视化，benchmark 里的全排序使用标准库 `slices.Sort`。
