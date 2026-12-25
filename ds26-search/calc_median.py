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
for n in (10000, 100000, 1000000):
    for m in (1000, 100000000):
        p = 'TopK/%s/n%d_M%d'
        s = med(p % ('Sort', n, m))[0]
        h = med(p % ('Heap', n, m))[0]
        q = med(p % ('Quick', n, m))[0]
        c = med(p % ('Count', n, m))[0]
        print('n=%d M=%d ns: Sort=%.0f Heap=%.0f Quick=%.0f Count=%.0f | Sort/Heap=%.2fx Sort/Quick=%.2fx' % (
            n, m, s, h, q, c, s / h, s / q))
for n in (1000, 10000, 100000):
    nv = med('TwoSum/Naive/n%d' % n)[0]
    mv = med('TwoSum/Map/n%d' % n)[0]
    print('TwoSum n=%d: Naive=%.0f ns Map=%.0f ns ratio=%.1fx' % (n, nv, mv, nv / mv))
