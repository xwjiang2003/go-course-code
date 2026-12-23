# -*- coding: utf-8 -*-
"""从 bench_raw.txt 按子基准取 ns/op 中位数，输出讲稿口径与关键比值。"""
import re
from statistics import median

lines = open('bench_raw.txt', encoding='utf-8').read().splitlines()
data = {}
for ln in lines:
    m = re.match(r'Benchmark(APIInt|APIPair|Layer)/(\w+)(?:/(n\d+))?-\d+\s+\d+\s+([\d.]+) ns/op', ln)
    if m:
        grp, impl, size, ns = m.group(1), m.group(2), m.group(3), float(m.group(4))
        data.setdefault((grp, impl, size), []).append(ns)

print('%-10s %-22s %-8s %12s' % ('group', 'impl', 'n', 'median_ns'))
for (grp, impl, size), vals in data.items():
    print('%-10s %-22s %-8s %12.0f' % (grp, impl, size or '-', median(vals)))

print('\n[ratio]')
def med(grp, impl, size=None):
    return median(data[(grp, impl, size)])

for tag in ('n2000', 'n100000'):
    print('APIInt %s: Slice/Ints = %.2fx, SortInterface/Ints = %.2fx, Slice/SlicesSort = %.2fx' % (
        tag, med('APIInt', 'Slice', tag) / med('APIInt', 'Ints', tag),
        med('APIInt', 'SortInterface', tag) / med('APIInt', 'Ints', tag),
        med('APIInt', 'Slice', tag) / med('APIInt', 'SlicesSort', tag)))
for tag in ('n2000', 'n100000'):
    print('APIPair %s: Stable/Slice = %.2fx, SliceStable/Slice = %.2fx, SliceStable/SlicesSortStableFunc = %.2fx' % (
        tag, med('APIPair', 'Stable', tag) / med('APIPair', 'Slice', tag),
        med('APIPair', 'SliceStable', tag) / med('APIPair', 'Slice', tag),
        med('APIPair', 'SliceStable', tag) / med('APIPair', 'SlicesSortStableFunc', tag)))
print('\n[Layer: 每轮 1000 次操作 -> 单次 ns]')
for impl in ('DirectLess', 'ClosureLess', 'DirectSwap', 'ClosureSwap', 'ReflectSwapperOnce', 'ReflectSwapperOnceAndSwap'):
    v = med('Layer', impl)
    print('  %-26s %10.2f ns/op  %8.3f ns/次' % (impl, v, v / 1000.0 if impl in (
        'DirectLess', 'ClosureLess', 'DirectSwap', 'ClosureSwap') else v))
