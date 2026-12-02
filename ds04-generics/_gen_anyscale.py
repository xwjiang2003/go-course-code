# -*- coding: utf-8 -*-
"""生成 any 版存 32 种类型的体积样本，和 scale32 做公平对照。"""
import os

BASE = os.path.dirname(os.path.abspath(__file__))
d = os.path.join(BASE, 'cmd', 'anyscale32')
os.makedirs(d, exist_ok=True)
lines = ['// any 栈存 32 种类型的体积样本，和 scale32 做公平对照。', 'package main', '',
         'import (', '\t"fmt"', '', '\tg "ds04generics"', ')', '']
for i in range(32):
    lines.append('type T%d struct { A, B int64 }' % i)
lines.append('')
lines.append('func main() {')
lines.append('\ts := g.NewAnyStack(32 * 8)')
for i in range(32):
    lines.append('\tfor j := 0; j < 8; j++ { s.Push(T%d{A: int64(j), B: int64(j * 2)}) }' % i)
lines.append('\tv, _ := s.Pop()')
lines.append('\tfmt.Println(v)')
lines.append('}')
open(os.path.join(d, 'main.go'), 'w', encoding='utf-8').write('\n'.join(lines) + '\n')
print('generated', d)
