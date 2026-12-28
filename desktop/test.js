'use strict';
// Uruchamia prawdziwy program z atrapą telewizora i sprawdza: start, telewizor, przejście do kopii i powrót, blokadę obcych stron, zamknięcie.
// Potrzebne: node sync.js oraz PAKER_TV = Connector zbudowany na ten system (go build).
const { _electron } = require('playwright-core'), assert = require('assert'), fs = require('fs'), os = require('os'), path = require('path');
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), 'debloat-')), LOG = path.join(tmp, 'adb.log'), OUT = process.env.ZRZUTY || tmp;
const until = async (f, what, ms = 20000) => { const t = Date.now(); for (;;) { const v = await f(); if (v) return v; if (Date.now() - t > ms) throw new Error('czas minął: ' + what); await new Promise((r) => setTimeout(r, 150)); } };
const shot = (p, n) => (process.env.ZRZUTY ? p.screenshot({ path: path.join(OUT, n) }) : null);
(async () => {
  const el = await _electron.launch({ args: [__dirname, '--no-sandbox', '--disable-gpu', '--lang=pl', '--user-data-dir=' + path.join(tmp, 'dane')], env: { ...process.env, LANGUAGE: 'pl', PAKER_TV_ADB: path.join(__dirname, 'proby', 'adb'), ADB_LOG: LOG } });
  const main = await el.firstWindow(), err = []; main.on('pageerror', (e) => err.push('debloat: ' + e)); await main.waitForLoadState();
  await el.evaluate(({ shell }) => { global.links = []; shell.openExternal = async (u) => { global.links.push(u); }; });
  /* strona wie, że jest programem; żadnych pobrań Connectora ani obcych skryptów */
  assert.equal(main.url(), 'app://paker/debloat/index.html'); assert.equal(await main.evaluate(() => typeof window.require + typeof window.pakerDebloat), 'undefinedobject');
  await main.evaluate(() => { lang = 'pl'; applyLang(); });
  assert.equal(await main.textContent('#bPB'), 'Zrób kopię telefonu'); assert.ok(!/przeglądar|nowej karcie/.test(await main.evaluate(() => $('krok2').innerText)));
  assert.ok(!fs.existsSync(LOG), 'ADB nie działa, dopóki nikt nie wybrał telewizora');
  await until(() => main.evaluate(() => !!document.getElementById('paker-ad')), 'pasek rodziny');
  await shot(main, '1-start.png');
  /* telewizor: bez kodu i osobnego programu */
  await main.click('#modeSw [data-mode=tv]'); await until(() => main.evaluate(() => !!conInfo && !busy), 'połączenie z siecią', 60000);
  assert.ok(await main.evaluate(() => $('conPair').hidden && getComputedStyle(document.querySelector('[data-t=bDlCon]')).display === 'none'));
  await main.evaluate(() => { $('manualBox').open = true; $('tvIp').value = '192.168.1.50'; return connectTv(); });
  assert.equal(await main.evaluate(() => adb && adb.model), 'Paker Test TV'); await main.locator('#krok2tv').scrollIntoViewIfNeeded(); await shot(main, '2-telewizor.png');
  /* bez nagłówka strony nie ma dostępu do ADB */
  assert.equal(await main.evaluate(() => fetch('/tv/v2/devices').then((r) => r.status)), 403);
  /* awaria pomocnika: program sam uruchamia go ponownie */
  await main.evaluate(() => window.pakerDebloat.tvStop()); assert.ok(/kill-server/.test(fs.readFileSync(LOG, 'utf8')));
  assert.equal(await main.evaluate(() => capi('/v2/devices').then((r) => r.status)), 503);
  await until(() => main.evaluate(() => !!conInfo), 'ponowne uruchomienie', 30000);
  /* kopia w tym samym oknie i powrót */
  await main.evaluate(() => { if (adb) { adb = null; setConn('off'); } }); await main.click('#modeSw [data-mode=phone]');
  await main.click('#bPB'); const view = await until(() => el.windows().find((w) => w.url().startsWith('app://paker/kopia/')), 'kopia');
  view.on('pageerror', (e) => err.push('kopia: ' + e)); await view.waitForLoadState();
  assert.ok(await view.evaluate(() => !$('bBack').hidden && $('noApi').hidden && !!navigator.usb && !!window.showDirectoryPicker && typeof window.pakerDebloat === 'undefined'));
  assert.equal(await view.evaluate(() => fetch('PhoneBackupByPaker.apk').then((r) => r.blob()).then((b) => b.size > 50000)), true);
  assert.ok(await view.evaluate(() => innerWidth) >= await main.evaluate(() => innerWidth) - 20); await new Promise((r) => setTimeout(r, 900)); await shot(view, '3-kopia.png');
  assert.ok(await view.evaluate(() => { const r = $('bBack').getBoundingClientRect(); return r.width > 80 && r.top > 0 && r.bottom < innerHeight; }), 'powrót na widoku'); assert.ok(!/przeglądar|nie instalujesz/.test(await view.evaluate(() => document.querySelector('[data-t=i1a]').innerText + document.querySelector('[data-t=foot]').innerText)));
  await view.click('#bBack', { noWaitAfter: true }).catch(() => {}); await until(() => !el.windows().some((w) => w.url().includes('/kopia/')), 'powrót');
  await main.click('#bPB'); await until(() => el.windows().some((w) => w.url().startsWith('app://paker/kopia/')), 'kopia drugi raz');
  /* drugi język: cała aplikacja, także kopia w środku */
  await el.windows().find((w) => w.url().includes('/kopia/')).click('#bBack', { noWaitAfter: true }).catch(() => {}); await until(() => !el.windows().some((w) => w.url().includes('/kopia/')), 'powrót 2');
  await main.evaluate(() => document.querySelector('.lang [data-lang=de]').click()); await until(() => main.evaluate(() => $('bPB').textContent === 'Handy sichern'), 'niemiecki');
  assert.deepEqual(await main.evaluate(() => Object.values(EN).filter((x) => /[a-z]{2}/i.test(x) && LX(x) === x && !/^(System|Connector|Standard|Android|Google|Nvidia|Code|Status)/.test(x) && LDICT.de[x] == null)), []);
  await main.click('#bPB'); const deView = await until(() => el.windows().find((w) => w.url().startsWith('app://paker/kopia/')), 'kopia po niemiecku'); await until(() => deView.evaluate(() => document.getElementById('bBack') && $('bBack').textContent === '← Zurück zu Debloat Pro'), 'kopia: niemiecki');
  assert.deepEqual(await deView.evaluate(() => Object.values(EN).filter((x) => /[a-z]{2}/i.test(x) && LDICT.de[x] == null)), []); await new Promise((r) => setTimeout(r, 600)); await shot(deView, '4-kopia-de.png'); await shot(main, '5-de.png');
  /* obce strony otwierają się w przeglądarce, nie w programie */
  await main.evaluate(() => { location.href = 'https://example.com/a'; }); await main.evaluate(() => { window.open('https://example.com/b'); window.open('file:///etc/passwd'); });
  await until(async () => (await el.evaluate(() => global.links)).length >= 2, 'linki'); assert.deepEqual((await el.evaluate(() => global.links)).sort(), ['https://example.com/a', 'https://example.com/b']); assert.equal(main.url(), 'app://paker/debloat/index.html');
  /* zamknięcie w trakcie pracy pyta, a po zgodzie sprząta */
  await el.evaluate(({ dialog }) => { global.asked = 0; dialog.showMessageBox = async () => { global.asked++; return { response: 1 }; }; });
  await main.evaluate(() => { busy = true; }); await el.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows()[0].close()); await until(() => el.evaluate(() => global.asked === 1), 'pytanie'); assert.equal(await el.evaluate(({ BrowserWindow }) => BrowserWindow.getAllWindows().length), 1);
  await main.evaluate(() => { busy = false; }); const gone = new Promise((r) => el.on('close', r)); await el.evaluate(({ BrowserWindow }) => { setTimeout(() => BrowserWindow.getAllWindows()[0].close(), 50); }); await Promise.race([gone, new Promise((r, j) => setTimeout(() => j(new Error('program się nie zamknął')), 15000))]);
  assert.deepEqual(err, []); console.log('OK: start, telewizor, kopia i powrót, linki, zamykanie'); process.exit(0);
})().catch((e) => { console.error(e); process.exit(1); });
