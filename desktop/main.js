'use strict';
/* Debloat Pro by Paker (Windows): strona Debloat Pro i pełna kopia telefonu (Phone Backup) w jednym oknie.
   Telefon obsługuje WebUSB, telewizor – PakerTvAdb.exe (Debloat Pro Connector) uruchamiany w tle dopiero, gdy jest potrzebny. */
const { app, BrowserWindow, WebContentsView, ipcMain, Menu, shell, dialog, session, protocol, net } = require('electron');
require('./menu-pol.js'); // Wklej pod prawym przyciskiem
const path = require('path'), fs = require('fs'), http = require('http'), { spawn, execFile } = require('child_process'), { pathToFileURL } = require('url');
const ORIGIN = 'app://paker', HOME = ORIGIN + '/debloat/index.html', BACKUP = ORIGIN + '/kopia/index.html';
const WEB_BACKUP = /^https:\/\/(jkusa87-art\.github\.io|pakersoft\.com)\/phone-backup\//, WEB_HOME = /^https:\/\/(jkusa87-art\.github\.io|pakersoft\.com)\/debloat-pro\//;
const TV_EXE = process.env.PAKER_TV || path.join(app.isPackaged ? process.resourcesPath : __dirname, 'PakerTvAdb.exe');
const saveDir = require('./paker-folder')('Debloat Pro', 'Debloat Pro');
let win = null, kopia = null, closing = false;
protocol.registerSchemesAsPrivileged([{ scheme: 'app', privileges: { standard: true, secure: true, supportFetchAPI: true, stream: true } }]);
Menu.setApplicationMenu(null);

