// Debloat Pro Connector – część projektu „Debloat Pro for Android by Paker”.
//
// Mały program dla Windows, który:
//   - znajduje ADB (Android SDK Platform-Tools) albo pobiera je od Google,
//   - łączy się z telewizorem / urządzeniem z Androidem przez Wi-Fi (adb connect, adb pair),
//   - udostępnia stronie https://jkusa87-art.github.io/debloat-pro/ proste API
//     tylko na tym komputerze (http://127.0.0.1:8766), z kontrolą pochodzenia (CORS)
//     i obsługą Private Network Access / Local Network Access w Chrome.
//
// Darmowy, bez instalacji. Zamknięcie okna kończy pracę.
package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	version         = "1.3.0"
	sessionLifetime = 8 * time.Hour
	defaultPort     = 8766
	pageURL         = "https://jkusa87-art.github.io/debloat-pro/?tryb=tv"
	toolsURL        = "https://dl.google.com/android/repository/platform-tools-latest-windows.zip"
)

var (
	adbPath        string
	adbVersion     string
	port           int
	sessionCode    string
	sessionExpires time.Time
	origins        = map[string]bool{
		"https://jkusa87-art.github.io": true,
		"http://localhost:8765":         true,
		"http://127.0.0.1:8765":         true,
	}
	reSerial = regexp.MustCompile(`^[A-Za-z0-9._:\-\[\]%]{1,128}$`)
	reAddr   = regexp.MustCompile(`^[A-Za-z0-9.\-\[\]:%]{1,100}$`)
	reCode   = regexp.MustCompile(`^[0-9]{6}$`)
	logMu    sync.Mutex
)

func say(format string, a ...any) {
	logMu.Lock()
	defer logMu.Unlock()
	fmt.Printf("[%s] %s\n", time.Now().Format("15:04:05"), fmt.Sprintf(format, a...))
}

func main() {
	var extraOrigin, adbFlag string
	var noBrowser bool
	flag.IntVar(&port, "port", defaultPort, "port API (tylko 127.0.0.1)")
	flag.StringVar(&adbFlag, "adb", "", "ścieżka do adb.exe (opcjonalnie)")
	flag.StringVar(&extraOrigin, "origin", "", "dodatkowa dozwolona strona, np. http://localhost:3000")
	flag.BoolVar(&noBrowser, "no-browser", false, "nie otwieraj przeglądarki")
	flag.Parse()
	if extraOrigin != "" {
		origins[strings.TrimRight(extraOrigin, "/")] = true
	}
	consoleSetup("Debloat Pro Connector " + version)

	fmt.Println("==============================================================")
	fmt.Println(" Debloat Pro Connector " + version + "  –  Debloat Pro for Android by Paker")
	fmt.Println(" Łączy stronę Debloat Pro z telewizorem / Androidem przez Wi-Fi (ADB).")
	fmt.Println(" Connects the Debloat Pro page to your Android TV over Wi-Fi (ADB).")
	fmt.Println(" Nie zamykaj tego okna podczas pracy. / Keep this window open.")
	fmt.Println("==============================================================")

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		say("Port %d jest zajęty – Connector już działa? Otwieram stronę. / Port busy – already running?", port)
		if !noBrowser {
			openBrowser(pageURL)
		}
		time.Sleep(4 * time.Second)
		return
	}

	if err := findOrDownloadAdb(adbFlag); err != nil {
		say("BŁĄD / ERROR: %v", err)
		say("Naciśnij Enter, aby zamknąć. / Press Enter to exit.")
		fmt.Scanln()
		os.Exit(1)
	}
	say("ADB: %s (%s)", adbPath, adbVersion)
	if out, err := runAdb(30*time.Second, "start-server"); err != nil {
		say("Uwaga: adb start-server: %v %s", err, strings.TrimSpace(out))
	}

	code := make([]byte, 16)
	if _, err := rand.Read(code); err != nil {
		say("Nie udało się wygenerować kodu sesji / Could not generate session code: %v", err)
		return
	}
	sessionCode = hex.EncodeToString(code)
	sessionExpires = time.Now().Add(sessionLifetime)
	fmt.Println("Kod sesji / Session code:", sessionCode)
	fmt.Println("Wpisz kod tylko na stronie Debloat Pro. Ważny 8 godzin lub do zamknięcia programu.")
	fmt.Println("Enter the code only on the Debloat Pro page. Valid for 8 hours or until the Connector closes.")
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/v1/hello", api(handleHello))
	mux.HandleFunc("/v2/devices", api(handleDevices))
	mux.HandleFunc("/v2/connect", api(handleConnect))
	mux.HandleFunc("/v2/pair", api(handlePair))
	mux.HandleFunc("/v2/disconnect", api(handleDisconnect))
	mux.HandleFunc("/v2/shell", api(handleShell))
	mux.HandleFunc("/v2/reboot", api(handleReboot))
	mux.HandleFunc("/v2/mdns", api(handleMdns))
	mux.HandleFunc("/v2/scan", api(handleScan))
	mux.HandleFunc("/v2/release", api(handleRelease))
	go releaseOnExit()

	srv := &http.Server{Handler: guard(mux), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	say("Gotowe: http://127.0.0.1:%d – wróć do strony Debloat Pro. / Ready – go back to the page.", port)
	if !noBrowser {
		openBrowser(pageURL)
	}
	if err := srv.Serve(ln); err != nil {
		say("Serwer zatrzymany: %v", err)
	}
}

