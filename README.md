# Debloat Pro for Android by Paker

**Usuń reklamy i zbędne aplikacje z Androida przez debugowanie USB (ADB) – prosto z przeglądarki.**
*Remove ads and bloatware from Android via USB debugging (ADB) – right in your browser.*

👉 **https://jkusa87-art.github.io/debloat-pro/**

## Co to jest

Profesjonalne narzędzie serwisowe, a nie kolejny „cleaner”. Łączy się z telefonem kablem USB przez ADB (WebUSB) i usuwa systemowe silniki reklam, usługi śledzące i preinstalowane aplikacje producenta, operatora i partnerów.

- bez instalowania programów – działa w Chrome, Edge i Operze na komputerze,
- skan tylko odczytuje dane; przed usunięciem widzisz opis każdej aplikacji i możesz ją odznaczyć,
- kategorie: śledzenie, reklamy, gry, aplikacje producenta, partnerów, Google, operatorów, diagnostyka,
- blokada reklam w całym systemie przez Prywatny DNS (AdGuard), szybsze animacje, optymalizacja aplikacji,
- wszystko jest odwracalne (`pm uninstall -k --user 0`, przywracanie przez `cmd package install-existing`),
- darmowe, bez reklam, bez zbierania danych – komunikacja odbywa się tylko między przeglądarką a telefonem,
- język polski i angielski.

## Jak używać

1. Włącz w telefonie **Opcje programisty → Debugowanie USB**.
2. Podłącz telefon kablem z transmisją danych. Jeśli masz zainstalowane ADB, zamknij je: `adb kill-server`.
3. Otwórz stronę w Chrome/Edge, kliknij **Połącz z telefonem** i zezwól na debugowanie na telefonie.
4. Zeskanuj, odznacz to, co chcesz zostawić, i kliknij **Usuń zaznaczone i zastosuj**.

Wersja offline: pobierz `index.html`, `serwer.ps1` i `Uruchom.bat` i uruchom `Uruchom.bat` (Windows).

## English

A professional service tool, not another “cleaner”. It connects to the phone over USB (ADB via WebUSB) and removes system ad engines, tracking services and preinstalled bloatware. Every app is described and can be unticked; everything is reversible. Works in Chrome, Edge and Opera on desktop.
