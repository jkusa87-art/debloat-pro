#!/usr/bin/env python3
"""Pobiera ikony aplikacji ze Sklepu Play dla pakietów z bazy strony (DB i APPS w index.html)
oraz z icons/extra.txt. Zapisuje icons/<pakiet>.webp (64 px) i icons/list.json (lista pakietów z ikoną).
Pakiety, których nie ma w Sklepie Play, trafiają do icons/missing.json i są sprawdzane ponownie po 60 dniach.
Uruchamiane przez GitHub Action (.github/workflows/play-icons.yml). Wymaga: pip install pillow."""
import io, json, os, re, sys, time, urllib.request, urllib.error

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
ICONS = os.path.join(ROOT, 'icons')
SIZE, RETRY_DAYS = 64, 60
LIMIT = int(os.environ.get('LIMIT', '600'))   # maks. zapytań na jedno uruchomienie
UA = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36'
PKG = re.compile(r'^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z0-9_]+)+$')

def block(src, name):
    i = src.index('const %s=[' % name)
    return src[i:src.index('\n];', i)]

def packages():
    src = open(os.path.join(ROOT, 'index.html'), encoding='utf-8').read()
    out = set()
    for name in ('DB', 'APPS'):
        for m in re.finditer(r'^\s*\[["\']([^"\']+)["\']|\],\s*\[["\']([^"\']+)["\']', block(src, name), re.M):
            p = m.group(1) or m.group(2)
            if PKG.match(p): out.add(p)           # pomija prefiksy z „*”
    extra = os.path.join(ICONS, 'extra.txt')
    if os.path.exists(extra):
        for line in open(extra, encoding='utf-8'):
            p = line.split('#')[0].strip()
            if PKG.match(p): out.add(p)
    return sorted(out)

def get(url):
    req = urllib.request.Request(url, headers={'User-Agent': UA, 'Accept-Language': 'en'})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read()

def icon_url(pkg):
    try:
        html = get('https://play.google.com/store/apps/details?id=%s&hl=en&gl=US' % pkg).decode('utf-8', 'replace')
    except urllib.error.HTTPError as e:
        if e.code == 404: return None
        raise
    for rx in (r'<img[^>]+src="(https://play-lh\.googleusercontent\.com/[^"]+)"[^>]*alt="Icon image"',
               r'<img[^>]+alt="Icon image"[^>]*src="(https://play-lh\.googleusercontent\.com/[^"]+)"',
               r'<meta property="og:image" content="(https://play-lh\.googleusercontent\.com/[^"]+)"'):
        m = re.search(rx, html)
        if m: return m.group(1).split('=')[0] + '=s128'
    return None

def main():
    from PIL import Image
    os.makedirs(ICONS, exist_ok=True)
    mpath = os.path.join(ICONS, 'missing.json')
    missing = json.load(open(mpath)) if os.path.exists(mpath) else {}
    now = int(time.time())
    todo = [p for p in packages()
            if not os.path.exists(os.path.join(ICONS, p + '.webp'))
            and now - missing.get(p, 0) > RETRY_DAYS * 86400]
    print('do sprawdzenia:', len(todo), '(limit', LIMIT, ')')
    got = fails = 0
    for p in todo[:LIMIT]:
        try:
            u = icon_url(p)
            if not u:
                missing[p] = now; continue
            im = Image.open(io.BytesIO(get(u))).convert('RGBA').resize((SIZE, SIZE), Image.LANCZOS)
            im.save(os.path.join(ICONS, p + '.webp'), 'WEBP', quality=82, method=6)
            missing.pop(p, None); got += 1
        except Exception as e:
            fails += 1; print('błąd', p, e, file=sys.stderr)
            if fails > 25: print('za dużo błędów – przerywam', file=sys.stderr); break
        time.sleep(0.7)
    have = sorted(f[:-5] for f in os.listdir(ICONS) if f.endswith('.webp'))
    json.dump(have, open(os.path.join(ICONS, 'list.json'), 'w'), separators=(',', ':'))
    json.dump(dict(sorted(missing.items())), open(mpath, 'w'), indent=0)
    print('pobrane:', got, 'razem ikon:', len(have), 'brak w Sklepie Play:', len(missing))

if __name__ == '__main__':
    main()
