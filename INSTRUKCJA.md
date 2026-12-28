# Debloat Pro for Android by Paker – instrukcja dla początkujących

Ta instrukcja prowadzi krok po kroku, bez fachowego słownictwa. Nie trzeba niczego instalować na komputerze ani na telefonie.

👉 Strona: **https://jkusa87-art.github.io/debloat-pro/**

---

## Do czego to służy

Telefony mają wgrane fabrycznie aplikacje, których większość ludzi nie używa: gry, sklepy producenta, „asystentów”, usługi wyświetlające reklamy i takie, które wysyłają dane o tym, jak korzystasz z telefonu. Zajmują miejsce, zużywają baterię i pokazują powiadomienia. Zwykle nie da się ich odinstalować w ustawieniach telefonu.

Debloat Pro pozwala je **wyłączyć albo usunąć** przez kabel USB, prosto z przeglądarki na komputerze. Wszystko da się cofnąć.

## Czego potrzebujesz

- **Komputera** z przeglądarką **Chrome, Edge albo Opera** (Firefox i Safari nie działają).
- **Kabla USB, który przesyła dane.** Najlepiej oryginalnego od telefonu. Tani kabel „tylko do ładowania” nie zadziała.
- **Około 15–30 minut.**
- Telefonu naładowanego **co najmniej do 30%**.

> **Najważniejsza zasada:** jeśli nie wiesz, do czego służy jakaś aplikacja, **zostaw ją**. Strona sama podpowiada, co jest bezpieczne.

---

## Krok 1. Włącz „Debugowanie USB” w telefonie

To jednorazowe ustawienie, które pozwala komputerowi rozmawiać z telefonem.

![Krok 1 – włączanie debugowania USB](docs/img/01-debugowanie.webp)

1. Otwórz w telefonie **Ustawienia → Informacje o telefonie**.
2. Znajdź **Numer wersji** (albo **Numer kompilacji**) i **stuknij go 7 razy pod rząd**. Telefon może poprosić o PIN. Pojawi się komunikat „Jesteś programistą”.
3. Wróć do ustawień i wejdź w **Opcje programisty**.
4. Włącz **Debugowanie USB** i potwierdź ostrzeżenie.

Gdzie to jest u różnych producentów:

| Telefon | Gdzie stuknąć 7 razy | Gdzie są Opcje programisty |
|---|---|---|
| **Samsung** | Ustawienia → Telefon – informacje → Informacje o oprogramowaniu → **Numer wersji** | Ustawienia → na samym dole **Opcje programisty** |
| **Xiaomi, Redmi, POCO** | Ustawienia → O telefonie → **Wersja MIUI / HyperOS** | Ustawienia → Ustawienia dodatkowe → **Opcje programisty** |
| **Huawei, Honor** | Ustawienia → Informacje o telefonie → **Numer kompilacji** | Ustawienia → System i aktualizacje → **Opcje programisty** |
| **OPPO, Realme, OnePlus** | Ustawienia → Informacje o urządzeniu → Wersja → **Numer wersji** | Ustawienia → Ustawienia dodatkowe → **Opcje programisty** |
| **Motorola, Nokia, Google Pixel** | Ustawienia → Informacje o telefonie → **Numer kompilacji** | Ustawienia → System → **Opcje programisty** |

Na stronie, w ramce **Objaśnienia** obok kroku 1, każdy producent ma swoją rozwijaną instrukcję.

---

## Krok 2. Podłącz telefon

1. Podłącz telefon kablem do komputera, najlepiej do portu z tyłu komputera, a nie przez rozgałęźnik (hub).
2. Na stronie kliknij **duży czerwony telefon z napisem „Połącz”**.
3. W okienku przeglądarki wybierz swój telefon i kliknij **Połącz**.
4. **Spójrz na telefon.** Pojawi się pytanie **„Zezwolić na debugowanie USB?”**. Zaznacz **„Zawsze zezwalaj z tego komputera”** i stuknij **Zezwól**.

![Krok 2 – telefon przed połączeniem](docs/img/02-polacz.webp)

Po połączeniu na rysunku telefonu pojawi się nazwa modelu, a obok informacje o telefonie: procesor, wersja Androida, pamięć i bateria.

![Krok 2 – telefon połączony](docs/img/03-polaczony.webp)

### Najpierw zrób kopię danych

