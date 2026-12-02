# -*- coding: utf-8 -*-
"""生成 1/4/16/32 种类型实例化的体积样本，实测泛型单态化的二进制代价。"""
import os

BASE = os.path.dirname(os.path.abspath(__file__))

for n in (1, 4, 16, 32):
    d = os.path.join(BASE, 'cmd', 'scale%d' % n)
    os.makedirs(d, exist_ok=True)
    lines = [
        '// 泛型栈实例化 %d 种元素类型的体积样本。' % n,
        'package main',
        '',
        'import (',
        '\t"fmt"',
        '',
        '\tg "ds04generics"',
        ')',
        '',
    ]
    for i in range(n):
        lines.append('type T%d struct { A, B int64 }' % i)
    lines.append('')
    lines.append('func main() {')
    for i in range(n):
        lines.append('\ts%d := g.NewStack[T%d](8)' % (i, i))
        lines.append('\tfor j := 0; j < 8; j++ { s%d.Push(T%d{A: int64(j), B: int64(j * 2)}) }' % (i, i))
    lines.append('\tv, _ := s0.Pop()')
    lines.append('\tfmt.Println(v)')
    lines.append('}')
    open(os.path.join(d, 'main.go'), 'w', encoding='utf-8').write('\n'.join(lines) + '\n')
    print('generated', d)
