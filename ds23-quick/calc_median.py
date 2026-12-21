# -*- coding: utf-8 -*-
"""从 bench_raw.txt 按 (impl, kind) 取 ns/op 中位数，输出讲稿口径。"""
import re
from statistics import median

lines = open('bench_raw.txt', encoding='utf-8').read().splitlines()
data = {}
for ln in lines:
    m = re.match(r'BenchmarkQuick/(\w+)/(\w+)-\d+\s+\d+\s+([\d.]+) ns/op', ln)
    if m:
        data.setdefault((m.group(1), m.group(2)), []).append(float(m.group(3)))

print('%-14s %-8s %12s' % ('impl', 'kind', 'median_ns'))
for (impl, kind), vals in data.items():
    print('%-14s %-8s %12.0f' % (impl, kind, median(vals)))

print()
# 关键比值
def med(impl, kind):
    return median(data[(impl, kind)])

pairs = [
    ('LomutoLast/sorted vs LomutoMedian3/sorted', 'LomutoLast', 'sorted', 'LomutoMedian3', 'sorted'),
    ('LomutoLast/equal vs ThreeWayMid/equal', 'LomutoLast', 'equal', 'ThreeWayMid', 'equal'),
    ('LomutoLast/few vs ThreeWayMid/few', 'LomutoLast', 'few', 'ThreeWayMid', 'few'),
    ('LomutoLast/sorted vs SortInts/sorted', 'LomutoLast', 'sorted', 'SortInts', 'sorted'),
    ('LomutoLast/random vs SortInts/random', 'LomutoLast', 'random', 'SortInts', 'random'),
    ('ThreeWayMid/equal vs SortInts/equal', 'ThreeWayMid', 'equal', 'SortInts', 'equal'),
]
for label, a, ka, b, kb in pairs:
    print('%-45s %8.0f / %8.0f = %.2fx' % (label, med(a, ka), med(b, kb), med(a, ka) / med(b, kb)))
