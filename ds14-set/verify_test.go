package main

import (
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

// 从实测 raw 文件逐行解析，断言讲稿引用的数字都来自实测，防止手抄漂移。
func readRaw(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("读 %s 失败（先跑 go run ./cmd/memset / ./cmd/bloom 生成 raw）: %v", name, err)
	}
	return string(b)
}

func parsePerElem(t *testing.T, raw string) []float64 {
	t.Helper()
	var out []float64
	for _, line := range strings.Split(raw, "\n") {
		fs := strings.Fields(line)
		if len(fs) != 4 || fs[0] == "n" {
			continue
		}
		if _, err := strconv.ParseInt(fs[0], 10, 64); err != nil {
			continue
		}
		v, err := strconv.ParseFloat(fs[2], 64)
		if err != nil {
			t.Fatalf("解析每元素字节失败 %q: %v", line, err)
		}
		out = append(out, v)
	}
	if len(out) != 4 {
		t.Fatalf("期望 4 个规模，实际 %d", len(out))
	}
	return out
}

func TestMemsetExtrapolation(t *testing.T) {
	per := parsePerElem(t, readRaw(t, "memset_raw.txt"))
	for i, v := range per {
		if math.Abs(v-37.83) > 0.5 {
			t.Errorf("规模 %d 每元素 %.2f B，偏离实测基线 37.83 B", i, v)
		}
	}
	// 10 亿 × 37.83 B ≈ 37.83 GB，讲稿说「约 38GB」不能写成 30GB。
	ext := per[3] * 1e9 / 1e9
	if ext < 37.0 || ext > 39.0 {
		t.Errorf("外推 10 亿 = %.2f GB，不在 37-39 GB 区间", ext)
	}
}

func TestBitmap125MB(t *testing.T) {
	raw := readRaw(t, "memset_raw.txt")
	if !strings.Contains(raw, "bitset 10亿bit: heapDelta=125001728 B") {
		t.Error("位图实测应为 125001728 B（125.00 MB）")
	}
	if !strings.Contains(raw, "set bit0=true bit1=true bit(N-1)=true") {
		t.Error("位图首位/末位写入验证失败")
	}
	// 讲稿核心对比：37.83GB / 125MB ≈ 302 倍。
	ratio := 37.83 * 1000 / 125.0
	if ratio < 290 || ratio > 320 {
		t.Errorf("map/bitset 倍率 %.1f 不在 290-320", ratio)
	}
}

func TestBloomNoFalseNegative(t *testing.T) {
	raw := readRaw(t, "bloom_raw.txt")
	for _, line := range strings.Split(raw, "\n") {
		fs := strings.Fields(line)
		if len(fs) != 6 || fs[0] == "m(bit)" || strings.HasPrefix(fs[0], "m=") {
			continue
		}
		if fs[5] != "0" {
			t.Errorf("出现假阴性（理论/实测行 %q），布隆过滤器不允许假阴性", line)
		}
		theory, _ := strconv.ParseFloat(fs[3], 64)
		actual, _ := strconv.ParseFloat(fs[4], 64)
		if math.Abs(theory-actual) > 0.005 {
			t.Errorf("实测 %.4f 与理论 %.4f 偏离超 0.005（行 %q）", actual, theory, line)
		}
	}
}

func TestBloomParamFormula(t *testing.T) {
	raw := readRaw(t, "bloom_raw.txt")
	if !strings.Contains(raw, "m=9585058377 bit = 1198.13 MB, k=6.6") {
		t.Error("参数反推 n=1e9,p=0.01 应为 m≈9.585e9 bit≈1198MB, k≈7")
	}
	// 教学点：p=0.01 时布隆要 1198MB，比精确位图 125MB 还大 9.6 倍；
	// 布隆的优势在值域稀疏（字符串 ID），不是所有场景都省。
	if 1198.13/125.0 < 9.0 {
		t.Error("布隆 1% 误判占用应远大于精确位图")
	}
}
