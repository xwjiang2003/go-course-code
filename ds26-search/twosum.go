package ds26

import "slices"

// TwoSumNaive 双层循环找两数之和等于 target，返回下标、比较/加法次数。
func TwoSumNaive(a []int, target int) (int, int, int) {
	cmp := 0
	for i := 0; i < len(a); i++ {
		for j := i + 1; j < len(a); j++ {
			cmp++
			if a[i]+a[j] == target {
				return i, j, cmp
			}
		}
	}
	return -1, -1, cmp
}

// TwoSumMap 一次扫描：每步先查补数 target-a[i]，没命中再把自己放进 map。
func TwoSumMap(a []int, target int) (int, int, int) {
	seen := make(map[int]int, len(a))
	lookups := 0
	for i, v := range a {
		lookups++
		if j, ok := seen[target-v]; ok {
			return j, i, lookups
		}
		seen[v] = i
	}
	return -1, -1, lookups
}

// TwoSumStep 一次扫描的单步记录，供可视化回放补数命中。
type TwoSumStep struct {
	I      int   `json:"i"`
	Val    int   `json:"val"`
	Need   int   `json:"need"`
	Hit    int   `json:"hit"` // -1 表示未命中，否则是已存下标
	Keys   []int `json:"keys"`
	Values []int `json:"values"`
}

// TwoSumMapTrace 带逐步记录的 Two-Sum map 解法。
func TwoSumMapTrace(a []int, target int) (int, int, []TwoSumStep) {
	seen := make(map[int]int, len(a))
	var steps []TwoSumStep
	for i, v := range a {
		need := target - v
		j, ok := seen[need]
		hit := -1
		if ok {
			hit = j
		}
		keys := make([]int, 0, len(seen))
		vals := make([]int, 0, len(seen))
		for k, idx := range seen {
			keys = append(keys, k)
			vals = append(vals, idx)
		}
		// 按插入下标排序，保证回放稳定（不依赖 map 遍历顺序）
		order := make([]int, len(keys))
		for t := range order {
			order[t] = t
		}
		slices.SortStableFunc(order, func(x, y int) int {
			if vals[x] < vals[y] {
				return -1
			}
			if vals[x] > vals[y] {
				return 1
			}
			return 0
		})
		sk := make([]int, len(keys))
		sv := make([]int, len(vals))
		for t, o := range order {
			sk[t] = keys[o]
			sv[t] = vals[o]
		}
		steps = append(steps, TwoSumStep{
			I: i, Val: v, Need: need, Hit: hit, Keys: sk, Values: sv,
		})
		if ok {
			return j, i, steps
		}
		seen[v] = i
	}
	return -1, -1, steps
}
