# ds12-panic｜map 并发读写 panic 实测

配套《Go 数据结构与底层原理》第 12 集。核心命题：**`fatal error` 不是 `panic`，`recover` 拦不住，进程直接 exit 2。**

## 环境
- Go 1.25.14 / windows/amd64
- 本机 `CGO_ENABLED=0` 且无 gcc，`-race` 无法构建——本包不以 race 报告为证据。

## 文件
- `cmd/crash/main.go`：崩溃子进程，`write` / `readwrite` 两种模式，顶层装了 recover。
- `cmd/trace/main.go`：父进程，编译崩溃二进制并执行，捕获退出码与 stderr 特征，写 `trace_raw.txt`。
- `fixed.go`：四种修复方案——Mutex / RWMutex / sync.Map / 分片16。
- `bench_test.go`：四方案 × 两种负载 × 3 轮 benchmark，加并发正确性测试。
- `verify_test.go`：`RESULT: ALL PASS` 门禁。

## 复现命令
```bash
go run ./cmd/trace                    # 两类崩溃实证，写 trace_raw.txt
go test -run '^$' -bench . -benchmem -benchtime=1s -count=3 ./... > bench_raw.txt
go test -v ./...                      # 门禁
go vet ./... && go build ./... && gofmt -l .
```

## 实测结果（trace_raw.txt）
| 模式 | 退出码 | fatal error |
|---|---|---|
| 写写并发 | **2** | `fatal error: concurrent map writes` |
| 读写并发 | **2** | `fatal error: concurrent map read and map write` |

顶层 recover 一次都没拦住——fatal error 走 runtime.fatal，不经过 panic/recover。

## 修复方案 benchmark（bench_raw.txt，中位数 ns/op）
| 方案 | 读多写少 | 写多读少 | allocs |
|---|---|---|---|
| Mutex | 334.2 | 312.6 | 1 |
| RWMutex | 285.1 | 288.7 | 1 |
| sync.Map | **45.65** | 112.3 | 2 / 4 |
| 分片16 | 134.1 | 161.7 | 1 |

读多写少、key 稳定时 sync.Map 比 Mutex 快 **7.3×**；读写都不少用分片；拿不准用 RWMutex。

## 门禁输出
`verify_result.txt` 末尾：`RESULT: ALL PASS`