Pod telefonem jest ramka **„Najpierw zrób kopię danych”**. Zanim cokolwiek zmienisz, kliknij **Zrób kopię (Phone Backup)**. W nowej karcie zapiszesz zdjęcia, kontakty, aplikacje i WhatsAppa na dysk komputera. Instrukcja: [Phone Backup – instrukcja dla początkujących](https://github.com/jkusa87-art/phone-backup/blob/main/INSTRUKCJA.md).

Na czas kopii Debloat Pro oddaje telefon. Po zakończeniu wróć do tej karty i połącz telefon ponownie.

---

## Krok 3. Skanuj i wybierz: aplikacje i powiadomienia

1. Kliknij **Skanuj telefon**. Skanowanie tylko czyta listę aplikacji i **niczego nie zmienia**.
2. Lista ma dwie części:
   - **Aplikacje systemowe** – wgrane fabrycznie, w grupach, np. „Śledzenie i telemetria”, „Gry i sklepy z grami”, „Zbędne aplikacje producenta”, „Zbędne aplikacje Google”,
   - **Twoje aplikacje** – zainstalowane przez Ciebie, także gry, w grupach, np. „Komunikatory i poczta”, „Zakupy”, „Gry”.

   Przełącznikiem **Wszystkie / Systemowe / Twoje aplikacje** obok wyszukiwarki pokażesz tylko jedną część.
3. Zaraz po skanowaniu strona odczytuje stan powiadomień i ikony aplikacji. Trwa to kilka–kilkanaście sekund.

![Krok 3 – lista aplikacji](docs/img/04-skanuj.webp)

### Jak czytać listę

Każdy wiersz to jedna aplikacja. Lewa część dotyczy samej aplikacji:

- **Teraz** – jak jest teraz w telefonie (włączona / wyłączona).
- **Zalecamy** – co radzi strona, np. „usuń”, „zostaw, jeśli używasz”, „zostaw – krytyczna”.
- **Po wykonaniu** – przełącznik i przycisk **🗑 Usuń**. Ty decydujesz, jak ma być **po kliknięciu „Zastosuj zmiany”** w kroku 4:
  - przełącznik zielony – **włączona**, nic się nie zmienia,
  - przełącznik szary – **wyłączona**, aplikacja zostaje w telefonie, ale nie działa i nie pokazuje powiadomień. Najbezpieczniejsza opcja,
  - **🗑 Usuń** (przycisk robi się czerwony) – **usunięta**, aplikacja znika dla Ciebie. **↶ Cofnij** odwołuje usunięcie. Aplikację systemową da się przywrócić w kroku 6. Twoją aplikację strona odinstaluje **razem z danymi** – wróci tylko po ponownej instalacji ze Sklepu Play, dlatego przed wykonaniem zapyta o potwierdzenie.

Prawa część (🔔) dotyczy powiadomień:

- **🔔 Teraz** – czy aplikacja może teraz wysyłać powiadomienia.
- **🔔 Zalecamy** – np. „wyłączyć” przy grach i sklepach, „zostawić – ważne” przy bankach, paczkach i komunikatorach (kody BLIK, paczki, wiadomości).
- **🔔 Po wykonaniu** – przełącznik: zielony to włączone, szary to wyłączone. Przycisk **Wyłącz sugerowane powiadomienia** ustawia na szaro wszystko, co strona uważa za zbędne. Przy kategoriach Twoich aplikacji jest też **Wycisz wszystkie**.

Na Androidzie 13 i nowszym strona wyłącza powiadomienia sama (przełącznik, zmiany wchodzą w kroku 4). Na starszym Androidzie system nie pozwala zmieniać powiadomień przez ADB. Zaznacz suwakami, co wyłączyć, i kliknij **Wyłącz zaznaczone na telefonie** – strona otworzy po kolei ustawienia powiadomień każdej aplikacji na odblokowanym telefonie, a Ty stukasz przełącznik i klikasz **Dalej**. Na końcu strona sama sprawdzi stan. Przycisk **⚙** przy aplikacji otwiera jej ustawienia powiadomień pojedynczo. Telefonu (dzwonienia), SMS-ów, budzika i aplikacji krytycznych nie da się wyciszyć – to celowe. Jeśli aplikacja będzie wyłączona albo usunięta, jej powiadomienia „nie dotyczą”.

Wiersze, które zmieniłeś, są podświetlone. Zaznacz **Pokaż opisy**, żeby przy każdej aplikacji zobaczyć, do czego służy.

### Kolory oznaczeń

| Oznaczenie | Co znaczy | Co robić |
|---|---|---|
| 🟢 **bezpieczne** | Nie wpływa na działanie telefonu | Można usunąć bez obaw |
| 🟠 **ostrożnie** | Przydatne dla części osób | Usuń lub wyłącz, jeśli z tego nie korzystasz |
| ⚪ **nieopisane** | Strona nie zna tej aplikacji | Zostaw. Jeśli bardzo chcesz, usuwaj pojedynczo |
| 🔴 **krytyczne** | Może zepsuć telefon | **Nie ruszaj**, chyba że wiesz, co robisz |
| 🔒 **zablokowane** | Niezbędne do działania | Nie da się usunąć ani wyłączyć |

### Najprostszy sposób dla początkujących

Kliknij **Usuń tylko bezpieczne**. Strona zaznaczy wyłącznie zielone pozycje. Przejrzyj listę i przy aplikacjach, których używasz, kliknij **↶ Cofnij** (przełącznik zostanie zielony), np. przy Bixby, jeśli z niego korzystasz.

**Cofnij wszystkie zmiany** przywraca listę i przełączniki powiadomień do stanu z telefonu, czyli nic nie zostanie zmienione.

### Ustawienia systemu (pod listą)

- **Blokada reklam (Prywatny DNS)** – AdGuard blokuje reklamy w całym telefonie, w przeglądarce i w wielu aplikacjach. Nic nie trzeba instalować.
- **Animacje** – „Szybsze (0,5×)” sprawia, że telefon wydaje się szybszy.
- **Optymalizuj aplikacje** – telefon w tle „przelicza” aplikacje. Trwa to kilka do kilkunastu minut. **Nie odłączaj kabla.**
- **Panel po lewej (Google Discover)** – wyłącza kanał z wiadomościami, który pojawia się po przesunięciu ekranu głównego w prawo. Aplikacja Google zostaje, więc wyszukiwarka i Asystent działają. Przez ADB działa na Xiaomi/Redmi/POCO oraz OPPO/OnePlus/realme; na innych telefonach strona podpowie, gdzie to wyłączyć ręcznie. Panel Xiaomi App Vault i Samsung Free usuniesz na liście (kategoria „Reklamy”).
- **Uruchom ponownie na końcu** – telefon sam się zrestartuje po zmianach. Zalecane.

- **Wyczyść pamięć podręczną wszystkich aplikacji** usuwa tylko pliki tymczasowe. Zalogowanie, ustawienia i Twoje dane zostają. Po wykonaniu zobaczysz, ile miejsca było przed i ile jest po.
- **Wyłączanie po bezczynności** (tylko telewizor): telewizor sam zgaśnie, gdy przez wybrany czas nikt nie dotknie pilota. Pod ustawieniami jest też podpowiedź, co sprawdzić, gdy telewizor sam włącza się w nocy.

### Pliki: folder Pobrane i największe pliki (pod ustawieniami systemu)

- **Folder Pobrane** pokazuje wszystkie pobrane pliki, od największego.
- **Największe pliki (ponad 20 MB)** przeszukuje całą pamięć telefonu: galerię, filmy, WhatsAppa, muzykę. Widać pełną ścieżkę, np. `DCIM/Camera/VID_….mp4`, rozmiar i datę. Folder `Android` (dane gier i aplikacji) jest pomijany.
- Nic nie jest zaznaczone. Zaznacz pliki sam albo użyj przycisków **Starsze niż 30 dni** czy **Pliki instalacyjne (APK)**.
- Pliki znikają dopiero po kliknięciu **Zastosuj zmiany** w kroku 4 i potwierdzeniu w okienku. **Tego nie da się cofnąć** – zdjęcia i filmy znikną też z galerii, więc najpierw zrób kopię w Phone Backup.

### Wyślij raport (dobrowolne)

Jeśli na liście jest dużo pozycji **nieopisanych**, możesz pomóc rozbudować bazę. Kliknij **Wyślij raport** (u góry kroku 3, pod listą albo w kroku 6). Najpierw zobaczysz, co dokładnie zostanie wysłane: tylko model, wersja Androida i nazwy pakietów systemowych. **Bez Twoich zdjęć, kontaktów, numeru seryjnego i konta.** Raport otworzy się jako zgłoszenie na GitHubie. Wystarczy kliknąć tam **Create**. Do tego potrzebne jest darmowe konto GitHub.

![Wyślij raport](docs/img/05-raport.webp)

---

## Krok 4. Wykonaj

1. Strona pokazuje, ile aplikacji zostanie usuniętych, wyłączonych i ile powiadomień się zmieni.
2. Kliknij **Zastosuj zmiany**.
3. Poczekaj, aż pasek dojdzie do końca i pojawi się napis „Gotowe”. **Nie odłączaj kabla** w trakcie.
4. Jeśli zaznaczyłeś restart, telefon się uruchomi ponownie.

![Krok 4 – wykonanie zmian](docs/img/06-wykonaj.webp)

W czarnym oknie (dzienniku) widać każdą zmianę. Przycisk **Pobierz dziennik** zapisuje go do pliku. Przyda się, gdy będziesz potrzebować pomocy.

**Gdy urządzenie nie pozwala usunąć aplikacji**, strona sama próbuje dalej: najpierw ją wyłącza, a jeśli i to jest zablokowane, wstrzymuje (aplikacja nie działa i nie da się jej otworzyć). W dzienniku zobaczysz, co się udało. Cofniesz to w kroku 3, przełączając aplikację z powrotem na „włączona”.

### Ile pamięci zwolniło czyszczenie?

Przy skanowaniu i tuż przed zmianami strona zapisuje w przeglądarce pomiar **„przed”**: zajęty RAM, liczbę procesów w tle, zajętą pamięć wewnętrzną oraz ile RAM-u zajmowały aplikacje, które usuwasz lub wyłączasz. Po restarcie **połącz telefon ponownie** – w kroku 2, pod danymi telefonu, pojawi się karta **Efekt czyszczenia** z porównaniem „przed”, „teraz” i różnicą.

- Zaraz po restarcie Android jeszcze uruchamia aplikacje w tle. Odczekaj kilka minut i kliknij **Zmierz ponownie**.
- Jeśli telefon przed czyszczeniem działał kilka dni bez restartu, część różnicy RAM-u daje sam restart – strona o tym napisze.
- Usuwanie aplikacji systemowych zwalnia głównie RAM i procesy. Pamięci wewnętrznej przybywa niewiele, bo pliki zostają w systemie (dzięki temu da się je przywrócić). Więcej miejsca zwalnia odinstalowanie Twoich aplikacji.
- **Zacznij od nowa** kasuje zapisany pomiar – kolejny skan zapisze nowy.

> Na Androidzie 17 (np. Pixel) system nie pozwala usuwać aplikacji systemowych bez tzw. roota. Strona wtedy je **wyłącza**. Efekt jest prawie taki sam.

---

## Krok 5. Aplikacje Google i aplikacje domyślne (opcjonalnie)

Tu możesz ustawić aplikacje Google jako domyślne: **Telefon, Kontakty, Wiadomości, Chrome i Zdjęcia Google**. Przydaje się to, gdy np. chcesz zastąpić aplikacje Samsunga czy Xiaomi aplikacjami Google.

1. Kliknij **Sprawdź**. Przy każdej aplikacji zobaczysz, czy jest zainstalowana i czy jest domyślna.
2. Zaznacz te, które chcesz mieć, i kliknij **Zainstaluj i ustaw jako domyślne**.
3. Jeśli aplikacji brakuje, na telefonie otworzy się Sklep Play. Stuknij tam **Zainstaluj**, a potem wróć i kliknij przycisk jeszcze raz.

![Krok 5 – aplikacje Google](docs/img/07-google.webp)

Przycisk **Kopia zapasowa** przy Zdjęciach Google otwiera ustawienia kopii zdjęć na telefonie. Kopię w chmurze Google trzeba włączyć ręcznie na telefonie, wskazówki są w objaśnieniach obok.

---

## Krok 6. Przywracanie – gdy coś przestało działać

Jeśli po zmianach coś nie działa (np. brakuje jakiejś funkcji), możesz to łatwo cofnąć.

![Krok 6 – przywracanie](docs/img/09-przywracanie.webp)

- **Pokaż usunięte** wyświetla listę usuniętych aplikacji. Przy każdej jest przycisk **Przywróć**.
- **Przywróć wszystkie** przywraca wszystko naraz.
- **Cofnij ostatnią sesję** przywraca dokładnie to, co usunąłeś ostatnim razem. Strona zapamiętuje to w przeglądarce.
- **Pobierz listę sesji** zapisuje listę usuniętych aplikacji do pliku na wszelki wypadek.
- **Włącz z powrotem wszystkie powiadomienia** cofa wyciszenie powiadomień z kroku 3.

Przywracanie działa bez internetu, bo aplikacje nie są kasowane z telefonu, tylko ukrywane.

### Tryb ratunkowy – telefon nie chce się uruchomić

Zdarza się bardzo rzadko, zwykle po usunięciu czegoś oznaczonego jako **krytyczne**. Telefon restartuje się w kółko albo wchodzi do menu „recovery”.

1. Podłącz telefon kablem i kliknij **Tryb ratunkowy**.
2. Na telefonie, w menu recovery, wybierz **Reboot → Reboot to System** (przyciskami głośności i przyciskiem zasilania).
3. Strona „złapie” telefon w trakcie uruchamiania i przywróci usunięte aplikacje. **Twoje dane zostają.**
4. Powtarzaj **Reboot**, aż pasek dojdzie do końca.

Jeśli to nie pomoże, ostateczność to przywrócenie ustawień fabrycznych. Wtedy wszystko wraca do stanu ze sklepu, ale dane z telefonu znikają. Dlatego warto najpierw zrobić kopię w Phone Backup.

---

## „Co faktycznie się zmieniło” – sprawdzenie przed i po

Strona sama porównuje stan telefonu, żeby było widać, czy czyszczenie naprawdę zadziałało. Nic nie trzeba włączać.

1. **Przed** – tuż przed kliknięciem „Zastosuj zmiany” strona zapisuje stan: pakiety (zainstalowane, wyłączone), powiadomienia aplikacji (uprawnienie, AppOps, kanał, aktywne powiadomienia) i ustawienia.
2. **Zaraz po** – po zmianach, przed restartem, strona czyta stan ponownie.
3. **Po** – po restarcie połącz telefon i kliknij **Skanuj telefon**. Strona sama zapisze stan „po”.

W kroku 4 pojawi się panel **Co faktycznie się zmieniło**: ile zmian się powiodło, które **cofnęły się po restarcie** (np. aplikacja sama odzyskała powiadomienia), a które **nie zadziałały** wcale. Pod spodem jest zestawienie RAM-u, procesów, pakietów i powiadomień przed i po.

- **Raport przed i po** otwiera zgłoszenie na GitHubie z pełnym zestawieniem, razem z dowodami dla powiadomień (uprawnienie, AppOps, kanał, aktywne powiadomienia). Przed wysłaniem widzisz całą treść.
- **Pobierz dane (JSON)** zapisuje surowe migawki do pliku.
- **Zacznij od nowa** kasuje zapisany stan.

Stan jest zapisywany tylko w Twojej przeglądarce. Nie zawiera numeru seryjnego ani konta.

---

## Najczęstsze problemy

**Przeglądarka nie widzi telefonu albo pisze, że jest zajęty.**
- Sprawdź kabel. Spróbuj innego, najlepiej oryginalnego, i innego portu USB.
- Odblokuj ekran telefonu.
- Zamknij programy, które łączą się z telefonem: Samsung Smart Switch, Mi PC Suite, Android Studio, scrcpy. Jeśli masz zainstalowane ADB, wpisz w wierszu poleceń `adb kill-server`.
- Na telefonie, po podłączeniu kabla, rozwiń powiadomienie „Ładowanie przez USB” i wybierz **Przesyłanie plików**.

**Nie pojawia się pytanie „Zezwolić na debugowanie USB?”.**
- Odłącz i podłącz kabel ponownie, z odblokowanym ekranem.
- W Opcjach programisty wybierz **Cofnij autoryzacje debugowania USB** i spróbuj jeszcze raz.

**Xiaomi, Redmi, POCO: zmiany się nie zapisują.**
- W Opcjach programisty włącz też **Debugowanie USB (ustawienia zabezpieczeń)**. Wymaga karty SIM i konta Mi.

**Usunąłem coś i brakuje mi funkcji.**
- Krok 6 → **Pokaż usunięte** → **Przywróć** przy tej aplikacji. Nie wiesz, która to? Kliknij **Cofnij ostatnią sesję**.

**Czy to bezpieczne dla gwarancji?**
- Tak. Nie jest potrzebny root ani odblokowanie bootloadera. Aplikacje są tylko ukrywane dla użytkownika, a reset do ustawień fabrycznych przywraca wszystko.

**Czy strona wysyła moje dane?**
- Nie. Wszystko dzieje się między przeglądarką a telefonem. Jedyny wyjątek to raport, który sam wysyłasz, i widzisz jego treść przed wysłaniem.

---

## Na koniec: wyłącz debugowanie USB

Gdy skończysz, możesz wyłączyć **Debugowanie USB** w Opcjach programisty. Przy kolejnym użyciu strony trzeba będzie je włączyć ponownie.

---

Pytania, błędy, propozycje: [pakersoft@gmail.com](mailto:pakersoft@gmail.com).

© 2026 PakerSoft (pakersoft.com) · licencja GPL-3.0
