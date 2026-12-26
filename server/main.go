package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// defaultPort is the HTTP port the server listens on when the config file
// does not specify one.
const defaultPort = 8090

// configPathCandidates are the locations searched for the config file, in
// order: the system location first, then the working directory.
var configPathCandidates = []string{
	"/etc/fluenx/config.yaml",
	"config.yaml",
}

// Config is the server configuration, loaded from the YAML config file.
type Config struct {
	// Port is the HTTP port the server listens on. Defaults to defaultPort.
	Port int `yaml:"port"`
}

// resolveConfigPath returns the first candidate path that exists.
func resolveConfigPath(candidates []string) (string, error) {
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("no config file found (looked in %s)", strings.Join(candidates, ", "))
}

// loadConfig reads and parses the YAML config file at path.
func loadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("reading config %s: %w", path, err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing config %s: %w", path, err)
	}
	if cfg.Port == 0 {
		cfg.Port = defaultPort
	}
	if cfg.Port < 0 {
		return Config{}, fmt.Errorf("invalid port %d in %s", cfg.Port, path)
	}
	return cfg, nil
}

func main() {
	path, err := resolveConfigPath(configPathCandidates)
	if err != nil {
		log.Fatalf("fluenx-server: %v", err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		log.Fatalf("fluenx-server: %v", err)
	}
	log.Printf("fluenx-server: loaded config from %s", path)

	addr := fmt.Sprintf(":%d", cfg.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("fluenx-server: listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("fluenx-server: %v", err)
	}
}

// newHandler builds the server's HTTP handler with all routes registered.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealthz)
	mux.HandleFunc("/readyz", handleReady)
	mux.HandleFunc("/", handleRoot)
	return withCORS(mux)
}

// handleHealthz answers Kubernetes liveness probes. The process is alive as
// long as it can answer this request, so it always reports OK.
func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writePlainOK(w)
}

// handleReady answers Kubernetes readiness probes. The server is ready to
// accept traffic as soon as it is listening; add dependency checks here if
// the server grows external dependencies.
func handleReady(w http.ResponseWriter, _ *http.Request) {
	writePlainOK(w)
}

// handleRoot is a placeholder response until real routes are added.
func handleRoot(w http.ResponseWriter, _ *http.Request) {
	_, _ = fmt.Fprintln(w, "hi")
}

func writePlainOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = fmt.Fprintln(w, "ok")
}

// withCORS allows cross-origin browser requests. The frontend is served from
// a different origin than the API (localhost:8090 in local development,
// api.<domain> in production), so the backend must send permissive CORS
// headers for the browser to call it directly. There is no authentication or
// cookies yet - revisit this when adding them.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		next.ServeHTTP(w, r)
	})
}
