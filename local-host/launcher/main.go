// BentoPDF Local Host launcher.
// Original project: BentoPDF by Alam, https://github.com/alam00000/bentopdf
// License: AGPL-3.0. This small launcher only serves the built BentoPDF
// files from the user's own computer, bound to 127.0.0.1 only.
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

//go:embed settings.html
var settingsPage []byte

type Settings struct {
	LocalHost     *bool  `json:"localHost"`
	Performance   string `json:"performance"`
	StartAtSignIn bool   `json:"startAtSignIn"`
	Port          int    `json:"port"`
}

var (
	distDir  string
	dataDir  string
	realPort int
)

func homeDataDir() string {
	if v := os.Getenv("BENTOPDF_DATA_DIR"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".bentopdf-local-host")
}

func findDist() string {
	if v := os.Getenv("BENTOPDF_DIST"); v != "" {
		return v
	}
	exe, _ := os.Executable()
	exeDir := filepath.Dir(exe)
	candidates := []string{
		downloadedDistDir(),
		filepath.Join(exeDir, "dist"),
		filepath.Join(exeDir, "..", "Resources", "dist"), // macOS .app
		filepath.Join(exeDir, "..", "dist"),
		"dist",
	}
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(c, "index.html")); err == nil {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return downloadedDistDir()
}

func settingsFile() string { return filepath.Join(dataDir, "settings.json") }

func loadSettings() Settings {
	s := Settings{Performance: "balanced", Port: 8080}
	data, err := os.ReadFile(settingsFile())
	if err == nil {
		_ = json.Unmarshal(data, &s)
	}
	if s.Performance != "light" && s.Performance != "balanced" && s.Performance != "best" {
		s.Performance = "balanced"
	}
	if s.Port <= 1024 || s.Port >= 65536 {
		s.Port = 8080
	}
	return s
}

func saveSettings(s Settings) Settings {
	_ = os.MkdirAll(filepath.Join(dataDir, "cache"), 0755)
	_ = os.MkdirAll(filepath.Join(dataDir, "temp"), 0755)
	data, _ := json.MarshalIndent(s, "", "  ")
	_ = os.WriteFile(settingsFile(), append(data, '\n'), 0644)
	return s
}

func dirSize(dir string) int64 {
	var total int64
	_ = filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func clearDir(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		_ = os.RemoveAll(filepath.Join(dir, e.Name()))
	}
}

func headers(w http.ResponseWriter) {
	// Cross-origin isolation: needed for SharedArrayBuffer (LibreOffice WASM).
	w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
	w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
}

