# ds23-quick · 快排：partition、三路切分与 Go 的 pdqsort

第 23 集配套代码（《Go 数据结构与底层原理》）。Go 1.25.14 本机实测。

## 文件

| 文件 | 内容 |
|---|---|
| `quick.go` | Lomuto 分区（`PartitionLomuto`，pivot 取末尾）、Hoare 双指针夹逼分区、中位 pivot、三数取中、短边先递归（`QuickShortSide`） |
| `quick3way.go` | 三路切分（荷兰国旗）：`< pivot` / `= pivot` / `> pivot`，等于区一次归位不再递归 |
| `cmd/probe/main.go` | n=2000 × 五类数据 × 六种实现，输出比较 / 交换 / 最大递归深度 |
| `bench_test.go` | n=2000 同五类数据的 benchmark（含 `sort.Ints` 对照） |
| `verify_test.go` | 覆盖讲稿全部数字与断言的 G1 门禁 |
| `calc_median.py` | 从 `bench_raw.txt` 取 5 轮中位数 |

## 实测（`probe_raw.txt`，n=2000）

| 数据 | 实现 | 比较 | 交换 | 深度 |
|---|---|---:|---:|---:|
| 随机 | LomutoLast | 23,472 | 10,534 | 22 |
| 随机 | HoareMid | 31,852 | 5,383 | 26 |
| 已排序 | LomutoLast | **1,999,000** | 0 | **2000** |
| 已排序 | LomutoMedian3 | **17,964** | 2,046 | **11** |
| 全相等 | LomutoLast | 1,999,000 | 1,999 | 2000 |
| 全相等 | ThreeWayMid | **2,000** | 0 | 2 |
| 8 种重复 | LomutoLast | 257,639 | 6,285 | 274 |
| 8 种重复 | ThreeWayMid | 5,662 | 3,649 | 5 |
| 已排序 | ShortSide | 1,999,000 | 0 | **2** |

关键比值：已排序 最坏/三数取中 = **111×**；全相等 两路/三路 = **1000×**；8 种重复 两路/三路 = **45.5×**；Hoare 相比 Lomuto（随机）比较 1.36×、交换 0.51×。

## 耗时（`bench_raw.txt` 5 轮中位数，n=2000）

| 数据 | LomutoLast | ThreeWayMid | sort.Ints（pdqsort） |
|---|---:|---:|---:|
| random | 160,067ns | 152,485ns | **109,012ns**（1.47× 快） |
| sorted | 1,996,346ns | 78,268ns | **7,486ns**（267× 快） |
| equal | 2,241,427ns | 9,772ns | **8,113ns**（三路只差 1.20×） |
| few | 356,063ns | 24,544ns | **18,187ns** |

结论：Go 1.19 起 `sort` 用 pdqsort（`src/sort` 里可见 `maxInsertion=12`、三数取中/ninther、`partialInsertionSort` 已排序检测、`partitionEqual` 三期化、`limit = bits.Len(n)` 用完回退堆排）。本集如实讲：短边先递归只压栈不省比较（ShortSide sorted 仍 1,999,000 次比较、深度 2）。

## 门禁

```
go test -count=1 -v ./...   # RESULT: ALL PASS
go vet ./...
gofmt -l .                  # 无输出
go build ./...
```
