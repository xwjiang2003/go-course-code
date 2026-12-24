# -*- coding: utf-8 -*-
"""从 bench_raw.txt 按子基准取 ns/op 中位数，输出讲稿口径与关键比值。"""
import re
from statistics import median

lines = open('bench_raw.txt', encoding='utf-8').read().splitlines()
data = {}
for ln in lines:
    m = re.match(r'BenchmarkSearch/(\w+)/(n\d+)-\d+\s+\d+\s+([\d.]+) ns/op', ln)
    if m:
        impl, size, ns = m.group(1), m.group(2), float(m.group(3))
        data.setdefault((impl, size), []).append(ns)

print('%-20s %-12s %14s' % ('impl', 'n', 'median_ns'))
for (impl, size), vals in sorted(data.items(), key=lambda kv: (kv[0][1], kv[0][0])):
    print('%-20s %-12s %14.0f' % (impl, size, median(vals)))

print('\n[ratio]')
def med(impl, size):
    return median(data[(impl, size)])

for tag in ('n1000', 'n100000', 'n10000000'):
    print('%s: Linear/BinaryPos = %.2fx, Linear/SortSearchInts = %.1fx, SortSearchClosure/SortSearchInts = %.2fx, LowerBound/BinaryPos = %.2fx, BinaryTrace/BinaryPos = %.2fx' % (
        tag, med('Linear', tag) / med('BinaryPos', tag),
        med('Linear', tag) / med('SortSearchInts', tag),
        med('SortSearchClosure', tag) / med('SortSearchInts', tag),
        med('LowerBound', tag) / med('BinaryPos', tag), med('BinaryTrace', tag) / med('BinaryPos', tag)))
