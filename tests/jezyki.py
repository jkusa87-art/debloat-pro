"""Każdy język z listy ma komplet tekstów: wszystkie tr(), słownik EN i tabele strony; te same znaczniki HTML. Strona działa po zmianie języka."""
import functools, http.server, json, pathlib, re, subprocess, sys, threading
from playwright.sync_api import sync_playwright
ROOT = pathlib.Path(sys.argv[1] if len(sys.argv) > 1 else pathlib.Path(__file__).resolve().parents[1])
JS = r"""()=>{const s=[...document.scripts].map(x=>x.textContent).join('\n'),out=new Set();let m;const re=/\btr\(/g;
while(m=re.exec(s)){let d=0,q='',i=m.index+3,st=i,a=[];for(;i<s.length;i++){const c=s[i];if(q){if(c==='\\')i++;else if(c===q)q='';continue}if("'\"`".includes(c)){q=c;continue}if('([{'.includes(c))d++;else if(')]}'.includes(c)){if(!d){a.push(s.slice(st,i));break}d--}else if(c===','&&!d){a.push(s.slice(st,i));st=i+1}}
 if(a.length===2)try{const v=Function('return ('+a[1]+')')();if(typeof v==='string')out.add(v)}catch(e){}}
Object.values(EN).forEach(v=>out.add(v));
if(typeof CATS!=='undefined'){Object.values(CATS).forEach(c=>{out.add(c[2]);out.add(c[3])});Object.values(ACATS).forEach(c=>out.add(c[1]));GAPPS.forEach(a=>{out.add(a.n[1]);out.add(a.d[1])})}
return [...out].filter(x=>/[A-Za-z]{2}/.test(x))}"""
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(type('H', (http.server.SimpleHTTPRequestHandler,), {'log_message': lambda *a: None}), directory=str(ROOT)))
threading.Thread(target=srv.serve_forever, daemon=True).start(); U = f'http://127.0.0.1:{srv.server_port}/'
with sync_playwright() as pw:
    b = pw.chromium.launch(); g = b.new_page(locale='pl-PL', viewport={'width': 1200, 'height': 900}); err = []; g.on('pageerror', lambda e: err.append(str(e)))
    g.route('**/*', lambda r: r.continue_() if r.request.url.startswith(U) else r.abort()); g.goto(U); g.wait_for_timeout(400)
    need = g.evaluate(JS); assert len(need) > 150, len(need)
    for c in g.evaluate('LANGS'):
        g.evaluate(f"document.querySelector('.lang [data-lang={c}]').click()"); g.wait_for_function(f"document.documentElement.lang==='{c}'")
        if c in ('pl', 'en'): continue
        miss = g.evaluate('n=>n.filter(x=>LDICT[lang][x]==null&&LDICT[lang][x.replace(/\\d+/g,"#")]==null)', need); assert not miss, (c, len(miss), miss[:15])
        bad = g.evaluate(r"n=>n.filter(x=>{const t=s=>(s.match(/<[^>]+>/g)||[]).sort().join();return t(x)!==t(LX(x))})", need); assert not bad, bad[:5]
        assert g.evaluate("LX('Your apps uninstalled: ')") if 'debloat' in ROOT.name else True
        g.screenshot(path=f'/tmp/jezyk-{ROOT.name}-{c}.png'); print(c, len(need), 'tekstów')
    assert not err, err
    d = b.new_page(locale='de-DE'); d.route('**/*', lambda r: r.continue_() if r.request.url.startswith(U) else r.abort()); d.goto(U); d.wait_for_timeout(500); assert d.evaluate('lang') == 'de' and d.evaluate("document.querySelector('[data-t=h1],[data-t=n1]').textContent") != d.evaluate("PL.n1")
    b.close(); print('PASS: języki', ROOT.name)
