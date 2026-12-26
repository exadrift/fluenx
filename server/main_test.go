package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveConfigPath(t *testing.T) {
	dir := t.TempDir()
	primary := filepath.Join(dir, "etc", "config.yaml")
	fallback := filepath.Join(dir, "config.yaml")

	// No config file anywhere: error.
	if _, err := resolveConfigPath([]string{primary, fallback}); err == nil {
		t.Fatal("expected an error when no config file exists")
	}

	// Only the fallback exists: use it.
	if err := os.WriteFile(fallback, []byte("port: 9001\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := resolveConfigPath([]string{primary, fallback})
	if err != nil {
		t.Fatal(err)
	}
	if got != fallback {
		t.Fatalf("resolveConfigPath = %q, want %q", got, fallback)
	}

	// Both exist: the primary location takes precedence.
	if err := os.MkdirAll(filepath.Dir(primary), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(primary, []byte("port: 9002\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = resolveConfigPath([]string{primary, fallback})
	if err != nil {
		t.Fatal(err)
	}
	if got != primary {
		t.Fatalf("resolveConfigPath = %q, want %q", got, primary)
	}
}

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()

	write := func(name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}

	// Explicit port.
	cfg, err := loadConfig(write("explicit.yaml", "port: 9001\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 9001 {
		t.Fatalf("Port = %d, want 9001", cfg.Port)
	}

	// Port omitted: default.
	cfg, err = loadConfig(write("default.yaml", "# no port set\n"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != defaultPort {
		t.Fatalf("Port = %d, want %d", cfg.Port, defaultPort)
	}

	// Completely empty config file: default.
	cfg, err = loadConfig(write("empty.yaml", ""))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != defaultPort {
		t.Fatalf("Port = %d, want %d", cfg.Port, defaultPort)
	}

	// Invalid YAML: error.
	if _, err := loadConfig(write("invalid.yaml", "port: [oops\n")); err == nil {
		t.Fatal("expected an error for invalid YAML")
	}

	// Negative port: error.
	if _, err := loadConfig(write("negative.yaml", "port: -1\n")); err == nil {
		t.Fatal("expected an error for a negative port")
	}

	// Missing file: error.
	if _, err := loadConfig(filepath.Join(dir, "missing.yaml")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestHealthEndpoints(t *testing.T) {
	handler := newHandler()

	tests := []struct {
		path     string
		wantBody string
	}{
		{"/healthz", "ok\n"},
		{"/readyz", "ok\n"},
		{"/", "hi\n"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s: status = %d, want %d", tt.path, rec.Code, http.StatusOK)
			}
			if rec.Body.String() != tt.wantBody {
				t.Fatalf("GET %s: body = %q, want %q", tt.path, rec.Body.String(), tt.wantBody)
			}
			// The frontend calls the backend cross-origin from the browser,
			// so every response must carry the CORS header.
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
				t.Fatalf("GET %s: Access-Control-Allow-Origin = %q, want %q", tt.path, got, "*")
			}
		})
	}
}
