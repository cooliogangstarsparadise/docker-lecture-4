package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

var (
	version      = "dev"
	buildTime    = "unknown"
	requestCount uint64
	spacePattern = regexp.MustCompile(`[\s_-]+`)
	slugPattern  = regexp.MustCompile(`[^a-z0-9-]`)
)

type infoResponse struct {
	Service      string `json:"service"`
	Version      string `json:"version"`
	BuildTime    string `json:"build_time"`
	Hostname     string `json:"hostname"`
	RequestCount uint64 `json:"request_count"`
	Time         string `json:"time"`
}

type slugResponse struct {
	Input string `json:"input"`
	Slug  string `json:"slug"`
}

func main() {
	port := envOrDefault("PORT", "8080")

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/healthz", handleHealth)
	mux.HandleFunc("/api/info", handleInfo)
	mux.HandleFunc("/api/slug", handleSlug)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           withLogging(mux),
		ReadHeaderTimeout: 3 * time.Second,
	}

	log.Printf("registry-demo listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Registry Demo Service</title>
  <style>
    :root {
      color-scheme: light;
      --bg: #f7f4ec;
      --panel: #fffdf8;
      --text: #1f2937;
      --accent: #b45309;
      --border: #e5dcc8;
    }
    body {
      margin: 0;
      font-family: "Iowan Old Style", "Palatino Linotype", serif;
      background:
        radial-gradient(circle at top right, rgba(180,83,9,0.15), transparent 25%%),
        linear-gradient(180deg, #f7f4ec 0%%, #efe7d7 100%%);
      color: var(--text);
    }
    main {
      max-width: 760px;
      margin: 48px auto;
      padding: 0 20px;
    }
    .card {
      background: var(--panel);
      border: 1px solid var(--border);
      border-radius: 20px;
      padding: 28px;
      box-shadow: 0 10px 30px rgba(31,41,55,0.08);
    }
    h1 {
      margin-top: 0;
      font-size: clamp(2rem, 4vw, 3rem);
    }
    code, pre {
      font-family: "SFMono-Regular", "Consolas", monospace;
      background: #f5efe1;
      border-radius: 12px;
    }
    code {
      padding: 2px 6px;
    }
    pre {
      padding: 16px;
      overflow-x: auto;
    }
    a {
      color: var(--accent);
    }
  </style>
</head>
<body>
  <main>
    <section class="card">
      <h1>Registry Demo Service</h1>
      <p>Small Go service for practicing Docker image push into a local registry.</p>
      <p>Useful endpoints:</p>
      <ul>
        <li><code>GET /healthz</code></li>
        <li><code>GET /api/info</code></li>
        <li><code>GET /api/slug?text=Hello Docker Registry</code></li>
      </ul>
      <pre>curl http://localhost:%s/api/slug?text=Push%20this%20image</pre>
    </section>
  </main>
</body>
</html>`, portFromRequest(r))
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func handleInfo(w http.ResponseWriter, _ *http.Request) {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	resp := infoResponse{
		Service:      "registry-demo",
		Version:      version,
		BuildTime:    buildTime,
		Hostname:     hostname,
		RequestCount: atomic.LoadUint64(&requestCount),
		Time:         time.Now().Format(time.RFC3339),
	}

	writeJSON(w, http.StatusOK, resp)
}

func handleSlug(w http.ResponseWriter, r *http.Request) {
	text := strings.TrimSpace(r.URL.Query().Get("text"))
	if text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "query parameter 'text' is required",
		})
		return
	}

	writeJSON(w, http.StatusOK, slugResponse{
		Input: text,
		Slug:  slugify(text),
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddUint64(&requestCount, 1)
		log.Printf("%s %s", r.Method, r.URL.String())
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func slugify(input string) string {
	slug := strings.ToLower(strings.TrimSpace(input))
	slug = spacePattern.ReplaceAllString(slug, "-")
	slug = slugPattern.ReplaceAllString(slug, "")
	slug = strings.Trim(slug, "-")

	if slug == "" {
		return "empty"
	}

	return slug
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func portFromRequest(r *http.Request) string {
	if port := os.Getenv("PORT"); port != "" {
		return port
	}

	if host := r.Host; strings.Contains(host, ":") {
		parts := strings.Split(host, ":")
		return parts[len(parts)-1]
	}

	return "8080"
}
