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
for n in (100, 1000, 3000):
    mns = med('ScanMatrix/n%d' % n)[0]
    ans = med('ScanAdj/n%d' % n)[0]
    print('Scan n=%d: Matrix=%.0f ns Adj=%.0f ns ratio=%.1fx' % (n, mns, ans, mns / ans))
for n in (1000, 10000):
    mb = med('BuildMatrix/n%d' % n)[1]
    ab = med('BuildAdj/n%d' % n)[1]
    print('Build n=%d: Matrix=%.0f B Adj=%.0f B ratio=%.1fx' % (n, mb, ab, mb / ab))
