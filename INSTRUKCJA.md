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

## Krok 3. Skanuj i wybierz, co usunąć

1. Kliknij **Skanuj telefon**. Skanowanie tylko czyta listę aplikacji i **niczego nie zmienia**.
2. Aplikacje pojawią się w grupach, np. „Śledzenie i telemetria”, „Gry i sklepy z grami”, „Zbędne aplikacje producenta”, „Zbędne aplikacje Google”.

![Krok 3 – lista aplikacji](docs/img/04-skanuj.webp)

### Jak czytać listę

Każdy wiersz to jedna aplikacja:

- **Teraz** – jak jest teraz w telefonie (włączona / wyłączona).
- **Zalecamy** – co radzi strona, np. „usuń”, „zostaw, jeśli używasz”, „zostaw – krytyczna”.
- **Po wykonaniu** – trzy przyciski. Ty decydujesz, jak ma być **po kliknięciu „Zastosuj zmiany”** w kroku 4:
  - **Włączona** – nic się nie zmienia,
  - **Wyłączona** – aplikacja zostaje w telefonie, ale nie działa i nie pokazuje powiadomień. Najbezpieczniejsza opcja,
  - **Usunięta** – aplikacja znika dla Ciebie. Da się ją przywrócić w kroku 7.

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

Kliknij **Usuń tylko bezpieczne**. Strona zaznaczy wyłącznie zielone pozycje. Przejrzyj listę i ustaw **Włączona** przy aplikacjach, których używasz, np. przy Bixby, jeśli z niego korzystasz.

**Cofnij wszystkie zmiany** przywraca listę do stanu z telefonu, czyli nic nie zostanie zmienione.

### Ustawienia systemu (pod listą)

- **Blokada reklam (Prywatny DNS)** – AdGuard blokuje reklamy w całym telefonie, w przeglądarce i w wielu aplikacjach. Nic nie trzeba instalować.
- **Animacje** – „Szybsze (0,5×)” sprawia, że telefon wydaje się szybszy.
- **Optymalizuj aplikacje** – telefon w tle „przelicza” aplikacje. Trwa to kilka do kilkunastu minut. **Nie odłączaj kabla.**
- **Uruchom ponownie na końcu** – telefon sam się zrestartuje po zmianach. Zalecane.

### Wyślij raport (dobrowolne)

Jeśli na liście jest dużo pozycji **nieopisanych**, możesz pomóc rozbudować bazę. Kliknij **Wyślij raport** (u góry kroku 3, pod listą albo w kroku 7). Najpierw zobaczysz, co dokładnie zostanie wysłane: tylko model, wersja Androida i nazwy pakietów systemowych. **Bez Twoich zdjęć, kontaktów, numeru seryjnego i konta.** Raport otworzy się jako zgłoszenie na GitHubie. Wystarczy kliknąć tam **Create**. Do tego potrzebne jest darmowe konto GitHub.

![Wyślij raport](docs/img/05-raport.webp)

---

## Krok 4. Wykonaj

1. Strona pokazuje, ile aplikacji zostanie usuniętych.
2. Kliknij **Zastosuj zmiany**.
3. Poczekaj, aż pasek dojdzie do końca i pojawi się napis „Gotowe”. **Nie odłączaj kabla** w trakcie.
4. Jeśli zaznaczyłeś restart, telefon się uruchomi ponownie.

![Krok 4 – wykonanie zmian](docs/img/06-wykonaj.webp)

W czarnym oknie (dzienniku) widać każdą zmianę. Przycisk **Pobierz dziennik** zapisuje go do pliku. Przyda się, gdy będziesz potrzebować pomocy.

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

## Krok 6. Twoje aplikacje i powiadomienia (opcjonalnie)

