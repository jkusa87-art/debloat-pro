"""Włącza języki w index.html obu repozytoriów: python3 tools/jezyki/wlacz.py cs sk"""
import os, re, sys
R = os.path.abspath(os.path.dirname(os.path.abspath(__file__)) + '/../../..') + '/'
for r in ('debloat-pro', 'phone-backup'):
    p = f'{R}{r}/index.html'; s = open(p, encoding='utf-8', newline='').read()
    for c in sys.argv[1:]:
        assert os.path.exists(f'{R}{r}/jezyki/{c}.js'), c
        if f'data-lang="{c}"' in s: continue
        n = 0
        def add(m):
            global n; n += 1; return m[1] + f",'{c}'" + m[2]
        s = re.sub(r"(\['pl'(?:,'[a-z]{2}')+)(\]\.find\(c=>\(navigator|\]\.includes\(lang\)|\],LDICT=)", add, s); assert n == 3, (r, c, n)
        s, k = re.subn(r'(<button data-lang="[a-z]{2}" aria-pressed="false">[A-Z]{2}</button>)(?=</span>)', lambda m: m[1] + f'<button data-lang="{c}" aria-pressed="false">{c.upper()}</button>', s); assert k == 1, (r, c, k)
    open(p, 'w', encoding='utf-8', newline='').write(s); print(r, re.search(r'const LANGS=\[[^\]]*\]', s)[0])
