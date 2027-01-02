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
for n in (20, 100, 500, 2000):
    g = med('Interval/Greedy_n%d' % n)[0]
    d = med('Interval/DP_n%d' % n)[0]
    print('Interval n=%d: Greedy=%.0f DP=%.0f | DP/Greedy=%.2fx' % (n, g, d, d / g))
for n in (100, 1000, 5000):
    h = med('Huffman/Heap_n%d' % n)
    l = med('Huffman/Linear_n%d' % n)
    print('Huffman n=%d: Heap=%.0f(%.0fB) Linear=%.0f(%.0fB) | Linear/Heap=%.2fx B=%.1fx' % (
        n, h[0], h[1], l[0], l[1], l[0] / h[0], h[1] / l[1]))
