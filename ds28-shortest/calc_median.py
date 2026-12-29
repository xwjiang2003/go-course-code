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


print('%-34s %14s %14s %10s' % ('benchmark', 'median_ns', 'B/op', 'allocs'))
for k in sorted(data):
    ns, b, a = med(k)
    print('%-34s %14.0f %14.0f %10d' % (k, ns, b, a))

print('\n[ratio]')
for n in (1000, 3000, 10000):
    nv = med('Dijkstra/Naive/n%d' % n)[0]
    hv = med('Dijkstra/Heap/n%d' % n)[0]
    print('Dijkstra n=%d: Naive=%.0f ns Heap=%.0f ns ratio=%.1fx' % (n, nv, hv, nv / hv))
print('BF n=100: %.0f ns' % med('BF/n100')[0])
for n in (1000, 3000):
    bv = med('BF/n%d' % n)[0]
    hv = med('Dijkstra/Heap/n%d' % n)[0]
    nv = med('Dijkstra/Naive/n%d' % n)[0]
    print('n=%d: BF=%.0f ns Heap=%.0f ns Naive=%.0f ns | BF/Heap=%.1fx Naive/Heap=%.1fx' % (
        n, bv, hv, nv, bv / hv, nv / hv))
