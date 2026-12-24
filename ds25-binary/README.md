# ds25-binary · 二分查找：循环不变量、边界与 sort.Search

第 25 集《二分查找：边界、循环不变量与 sort.Search》配套代码与实测。
Go 1.25.14，无第三方依赖。

## 文件

- `bsearch.go`：左闭右闭 / 左闭右开二分（带逐轮 `Step` 记录）、无 trace 的位置查询 `BinaryPos`、`int32` 中点溢出对照。
- `bounds.go`：`LowerBound` / `UpperBound` / `EqualRange` / `NaiveEqualIndex` / `SearchGo`，全部用 `sort.Search` 的「第一个满足条件的位置」表达。
- `search_rotated.go`：无重复旋转数组二分与有重复值退化版。
- `cmd/probe/main.go` → `probe_raw.txt`：逐轮 trace、不变量检查、比较次数与溢出对照。
- `bench_test.go` → `bench_raw.txt`：count=5 中位数，线性 vs 二分 / 标准库 / 闭包 / 边界 / trace 版。
- `calc_median.py`：benchmark 中位数与比值。
- `verify_test.go` → `verify_result.txt`：逐位断言 probe、bench 中位数、随机对照，输出 `RESULT: ALL PASS`。

## 核心结论（本轮 raw）

- 重复值 `[1,2,2,2,3,4]` 找 2：常规命中即返回下标 3（1 次比较）；`LowerBound=1`、`UpperBound=4`（各 3 次比较），相等区间 `[1,4)`。
- 不变量 `f(i-1)==false && f(j)==true`（约定 `f(-1)=false, f(n)=true`）在十二个数 `[2,5,8,12,16,23,38,56,72,91,105,120]` 找 16 的 4 轮中 `violations=0`，结果 4。
- 左闭右闭与左闭右开找 16 都是 4 轮，但 mid 落点不同（`[5,2,3,4]` vs `[6,3,5,4]`）；差别在边界更新规则，不在快慢。
- 旋转数组 `[4,5,6,7,0,1,2]` 找 0：3 次比较得下标 4；有重复值 `[2,2,2,2,2,3,2]` 找 3 需 5 次比较（两端与中点相等无法判半有序，只能逐格收缩）。
- `int32` 下 `l=1_500_000_000, r=2_000_000_000`：`(l+r)/2 = -397483648` 溢出，`l+(r-l)/2 = 1750000000` 正确。
- 比较次数（目标置末位，线性最坏）：n=1000 线性 1000 vs 二分 9；n=100000 线性 100000 vs 二分 16；n=10000000 线性 10000000 vs 二分 23。
- bench 中位数 ns（count=5，目标 `opaque(a[n/2])`）：
  - n=1000：Linear 296 / BinaryPos 19 / SortSearchInts 10 / SortSearchClosure 10 / LowerBound 12 / UpperBound 12 / BinaryTrace 83
  - n=100000：Linear 29671 / BinaryPos 41 / SortSearchInts 17 / SortSearchClosure 18 / LowerBound 20 / UpperBound 18 / BinaryTrace 89
  - n=10000000：Linear 5159694 / BinaryPos 66 / SortSearchInts 27 / SortSearchClosure 28 / LowerBound 30 / UpperBound 25 / BinaryTrace 69
- 诚实口径：`sort.Search` 的闭包写法与 `SearchInts` 几乎同速（比较次数少，闭包开销摊薄）；为逐轮记录区间而分配 `[]Step` 的教学版有 80 B/op 分配，比标准库慢 2–8 倍，属于可观测性代价而非二分算法代价。

## 门禁

```bash
gofmt -l .          # 无输出
go vet ./...
go build ./...
go test -count=1 -v ./...   # RESULT: ALL PASS
```
