package ds31

type BFSLevel struct {
	Level int      `json:"level"`
	Nodes []string `json:"nodes"`
	Queue []string `json:"queue"`
}

type BFSTraceResult struct {
	Levels   []BFSLevel        `json:"levels"`
	Prev     map[string]string `json:"prev"`
	Dist     map[string]int    `json:"dist"`
	Order    []string          `json:"order"`
	Path     []string          `json:"path"`
	Expanded int               `json:"expanded"`
	Found    bool              `json:"found"`
	Level    int               `json:"level"`
}

// BFSTrace 按层扩散，第一次碰到 target 即停，并记录每层队列与 prev 指针。
func BFSTrace(adj Adj, start, target string) BFSTraceResult {
	prev := map[string]string{start: ""}
	dist := map[string]int{start: 0}
	q := []string{start}
	res := BFSTraceResult{
		Levels: []BFSLevel{}, Prev: prev, Dist: dist,
		Order: []string{}, Path: []string{},
	}
	for head := 0; head < len(q); head++ {
		u := q[head]
		res.Order = append(res.Order, u)
		res.Expanded++
		d := dist[u]
		added := make([]string, 0)
		for _, v := range adj[u] {
			if _, ok := dist[v]; ok {
				continue
			}
			dist[v] = d + 1
			prev[v] = u
			q = append(q, v)
			added = append(added, v)
		}
		res.Levels = append(res.Levels, BFSLevel{
			Level: d, Nodes: added, Queue: append([]string(nil), q[head+1:]...),
		})
		if u == target {
			res.Found = true
			res.Level = d
			break
		}
	}
	if res.Found {
		for cur := target; cur != ""; cur = prev[cur] {
			res.Path = append([]string{cur}, res.Path...)
		}
	}
	return res
}

// BFSOrderCore 只求层距，供 benchmark 使用。
//
//go:noinline
func BFSOrderCore(adj Adj, start, target string) int {
	dist := map[string]int{start: 0}
	q := []string{start}
	for head := 0; head < len(q); head++ {
		u := q[head]
		if u == target {
			return dist[u]
		}
		for _, v := range adj[u] {
			if _, ok := dist[v]; ok {
				continue
			}
			dist[v] = dist[u] + 1
			q = append(q, v)
		}
	}
	return -1
}
