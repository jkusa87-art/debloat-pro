"""Uruchamia prawdziwą stronę w przeglądarce z udawanym telewizorem (atrapa ADB) i sprawdza cały przebieg."""
import functools, http.server, pathlib, threading
from playwright.sync_api import sync_playwright
ROOT = pathlib.Path(__file__).resolve().parents[1]
class H(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *a): pass
srv = http.server.ThreadingHTTPServer(('127.0.0.1', 0), functools.partial(H, directory=str(ROOT)))
threading.Thread(target=srv.serve_forever, daemon=True).start()
FAKE = r"""
const INP='com.xiaomi.android.tvsetup.partnercustomizer';
window.T={cmds:[],inst:new Set([INP,'com.netflix.ninja','com.a.ok','com.a.blok','com.a.twarda','com.a.beton','com.mitv.tvhome.mitvplus']),
 dis:new Set(),susp:new Set(),free:1000000,sleep:'null'};
const pk=x=>[...x].map(p=>'package:'+p).join('\n')+'\n';const all=pk(T.inst);
T.one=c=>{c=c.replace(/ 2>&1| 2>\/dev\/null/g,'').trim();let m;
 if(c==='getprop')return '[ro.product.manufacturer]: [Nokia]\n[ro.product.model]: [Streaming Box 8000]\n[ro.build.version.sdk]: [30]\n[ro.serialno]: [T1]\n';
 if(c==='pm list packages')return pk(T.inst);if(/packages -[us]$/.test(c))return all;if(/packages -d$/.test(c))return pk(T.dis);
 if(c.startsWith('dumpsys package packages'))return [...T.inst].map(p=>'  Package ['+p+'] (1):\n'+(T.susp.has(p)?'    User 0: installed=true suspended=true\n':'')).join('');
 if(c.startsWith('df '))return '/dev/x 8000000 '+(8000000-T.free)+' '+T.free+' 80% /data\n';
 if(c==='cat /proc/meminfo')return 'MemTotal: 2000000 kB\nMemAvailable: 900000 kB\n';
 if(m=c.match(/^pm uninstall -k --user 0 (.+)$/)){if(/\.ok$|mitv/.test(m[1])){T.inst.delete(m[1]);return 'Success\n'}return 'Failure [DELETE_FAILED_INTERNAL_ERROR]\n'}
 if(m=c.match(/^pm disable-user --user 0 (.+)$/)){if(/twarda|beton/.test(m[1]))return "Exception: java.lang.SecurityException: Cannot disable a protected package\n";T.dis.add(m[1]);return 'Package '+m[1]+' new state: disabled-user\n'}
 if(m=c.match(/^pm suspend --user 0 (.+)$/)){if(/beton/.test(m[1]))return 'Package '+m[1]+' new suspended state: false\n';T.susp.add(m[1]);return 'Package '+m[1]+' new suspended state: true\n'}
 if(m=c.match(/^pm unsuspend --user 0 (.+)$/)){T.susp.delete(m[1]);return 'Package '+m[1]+' new suspended state: false\n'}
 if(m=c.match(/^pm enable (.+)$/)){T.dis.delete(m[1]);return 'Package '+m[1]+' new state: enabled\n'}
 if(c.startsWith('pm trim-caches')){T.free+=512000;return 'Exception: java.io.IOException: Failed to free 1048576000000\n'}
 if(m=c.match(/^settings put secure sleep_timeout (.+)$/)){T.sleep=m[1];return ''}
 if(c==='settings get secure sleep_timeout')return T.sleep+'\n';
 if(c.startsWith('settings get'))return 'null\n';
 if(m=c.match(/^echo (@@)$/))return '@@\n';return ''};
adb={net:true,serial:'T1',model:'Nokia',alive:true,close:async()=>{},run:async()=>{},shell:async c=>{T.cmds.push(c);
  return c.split(/;(?![^(]*\))/).map(T.one).join('')}};
setConn('on');
"""
with sync_playwright() as pw:
    b = pw.chromium.launch(); g = b.new_page(viewport={'width': 1200, 'height': 1000}, locale='pl-PL'); err = []
    g.on('pageerror', lambda e: err.append(str(e)))
    g.route('**/*', lambda r: r.continue_() if r.request.url.startswith(f'http://127.0.0.1:{srv.server_port}/') else r.abort())
    g.goto(f'http://127.0.0.1:{srv.server_port}/?tryb=tv'); g.wait_for_timeout(500)
    g.add_script_tag(content=FAKE); ev = g.evaluate
    ev('doScan()')
    # przycisk Input chroniony: ma opis, nie da się go zaznaczyć ani usunąć
    assert ev("items().find(i=>i[0]===INP).slice(2,5).join('|')").startswith('lock|') and ev("isProtected(INP)")
    assert g.locator(f'[data-arm="com.xiaomi.android.tvsetup.partnercustomizer"]').is_disabled()
    ev("sel=new Set([INP,'com.a.ok','com.a.blok','com.a.twarda','com.a.beton']);$('oReboot').checked=false;$('oDex').checked=false;$('oDns').value='';$('oAnim').value='';$('oSleep').value='7200000';render();setConn();armed=true")
    ev('run()'); T = lambda e: ev('(()=>{const t=T;return ' + e + '})()'); log = ev("logLines.join('\\n')")
    assert T('t.inst.has(INP)') and not T("t.cmds.some(c=>c.includes('uninstall')&&c.includes(INP))")
    assert not T("t.inst.has('com.a.ok')") and T("t.dis.has('com.a.blok')&&t.susp.has('com.a.twarda')&&!t.susp.has('com.a.beton')")
    assert '✘ com.a.beton' in log and 'wstrzymana' in log, log
    assert T('t.sleep') == '7200000' and '✔ Wyłączanie po bezczynności' in log
    assert 'zwolniono 500.0 MB'.replace('.', ',') in log, log
    eff = g.locator('#effTv').inner_text(); assert 'Wolne miejsce' in eff and '500 MB' in eff and 'aplikacje: 3' in eff, eff
    g.locator('#krok3').scroll_into_view_if_needed(); g.evaluate("$('wakeTip').open=true")
    for l in ('pl', 'en'):
        ev(f"lang='{l}';applyLang()"); g.locator('#wakeTip').screenshot(path=f'/tmp/wake-{l}.png'); g.locator('.opts').first.screenshot(path=f'/tmp/opts-{l}.png')
        missing = ev("[...document.querySelectorAll('[data-t]')].map(e=>e.dataset.t).filter(k=>!(k in EN))"); assert not missing, missing
    g.locator('#effTv').screenshot(path='/tmp/eff.png')
    # po ponownym skanie wstrzymana widoczna jako wyłączona i da się ją włączyć
    ev("lang='pl';applyLang();doScan()"); assert ev("scan.dis.has('com.a.twarda')&&scan.susp.has('com.a.twarda')")
    ev("sel=new Set();act=new Map([['com.a.twarda','on']]);$('oCache').checked=false;$('oSleep').value='';armed=true;run()")
    assert not T("t.susp.has('com.a.twarda')") and not ev("scan.dis.has('com.a.twarda')")
    ev("document.querySelector('[data-mode=phone]').click()"); g.wait_for_timeout(200); assert not g.locator('#wakeTip').is_visible() and not g.locator('#oSleep').is_visible()
    assert not err, err; print('PASS: Debloat Pro, telewizor'); b.close()
