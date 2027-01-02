package main

import (
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestSpaHandlerServesFilesAndSPAFallback(t *testing.T) {
	webFS := fstest.MapFS{
		"index.html":    {Data: []byte("<html>root</html>")},
		"assets/app.js": {Data: []byte("console.log('ok')")},
		"favicon.svg":   {Data: []byte("<svg/>")},
	}
	h := spaHandler(webFS, discardLogger())

	cases := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
		wantCache  string
	}{
		{"root", http.MethodGet, "/", 200, "root", "no-cache"},
		{"asset", http.MethodGet, "/assets/app.js", 200, "console.log", "public, max-age=31536000, immutable"},
		{"static file", http.MethodGet, "/favicon.svg", 200, "<svg/>", "no-cache"},
		{"spa route", http.MethodGet, "/models/123", 200, "root", "no-cache"},
		{"api not handled", http.MethodGet, "/api/health", 404, "", ""},
		{"v1 not handled", http.MethodGet, "/v1/chat/completions", 404, "", ""},
		{"post rejected", http.MethodPost, "/", 405, "", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}
			if tc.wantBody != "" && !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body = %q, want to contain %q", rec.Body.String(), tc.wantBody)
			}
			if tc.wantCache != "" && rec.Header().Get("Cache-Control") != tc.wantCache {
				t.Errorf("Cache-Control = %q, want %q", rec.Header().Get("Cache-Control"), tc.wantCache)
			}
		})
	}
}

func TestSpaHandlerMissingWebUI(t *testing.T) {
	h := spaHandler(nil, discardLogger())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "前端尚未构建") {
		t.Errorf("body missing hint: %q", rec.Body.String())
	}
}

func TestSelectWebFSUsesDiskDistDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	webFS := selectWebFS(dir, discardLogger())
	if webFS == nil {
		t.Fatal("expected disk filesystem")
	}
	if _, err := webFS.Open("index.html"); err != nil {
		t.Fatalf("open index.html: %v", err)
	}
}

func TestResolveAgainst(t *testing.T) {
	dir := "/etc/eerouter"
	if got := resolveAgainst(dir, "./eerouter.db"); got != filepath.Join(dir, "eerouter.db") {
		t.Errorf("relative = %q", got)
	}
	if got := resolveAgainst(dir, "/var/lib/eerouter.db"); got != "/var/lib/eerouter.db" {
		t.Errorf("absolute = %q", got)
	}
	if got := resolveAgainst(dir, ""); got != "" {
		t.Errorf("empty = %q", got)
	}
}

func TestLocalURL(t *testing.T) {
	cases := []struct {
		addr net.Addr
		want string
	}{
		{&net.TCPAddr{IP: net.IPv4zero, Port: 8011}, "http://127.0.0.1:8011"},
		{&net.TCPAddr{IP: net.IPv6unspecified, Port: 8011}, "http://127.0.0.1:8011"},
		{&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 9000}, "http://127.0.0.1:9000"},
	}
	for _, tc := range cases {
		if got := localURL(tc.addr); got != tc.want {
			t.Errorf("localURL(%s) = %q, want %q", tc.addr, got, tc.want)
		}
	}
}

func TestDefaultConfigPath(t *testing.T) {
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(orig) }()

	cwd := t.TempDir()
	exeDir := t.TempDir()
	if err := os.Chdir(cwd); err != nil {
		t.Fatal(err)
	}

	// 两处都没有时返回当前目录的 config.yaml（交给向导创建）。
	if got := defaultConfigPath(exeDir); got != "config.yaml" {
		t.Errorf("no config = %q, want config.yaml", got)
	}
	// 可执行文件目录有 config.yaml 时回退到该文件。
	exeConfig := filepath.Join(exeDir, "config.yaml")
	if err := os.WriteFile(exeConfig, []byte("mode: lite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := defaultConfigPath(exeDir); got != exeConfig {
		t.Errorf("exe config = %q, want %q", got, exeConfig)
	}
	// 当前目录有 config.yaml 时优先使用当前目录。
	if err := os.WriteFile(filepath.Join(cwd, "config.yaml"), []byte("mode: lite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := defaultConfigPath(exeDir); got != "config.yaml" {
		t.Errorf("cwd config = %q, want config.yaml", got)
	}
}
