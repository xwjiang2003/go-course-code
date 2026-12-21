# -*- coding: utf-8 -*-
"""从 bench_raw.txt 按 size 取 ns/op 中位数，输出讲稿口径。"""
import re
from statistics import median

lines = open('bench_raw.txt', encoding='utf-8').read().splitlines()
data = {}
for ln in lines:
    m = re.match(r'BenchmarkSmallN/(insert|stdsort)_n(\d+)-\d+\s+\d+\s+([\d.]+) ns/op', ln)
    if m:
        key = (m.group(1), int(m.group(2)))
        data.setdefault(key, []).append(float(m.group(3)))

for n in (8, 16, 32, 64, 128, 1024):
    ins = median(data[('insert', n)])
    std = median(data[('stdsort', n)])
    ratio = ins / std
    print(f'n={n:<5} 插入={ins:>9.1f}ns  sort.Ints={std:>9.1f}ns  比值={ratio:.2f}x  '
          f'{"插入快" if ratio < 1 else "标准库快"}')
