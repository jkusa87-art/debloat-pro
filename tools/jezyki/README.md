# Dodanie języka (Debloat Pro i Phone Backup, wspólny słownik)

Repozytoria `debloat-pro` i `phone-backup` leżą obok siebie.

1. `en.json` – teksty angielskie, numerowane od 0. Przetłumacz je do `<kod>1.txt` (0–399) i `<kod>2.txt` (400–781): `numer tekst`, jedna linia na tekst, te same znaczniki HTML.
2. `<kod>3.tsv` – kategorie, foldery i teksty tylko z programu: lewa kolumna jak w `de3.tsv`, prawa przetłumaczona. `#` oznacza liczbę.
3. `python3 tools/jezyki/build.py <kod>` zapisuje `jezyki/<kod>.js` w obu repozytoriach.
4. W obu `index.html`: kod w `LANGS`, w liście przy `let lang` i w wykrywaniu języka, oraz `<button data-lang="<kod>">`.
5. `python3 tests/jezyki.py` i `python3 tests/jezyki.py ../phone-backup` – komplet tekstów i zgodność znaczników.