/* ---- telewizor ---- */
let tv = null; // { proc, port, code, ready, failed }
const freePort = () => new Promise((res, rej) => { const s = http.createServer(); s.on('error', rej); s.listen(0, '127.0.0.1', () => { const p = s.address().port; s.close(() => res(p)); }); });
function tvStart() {
  const t = tv = { failed: false, code: '' };
  t.ready = freePort().then((port) => new Promise((res) => {
    if (tv !== t) return res(false);
    t.port = port;
    const extra = process.env.PAKER_TV_ADB ? ['-adb', process.env.PAKER_TV_ADB] : [], p = t.proc = spawn(TV_EXE, ['-no-browser', '-port', String(port)].concat(extra), { windowsHide: true, stdio: ['ignore', 'pipe', 'ignore'] });
    let buf = ''; p.stdout.setEncoding('utf8');
    p.stdout.on('data', (d) => { if (t.up) return; buf = (buf + d).slice(-20000); const m = /Session code: ([a-f0-9]{32})/.exec(buf); if (m) t.code = m[1]; if (t.code && buf.includes('http://127.0.0.1:' + port)) { t.up = true; buf = ''; res(true); } });
    const end = () => { t.failed = true; t.up = false; res(false); }; p.on('error', end); p.on('close', end);
  })).catch(() => { t.failed = true; return false; });
  return t;
}
function tvAsk(t, method, url, body) {
  return new Promise((res) => {
    const q = http.request({ host: '127.0.0.1', port: t.port, method, path: url, headers: { Origin: 'https://jkusa87-art.github.io', 'X-Debloat-Pro': '1', 'X-Debloat-Session': t.code, 'Content-Type': 'application/json', 'Content-Length': body ? body.length : 0 } }, (r) => { const c = []; r.on('data', (d) => c.push(d)); r.on('end', () => res({ status: r.statusCode, body: Buffer.concat(c) })); r.on('error', () => res(null)); });
    q.on('error', () => res(null)); q.end(body || undefined);
  });
}
async function tvStop() { // oddaje też telefon na kablu: zatrzymuje serwer ADB, który sami uruchomiliśmy
  const t = tv; tv = null; if (!t) return;
  if (t.up) await Promise.race([tvAsk(t, 'POST', '/v2/release', Buffer.from('{}')), new Promise((r) => setTimeout(r, 6000))]);
  if (t.proc && t.proc.exitCode === null) t.proc.kill();
}
const json = (status, o) => new Response(JSON.stringify(o), { status, headers: { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' } });
async function tvRoute(r, u) {
  const p = u.pathname.slice(3); if (!/^\/v[12]\/[a-z]+$/.test(p)) return json(404, { error: 'not found' });
  if (r.headers.get('X-Debloat-Pro') !== '1') return json(403, { error: 'forbidden' });
  if (p === '/v1/hello') { const hours = 7 * 3600e3; if (!tv || (tv.at && Date.now() - tv.at > hours)) { await tvStop(); tvStart().at = Date.now(); } }
  const t = tv; if (!t) return json(503, { error: 'starting' });
  if (!t.up) return json(503, { error: t.failed ? 'failed' : 'starting' });
  const a = await tvAsk(t, r.method, p, r.method === 'POST' ? Buffer.from(await r.arrayBuffer()) : null);
  if (!a || a.status === 401) { if (tv === t) { tv = null; if (t.proc) t.proc.kill(); } return json(503, { error: 'starting' }); }
  return new Response(a.body, { status: a.status, headers: { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' } });
}

/* ---- okno: Debloat Pro, a nad nim – na czas kopii – Phone Backup ---- */
const js = (wc, code) => Promise.race([wc.executeJavaScript(code, true).catch(() => null), new Promise((r) => setTimeout(() => r(null), 1500))]);
const pl = () => /^pl/i.test(app.getLocale() || '');
/* telefon już podłączony i dopuszczony: łączymy od razu, bez klikania */
const CONNECT = `(async()=>{if(adb||busy||(typeof isTv==='function'&&isTv()))return;const l=await navigator.usb.getDevices();if(l.some(d=>d.configurations.some(c=>c.interfaces.some(i=>i.alternates.some(a=>a.interfaceClass===255&&a.interfaceSubclass===66&&a.interfaceProtocol===1)))))connect()})()`;
const fit = () => { if (win && kopia) { const [width, height] = win.getContentSize(); kopia.setBounds({ x: 0, y: 0, width, height }); } };
const web = () => ({ preload: path.join(__dirname, 'preload.js'), contextIsolation: true, nodeIntegration: false, sandbox: true });
const outside = (url) => { if (/^(https:\/\/|mailto:)/.test(url)) shell.openExternal(url).catch(() => {}); };
function guard(wc, home) {
  const own = (url) => { if (home && WEB_BACKUP.test(url)) openBackup(url); else if (!home && WEB_HOME.test(url)) closeBackup(); else outside(url); };
  wc.setWindowOpenHandler(({ url }) => { own(url); return { action: 'deny' }; });
  wc.on('will-navigate', (e, url) => { if (url.startsWith(home ? HOME : BACKUP)) return; e.preventDefault(); own(url); });
}
function openBackup(url) {
  if (kopia || !win) return;
  const lang = /lang=en/.test(url) || !/from=debloat/.test(url) && !pl() ? 'en' : 'pl';
  kopia = new WebContentsView({ webPreferences: web() }); kopia.setBackgroundColor('#0b101b'); const wc = kopia.webContents;
  guard(wc, false); win.contentView.addChildView(kopia); fit();
  wc.once('did-finish-load', () => setTimeout(() => { if (!wc.isDestroyed()) js(wc, CONNECT); }, 600)); // Debloat Pro najpierw oddaje telefon
  wc.loadURL(BACKUP + '?from=debloat&lang=' + lang); wc.focus();
}
function closeBackup() {
  if (!kopia) return; const v = kopia; kopia = null;
  if (win) win.contentView.removeChildView(v); v.webContents.close();
  if (win) { win.webContents.focus(); setTimeout(() => { if (win) js(win.webContents, CONNECT); }, 800); }
}
function createWindow() {
  win = new BrowserWindow({ width: 1280, height: 860, minWidth: 720, minHeight: 560, backgroundColor: '#0b101b', icon: path.join(__dirname, 'icon.png'), title: 'Debloat Pro by Paker', webPreferences: web() });
  guard(win.webContents, true); win.loadURL(HOME); win.on('resize', fit);
  win.on('close', async (e) => {
    if (closing) return; e.preventDefault(); if (win.asking) return; win.asking = true;
    const work = await js(win.webContents, 'typeof busy!=="undefined"&&!!busy') || (kopia && await js(kopia.webContents, 'typeof busy!=="undefined"&&!!busy'));
    if (work && (await dialog.showMessageBox(win, { type: 'question', buttons: ['OK', '✕'], defaultId: 1, cancelId: 1, message: 'Debloat Pro by Paker', detail: pl() ? 'Praca na urządzeniu trwa. Przerwać i zamknąć?' : 'Work on the device is in progress. Stop and close?' })).response !== 0) { win.asking = false; return; }
    closing = true; win.hide(); await tvStop(); win.close();
  });
  win.on('closed', () => { win = null; kopia = null; });
}
if (!app.requestSingleInstanceLock()) app.quit();
else {
  app.on('second-instance', () => { if (win) { if (win.isMinimized()) win.restore(); win.focus(); } });
  app.whenReady().then(() => {
    const root = path.join(__dirname, 'app');
    protocol.handle('app', (r) => {
      const u = new URL(r.url); if (u.host !== 'paker') return new Response('', { status: 404 });
      if (u.pathname.startsWith('/tv/')) return tvRoute(r, u);
      const f = path.normalize(path.join(root, decodeURIComponent(u.pathname)));
      return f.startsWith(root + path.sep) && fs.existsSync(f) ? net.fetch(pathToFileURL(f).href) : new Response('', { status: 404 });
    });
    const ses = session.defaultSession, own = (o) => { const s = String(o || ''); return s === ORIGIN || s.startsWith(ORIGIN + '/'); }, ALLOW = new Set(['fileSystem', 'usb', 'screen-wake-lock', 'clipboard-sanitized-write', 'fullscreen']);
    ses.setPermissionRequestHandler((wc, p, cb, d) => cb(ALLOW.has(p) && own(d.requestingUrl || wc.getURL())));
    ses.setPermissionCheckHandler((wc, p, o) => ALLOW.has(p) && own(o));
    ses.on('file-system-access-restricted', (e, d, cb) => cb(own(d.origin) ? 'allow' : 'deny')); // folder wskazany w oknie systemowym
    ses.setDevicePermissionHandler((d) => d.deviceType === 'usb' && own(d.origin));
    ses.on('select-usb-device', async (e, d, cb) => { // przy kilku telefonach pytamy, który
      e.preventDefault(); const l = d.deviceList || []; if (l.length < 2) return cb(l[0] ? l[0].deviceId : undefined);
      const names = l.map((x) => [x.manufacturerName, x.productName].filter(Boolean).join(' ') || x.serialNumber || 'Android'), r = await dialog.showMessageBox(win, { type: 'question', buttons: names.concat('✕'), cancelId: names.length, message: 'USB' });
      cb(l[r.response] ? l[r.response].deviceId : undefined);
    });
    saveDir.downloads(ses);
    createWindow();
  });
  app.on('window-all-closed', () => app.quit());
  const mine = (e) => win && e.sender === win.webContents && e.senderFrame === win.webContents.mainFrame && e.senderFrame.url.startsWith(ORIGIN + '/debloat/');
  ipcMain.handle('tv-stop', (e) => (mine(e) ? tvStop() : null));
  /* tylko po kliknięciu: zamyka adb.exe innych programów, bo trzyma telefon */
  ipcMain.handle('free-usb', async (e) => { if (!mine(e)) return; await tvStop(); if (process.platform === 'win32') await new Promise((r) => execFile('taskkill', ['/IM', 'adb.exe', '/F'], { windowsHide: true }, () => r())); await new Promise((r) => setTimeout(r, 1200)); });
}
