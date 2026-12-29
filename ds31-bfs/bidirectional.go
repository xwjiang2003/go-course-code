package ds31

type BiLevel struct {
	Round     int      `json:"round"`
	FrontAdd  []string `json:"frontAdd"`
	BackAdd   []string `json:"backAdd"`
	FrontSeen []string `json:"frontSeen"`
	BackSeen  []string `json:"backSeen"`
	Meet      string   `json:"meet"`
}

type BiBFSResult struct {
	Rounds   []BiLevel `json:"rounds"`
	Meet     string    `json:"meet"`
	Path     []string  `json:"path"`
	Expanded int       `json:"expanded"`
	Found    bool      `json:"found"`
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// BiBFSTrace 从两端同步逐层扩散；任一端碰到对方已访问集合即相遇，路径由两侧前驱拼接。
func BiBFSTrace(adj Adj, start, target string) BiBFSResult {
	prevF := map[string]string{start: ""}
	prevB := map[string]string{target: ""}
	front := []string{start}
	back := []string{target}
	res := BiBFSResult{Rounds: []BiLevel{}, Path: []string{}}
	for len(front) > 0 && len(back) > 0 {
		round := len(res.Rounds) + 1
		nf, nb := []string{}, []string{}
		meet := ""
		for _, u := range front {
			res.Expanded++
			for _, v := range adj[u] {
				if _, ok := prevF[v]; ok {
					continue
				}
				prevF[v] = u
				nf = append(nf, v)
				if _, ok := prevB[v]; ok && meet == "" {
					meet = v
				}
			}
		}
		if meet == "" {
			for _, u := range back {
				res.Expanded++
				for _, v := range adj[u] {
					if _, ok := prevB[v]; ok {
						continue
					}
					prevB[v] = u
					nb = append(nb, v)
					if _, ok := prevF[v]; ok && meet == "" {
						meet = v
					}
				}
			}
		}
		fSeen := map[string]bool{}
		for k := range prevF {
			fSeen[k] = true
		}
		bSeen := map[string]bool{}
		for k := range prevB {
			bSeen[k] = true
		}
		res.Rounds = append(res.Rounds, BiLevel{
			Round: round, FrontAdd: nf, BackAdd: nb,
			FrontSeen: keysOf(fSeen), BackSeen: keysOf(bSeen), Meet: meet,
		})
		if meet != "" {
			res.Meet = meet
			res.Found = true
			break
		}
		front, back = nf, nb
	}
	if res.Found {
		fPath := []string{}
		for cur := res.Meet; cur != ""; cur = prevF[cur] {
			fPath = append([]string{cur}, fPath...)
		}
		for cur := prevB[res.Meet]; cur != ""; cur = prevB[cur] {
			fPath = append(fPath, cur)
		}
		res.Path = fPath
	}
	return res
}

// BiCore 只判距离，供 benchmark 使用。
//
//go:noinline
func BiCore(adj Adj, start, target string) int {
	prevF := map[string]string{start: ""}
	prevB := map[string]string{target: ""}
	front, back := []string{start}, []string{target}
	for len(front) > 0 && len(back) > 0 {
		nf, nb := []string{}, []string{}
		meet := ""
		for _, u := range front {
			for _, v := range adj[u] {
				if _, ok := prevF[v]; ok {
					continue
				}
				prevF[v] = u
				nf = append(nf, v)
				if _, ok := prevB[v]; ok && meet == "" {
					meet = v
				}
			}
		}
		if meet == "" {
			for _, u := range back {
				for _, v := range adj[u] {
					if _, ok := prevB[v]; ok {
						continue
					}
					prevB[v] = u
					nb = append(nb, v)
					if _, ok := prevF[v]; ok && meet == "" {
						meet = v
					}
				}
			}
		}
		if meet != "" {
			df, db := 0, 0
			for cur := meet; cur != ""; cur = prevF[cur] {
				df++
			}
			for cur := meet; cur != ""; cur = prevB[cur] {
				db++
			}
			return df + db - 1
		}
		front, back = nf, nb
	}
	return -1
}