Tu wyciszysz powiadomienia uciążliwych aplikacji (gier, sklepów, YouTube'a) i odinstalujesz aplikacje, które sam kiedyś zainstalowałeś, a już ich nie potrzebujesz.

![Krok 6 – powiadomienia](docs/img/08-powiadomienia.webp)

- **Przełącznik** przy aplikacji: zielony oznacza, że powiadomienia są włączone, a szary, że wyłączone.
- **Wyłącz sugerowane** wycisza to, co strona uważa za zbędne. Banki, paczkomaty i komunikatory nie są sugerowane, bo ich powiadomienia bywają ważne (kody BLIK, paczki, wiadomości).
- Nic się nie zmienia, dopóki nie klikniesz **Wyślij zmiany powiadomień do urządzenia**.
- **Odinstaluj** (zaznacz i kliknij **Odinstaluj zaznaczone**) usuwa aplikację razem z danymi. Cofnąć to można tylko, instalując ją ponownie ze Sklepu Play.
- **Włącz z powrotem wszystkie powiadomienia** cofa wyciszenie.

Telefonu (dzwonienia), SMS-ów i budzika nie da się wyciszyć. To celowe.

---

## Krok 7. Przywracanie – gdy coś przestało działać

Jeśli po zmianach coś nie działa (np. brakuje jakiejś funkcji), możesz to łatwo cofnąć.

![Krok 7 – przywracanie](docs/img/09-przywracanie.webp)

- **Pokaż usunięte** wyświetla listę usuniętych aplikacji. Przy każdej jest przycisk **Przywróć**.
- **Przywróć wszystkie** przywraca wszystko naraz.
- **Cofnij ostatnią sesję** przywraca dokładnie to, co usunąłeś ostatnim razem. Strona zapamiętuje to w przeglądarce.
- **Pobierz listę sesji** zapisuje listę usuniętych aplikacji do pliku na wszelki wypadek.

Przywracanie działa bez internetu, bo aplikacje nie są kasowane z telefonu, tylko ukrywane.

### Tryb ratunkowy – telefon nie chce się uruchomić

Zdarza się bardzo rzadko, zwykle po usunięciu czegoś oznaczonego jako **krytyczne**. Telefon restartuje się w kółko albo wchodzi do menu „recovery”.

1. Podłącz telefon kablem i kliknij **Tryb ratunkowy**.
2. Na telefonie, w menu recovery, wybierz **Reboot → Reboot to System** (przyciskami głośności i przyciskiem zasilania).
3. Strona „złapie” telefon w trakcie uruchamiania i przywróci usunięte aplikacje. **Twoje dane zostają.**
4. Powtarzaj **Reboot**, aż pasek dojdzie do końca.

Jeśli to nie pomoże, ostateczność to przywrócenie ustawień fabrycznych. Wtedy wszystko wraca do stanu ze sklepu, ale dane z telefonu znikają. Dlatego warto najpierw zrobić kopię w Phone Backup.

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
- Krok 7 → **Pokaż usunięte** → **Przywróć** przy tej aplikacji. Nie wiesz, która to? Kliknij **Cofnij ostatnią sesję**.

**Czy to bezpieczne dla gwarancji?**
- Tak. Nie jest potrzebny root ani odblokowanie bootloadera. Aplikacje są tylko ukrywane dla użytkownika, a reset do ustawień fabrycznych przywraca wszystko.

**Czy strona wysyła moje dane?**
- Nie. Wszystko dzieje się między przeglądarką a telefonem. Jedyny wyjątek to raport, który sam wysyłasz, i widzisz jego treść przed wysłaniem.

---

## Na koniec: wyłącz debugowanie USB

Gdy skończysz, możesz wyłączyć **Debugowanie USB** w Opcjach programisty. Przy kolejnym użyciu strony trzeba będzie je włączyć ponownie.

---

Pytania, błędy, propozycje: [zgłoszenia na GitHubie](https://github.com/jkusa87-art/debloat-pro/issues).

© 2026 jkusa87-art · licencja GPL-3.0
