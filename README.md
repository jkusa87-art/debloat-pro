# Debloat Pro for Android by Paker

[English](README.en.md)

**Usuń reklamy i zbędne aplikacje z Androida przez debugowanie USB (ADB) – prosto z przeglądarki.**
*Remove ads and bloatware from Android via USB debugging (ADB) – right in your browser.*

👉 **https://jkusa87-art.github.io/debloat-pro/**

📖 **[Instrukcja dla początkujących – krok po kroku ze zrzutami ekranu](INSTRUKCJA.md)**

[![Debloat Pro for Android by Paker](assets/debloat-pro-fb.png)](https://jkusa87-art.github.io/debloat-pro/)

## Co to jest

Profesjonalne narzędzie serwisowe, a nie kolejny „cleaner”. Łączy się z telefonem kablem USB przez ADB (WebUSB) i usuwa systemowe silniki reklam, usługi śledzące i preinstalowane aplikacje producenta, operatora i partnerów.

- bez instalowania programów – działa w Chrome, Edge i Operze na komputerze,
- skan tylko odczytuje dane; przed usunięciem widzisz opis każdej aplikacji i możesz ją odznaczyć,
- kategorie: śledzenie, reklamy, gry, aplikacje producenta, partnerów, Google, operatorów, diagnostyka,
- w jednej liście **aplikacje systemowe i Twoje aplikacje (także gry)**: przy każdej stan, zalecenie i wybór (włączona / wyłączona / usunięta) oraz stan, zalecenie i przełącznik powiadomień (Android 13+),
- **efekt czyszczenia** – porównanie „przed” i „po” (zajęty RAM, procesy w tle, pamięć, RAM zajmowany przez usunięte aplikacje) po ponownym połączeniu,
- **pliki** – folder Pobrane i największe pliki w pamięci (ponad 20 MB, bez folderu `Android`) do przejrzenia i usunięcia, nic nie jest zaznaczone domyślnie,
- blokada reklam w całym systemie przez Prywatny DNS (AdGuard), szybsze animacje, optymalizacja aplikacji,
- wszystko jest odwracalne (`pm uninstall -k --user 0`, przywracanie przez `cmd package install-existing`),
- darmowe – komunikacja odbywa się tylko między przeglądarką a telefonem,
- **tryb Telewizor (Wi-Fi)** – Android TV i Google TV (Philips, Sony, TCL, Xiaomi, Hisense, Chromecast) przez Debloat Pro Connector, z parowaniem kodem (Android 11+), bazą bloatware telewizorów i ustawianiem launchera Projectivy (odwracalnie),
- **aplikacje Google i domyślne** (telefon) – Telefon, Kontakty, Wiadomości, Chrome i Zdjęcia Google: przywracanie, instalacja przez Sklep Play na telefonie, ustawianie jako domyślne,
- język polski i angielski.

**Kopia przed zmianami:** w kroku „Wykonaj” jest przycisk do [Phone Backup by Paker](https://jkusa87-art.github.io/phone-backup/) – kopia zdjęć, kontaktów, SMS-ów, historii połączeń, aplikacji i WhatsAppa na dysk komputera, w nowej karcie (Debloat Pro na ten czas oddaje telefon).

## Jak używać

1. Włącz w telefonie **Opcje programisty → Debugowanie USB**.
2. Podłącz telefon kablem z transmisją danych. Jeśli masz zainstalowane ADB, zamknij je: `adb kill-server`.
3. Otwórz stronę w Chrome/Edge, kliknij **Połącz z telefonem** i zezwól na debugowanie na telefonie.
4. Zeskanuj, odznacz to, co chcesz zostawić, i kliknij **Usuń zaznaczone i zastosuj**.

### Telewizor (Wi-Fi)

1. Na telewizorze włącz **Opcje programisty → Debugowanie USB** (Google TV: także Debugowanie bezprzewodowe).
2. Pobierz [Debloat Pro Connector](https://jkusa87-art.github.io/debloat-pro/connector/DebloatProConnector.zip), rozpakuj i uruchom `DebloatProConnector.exe`.
3. Na stronie przełącz na **Telewizor (Wi-Fi)**, wpisz adres IP telewizora i zaakceptuj debugowanie pilotem.

Connector (kod w `connector/`, Go, bez zależności) pobiera oficjalne Platform-Tools od Google, nasłuchuje tylko na `127.0.0.1:8766` i sprawdza Origin/Host (CORS, Private Network Access). Od wersji 1.3.0 dodatkowo wymaga losowego 32-znakowego kodu sesji widocznego w oknie Connectora. Wpisz go w kroku 2; nie udostępniaj innym osobom. Kod jest przechowywany w pamięci, wygasa po 8 godzinach lub zamknięciu programu i nie jest zapisywany w przeglądarce. Po wygaśnięciu uruchom Connector ponownie. Starsze wersje protokołu nie obsługują nowego API operacji ADB i wymagają aktualizacji. Kod chroni przed przypadkowym dostępem innej strony z tego samego originu, ale nie przed złośliwym kodem wykonywanym wewnątrz strony po zatwierdzeniu sesji.

Wersja offline: pobierz `index.html`, `serwer.ps1` i `Uruchom.bat` i uruchom `Uruchom.bat` (Windows).

## English

A professional service tool, not another “cleaner”. It connects to the phone over USB (ADB via WebUSB) and removes system ad engines, tracking services and preinstalled bloatware. Every app is described and can be unticked; everything is reversible. Works in Chrome, Edge and Opera on desktop.

## Licencja / License

Kod tego projektu jest udostępniony na licencji **GNU GPL v3.0** (plik [`LICENSE.txt`](LICENSE.txt)). Możesz go używać, zmieniać i rozpowszechniać, ale kopie i przeróbki muszą pozostać otwarte na tej samej licencji i zachować informację o autorze: **pakersoft.com**.

**Nazwa i grafika.** Nazwa „Debloat Pro for Android by Paker”, nazwa „Paker” oraz grafiki promocyjne (`assets/`) nie są objęte licencją GPL. Przeróbki i kopie nie mogą występować pod tą nazwą ani sugerować, że są oficjalną wersją autora – użyj własnej nazwy. Oficjalna strona: https://jkusa87-art.github.io/debloat-pro/. Ikony aplikacji mają własne zasady (patrz niżej).

The code is released under the **GNU GPL v3.0** (see [`LICENSE.txt`](LICENSE.txt)). Copies and modified versions must stay open under the same licence and credit the author: **pakersoft.com**. The name “Debloat Pro for Android by Paker”, “Paker” and the promotional graphics (`assets/`) are not covered by the GPL: forks must use a different name and must not present themselves as the official version.

## Ikony aplikacji
Ikony konturowe pochodzą z projektu [Lawnicons](https://github.com/LawnchairLauncher/lawnicons) (licencja Apache 2.0). Prawdziwe ikony strona odczytuje z aplikacji na podłączonym urządzeniu i nigdzie ich nie wysyła.

Ikony ze Sklepu Play (64 px, `icons/<pakiet>.webp`) pobiera raz w tygodniu GitHub Action `Ikony ze Sklepu Play` (`tools/play_icons.py`) dla pakietów z bazy strony i z pliku `icons/extra.txt`. Kolejność na stronie: ikona z urządzenia → ze Sklepu Play → Lawnicons → pierwsza litera nazwy. Ikony aplikacji należą do ich twórców i służą tu wyłącznie do rozpoznania aplikacji na liście.
