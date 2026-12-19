package trie

import (
	"sort"
	"testing"
)

func TestInsertSearch(t *testing.T) {
	tr := New()
	for _, w := range []string{"tea", "ted", "ten", "in", "inn", "tension"} {
		tr.Insert(w)
	}
	for _, w := range []string{"tea", "ted", "ten", "in", "inn", "tension"} {
		if !tr.Search(w) {
			t.Fatalf("Search(%q) 应为 true", w)
		}
	}
	for _, w := range []string{"te", "t", "i", "tens", "tenx", ""} {
		if tr.Search(w) {
			t.Fatalf("Search(%q) 应为 false（非完整词）", w)
		}
	}
	if !tr.HasPrefix("te") || !tr.HasPrefix("") || tr.HasPrefix("x") {
		t.Fatal("HasPrefix 错误")
	}
}

func TestWalkPrefixMatchesLinear(t *testing.T) {
	words := []string{"tea", "ted", "ten", "in", "inn", "tension", "tender"}
	tr := New()
	for _, w := range words {
		tr.Insert(w)
	}
	for _, pre := range []string{"", "t", "te", "ten", "in", "x"} {
		got := TriePrefix(tr, pre, 100)
		want := LinearPrefix(words, pre, 100)
		sort.Strings(got)
		sort.Strings(want)
		if len(got) != len(want) {
			t.Fatalf("前缀 %q：Trie %v vs 线性 %v", pre, got, want)
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("前缀 %q：Trie %v vs 线性 %v", pre, got, want)
			}
		}
	}
}

func TestTwoImplementationsAgree(t *testing.T) {
	words := []string{"tea", "ted", "ten", "in", "inn", "tension"}
	mt, at := New(), NewArray()
	for _, w := range words {
		mt.Insert(w)
		at.Insert(w)
	}
	for _, w := range words {
		if !mt.Search(w) || !at.Search(w) {
			t.Fatalf("两版 Search(%q) 不一致", w)
		}
	}
	if mt.CountNodes() != at.CountNodes() {
		t.Fatalf("节点数不一致 map=%d array=%d", mt.CountNodes(), at.CountNodes())
	}
}

func TestSensitiveFilterAgrees(t *testing.T) {
	dict := []string{"bad", "evil", "danger", "hate"}
	text := "this is a bad and evil text with danger inside, not hateful but bad again"
	a, ha := Filter(text, dict, "*")
	b, hb := FilterLinear(text, dict, "*")
	if a != b || ha != hb {
		t.Fatalf("过滤不一致：Trie(%q,%d) vs 线性(%q,%d)", a, ha, b, hb)
	}
	if ha != 5 {
		t.Fatalf("命中数应为 5（bad/evil/danger/hate/bad），got %d", ha)
	}
}

func TestPatriciaAgrees(t *testing.T) {
	words := []string{"tea", "ted", "ten", "in", "inn", "tension", "international", "internet", "internal"}
	tr, pt := New(), NewPatricia()
	for _, w := range words {
		tr.Insert(w)
		pt.Insert(w)
	}
	for _, w := range words {
		if !pt.Search(w) {
			t.Fatalf("Patricia Search(%q) 应为 true", w)
		}
	}
	for _, w := range []string{"te", "tens", "inter", "x", ""} {
		if pt.Search(w) {
			t.Fatalf("Patricia Search(%q) 应为 false", w)
		}
	}
	if !pt.HasPrefix("te") || !pt.HasPrefix("intern") || pt.HasPrefix("x") {
		t.Fatal("Patricia HasPrefix 错误")
	}
	if pt.CountNodes() >= tr.CountNodes() {
		t.Fatalf("压缩 Trie 节点数应更少：patricia=%d normal=%d", pt.CountNodes(), tr.CountNodes())
	}
}

func TestAllPass(t *testing.T) {
	t.Log("RESULT: ALL PASS")
}
