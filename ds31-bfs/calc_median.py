# -*- coding: utf-8 -*-
"""从 bench_raw.txt 取 ns/op、B/op、allocs/op 中位数，输出讲稿口径与关键比值。"""
import re
from statistics import median

lines = open('bench_raw.txt', encoding='utf-8').read().splitlines()
data = {}
for ln in lines:
    m = re.match(r'Benchmark([\w/]+)-\d+\s+\d+\s+([\d.]+) ns/op(?:\s+([\d.]+) B/op\s+(\d+) allocs/op)?', ln)
    if m:
        name, ns = m.group(1), float(m.group(2))
        b = float(m.group(3)) if m.group(3) else 0.0
        allocs = int(m.group(4)) if m.group(4) else 0
        data.setdefault(name, []).append((ns, b, allocs))


def med(name):
    v = data[name]
    return tuple(median(x[i] for x in v) for i in range(3))


print('%-24s %14s %14s %10s' % ('benchmark', 'median_ns', 'B/op', 'allocs'))
for k in sorted(data):
    ns, b, a = med(k)
    print('%-24s %14.0f %14.0f %10d' % (k, ns, b, a))

print('\n[ratio]')
for n in (200, 1000, 5000):
    p = med('PairBuild%d' % n)[0]
    w = med('WildBuild%d' % n)[0]
    print('Build n=%d: Pair=%.0f Wild=%.0f | Pair/Wild=%.2fx' % (n, p, w, p / w))
for tag in ('2000', 'All'):
    b = med('BFSearch' + tag)[0]
    bi = med('BiSearch' + tag)[0]
    print('Search %s: BFS=%.0f BiBFS=%.0f | BFS/Bi=%.2fx' % (tag, b, bi, b / bi))
