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


print('%-30s %14s %14s %10s' % ('benchmark', 'median_ns', 'B/op', 'allocs'))
for k in sorted(data):
    ns, b, a = med(k)
    print('%-30s %14.0f %14.0f %10d' % (k, ns, b, a))

print('\n[ratio]')
for n in (1000, 3000, 10000):
    k = med('KahnSparse%d' % n)[0]
    d = med('DFSSparse%d' % n)[0]
    v = med('NaiveSparse%d' % n)[0]
    print('Sparse n=%d: Kahn=%.0f DFS=%.0f Naive=%.0f | Naive/Kahn=%.1fx DFS/Kahn=%.2fx' % (
        n, k, d, v, v / k, d / k))
for n in (100, 500, 1000):
    k = med('KahnDense%d' % n)[0]
    d = med('DFSDense%d' % n)[0]
    v = med('NaiveDense%d' % n)[0]
    print('Dense n=%d: Kahn=%.0f DFS=%.0f Naive=%.0f | Naive/Kahn=%.2fx' % (
        n, k, d, v, v / k))