/* ---------------- bezpieczeństwo: Host, Origin, CORS, PNA ---------------- */

func guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ochrona przed DNS rebinding: tylko adresy pętli zwrotnej.
		host := r.Host
		if host != fmt.Sprintf("127.0.0.1:%d", port) && host != fmt.Sprintf("localhost:%d", port) && host != fmt.Sprintf("[::1]:%d", port) {
			http.Error(w, "bad host", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		allowed := origins[origin]
		if allowed {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type, X-Debloat-Pro, X-Debloat-Session")
			h.Set("Access-Control-Max-Age", "600")
			// Private Network Access (starsze Chrome) – zgoda na żądania z publicznej strony do localhost.
			if r.Header.Get("Access-Control-Request-Private-Network") == "true" {
				h.Set("Access-Control-Allow-Private-Network", "true")
			}
		}
		if r.Method == http.MethodOptions {
			if !allowed {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasPrefix(r.URL.Path, "/v2/") {
			// Tylko dozwolona strona + własny nagłówek (wymusza preflight CORS – brak „prostych” żądań CSRF).
			if !allowed || r.Header.Get("X-Debloat-Pro") != "1" {
				say("Odrzucono żądanie z %q (niedozwolona strona) / rejected origin", origin)
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "origin not allowed"})
				return
			}
			// Hello bez kodu ujawnia tylko wersję protokołu, nigdy dane urządzeń.
			if r.URL.Path != "/v1/hello" && !validSession(r.Header.Get("X-Debloat-Session")) {
				writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "session required or expired"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func validSession(code string) bool {
	return len(sessionCode) == 32 && time.Now().Before(sessionExpires) && subtle.ConstantTimeCompare([]byte(code), []byte(sessionCode)) == 1
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>Debloat Pro Connector</title>
<body style="font:16px system-ui;padding:40px;max-width:640px">
<h1>Debloat Pro Connector %s działa</h1>
<p>Wróć do strony <a href="%s">Debloat Pro for Android by Paker</a> i przełącz na <b>Telewizor (Wi-Fi)</b>.</p>
<p lang="en">Debloat Pro Connector is running. Go back to the page and switch to <b>TV (Wi-Fi)</b>.</p>`, version, pageURL)
}

type apiFunc func(r *http.Request, body map[string]any) (int, any)

func api(f apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body := map[string]any{}
		if r.Method == http.MethodPost {
			dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
			if err := dec.Decode(&body); err != nil && !errors.Is(err, io.EOF) {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad json"})
				return
			}
		} else if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method"})
			return
		}
		code, v := f(r, body)
		writeJSON(w, code, v)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func str(b map[string]any, k string) string {
	if v, ok := b[k].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

/* ---------------- endpointy ---------------- */

func handleHello(r *http.Request, b map[string]any) (int, any) {
	result := map[string]any{"app": "debloat-pro-connector", "version": version, "sessionRequired": true, "authenticated": validSession(r.Header.Get("X-Debloat-Session"))}
	if result["authenticated"] == true {
		result["adbVersion"] = adbVersion
	}
	return 200, result
}

type device struct {
	Serial string            `json:"serial"`
	State  string            `json:"state"`
	Info   map[string]string `json:"info"`
	Wifi   bool              `json:"wifi"`
}

func listDevices() ([]device, error) {
	out, err := runAdb(15*time.Second, "devices", "-l")
	if err != nil {
		return nil, fmt.Errorf("%v: %s", err, strings.TrimSpace(out))
	}
	var list []device
	for _, ln := range strings.Split(out, "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" || strings.HasPrefix(ln, "List of devices") || strings.HasPrefix(ln, "*") {
			continue
		}
		f := strings.Fields(ln)
		if len(f) < 2 {
			continue
		}
		d := device{Serial: f[0], State: f[1], Info: map[string]string{}}
		for _, kv := range f[2:] {
			if i := strings.IndexByte(kv, ':'); i > 0 {
				d.Info[kv[:i]] = kv[i+1:]
			}
		}
		d.Wifi = strings.Contains(d.Serial, ":") || strings.Contains(d.Serial, "._adb-tls-connect.")
		list = append(list, d)
	}
	return list, nil
}

func handleDevices(r *http.Request, b map[string]any) (int, any) {
	list, err := listDevices()
	if err != nil {
		return 500, map[string]any{"error": err.Error()}
	}
	if list == nil {
		list = []device{}
	}
	return 200, map[string]any{"devices": list}
}

func normAddr(a string) (string, bool) {
	a = strings.TrimSpace(a)
	if !reAddr.MatchString(a) {
		return "", false
	}
	if !strings.Contains(a, ":") || (strings.HasPrefix(a, "[") && strings.HasSuffix(a, "]")) {
		a += ":5555"
	}
	return a, true
}

func stateOf(serial string) string {
	list, _ := listDevices()
	for _, d := range list {
		if d.Serial == serial {
			return d.State
		}
	}
	return ""
}

func handleConnect(r *http.Request, b map[string]any) (int, any) {
	addr, ok := normAddr(str(b, "addr"))
	if !ok {
		return 400, map[string]any{"error": "bad address"}
	}
	say("Łączenie z %s… (na TV może pojawić się pytanie o zgodę na debugowanie)", addr)
	out, err := runAdb(25*time.Second, "connect", addr)
	out = strings.TrimSpace(out)
	st := stateOf(addr)
	say("adb connect %s → %s [%s]", addr, out, st)
	res := map[string]any{"serial": addr, "out": out, "state": st}
	if err != nil {
		res["error"] = err.Error()
	}
	return 200, res
}

func handlePair(r *http.Request, b map[string]any) (int, any) {
	addr, ok := normAddr(str(b, "addr"))
	code := str(b, "code")
	if !ok || !reCode.MatchString(code) {
		return 400, map[string]any{"error": "bad address or code"}
	}
	say("Parowanie z %s…", addr)
	out, err := runAdb(40*time.Second, "pair", addr, code)
	out = strings.TrimSpace(out)
	say("adb pair %s → %s", addr, out)
	res := map[string]any{"out": out, "ok": strings.Contains(strings.ToLower(out), "successfully paired")}
	if err != nil {
		res["error"] = err.Error()
	}
	return 200, res
}

func handleDisconnect(r *http.Request, b map[string]any) (int, any) {
	s := str(b, "serial")
	if !reSerial.MatchString(s) {
		return 400, map[string]any{"error": "bad serial"}
	}
	out, _ := runAdb(15*time.Second, "disconnect", s)
	say("Rozłączono %s", s)
	return 200, map[string]any{"out": strings.TrimSpace(out)}
}

// handleRelease zatrzymuje serwer ADB, żeby zwolnić telefon podłączony kablem
// (strona łączy się z telefonem przez WebUSB, a serwer ADB go blokuje).
func handleRelease(r *http.Request, b map[string]any) (int, any) {
	out, _ := runAdb(15*time.Second, "kill-server")
	say("Zatrzymano serwer ADB – telefon na kablu jest wolny / ADB server stopped – USB phone released")
	return 200, map[string]any{"out": strings.TrimSpace(out)}
}

// releaseOnExit zatrzymuje serwer ADB przy zamykaniu okna Connectora,
// żeby nie blokował telefonów podłączonych później kablem.
func releaseOnExit() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c
	runAdb(4*time.Second, "kill-server")
	os.Exit(0)
}

func handleShell(r *http.Request, b map[string]any) (int, any) {
	s, cmd := str(b, "serial"), str(b, "cmd")
	if !reSerial.MatchString(s) || cmd == "" || len(cmd) > 64*1024 {
		return 400, map[string]any{"error": "bad request"}
	}
	t := 120
	if v, ok := b["timeout"].(float64); ok && v > 0 && v <= 3600 {
		t = int(v)
	}
	short := cmd
	if len(short) > 90 {
		short = short[:90] + "…"
	}
	say("%s $ %s", s, short)
	out, err := runAdb(time.Duration(t)*time.Second, "-s", s, "shell", cmd)
	res := map[string]any{"out": out}
	if err != nil {
		res["error"] = err.Error()
		lo := strings.ToLower(out)
		if strings.Contains(lo, "not found") && strings.Contains(lo, "device") || strings.Contains(lo, "offline") || strings.Contains(lo, "unauthorized") || strings.Contains(lo, "no devices") || strings.Contains(lo, "closed") {
			res["lost"] = true
			res["state"] = stateOf(s)
			return 502, res
		}
	}
	return 200, res
}

func handleReboot(r *http.Request, b map[string]any) (int, any) {
	s := str(b, "serial")
	if !reSerial.MatchString(s) {
		return 400, map[string]any{"error": "bad serial"}
	}
	say("Restart %s", s)
	out, _ := runAdb(20*time.Second, "-s", s, "reboot")
	return 200, map[string]any{"out": strings.TrimSpace(out)}
}

func handleMdns(r *http.Request, b map[string]any) (int, any) {
	out, err := runAdb(10*time.Second, "mdns", "services")
	res := map[string]any{"out": out}
	if err != nil {
		res["error"] = err.Error()
	}
	return 200, res
}

/* ---------------- ADB ---------------- */

func runAdb(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, adbPath, args...)
	hideWindow(cmd)
	// adb może uruchomić w tle serwer, który dziedziczy potoki – nie czekamy na nie w nieskończoność.
	cmd.WaitDelay = 3 * time.Second
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return buf.String(), fmt.Errorf("timeout after %s", timeout)
	}
	return buf.String(), err
}

var reAdbVer = regexp.MustCompile(`Android Debug Bridge version 1\.0\.(\d+)`)
var reToolsVer = regexp.MustCompile(`Version ([0-9][0-9.\-a-z]*)`)

// adbUsable zwraca wersję adb, jeśli plik działa i obsługuje „adb pair” (1.0.41+, Platform-Tools 30+).
func adbUsable(p string) (string, bool) {
	if p == "" {
		return "", false
	}
	if st, err := os.Stat(p); err != nil || st.IsDir() {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, "version")
	hideWindow(c)
	c.WaitDelay = 3 * time.Second
	out, err := c.CombinedOutput()
	if err != nil {
		return "", false
	}
	m := reAdbVer.FindSubmatch(out)
	if m == nil {
		return "", false
	}
	n, _ := strconv.Atoi(string(m[1]))
	v := "1.0." + string(m[1])
	if t := reToolsVer.FindSubmatch(out); t != nil {
		v = string(t[1])
	}
	return v, n >= 41
}

func dataDir() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "DebloatPro")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".debloat-pro")
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "adb.exe"
	}
	return "adb"
}

func findOrDownloadAdb(flagPath string) error {
	var cands []string
	if flagPath != "" {
		cands = append(cands, flagPath)
	}
	if exe, err := os.Executable(); err == nil {
		cands = append(cands, filepath.Join(filepath.Dir(exe), "platform-tools", exeName()))
	}
	// Android Studio / SDK – użycie tej samej wersji co Studio nie restartuje jego serwera ADB.
	if d := os.Getenv("ANDROID_HOME"); d != "" {
		cands = append(cands, filepath.Join(d, "platform-tools", exeName()))
	}
	if d := os.Getenv("ANDROID_SDK_ROOT"); d != "" {
		cands = append(cands, filepath.Join(d, "platform-tools", exeName()))
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		cands = append(cands, filepath.Join(d, "Android", "Sdk", "platform-tools", exeName()))
	}
	if p, err := exec.LookPath("adb"); err == nil {
		cands = append(cands, p)
	}
	own := filepath.Join(dataDir(), "platform-tools", exeName())
	cands = append(cands, own)
	for _, c := range cands {
		if v, ok := adbUsable(c); ok {
			adbPath, adbVersion = c, v
			return nil
		}
	}
	if runtime.GOOS != "windows" {
		return errors.New("nie znaleziono adb (1.0.41+) – zainstaluj Android Platform-Tools lub podaj -adb")
	}
	say("Nie znaleziono ADB – pobieram Android SDK Platform-Tools od Google (ok. 7 MB)…")
	say("Downloading Android SDK Platform-Tools from Google (developer.android.com/tools/releases/platform-tools)")
	if err := downloadTools(filepath.Join(dataDir())); err != nil {
		return fmt.Errorf("pobieranie ADB nie powiodło się: %w", err)
	}
	if v, ok := adbUsable(own); ok {
		adbPath, adbVersion = own, v
		say("Zapisano w %s", filepath.Dir(own))
		return nil
	}
	return errors.New("pobrane adb.exe nie działa")
}

type progress struct {
	total, n int64
	last     time.Time
}

func (p *progress) Write(b []byte) (int, error) {
	p.n += int64(len(b))
	if time.Since(p.last) > 400*time.Millisecond {
		p.last = time.Now()
		if p.total > 0 {
			fmt.Printf("\r  %3d%%  %.1f / %.1f MB   ", p.n*100/p.total, float64(p.n)/1e6, float64(p.total)/1e6)
		}
	}
	return len(b), nil
}

func downloadTools(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	cl := &http.Client{Timeout: 5 * time.Minute}
	resp, err := cl.Get(toolsURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	pr := &progress{total: resp.ContentLength}
	data, err := io.ReadAll(io.TeeReader(io.LimitReader(resp.Body, 200<<20), pr))
	fmt.Println()
	if err != nil {
		return err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	want := map[string]bool{"adb.exe": true, "AdbWinApi.dll": true, "AdbWinUsbApi.dll": true, "NOTICE.txt": true, "source.properties": true}
	dst := filepath.Join(dir, "platform-tools")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	got := 0
	for _, f := range zr.File {
		name := filepath.Base(f.Name)
		if !strings.HasPrefix(f.Name, "platform-tools/") || !want[name] || f.FileInfo().IsDir() {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		tmp := filepath.Join(dst, name+".tmp")
		out, err := os.Create(tmp)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, io.LimitReader(rc, 100<<20))
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
		if err := os.Rename(tmp, filepath.Join(dst, name)); err != nil {
			return err
		}
		got++
	}
	if got < 3 {
		return errors.New("archiwum nie zawiera adb.exe")
	}
	return nil
}

func openBrowser(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		c = exec.Command("open", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	_ = c.Start()
}

/* ---------------- wyszukiwanie urządzeń w sieci ---------------- */

type found struct {
	Addr   string `json:"addr"`
	IP     string `json:"ip"`
	Name   string `json:"name"`
	Source string `json:"source"`
	State  string `json:"state,omitempty"`
}

// localSubnets zwraca prywatne sieci IPv4 komputera (maks. /24 wokół własnego adresu).
func localSubnets() []net.IP {
	var out []net.IP
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		n := strings.ToLower(i.Name)
		if strings.Contains(n, "vmware") || strings.Contains(n, "virtualbox") || strings.Contains(n, "vethernet") || strings.Contains(n, "wsl") || strings.Contains(n, "docker") {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			ipn, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipn.IP.To4()
			if ip == nil || !ip.IsPrivate() {
				continue
			}
			out = append(out, ip)
		}
	}
	return out
}

func castName(ip string) string {
	cl := &http.Client{Timeout: 1500 * time.Millisecond}
	resp, err := cl.Get("http://" + ip + ":8008/setup/eureka_info?params=name,device_info")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var v struct {
		Name       string `json:"name"`
		DeviceInfo struct {
			Manufacturer string `json:"manufacturer"`
			ModelName    string `json:"model_name"`
		} `json:"device_info"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&v) != nil {
		return ""
	}
	n := v.Name
	if m := strings.TrimSpace(v.DeviceInfo.Manufacturer + " " + v.DeviceInfo.ModelName); m != "" && !strings.Contains(n, m) {
		if n != "" {
			n += " – "
		}
		n += m
	}
	return n
}

func hostName(ip string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	return strings.TrimSuffix(names[0], ".")
}

var reMdns = regexp.MustCompile(`^(\S+)\s+(_adb-tls-(?:connect|pairing)|_adb)\._tcp\.?\s+(\d+\.\d+\.\d+\.\d+):(\d+)`)

func handleScan(r *http.Request, b map[string]any) (int, any) {
	say("Szukam urządzeń z ADB w sieci lokalnej… / Scanning the local network…")
	var mu sync.Mutex
	res := map[string]*found{}
	add := func(f *found) {
		mu.Lock()
		defer mu.Unlock()
		if old, ok := res[f.Addr]; ok {
			if old.Name == "" {
				old.Name = f.Name
			}
			return
		}
		res[f.Addr] = f
	}
	// 1) już połączone
	if list, err := listDevices(); err == nil {
		for _, d := range list {
			if d.Wifi {
				ip := d.Serial
				if h, _, err := net.SplitHostPort(d.Serial); err == nil {
					ip = h
				}
				add(&found{Addr: d.Serial, IP: ip, Name: strings.ReplaceAll(d.Info["model"], "_", " "), Source: "connected", State: d.State})
			}
		}
	}
	var wg sync.WaitGroup
	// 2) mDNS (Android 11+, Debugowanie bezprzewodowe)
	wg.Add(1)
	go func() {
		defer wg.Done()
		out, _ := runAdb(8*time.Second, "mdns", "services")
		for _, ln := range strings.Split(out, "\n") {
			m := reMdns.FindStringSubmatch(strings.TrimSpace(ln))
			if m == nil {
				continue
			}
			src := "mdns"
			if strings.Contains(m[2], "pairing") {
				src = "pairing"
			}
			add(&found{Addr: m[3] + ":" + m[4], IP: m[3], Name: m[1], Source: src})
		}
	}()
	// 3) port 5555 w sieciach /24 komputera
	own := map[string]bool{}
	var targets []string
	seen := map[string]bool{}
	for _, ip := range localSubnets() {
		own[ip.String()] = true
		base := fmt.Sprintf("%d.%d.%d.", ip[0], ip[1], ip[2])
		if seen[base] {
			continue
		}
		seen[base] = true
		for h := 1; h < 255; h++ {
			targets = append(targets, base+strconv.Itoa(h))
		}
	}
	jobs := make(chan string)
	for w := 0; w < 128; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range jobs {
				if own[ip] {
					continue
				}
				c, err := net.DialTimeout("tcp", ip+":5555", 700*time.Millisecond)
				if err != nil {
					continue
				}
				c.Close()
				name := castName(ip)
				if name == "" {
					name = hostName(ip)
				}
				add(&found{Addr: ip + ":5555", IP: ip, Name: name, Source: "port"})
			}
		}()
	}
	for _, t := range targets {
		jobs <- t
	}
	close(jobs)
	wg.Wait()
	list := make([]*found, 0, len(res))
	for _, f := range res {
		if f.Name == "" && f.Source != "pairing" {
			f.Name = castName(f.IP)
		}
		list = append(list, f)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Addr < list[j].Addr })
	say("Znaleziono: %d", len(list))
	return 200, map[string]any{"devices": list, "subnets": len(seen)}
}
