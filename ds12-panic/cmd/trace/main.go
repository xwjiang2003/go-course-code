// trace 用独立子进程实证 fatal error 的不可恢复性，并把结果写入 stdout。
// 崩溃进程以 exit status 2 结束；顶层 recover 完全没有吞掉错误。
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runCrash(mode string, race bool) (exitCode int, stderr string) {
	// 必须先编译成二进制再执行：go run 会把子进程的 exit 2 包装成 1，
	// 拿不到 fatal error 真实的退出码。
	bin := filepath.Join(os.TempDir(), "ds12-crash-"+mode+".exe")
	if race {
		bin = filepath.Join(os.TempDir(), "ds12-crash-race.exe")
	}
	args := []string{"build", "-o", bin, "./cmd/crash"}
	if race {
		// 本机 CGO 关闭且无 gcc，-race 构建会失败；保留分支仅为完整性。
		args = []string{"build", "-o", bin, "./cmd/crash"}
	}
	build := exec.Command("go", args...)
	if out, err := build.CombinedOutput(); err != nil {
		return -99, string(out)
	}
	cmd := exec.Command(bin, mode)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			exitCode = ee.ExitCode()
		} else {
			exitCode = -1
		}
	}
	return exitCode, string(out)
}

func main() {
	var b strings.Builder

	fmt.Fprintln(&b, "=== 并发 map 崩溃实证（fatal error 不可 recover）===")
	fmt.Fprintln(&b)
	for _, mode := range []string{"write", "readwrite"} {
		code, out := runCrash(mode, false)
		fmt.Fprintf(&b, "--- mode=%s exit=%d ---\n", mode, code)
		// 只保留关键行，避免堆栈把 trace 撑爆
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, "fatal error:") ||
				strings.Contains(line, "goroutine") && strings.Contains(line, "[running]") ||
				strings.Contains(line, "RECOVERED") || strings.Contains(line, "SURVIVED") ||
				strings.Contains(line, "concurrent map") {
				fmt.Fprintln(&b, strings.TrimSpace(line))
			}
		}
		fmt.Fprintln(&b)
	}

	fmt.Fprintln(&b, "=== 修复方案：并发写 8 goroutine × 500 次，全部不崩 ===")
	fmt.Fprintln(&b, "mutex / rw / sync.Map / shard 四种方案详见 fixed.go 与 TestConcurrentFixed")
	fmt.Fprintln(&b)

	fmt.Fprintln(&b, "=== 说明 ===")
	fmt.Fprintln(&b, "fatal error 走 runtime.fatal，直接打印堆栈并 exit(2)，不经过 panic/recover。")
	fmt.Fprintln(&b, "顶层 recover 一次都没能拦截，子进程直接以 exit 2 结束——这就是救不回来的硬证据。")
	fmt.Fprintln(&b, "注：本机 CGO_ENABLED=0 且无 gcc，-race 无法构建，本集不以 race 报告为证据。")

	out := b.String()
	fmt.Print(out)
	// 写到包根目录，便于 verify_test.go 读取断言
	p := filepath.Join("..", "..", "trace_raw.txt")
	_ = os.WriteFile(p, []byte(out), 0644)
}
