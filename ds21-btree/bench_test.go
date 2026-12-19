package bptree

import (
	"sort"
	"testing"
)

const benchN = 1_000_000

// xorshift 固定种子，保证每轮查的键分布一致。
type rng struct{ s uint64 }

func (r *rng) next() int {
	r.s ^= r.s << 13
	r.s ^= r.s >> 7
	r.s ^= r.s << 17
	return int(r.s % benchN)
}

func benchSetup() (*Tree, map[int]int, []int, []int) {
	tree := New()
	m := make(map[int]int, benchN)
	arr := make([]int, benchN)
	keys := make([]int, 4096)
	r := &rng{s: 0x9E3779B97F4A7C15}
	for i := 0; i < benchN; i++ {
		tree.Insert(i, i*2)
		m[i] = i * 2
		arr[i] = i
	}
	for i := range keys {
		keys[i] = r.next()
	}
	return tree, m, arr, keys
}

func BenchmarkMapLookup(b *testing.B) {
	_, m, _, keys := benchSetup()
	b.ResetTimer()
	var sink int
	for i := 0; i < b.N; i++ {
		sink += m[keys[i%len(keys)]]
	}
	_ = sink
}

func BenchmarkBinarySearch(b *testing.B) {
	_, _, arr, keys := benchSetup()
	b.ResetTimer()
	var sink int
	for i := 0; i < b.N; i++ {
		k := keys[i%len(keys)]
		j := sort.SearchInts(arr, k)
		if j < len(arr) && arr[j] == k {
			sink += arr[j]
		}
	}
	_ = sink
}

func BenchmarkBPlusSearch(b *testing.B) {
	tree, _, _, keys := benchSetup()
	b.ResetTimer()
	var sink int
	for i := 0; i < b.N; i++ {
		v, ok, _ := tree.Search(keys[i%len(keys)])
		if ok {
			sink += v
		}
	}
	_ = sink
}
