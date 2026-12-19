# ds20-trie · Trie 字典树（前缀匹配与敏感词过滤）

《Go 数据结构与底层原理》第 20 集配套代码。

## 文件
- `trie.go`：`Node{Children map[byte]*Node, End bool}` + `Insert` / `Search` / `HasPrefix` / `WalkPrefix`（自动补全核心）/ `CountNodes`
- `trie_array.go`：`[26]*Node` 定长数组版，内存对照
- `prefix_search.go`：`LinearPrefix`（全表扫描对照）vs `TriePrefix`
- `sensitive_filter.go`：`Filter`（Trie 一次扫描）vs `FilterLinear`（逐词循环）
- `patricia.go`：压缩 Trie（radix），公共前缀分裂，节点数对照
- `cmd/probe/main.go`：输出可复现 raw 数据
- `bench_test.go` / `verify_test.go`：基准与正确性门禁

## 实测（本轮 raw，xorshift 种子固定，count=5 中位数）
| 指标 | 结果 |
|---|---|
| 4 字符前缀查询 2000 次（5 万词库） | Trie 10.23ms vs 全表线性 773.81ms = **75.62×** |
| 内存（5 万随机词） | map 版 12.66MB vs 数组版 34.18MB = **2.70×** |
| 压缩 Trie 节点数（10 个长公共前缀词） | 普通 41 → 压缩 16 = 省 **61%** |
| 敏感词过滤（词典 7 词） | Trie 15.996ms vs 逐词 18.19ms = 1.14×（词少差距小，诚实讲） |
| 正确性 | 敏感词命中数/前缀结果 Trie 与线性一致；verify RESULT ALL PASS |

## 核心结论
- 哈希按完整 key 精确查很快，但「有哪些词以 te 开头」没有 key 可查——Trie 沿路径走一遍就出所有联想词，这是数据结构选型的判断点。
- 子节点 map vs 数组：字母表小（如 26 小写字母）数组省去哈希但空槽也占内存，本轮 5 万随机词 map 版反而省 2.70×；字母表大或稀疏必须用 map。
- 压缩 Trie 把单子节点链压成带字符串的边，公共前缀越长省得越多（本轮 61%）。
- 敏感词过滤是 Trie 的顺手能力：词典 7 个词时 Trie 优势不明显（1.14×），词多、文本长才拉开；不要把小词典的 1.14× 吹成卖点。

## 门禁
`go test -count=1 -v ./...` + `go vet ./...` + `gofmt -l .`（空）+ `go build ./...`，verify 输出 `RESULT: ALL PASS`。
