# statstogo

A real-time terminal system stats dashboard written in Go. It showcases several
of Go's core strengths: first-class concurrency with goroutines and channels,
generics, a clean interface-driven architecture, and cross-platform compilation
to a single self-contained binary.

```
╭─ ◆ statstogo  System Statistics Dashboard ──────────────── updated 14:32:01 ─╮
╰───────────────────────────────────────────────────────────────────────────────╯
╭──────────────────────────────╮ ╭──────────────────────────────╮
│ CPU                          │ │ MEMORY                       │
│  Overall  ████████░░  52.3%  │ │  RAM     ████████████░ 78.4% │
│  Core 0   ██████░░░░  45.0%  │ │          8.2 GB / 16.0 GB    │
│  Core 1   ████████░░  60.0%  │ │                              │
│  Core 2   ████░░░░░░  24.0%  │ │  Swap    ██░░░░░░░░░░ 11.5%  │
│  Core 3   ██████████  72.0%  │ │          1.2 GB / 8.0 GB     │
╰──────────────────────────────╯ ╰──────────────────────────────╯
╭──────────────────────────────╮ ╭──────────────────────────────╮
│ DISK                         │ │ NETWORK                      │
│               /              │ │  ↑ Send Rate    1.2 MB/s     │
│  root         ████████  89.3%│ │  ↓ Recv Rate    4.5 MB/s     │
│               45 / 107 GB    │ │                              │
╰──────────────────────────────╯ │  Total Sent    1.2 GB        │
╭───────────────────────────────  │  Total Recv    5.6 GB        │
│ GO RUNTIME  — the program int ╰──────────────────────────────╯
│  Version go1.21  GOOS darwin  GOARCH arm64
│  Goroutines 8  NumCPU 10  GC Cycles 23
╰───────────────────────────────────────────────────────────────────────────────╯
  mac.lan  darwin 15.7  uptime: 2d 3h  procs: 387   [↑/↓] scroll  [r] refresh  [q] quit
```

---

## Prerequisites

- **Go 1.21 or newer** — [download at go.dev/dl](https://go.dev/dl/)

Verify with:

```bash
go version
```

---

## Quick Start (run from source)

```bash
# 1. Clone or download the project
git clone <repo-url> statstogo
cd statstogo

# 2. Download dependencies
go mod tidy

# 3. Run
go run .
```

---

## Install as `stats` system command

Build and install to `/usr/local/bin` so you can run `stats` from anywhere:

```bash
go build -o stats .
sudo mv stats /usr/local/bin/stats
```

Then just run:

```bash
stats
```

To reinstall after making changes:

```bash
go build -o stats . && sudo mv stats /usr/local/bin/stats
```

---

## Cross-compilation

One of Go's biggest strengths: a single `go build` invocation produces a
self-contained binary for any target platform. No Docker, no cross-toolchain,
no runtime to install on the target machine.

Set `GOOS` and `GOARCH` before building:

```bash
# macOS (Apple Silicon)
GOOS=darwin  GOARCH=arm64  go build -o dist/stats-darwin-arm64  .

# macOS (Intel)
GOOS=darwin  GOARCH=amd64  go build -o dist/stats-darwin-amd64  .

# Linux (x86-64)
GOOS=linux   GOARCH=amd64  go build -o dist/stats-linux-amd64   .

# Linux (ARM64 — Raspberry Pi, AWS Graviton, etc.)
GOOS=linux   GOARCH=arm64  go build -o dist/stats-linux-arm64   .

# Windows (x86-64)
GOOS=windows GOARCH=amd64  go build -o dist/stats-windows-amd64.exe .
```

List all supported targets:

```bash
go tool dist list
```

Optimise binary size with:

```bash
go build -ldflags="-s -w" -o stats .
```

---

## Controls

| Input | Action |
|-------|--------|
| `↑` / `k` | Scroll up |
| `↓` / `j` | Scroll down |
| Trackpad / mouse wheel | Scroll up or down |
| `r` / `R` | Force refresh immediately |
| `q` / `Q` / `Ctrl+C` | Quit |

Stats refresh automatically every **2 seconds**. Scrolling is bounded — you
cannot scroll past the top or bottom of the dashboard.

---

## Go concepts demonstrated

| Concept | Where |
|---------|-------|
| **Goroutines** | `stats.go` — every stat type is fetched in its own goroutine |
| **Channels** | `stats.go` — results flow back via typed buffered channels |
| **Generics** | `stats.go` — `result[T any]` wraps goroutine output without boxing |
| **Interfaces** | `model.go` — bubbletea's `tea.Model` interface (`Init`, `Update`, `View`) |
| **`runtime` package** | `stats.go` — introspecting heap, GC cycles, goroutine count *live* |
| **`sync` package** | `stats.go` — `netHistory` mutex for safe rate calculation across ticks |
| **`defer`** | Used throughout for cleanup |
| **Single binary output** | `go build` — no installer, no runtime dependency on the target |
| **Cross-compilation** | Any OS/arch target with a single env-var change |

---

## Dependencies

| Package | Purpose |
|---------|---------|
| [`charmbracelet/bubbletea`](https://github.com/charmbracelet/bubbletea) | Elm-architecture TUI framework |
| [`charmbracelet/lipgloss`](https://github.com/charmbracelet/lipgloss) | Declarative terminal styling |
| [`shirou/gopsutil/v3`](https://github.com/shirou/gopsutil) | Cross-platform system metrics (CPU, memory, disk, network) |

All dependencies are fetched automatically by `go mod tidy`.

---

## Project layout

```
statstogo/
├── main.go    — entry point; creates and runs the bubbletea program
├── model.go   — bubbletea model: state, Init, Update, View + scroll logic
├── stats.go   — concurrent stats collection via goroutines + channels
├── render.go  — lipgloss-based dashboard rendering
├── go.mod     — module definition (run `go mod tidy` to populate go.sum)
└── README.md
```
