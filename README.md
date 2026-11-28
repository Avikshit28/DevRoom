# DevRoom

A real-time room for running technical mock interviews: a **shared code editor**, a **code runner with a judge**, a **WebRTC video call**, a **server-controlled timer**, and a **private notes panel** for the interviewer, all in one browser tab.

The backend is written in **Go**; the frontend uses **React + TypeScript**.
---
## Features

| Feature | Description | Status |
|---|---|---|
| Collaborative editor | Monaco editor synced live between participants with Yjs (CRDT); shared cursors | Planned (Week 1) |
| Code runner and judge | Run code with custom input or submit against hidden test cases, in isolated Docker containers | Planned (Week 2) |
| Video call | Peer-to-peer WebRTC with mute, camera toggle and screen share; TURN relay for strict networks | Planned (Week 3) |
| Timer | Server-controlled countdown (start / pause / +5 min); every participant sees the same time | Planned (Week 3) |
| Interviewer notes | Private markdown notes, autosaved, plus rubric scores; never visible to the candidate | Planned (Week 3) |
| Session report | Final code, submissions, notes and scores saved when the interview ends | Planned (Week 4) |

### Roles
- **Interviewer:** creates the room, picks the problem, controls the timer, writes private notes, ends the session.
- **Candidate:** edits code, runs and submits code, sees the timer.
- **Observer** (optional): watches; sees everything except notes.

---

## Architecture

```
          Browser (React)                                Browser (React)
  ┌───────────────────────────────┐            ┌───────────────────────────────┐
  │ Monaco + Yjs │ Video │ Timer  │◄──WebRTC──►│ Monaco + Yjs │ Video │ Notes  │
  └──────┬────────────────────────┘ (P2P media)└───────────────────────┬───────┘
         │  WebSocket (doc, awareness, signal, timer, run, presence)   │
         │  REST (auth, rooms, problems, notes)                        │
         ▼                                                             ▼
  ┌──────────────────────────────────────────────────────────────────────────┐
  │                             Go API server                                │
  │   auth · rooms · realtime hub (1 goroutine per room) · signaling ·       │
  │   timer · notes · judge client                                           │
  └───────┬───────────────────────┬────────────────────────────┬─────────────┘
          │                       │                            │
     PostgreSQL               Redis                        coturn
  (users, rooms, problems,  (judge queue,               (TURN relay for
   submissions, notes,       results pub/sub)            WebRTC behind NAT)
   doc snapshots)              │
                               ▼
                     ┌─────────────────────┐
                     │   Judge worker(s)   │ → throwaway Docker containers
                     │   (worker pool)     │   (no network, CPU/mem/pid limits)
                     └─────────────────────┘
```

### Key design decisions
- **Yjs relay instead of server-side OT.** Yjs updates are CRDT operations that merge correctly in any order, so the Go server only relays and stores binary updates; it never needs to understand them.
- **Peer-to-peer video.** Interviews have 2–3 people, so browsers connect directly. The Go server handles only *signaling* (offer / answer / ICE). A coturn TURN server relays media when a direct path isn't possible.
- **Server-controlled timer.** The server stores timestamps (`started_at`, `duration`, `paused_total`), not a ticking counter. Clients compute the remaining time locally, with clock-offset correction.
- **Sandboxed execution.** Each run happens in a fresh container with `--network none`, a read-only root filesystem, a non-root user, memory, CPU and PID limits, all capabilities dropped, and `no-new-privileges`. The judge worker runs as a separate service, so the public API never has Docker access.
- **Private data stays out of broadcasts.** Interviewer notes are served only over role-checked REST endpoints, never through the shared room WebSocket.

---

## Tech stack

| Layer | Tools |
|---|---|
| Backend | Go 1.22+, `net/http`, `log/slog`, `coder/websocket`, `pgx` + `sqlc`, `golang-migrate`, Docker Engine SDK, `go-redis` |
| Frontend | React, TypeScript, Vite, Monaco Editor, Yjs (`y-monaco`) |
| Data | PostgreSQL 16, Redis 7 |
| Infrastructure | Docker Compose, Caddy (HTTPS), coturn (TURN) |

---

## Project structure

```
.
├── cmd/
│   └── server/          # main package: wires config, logger, HTTP server
├── internal/
│   ├── config/          # loads settings from environment variables
│   └── server/          # routes, middleware, HTTP helpers
│   # coming soon: auth/, room/, realtime/, judge/, signal/, timer/, notes/
├── web/                 # React frontend (coming in Week 1)
├── compose.yaml         # Postgres + Redis for local development
├── .env.example         # template for local environment variables
├── PLAN.md              # 30-day roadmap with concepts and checklists
└── SPEC.md              # scope, roles, decisions, non-goals
```

---

## Getting started

### Prerequisites
- Go **1.22 or newer** (`go version`)
- Docker with Docker Compose

### 1. Clone and configure
```bash
git clone https://github.com/<your-github-username>/interview.git
cd interview
cp .env.example .env    # then edit JWT_SECRET to a long random string
```

### 2. Start Postgres and Redis
```bash
docker compose up -d
docker compose ps       # wait until both show "healthy"
```

### 3. Run the server
```bash
set -a; source .env; set +a   # load .env into your shell
go run ./cmd/server
```

### 4. Check it's alive
```bash
curl localhost:8080/healthz
# {"status":"ok"}
```

Press **Ctrl+C** to stop. The server shuts down gracefully and finishes in-flight requests first.

---

## Configuration

All settings come from environment variables (see `.env.example`).

| Variable | Required | Default | Description |
|---|---|---|---|
| `ADDR` | No | `:8080` | Address the HTTP server listens on |
| `APP_ENV` | No | `dev` | `dev` = text logs, `prod` = JSON logs |
| `DATABASE_URL` | **Yes** | none | PostgreSQL connection string |
| `REDIS_URL` | No | `redis://localhost:6379` | Redis connection string |
| `JWT_SECRET` | **Yes** | none | Secret used to sign auth tokens; use a long random value |

The server refuses to start if a required variable is missing.

---

## API

| Method | Path | Description |
|---|---|---|
| `GET` | `/healthz` | Liveness check; returns `{"status":"ok"}` |

More endpoints (auth, rooms, problems, notes, WebSocket) will be documented here as they're built.

---

## Development

```bash
go vet ./...        # static checks
go build ./...      # compile everything
go test -race ./... # run tests with the race detector
gofmt -l .          # list files that need formatting
```


MIT 
