# homelab-dash — Learn Go by Building an Infrastructure Dashboard

## Context

Aditya wants to learn Go by building something real. The project is a minimal homelab dashboard that monitors all Docker containers and system metrics on his machine (i7-4790, 8GB RAM, 18 containers including POView, Plex, Sonarr, Radarr, Jackett, qBittorrent, Overseerr, Jellyfin, PostgreSQL, LanceDB, FlareSolverr, Kali, etc.).

**Goal:** Learn Go fundamentals through a practical project, not just tutorials. Each phase introduces specific Go concepts.

**Stack:** Go stdlib + 2 packages (`gopsutil`, Docker client) + oat.ink (HTML/CSS, embedded in binary)

**Repo:** `github.com/adityasugandhi/homelab-dash` (initialized, Go 1.22.2)

---

## Phase 1: Hello HTTP — Go basics + stdlib HTTP server
**Go concepts:** packages, `func main()`, `net/http`, `encoding/json`, structs, slices

### What to build
- `main.go` — HTTP server on `:9090` with 2 routes
- `GET /` → serves a plain HTML page that says "homelab-dash"
- `GET /api/ping` → returns `{"status": "ok", "timestamp": "..."}`

### What you'll learn
- How a Go program starts (`package main`, `func main()`)
- `net/http.HandleFunc` — registering routes (like Flask/FastAPI decorators)
- `http.ResponseWriter` and `*http.Request` — the two params every handler gets
- `json.NewEncoder(w).Encode(data)` — marshaling structs to JSON
- `go run main.go` — running without compiling
- `go build` — producing a binary

### Files
- `main.go`

---

## Phase 2: System Metrics — structs, `gopsutil`, error handling
**Go concepts:** structs, multiple return values, error handling (`if err != nil`), pointers, importing packages

### What to build
- `metrics.go` — functions to collect CPU, RAM, disk, swap
- `GET /api/system` → returns system metrics as JSON

### What you'll learn
- Defining structs (`type SystemMetrics struct { ... }`)
- Go's error pattern: `value, err := someFunc()` + `if err != nil`
- Pointers basics — why `gopsutil` returns `*mem.VirtualMemoryStat`
- `go get` — adding dependencies
- Organizing code across files (same `package main`, no imports needed between files in same package)

### Files
- `metrics.go`
- Update `main.go` with new route

---

## Phase 3: Docker Containers — interfaces, the Docker SDK, sorting
**Go concepts:** interfaces, slices of structs, `sort.Slice`, context, `range` loops, string manipulation

### What to build
- `docker.go` — connects to Docker socket, lists containers with stats
- `GET /api/containers` → returns all containers with name, status, image, CPU%, memory

### What you'll learn
- `context.Background()` — why Go passes context everywhere (cancellation, timeouts)
- Docker client SDK — `client.NewClientWithOpts(client.FromEnv)`
- Iterating with `for _, container := range containers`
- `sort.Slice` — custom sorting (group by project name)
- String methods — `strings.TrimPrefix`, `strings.Split`

### Files
- `docker.go`
- Update `main.go` with new route

---

## Phase 4: The Dashboard UI — `embed`, templates, oat.ink
**Go concepts:** `//go:embed`, `html/template`, `embed.FS`, serving static content

### What to build
- `dashboard.html` — full dashboard UI using oat.ink
- Embed the HTML into the Go binary (no external files to deploy)
- JavaScript fetches `/api/system` and `/api/containers`, renders UI

### What you'll learn
- `//go:embed` directive — baking files into the binary at compile time
- Why this is powerful: your entire app is ONE file you can `scp` to any server
- `html/template` — Go's built-in templating (like Jinja2 but safer)
- How oat.ink works — semantic HTML, no classes, no build step

### Files
- `dashboard.html`
- Update `main.go` to serve embedded HTML

---

## Phase 5: Live Updates — goroutines, channels, WebSocket
**Go concepts:** goroutines, channels, `sync.Mutex`, `time.Ticker`, WebSocket (gorilla/websocket)

### What to build
- Background goroutine collects metrics every 5s
- WebSocket endpoint `/ws/metrics` pushes updates to connected browsers
- Dashboard auto-updates without page refresh

### What you'll learn
- `go func() { ... }()` — launching a goroutine (like `asyncio.create_task` but lighter)
- Channels (`chan MetricsUpdate`) — how goroutines communicate
- `sync.Mutex` — protecting shared state from race conditions
- `time.NewTicker(5 * time.Second)` — periodic work
- `select` statement — waiting on multiple channels
- Why Go's concurrency model is different from Python's async/await

### Files
- `hub.go` — WebSocket hub (manages connected clients)
- `collector.go` — background metrics collector
- Update `main.go`

---

## Phase 6: GitHub Deploys — HTTP client, JSON parsing, environment variables
**Go concepts:** `http.Client`, `json.Unmarshal`, `os.Getenv`, struct tags, API integration

### What to build
- `github.go` — fetches recent workflow runs from GitHub API
- `GET /api/deploys` → list recent deploys for configured repos
- `POST /api/redeploy` → trigger workflow_dispatch
- Dashboard shows deploy history + redeploy button

### What you'll learn
- Making HTTP requests in Go (`http.NewRequest`, setting headers)
- JSON struct tags (`json:"workflow_runs"`) — mapping JSON fields to struct fields
- Reading environment variables (`os.Getenv("GITHUB_TOKEN")`)
- Building an HTTP client with timeout (`&http.Client{Timeout: 10 * time.Second}`)

### Files
- `github.go`
- Update `dashboard.html`

---

## Phase 7: Dockerize + Deploy — multi-stage builds, scratch images
**Go concepts:** cross-compilation, static linking, `CGO_ENABLED=0`

### What to build
- `Dockerfile` — multi-stage build producing a ~8MB image
- `docker-compose.yml` — runs alongside your other services
- The binary runs from `scratch` (empty image — no shell, no OS, just your binary)

### What you'll learn
- `CGO_ENABLED=0 GOOS=linux go build` — static binary, no libc dependency
- Multi-stage Docker: builder stage (Go toolchain) → scratch (just the binary)
- Why Go is perfect for containers (single static binary, no runtime)
- Docker socket mounting for container monitoring

### Files
- `Dockerfile`
- `docker-compose.yml`

---

## Phase 8 (Optional): CI/CD for homelab-dash itself
- GitHub Actions: `go vet`, `go test`, `go build`
- Auto-build Docker image on push
- Self-hosted runner deploys it

---

## Verification (end state)
- `curl http://localhost:9090/api/system` → CPU/RAM/disk JSON
- `curl http://localhost:9090/api/containers` → all 18+ containers with stats
- `curl http://localhost:9090/api/deploys` → recent GitHub Actions runs
- Browser at `http://localhost:9090` → live-updating dashboard
- `docker images homelab-dash` → ~8MB image
- Single binary at `~/Projects/homelab-dash/homelab-dash` that runs with zero dependencies

## Key Principle
**Every phase produces a working, runnable program.** You never have a broken state. Each phase adds one layer. This is how you learn — not by reading docs, but by building incrementally and seeing it work.