func sendJSON(w http.ResponseWriter, status int, value interface{}) {
	headers(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func statusMap() map[string]interface{} {
	s := loadSettings()
	_, err := os.Stat(filepath.Join(distDir, "index.html"))
	distReady := err == nil
	ready := componentsReady()
	note := "Slim installer: BentoPDF files are not downloaded yet, so offline use is not ready. Allow local host, then download components in Settings."
	if ready {
		note = "Downloaded BentoPDF dist plus WASM/English OCR are served from this same local address. A few optional online features still need internet."
	}
	return map[string]interface{}{
		"ok": true, "app": "BentoPDF Local Host edition",
		"original": "BentoPDF by Alam",
		"source":   "https://github.com/alam00000/bentopdf",
		"license":  "AGPL-3.0",
		"address":  fmt.Sprintf("http://127.0.0.1:%d", realPort),
		"bind":     "127.0.0.1", "port": realPort, "distReady": distReady,
		"componentsReady": ready, "download": downloadSnapshot(),
		"offlineNote": note,
		"settings":    s,
		"storage": map[string]interface{}{
			"dataDir":    dataDir,
			"cacheBytes": dirSize(filepath.Join(dataDir, "cache")),
			"tempBytes":  dirSize(filepath.Join(dataDir, "temp")),
		},
		"accountLinking": map[string]interface{}{
			"configured": os.Getenv("GOOGLE_OAUTH_CLIENT_ID") != "",
			"connected":  false,
			"scopes":     []string{"openid", "email", "https://www.googleapis.com/auth/drive.file"},
			"note":       "Optional online-only. Set GOOGLE_OAUTH_CLIENT_ID from a Google Cloud OAuth client to enable Drive/email linking. No password is collected. Local editing works without it.",
		},
		"memory": map[string]interface{}{
			"note":            "The browser and operating system cap RAM use. Best speed uses parallel workers where BentoPDF supports them.",
			"performance":     s.Performance,
			"parallelWorkers": s.Performance != "light",
		},
	}
}

func handler(w http.ResponseWriter, r *http.Request) {
	route := r.URL.Path
	switch {
	case route == "/local-host" || route == "/local-host/":
		headers(w)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(settingsPage)
		return
	case route == "/api/local-host/status" && r.Method == http.MethodGet:
		sendJSON(w, 200, statusMap())
		return
	case route == "/api/local-host/test" && r.Method == http.MethodGet:
		st := statusMap()
		sendJSON(w, 200, map[string]interface{}{"ok": true, "test": "passed",
			"address": st["address"], "distReady": st["distReady"]})
		return
	case route == "/api/local-host/settings" && r.Method == http.MethodPost:
		body, _ := io.ReadAll(io.LimitReader(r.Body, 65536))
		s := loadSettings()
		_ = json.Unmarshal(body, &s)
		saved := saveSettings(s)
		if saved.LocalHost != nil && *saved.LocalHost && !componentsReady() {
			startDownload()
		}
		sendJSON(w, 200, map[string]interface{}{"ok": true, "settings": saved,
			"note": "Saved. Restart the local host to apply a port change."})
		return
	case route == "/api/local-host/download-components" && r.Method == http.MethodPost:
		s := loadSettings()
		if s.LocalHost == nil || !*s.LocalHost {
			sendJSON(w, 403, map[string]interface{}{"ok": false, "error": "Allow local host first, then download components."})
			return
		}
		startDownload()
		sendJSON(w, 200, map[string]interface{}{"ok": true, "download": downloadSnapshot()})
		return
	case route == "/api/local-host/clear-cache" && r.Method == http.MethodPost:
		clearDir(filepath.Join(dataDir, "cache"))
		clearDir(filepath.Join(dataDir, "temp"))
		sendJSON(w, 200, map[string]interface{}{"ok": true, "storage": statusMap()["storage"]})
		return
	case route == "/api/local-host/accounts/disconnect" && r.Method == http.MethodPost:
		sendJSON(w, 200, map[string]interface{}{"ok": true, "connected": false,
			"note": "Local link removed. Revoke in Google account settings if previously connected."})
		return
	case strings.HasPrefix(route, "/api/"):
		sendJSON(w, 404, map[string]interface{}{"ok": false, "error": "Unknown local API route"})
		return
	}

	// Static BentoPDF files, path traversal blocked.
	wanted := strings.TrimPrefix(route, "/")
	if wanted == "" {
		wanted = "index.html"
	}
	filePath := filepath.Join(distDir, filepath.FromSlash(wanted))
	if filePath != distDir && !strings.HasPrefix(filePath, distDir+string(os.PathSeparator)) {
		sendJSON(w, 403, map[string]interface{}{"ok": false, "error": "Blocked path"})
		return
	}
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		if route == "/" {
			headers(w)
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(settingsPage)
			return
		}
		sendJSON(w, 404, map[string]interface{}{"ok": false, "error": "Not found"})
		return
	}
	ctype := mime.TypeByExtension(strings.ToLower(filepath.Ext(filePath)))
	if strings.HasSuffix(filePath, ".wasm") {
		ctype = "application/wasm"
	}
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	headers(w)
	w.Header().Set("Content-Type", ctype)
	http.ServeFile(w, r, filePath)
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func main() {
	dataDir = homeDataDir()
	_ = os.MkdirAll(filepath.Join(dataDir, "cache"), 0755)
	_ = os.MkdirAll(filepath.Join(dataDir, "temp"), 0755)
	distDir = findDist()
	settings := loadSettings()
	if settings.LocalHost != nil && *settings.LocalHost && !componentsReady() {
		startDownload()
	}
	port := settings.Port
	if v := os.Getenv("PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			port = n
		}
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil { // free local port fallback
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Println("Could not start local host:", err)
			os.Exit(1)
		}
	}
	realPort = ln.Addr().(*net.TCPAddr).Port
	base := fmt.Sprintf("http://127.0.0.1:%d", realPort)
	fmt.Println("BentoPDF Local Host:", base)
	fmt.Println("Settings:", base+"/local-host")
	fmt.Println("Bound to 127.0.0.1 only. Other computers cannot reach it.")
	fmt.Println("Original: BentoPDF by Alam, AGPL-3.0.")

	noOpen := false
	wantSettings := false
	for _, a := range os.Args[1:] {
		if a == "--no-open" {
			noOpen = true
		}
		if a == "--settings" {
			wantSettings = true
		}
	}
	if !noOpen {
		// First launch (or Settings shortcut) opens the permission tab.
		if wantSettings || settings.LocalHost == nil {
			openBrowser(base + "/local-host")
		} else {
			openBrowser(base)
		}
	}
	_ = http.Serve(ln, http.HandlerFunc(handler))
}
