'use strict';
// Składa folder app/ z obu stron: Debloat Pro (to repozytorium) i Phone Backup (repozytorium phone-backup; ścieżka w PHONE_BACKUP albo obok).
const fs = require('fs'), path = require('path');
const up = path.join(__dirname, '..'), pb = path.resolve(process.env.PHONE_BACKUP || path.join(up, '..', 'phone-backup')), out = path.join(__dirname, 'app');
fs.rmSync(out, { recursive: true, force: true });
const put = (from, dir, names) => { fs.mkdirSync(path.join(out, dir), { recursive: true }); for (const n of names) fs.cpSync(path.join(from, n), path.join(out, dir, n), { recursive: true }); };
put(up, 'debloat', ['index.html', 'paker-theme.js', 'paker-ads.js', 'assets', 'icons', 'jezyki']);
put(pb, 'kopia', ['index.html', 'paker-theme.js', 'paker-ads.js', 'privacy.html', 'icon.png', 'assets', 'docs', 'PhoneBackupByPaker.apk', 'helper-version.json']);
/* jedna, najnowsza wersja wspólnych skryptów rodziny (pasek, ustawienia, pytanie o aktualizację) w obu częściach */
for (const n of ['paker-theme.js', 'paker-ads.js']) fs.copyFileSync(path.join(pb, n), path.join(out, 'debloat', n));
fs.cpSync(path.join(up, 'jezyki'), path.join(out, 'kopia', 'jezyki'), { recursive: true });
/* wbudowana kopia aktualizuje się razem z programem, więc sama nie pyta o nową wersję */
const f = path.join(out, 'kopia', 'index.html'), a = 'data-app="phone-backup" defer', s = fs.readFileSync(f, 'utf8');
if (s.split(a).length !== 2) throw new Error('phone-backup/index.html: brak znacznika paker-ads.js');
fs.writeFileSync(f, s.replace('<script src="paker-ads.js" ' + a, () => '<script src="kopia-w-programie.js"></script>\n<script src="paker-ads.js" data-app="phone-backup" data-wersja="nie" defer'));
fs.copyFileSync(path.join(__dirname, 'kopia-w-programie.js'), path.join(out, 'kopia', 'kopia-w-programie.js'));
fs.copyFileSync(path.join(up, 'assets', 'debloat-pro.png'), path.join(__dirname, 'icon.png'));
