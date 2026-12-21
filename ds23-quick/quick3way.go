package quick

// Quick3Way：三路切分快排（荷兰国旗）。把区间切成 < pivot / = pivot / > pivot 三段，
// 等于 pivot 的元素一次归位、不再参与递归。大量重复元素时由平方级降到线性。
// pivot 取区间中点的值（不用首/末元素，避免有序输入退化）。
func Quick3Way(a []int) Stats {
	var st Stats
	quick3Way(a, 0, len(a)-1, 1, &st)
	return st
}

func quick3Way(a []int, lo, hi, depth int, st *Stats) {
	if depth > st.MaxDepth {
		st.MaxDepth = depth
	}
	if lo >= hi {
		return
	}
	pivot := a[lo+(hi-lo)/2]
	lt, i, gt := lo, lo, hi
	for i <= gt {
		st.Cmp++
		switch {
		case a[i] < pivot:
			if i != lt {
				a[lt], a[i] = a[i], a[lt]
				st.Swap++
			}
			lt++
			i++
		case a[i] > pivot:
			if i != gt {
				a[i], a[gt] = a[gt], a[i]
				st.Swap++
			}
			gt--
		default:
			i++
		}
	}
	quick3Way(a, lo, lt-1, depth+1, st)
	quick3Way(a, gt+1, hi, depth+1, st)
}
