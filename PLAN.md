# Mock Interview Room — 30-Day Plan (with concepts)

Shared editor + code runner + WebRTC video + timer + interviewer notes. Backend in Go.

**Stack:** React + TS (Vite), Monaco, Yjs (`y-monaco`) · Go (`net/http`/`chi`, `coder/websocket`, `pgx` + `sqlc`, `golang-migrate`, Docker Engine SDK, `go-redis`) · PostgreSQL · Redis · Docker Compose · Caddy · coturn

**Realtime envelope:** `{type, payload}` where type ∈ `doc` · `awareness` · `signal` · `timer` · `run` · `presence`

**How to use this file:** each day has a **📘 Concepts** block (read it first) and a **Tasks** checklist (tick as you go: `- [ ]` → `- [x]`). Concepts are short on purpose: enough to know *what* and *why*, so you can look up details while you code.

### Go concepts index (where you'll first meet them)
| Concept | Day |
|---|---|
| `cmd/` + `internal/` layout, modules | 1 |
| Structured logging (`log/slog`), dependency injection by hand | 1 |
| `context.Context` | 2 |
| Connection pools, code generation (`sqlc`) | 2 |
| Middleware, request-scoped values | 3 |
| Goroutines, channels, `select`, hub pattern | 4 |
| `json.RawMessage`, `sync.Mutex` vs channels | 4 |
| `go:embed` | 5 |
| `[]byte` binary protocols, `time.Ticker` | 6 |
| Worker pools, `context.WithTimeout`, `io.LimitReader` | 9 |
| Table-driven tests | 11 |
| Rate limiting (`x/time/rate`) | 12 |
| Transactions | 13 |
| HMAC (`crypto/hmac`) | 17 |
| `time.Time`, `time.Duration`, `time.AfterFunc` | 19 |
| State machines | 22 |
| Graceful shutdown, `pprof`, `recover` | 24 |
| Interfaces for testing, race detector | 26 |
| Prometheus metrics | 27 |
| Multi-stage Docker builds, static binaries | 28 |

---

## Week 1: Foundation and collaborative editor

### Day 1: Scope and scaffolding

#### 📘 Concepts
- **Spec first.** A one-page spec lists features, who can do what (roles), and *non-goals* (things you won't build, such as recording and an SFU). It stops scope creep.
- **Go modules.** `go mod init github.com/you/interview` creates `go.mod` (your module path + dependencies). `go mod tidy` adds missing deps and removes unused ones. `go.sum` holds checksums. Commit both.
- **Project layout.**
  - `cmd/devroom/main.go`: the entry point (`package main`). Each folder under `cmd/` is one binary.
  - `internal/...`: the Go compiler **forbids** importing `internal` packages from outside your module, so your code stays private.
  - Organize **by feature** (`internal/room`, `internal/judge`), not by layer (`models/`, `controllers/`). Each feature package holds its handlers, store and types.
- **Docker vs Compose.** An *image* is a frozen filesystem + start command; a *container* is a running instance of it. **Docker Compose** (`compose.yaml`) describes several services (postgres, redis, later coturn) with their ports, env vars and *volumes* (data that survives container restarts). `docker compose up -d` starts them all.
- **Config from environment variables.** Read settings like `DATABASE_URL` and `JWT_SECRET` from env (the "12-factor" approach), so the same binary runs locally and in prod with different config. Never hardcode secrets.
  ```go
  type Config struct{ Addr, DatabaseURL, JWTSecret string }
  func Load() Config {
      return Config{
          Addr:        getenv("ADDR", ":8080"),
          DatabaseURL: os.Getenv("DATABASE_URL"),
          JWTSecret:   os.Getenv("JWT_SECRET"),
      }
  }
  ```
- **Structured logging with `log/slog`** (standard library). Logs are key-value pairs, often JSON, so you can search by `room_id` later.
  ```go
  logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
  logger.Info("room created", "room_id", id, "user_id", uid)
  ```
- **Dependency injection by hand.** Build the DB pool, logger and config in `main`, then pass them into handler structs (`&room.Handler{DB: pool, Log: logger}`). Avoid global variables; this makes testing easy.
- **Health endpoint.** `/healthz` returns 200 when the app is alive. Docker, load balancers and uptime monitors call it.

#### Tasks
- [x] Write one-page spec (features, roles, non-goals)
- [x] Decide: Yjs relay vs reusing own OT; P2P mesh (no SFU); Docker sandbox
- [x] Repo layout: `cmd/devroom`, `internal/{auth,room,realtime,judge,signal,timer,notes}`, `web/`
- [x] Docker Compose with Postgres + Redis
- [x] Config loading (env), `slog` structured logging
- [x] `/healthz` endpoint

### Day 2: Database

#### 📘 Concepts
- **Migrations.** Versioned SQL files (`0001_init.up.sql` / `0001_init.down.sql`) that change the schema step by step. The tool records which ones have run in a table, so every environment ends up with the same schema. Never edit a migration that has already run; add a new one.
- **Schema modeling.**
  - `participants(room_id, user_id, role)` is a **join table**: a user can be an interviewer in one room and a candidate in another. That's why the role lives here and not on `users`. Use `PRIMARY KEY (room_id, user_id)`.
  - Use **foreign keys** (`REFERENCES rooms(id) ON DELETE CASCADE`) so you can't end up with orphan rows.
  - Use `timestamptz` for times (stored as UTC) and UUIDs for IDs that appear in URLs, so they can't be guessed.
  - Add **indexes** on the columns you filter by, e.g. `submissions(room_id)`.
- **`context.Context`**, the most important Go concept in this project. It carries a **cancellation signal and a deadline** through your call chain. If the HTTP client disconnects, `r.Context()` is cancelled and your DB query stops too. The convention is to make it the first parameter of anything that does I/O: `func (s *Store) GetRoom(ctx context.Context, id uuid.UUID)`.
- **Connection pool (`pgxpool`).** Opening a DB connection is slow, so a pool keeps a few open and lends them out. Create **one** pool in `main` and share it; it's safe for concurrent use.
  ```go
  pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
  ```
- **`sqlc`.** You write plain SQL with annotations and `sqlc generate` produces type-safe Go functions and structs. Compared to an ORM, you see exactly what SQL runs, and type mistakes are caught at compile time.
  ```sql
  -- name: GetRoom :one
  SELECT * FROM rooms WHERE id = $1;
  ```
  This generates `q.GetRoom(ctx, id) (Room, error)`.
- **Parameterized queries (`$1`)** keep data separate from SQL, which prevents SQL injection. `sqlc` always uses them.

#### Tasks
- [x] Migrations set up with `golang-migrate`
- [x] Tables: `users`, `rooms`, `participants(role)`, `problems`, `test_cases`, `submissions`, `notes`, `sessions`
- [x] `sqlc` configured and queries generated
- [x] Seed script

### Day 3: Auth and rooms (GitHub + Google OAuth, then our own JWTs)

> **Decision (changed from the original plan):** no passwords. Users sign in with **GitHub or Google OAuth** (`golang.org/x/oauth2`, `state` + PKCE). After OAuth, DevRoom issues **its own** short-lived JWT access token and a hashed, rotating refresh token. Clerk was considered and rejected (we want to own auth).

#### 📘 Concepts
- **Authentication vs authorization.** *Authentication* asks who you are (OAuth login). *Authorization* asks what you're allowed to do (roles per room in `participants`).
- **OAuth Authorization Code flow.** `/login` makes a random `state` + PKCE verifier (10-min HttpOnly, `SameSite=Lax` cookies, Path `/api/auth`) and redirects to the provider. `/callback` checks `state` == cookie (blocks login CSRF), clears the cookies, swaps the `code` for a provider token server-to-server (`Exchange` + `VerifierOption`), fetches the profile, then finds or creates the user. The provider token is used once and thrown away.
- **Account linking.** `user_identities (provider, provider_user_id)` → user. Find by identity first; else link to an existing user **only by a verified email**; else create user + identity, in one transaction.
- **JWT access token.** `header.payload.signature`, HS256 signed with `JWT_SECRET`; claims `sub` = user id, `exp` = 15 min, `iat`, `iss=devroom`. Verified without a DB lookup. Sent as `Authorization: Bearer <token>`. Never put room roles in it (roles are per room).
- **Refresh token.** 32 random bytes; only its **SHA-256 hash** is stored (`refresh_tokens`). 7-day expiry, HttpOnly cookie `refresh_token` (Path `/api/auth`, `SameSite=Lax`, `Secure` in prod). **Rotation:** every use consumes it atomically (`ConsumeRefreshToken` = one `UPDATE ... RETURNING`) and issues a new one.
- **Middleware** wraps handlers (`func(http.Handler) http.Handler`), verifies the Bearer token, and stores the user id in the request context under an unexported key type.
- **Invite links.** Random token (`crypto/rand`, 32 bytes, base64url); store only its SHA-256 hash; single-use (`ConsumeInvite`), 24 h expiry; the DB `CHECK` forbids `interviewer` invites.

#### Part A: schema and queries ✅
- [x] Migration `000002_auth`: drop `users.password_hash`, add `users.avatar_url`; tables `user_identities`, `refresh_tokens`, `invites`
- [x] Queries: `users.sql` (GetUserByID, **UpsertUserByEmail** — replaced CreateUser/GetUserByEmail, which were deleted: one upsert closes a race where two concurrent first logins both insert the same email), `identity.sql` (GetUserByIdentity, CreateIdentity), `auth.sql` (CreateRefreshToken, ConsumeRefreshToken, RevokeRefreshToken, RevokeAllRefreshTokensForUser), `invites.sql` (CreateInvite, ConsumeInvite)

#### Part B1: OAuth app registration and config ✅
- [x] GitHub OAuth App, callback `http://localhost:8080/api/auth/github/callback`
- [x] Google OAuth client (Testing mode, test users added), redirect `http://localhost:8080/api/auth/google/callback`
- [x] Config: `BASE_URL`, `FRONTEND_URL`, `GITHUB_CLIENT_ID/SECRET`, `GOOGLE_CLIENT_ID/SECRET` (each provider optional)
- [x] `internal/auth/providers.go`: `NewProviders(cfg) map[string]*oauth2.Config`; startup log lists enabled providers

#### Part B2: login and callback
- [x] `internal/auth/handler.go`: `Handler{log, pool, queries, providers, secure}`, `NewHandler(...)`; `GET /api/auth/{provider}/login` and `GET /api/auth/{provider}/callback` (404 for unknown provider; 400 for bad/missing state; 502 when the provider fails; 500 for our errors; log details, return vague messages)
- [x] `internal/auth/profile.go`: provider-independent `Profile{ProviderUserID, Email, Name, AvatarURL}`; GitHub (`/user` + `/user/emails`, primary **and** verified email only, name falls back to login); Google (`https://openidconnect.googleapis.com/v1/userinfo`, requires `email_verified`); emails lower-cased and trimmed; response bodies capped at 1 MB
- [x] `internal/auth/users.go`: `findOrCreateUser` as described above (transaction via `pool.Begin` + `queries.WithTx`, `defer tx.Rollback`)
- [x] Wire: `server.New(logger, pool, authHandler)` registers the two routes; `main.go` builds `auth.NewHandler(logger, pool, providers, cfg.Env == "prod")`
- [x] Temporary: callback returns the user as JSON (replaced in Part C)
- [ ] Verify: Google login ✅ (browser, 2026-12-08: user + avatar created, room made through the UI) · fake `state` → 400 ✅ · `/api/auth/twitter/login` → 404 ✅ · **still to do: GitHub login, and the same verified email linking to one user with 2 identities**

#### Part C: DevRoom session (JWT + refresh) ✅
- [x] `github.com/golang-jwt/jwt/v5`; `internal/auth/tokens.go`: issue/verify access tokens (HS256, 15 min, `sub`, `iat`, `exp`, `iss=devroom`; reject other algorithms)
- [x] Refresh tokens: generate, hash (SHA-256 hex), store with 7-day expiry, set/clear `refresh_token` cookie
- [x] Callback end: create refresh token + cookie, then redirect to `FRONTEND_URL + "/auth/callback"` (no tokens in URLs)
- [x] `POST /api/auth/refresh`: consume cookie token atomically, rotate (new cookie), return `{"access_token", "expires_in"}`; 401 if invalid/expired/reused
- [x] **Beyond the plan:** a *reused* refresh token revokes the whole family (`GetRefreshTokenOwner` + `RevokeAllRefreshTokensForUser`), since reuse means someone has a copy
- [x] `POST /api/auth/logout`: revoke current refresh token, clear cookie, 204
- [x] Middleware `RequireAuth` (Bearer access token → user id in context) + helper `UserIDFromContext(ctx)`
- [x] `GET /api/me` (protected) returns the current user
- [x] Verify with curl: no token → 401; valid token → user; refresh rotates (old cookie no longer works); logout revokes

#### Part D: rooms and invites ✅
- [x] New query `JoinRoom :exec` = `INSERT INTO participants ... ON CONFLICT (room_id, user_id) DO NOTHING`
- [x] `internal/room` package with handlers (all behind `RequireAuth`)
- [x] `POST /api/rooms {title}`: create room + add creator as `interviewer` in one transaction
- [x] `GET /api/rooms`: `ListRoomsForUser`
- [x] `GET /api/rooms/{id}`: only participants (otherwise 404, so room ids can't be probed)
- [x] `POST /api/rooms/{id}/invites {role}`: interviewer only (403 otherwise); role `candidate`/`observer`; 24 h; return `{"url": FRONTEND_URL + "/join/<token>", "expires_at"}`
- [x] `POST /api/invites/{token}/accept`: in one transaction `ConsumeInvite` (by hash) + `JoinRoom`; return `{"room_id", "role"}`; 404 if invalid/used/expired
- [x] Verify: second user (other provider or incognito) accepts an invite and becomes candidate; reusing the link fails

### Day 4: Realtime hub

#### 📘 Concepts
- **WebSocket.** It starts as a normal HTTP request with `Upgrade: websocket`; then the TCP connection stays open and **both sides can send messages anytime**. That's what live editing, signaling and the timer need. Polling (asking every second) is slow and wasteful.
  ```go
  conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
      OriginPatterns: []string{"localhost:5173"},
  })
  ```
- **Goroutines and channels refresher.** `go f()` runs `f` concurrently (goroutines are cheap; thousands are fine). A channel `ch := make(chan T, n)` passes values between goroutines safely; `n` is the buffer size. `select` waits on several channel operations at once and runs whichever is ready first.
- **Hub pattern ("share memory by communicating").** Each room has **one goroutine that owns all the room's state** (its clients). Other goroutines never touch that map. They send requests over channels, so you need no locks and get no data races.
  ```go
  type Hub struct {
      clients    map[*Client]bool
      register   chan *Client
      unregister chan *Client
      broadcast  chan []byte
  }

  func (h *Hub) Run(ctx context.Context) {
      for {
          select {
          case c := <-h.register:
              h.clients[c] = true
          case c := <-h.unregister:
              if h.clients[c] {
                  delete(h.clients, c)
                  close(c.send)
              }
          case msg := <-h.broadcast:
              for c := range h.clients {
                  select {
                  case c.send <- msg: // queued
                  default: // client too slow: drop it
                      delete(h.clients, c)
                      close(c.send)
                  }
              }
          case <-ctx.Done():
              return
          }
      }
  }
  ```
- **Read pump / write pump.** A WebSocket connection must not be written to by two goroutines at once. So each client gets:
  - a **read goroutine**: reads messages and forwards them to the hub;
  - a **write goroutine**: the *only* writer, which drains `c.send`.
- **Backpressure.** If one client's network is slow, its `send` buffer fills up. The `default:` branch above drops that client instead of blocking the whole room.
- **Ping/pong and deadlines.** A TCP connection can die silently (laptop closed). Sending a ping every ~30 s with a read deadline lets you detect dead clients and clean them up.
- **Delayed JSON decoding with `json.RawMessage`.** Decode the envelope first, then decode `Payload` into the right struct based on `Type`.
  ```go
  type Envelope struct {
      Type    string          `json:"type"`
      To      string          `json:"to,omitempty"`
      Payload json.RawMessage `json:"payload"`
  }
  ```
- **When to use a mutex.** The *registry* of rooms (`map[roomID]*Hub`) is accessed by every HTTP request, so protect it with `sync.Mutex` (lock, get or create the hub, unlock). Rule of thumb: use a mutex for a small shared map and channels for coordinating long-running work.
- **Goroutine leaks.** A goroutine blocked forever on a channel never gets freed. Every goroutine needs a way to exit (`ctx.Done()`, a closed channel). Only the **sender** closes a channel.
- **Testing.** `httptest.NewServer(handler)` gives you a real local URL; dial it with several WebSocket clients in a test.

#### Tasks
- [ ] WebSocket endpoint `/ws/rooms/{id}` with auth
- [ ] One hub goroutine per room
- [ ] Read pump / write pump per client
- [ ] Ping/pong + dead connection cleanup
- [ ] Message envelope + routing by type
- [ ] Presence: join / leave broadcast
- [ ] Test with multiple Go clients

### Day 5: Frontend skeleton

#### 📘 Concepts
- **SPA (single-page app).** The browser loads one HTML page and React swaps views without full reloads. **Vite** is the dev server and bundler (fast reloads, builds into `dist/`).
- **React basics you'll need.**
  - Components are functions that return UI.
  - `useState` holds state.
  - `useEffect` runs side effects like opening a WebSocket, and its *cleanup function* closes it when the component unmounts.
  - `useRef` holds a value (like the socket) that shouldn't trigger re-renders.
- **TypeScript types mirror your Go structs.** Define `type Envelope = { type: string; payload: unknown }` so the frontend and backend agree on message shapes.
- **CORS and the dev proxy.** Browsers block requests to a different origin (port `5173` vs `8080`) unless the server allows it. In development, configure Vite's `server.proxy` to forward `/api` and `/ws` to Go, so everything is the same origin and there's no CORS hassle.
- **Reconnect with exponential backoff + jitter.** On disconnect, wait 0.5 s, 1 s, 2 s, 4 s… (capped), plus a little randomness. The randomness stops every client from reconnecting in the same instant after a server restart.
- **`go:embed`.** In production you can bake the built frontend into the Go binary and serve it, so you deploy one file.
  ```go
  //go:embed all:dist
  var dist embed.FS
  ```

#### Tasks
- [ ] Vite + React + TS project
- [ ] Login / signup pages
- [ ] Lobby (create / join room)
- [ ] Room layout: editor · video · side panel
- [ ] WebSocket client with reconnect + backoff

### Day 6: Collaborative editor

#### 📘 Concepts
- **The core problem.** Two people type at the same moment. If you just send the whole document ("last write wins"), someone's edits disappear. You need a way to **merge** concurrent edits.
- **OT vs CRDT.**
  - *OT (Operational Transformation)*: a central server transforms conflicting operations against each other. It's how Google Docs works, and complex to get right.
  - *CRDT (Conflict-free Replicated Data Type)*: a data structure designed so that applying the same set of updates **in any order** gives the same result. No central logic is needed.
- **Yjs** is a CRDT library for the browser. Updates are **binary blobs** that are *commutative* (order doesn't matter) and *idempotent* (applying one twice is harmless). So **the Go server doesn't need to understand them**: it just relays and stores bytes. This is why Go works fine here even though Yjs is JavaScript.
- **Awareness** is *ephemeral* state: cursor position, selection, user name and color. Relay it to others but don't persist it.
- **Binary framing.** Send binary WebSocket messages where the first byte is a tag: `0` = doc update, `1` = awareness. In Go: `tag := msg[0]; data := msg[1:]`.
- **Relay protocol (simple version).**
  1. On join, the server sends the joiner every stored update (or the latest snapshot plus the updates after it).
  2. On a doc update from a client, the server appends it to the room's log and broadcasts it to the others.
- **Compaction.** The log grows forever. Periodically the interviewer's client sends `Y.encodeStateAsUpdate(doc)`, the whole document merged into one update. The server replaces the log with it and saves it to Postgres as `bytea`.
- **Periodic work with `time.Ticker`.**
  ```go
  t := time.NewTicker(10 * time.Second)
  defer t.Stop()
  // inside the hub's select loop:
  case <-t.C:
      h.persistSnapshot(ctx)
  ```
  Putting the ticker inside the hub's `select` means persistence runs in the same goroutine that owns the state, so there's no race.

#### Tasks
- [ ] Monaco + Yjs + `y-monaco` wired up
- [ ] Go relays binary Yjs updates
- [ ] Relay awareness (cursors, selections, names)
- [ ] Keep update log in memory per room
- [ ] Persist snapshot to Postgres (periodic + when room empties)
- [ ] Late joiner receives full state
- [ ] Language selector synced across users

### Day 7: Buffer / milestone

#### 📘 Concepts
- **Testing realtime apps by hand.** Use two different browsers (or one in incognito) so they're two separate users.
- **Chrome DevTools.** Under Network, set throttling to "Offline" to simulate dropping the connection; the WS filter shows each WebSocket frame. This is the fastest way to debug your protocol.
- **Run Go with `-race`** (`go run -race ./cmd/devroom`). The race detector reports any unsafe concurrent access to memory. Run it often from now on.

#### Tasks
- [ ] Two-browser editing test
- [ ] Reconnect test (kill network, come back)
- [ ] Refresh mid-edit, nothing lost
- [ ] **Milestone: two people edit code together live**

---

## Week 2: Code runner and judge

### Day 8: Sandbox basics

#### 📘 Concepts
- **Why a sandbox.** Running user code is remote code execution *by design*. Without isolation, `os.system("rm -rf /")` or stealing your env secrets is one submission away.
- **What a container really is.** It's an ordinary Linux process with:
  - **namespaces**, which give it its own view of process IDs, network, filesystem and hostname;
  - **cgroups**, which limit how much CPU, memory and how many processes it can use.

  It **shares the host kernel**, so it's weaker isolation than a VM. For stronger isolation later, look at gVisor (`runsc`).
- **One image per language.** Each language gets a small Dockerfile (e.g. `python:3.12-slim`, `gcc:14`). Build or pull the images *before* any runs, so a run never waits for a download.
- **Docker Engine SDK for Go.** It talks to the Docker daemon over its socket. The flow:
  1. `cli, _ := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())`
  2. Write the code to a temp dir and **bind-mount** it into the container (or copy it in as a tar).
  3. `ContainerCreate` → `ContainerStart` → `ContainerWait` → `ContainerLogs` → `ContainerRemove`.
- **⚠️ The Docker socket is root access.** Whatever can talk to `/var/run/docker.sock` controls the host. That's why the judge gets its own service later (Day 28).

#### Tasks
- [ ] Docker image per language: Python, C++, Java, Go, JS
- [ ] Run "hello world" in a container from Go via Docker SDK
- [ ] Container auto-removed after run

### Day 9: Execution worker

#### 📘 Concepts
- **Job queue.** The HTTP or WebSocket handler shouldn't run code itself; it would block and couldn't limit load. It pushes a *job* onto a queue and returns a job ID. *Workers* pull jobs and run them. This is the producer/consumer pattern. With Redis: `LPUSH jobs <json>` to enqueue and `BRPOP jobs 0` to wait for one.
- **Worker pool.** A fixed number of goroutines, so at most N programs run at once and your server can't be overloaded.
  ```go
  jobs := make(chan Job, 100)
  for i := 0; i < runtime.NumCPU(); i++ {
      go func() {
          for j := range jobs { // loop ends when jobs is closed
              res := runner.Run(ctx, j)
              publish(res)
          }
      }()
  }
  ```
- **Timeouts with `context.WithTimeout`.**
  ```go
  ctx, cancel := context.WithTimeout(parent, 3*time.Second)
  defer cancel() // always call cancel to free resources
  ```
  When the deadline passes, `ctx.Done()` fires. Then **kill the container** (`ContainerKill`). Cancelling the context alone doesn't stop the process inside it.
- **Compile and run as separate steps**, each with its own limits. A compile error (CE) is a different verdict from a runtime error (RE).
- **Output caps.** A program that prints forever would fill your memory. Wrap the reader: `io.LimitReader(r, 64<<10)` reads at most 64 KB. Docker merges stdout and stderr into one stream; split them with `stdcopy.StdCopy`.
- **Exit codes → verdicts.** Exit code `0` = OK. Exit code `137` = killed by SIGKILL: if `ContainerInspect` shows `State.OOMKilled` it's MLE, otherwise it was your timeout (TLE). Any other non-zero code = RE.
- **Getting results back.** The worker publishes the result to Redis pub/sub on `room:<id>`. The room's hub is subscribed and broadcasts it to the room. This also works once you run several server instances.

#### Tasks
- [ ] Redis job queue
- [ ] Worker pool sized to CPU count
- [ ] Separate compile and run steps
- [ ] Timeouts via `context`
- [ ] Capture stdout / stderr with size cap
- [ ] Verdict mapping: OK, CE, RE, TLE, MLE

### Day 10: Sandbox hardening

#### 📘 Concepts
**Defense in depth:** each setting blocks one kind of attack, and together they make escape hard. These are set on `container.HostConfig` in the SDK.
```go
pids := int64(64)
hc := &container.HostConfig{
    NetworkMode:    "none",
    ReadonlyRootfs: true,
    Tmpfs:          map[string]string{"/tmp": "rw,exec,size=64m"},
    CapDrop:        []string{"ALL"},
    SecurityOpt:    []string{"no-new-privileges"},
    Resources: container.Resources{
        Memory:     256 << 20, // 256 MB
        MemorySwap: 256 << 20, // equal to Memory, so no swap
        NanoCPUs:   1e9,       // 1 CPU
        PidsLimit:  &pids,
    },
}
```
| Setting | Blocks |
|---|---|
| `NetworkMode: "none"` | Downloading malware, attacking your DB or Redis, mining crypto to a pool |
| `ReadonlyRootfs` | Modifying system files inside the container |
| `Tmpfs /tmp` | Gives a small writable, in-memory scratch space. `exec` is needed so compiled binaries can run (Docker's default is `noexec`). |
| `User: "nobody"` (on `container.Config`) | Running as root inside the container |
| `PidsLimit` | **Fork bomb** (a process that endlessly copies itself) |
| `Memory` + `MemorySwap` | Memory hogs (they get OOM-killed, which you report as MLE) |
| `NanoCPUs` | One submission starving the others of CPU |
| `CapDrop: ALL` | Removes special kernel permissions (Linux "capabilities") root normally has |
| `no-new-privileges` | Gaining privileges through setuid binaries |
| Default **seccomp** profile | Blocks dangerous system calls; Docker enables it unless you turn it off, so don't |

- **Attack your own sandbox.** Write each attack as a test submission. If any one succeeds, fix it before moving on.

#### Tasks
- [ ] `--network none`
- [ ] Read-only root filesystem + tmpfs `/tmp`
- [ ] Non-root user in container
- [ ] `pids-limit`, memory cap, CPU cap
- [ ] `no-new-privileges`, drop all capabilities, default seccomp
- [ ] Attack test: fork bomb
- [ ] Attack test: infinite loop
- [ ] Attack test: 1 GB output
- [ ] Attack test: memory hog
- [ ] Attack test: network access attempt

### Day 11: Judge

#### 📘 Concepts
- **How a judge works.** For each test case: feed `input` on stdin, capture stdout, compare it with `expected_output`. Overall verdict = the first non-OK result (CE > RE/TLE/MLE > WA > OK).
- **Output normalization.** Trim trailing spaces on each line and trailing newlines before comparing, so `"5\n"` matches `"5"`.
- **Hidden vs sample tests.** Sample tests (shown to the candidate) can return the full input and output. Hidden tests return only pass/fail, and **their inputs never leave the server.**
- **Run all tests in one container** to avoid paying container startup (~0.5 s) per test. A small runner script inside the container loops over the test files and applies the time limit to each one.
- **Table-driven tests**, the idiomatic Go way to test many cases.
  ```go
  func TestVerdict(t *testing.T) {
      cases := []struct {
          name     string
          exitCode int
          oom      bool
          want     Verdict
      }{
          {"ok", 0, false, OK},
          {"oom", 137, true, MLE},
          {"crash", 1, false, RE},
      }
      for _, tc := range cases {
          t.Run(tc.name, func(t *testing.T) {
              if got := toVerdict(tc.exitCode, tc.oom); got != tc.want {
                  t.Fatalf("got %v want %v", got, tc.want)
              }
          })
      }
  }
  ```

#### Tasks
- [ ] Sample (visible) vs hidden test cases
- [ ] Run all tests in one container
- [ ] Output comparison (trailing whitespace normalized)
- [ ] Per-test results (verdict, time, memory)
- [ ] Submissions saved to DB

### Day 12: Judge in the room

#### 📘 Concepts
- **Async UX.** Clicking Run sends a `run` message, the server replies `{status: "queued", job_id}`, and later the result arrives through the hub. The UI shows a spinner until a result with the matching `job_id` comes back.
- **Broadcast results** so the interviewer sees the candidate's output live. That's the point of a shared room.
- **Rate limiting with a token bucket.** The bucket holds N tokens and refills at a fixed rate; each run spends one, and an empty bucket means "slow down".
  ```go
  lim := rate.NewLimiter(rate.Every(3*time.Second), 2) // burst of 2, then one every 3 s
  if !lim.Allow() { /* reply: too many runs */ }
  ```
  Keep one limiter per room, stored in the hub.

#### Tasks
- [ ] **Run** button with custom stdin
- [ ] **Submit** button against tests
- [ ] Results broadcast to everyone in the room
- [ ] Per-room rate limit
- [ ] Output panel UI

### Day 13: Problem bank

#### 📘 Concepts
- **CRUD** you already know. New here: **validation** (reject an empty title, or a time limit over 10 s) before touching the DB, returning `400` with a clear message.
- **Transactions.** A problem and its test cases must be saved together: either all succeed or none do.
  ```go
  tx, err := pool.Begin(ctx)
  if err != nil { return err }
  defer tx.Rollback(ctx) // no-op if already committed
  q := db.New(tx)
  // insert problem, then test cases...
  return tx.Commit(ctx)
  ```
- **Markdown and XSS.** Problem statements are rendered as HTML. Sanitize that HTML (e.g. `DOMPurify` on the frontend) so a `<script>` in a statement can't run in someone's browser.

#### Tasks
- [ ] Interviewer CRUD for problems + test cases
- [ ] Pick problem for a room
- [ ] Problem statement panel (markdown)
- [ ] Seed 5–10 problems

### Day 14: Buffer / milestone

#### 📘 Concepts
- **Load testing.** A small Go program that fires 20 submissions concurrently (goroutines + `sync.WaitGroup`) and measures how long each takes. Watch CPU and memory with `docker stats`. Expect queueing: the worker pool is doing its job.
  ```go
  var wg sync.WaitGroup
  for i := 0; i < 20; i++ {
      wg.Add(1)
      go func() { defer wg.Done(); submit() }()
  }
  wg.Wait()
  ```

#### Tasks
- [ ] Load test: ~20 concurrent submissions
- [ ] Fix bottlenecks
- [ ] **Milestone: safe code execution and judging inside the room**

---

## Week 3: Video, timer and notes

### Day 15: WebRTC basics

#### 📘 Concepts
- **WebRTC** sends audio and video **directly between browsers**. Your Go server **never touches the media**; it only helps the two browsers find each other. That's *signaling*.
- **The pieces.**
  - `getUserMedia({video: true, audio: true})` returns a `MediaStream` from the camera and mic. It only works on `https://` or `localhost`.
  - `RTCPeerConnection` is the connection object in each browser.
  - **SDP offer/answer** is text describing "here are the codecs and media I can send". The caller creates an *offer*, the other side replies with an *answer*.
  - **ICE candidates** are the possible network addresses to reach a browser (local IP, public IP, relay). They're discovered gradually and sent one by one ("trickle ICE").
  - **STUN** is a server that tells a browser its public IP (`stun:stun.l.google.com:19302` is fine for development).
  - **TURN** is a relay server, used when no direct path works (Day 17).
- **Signaling in Go.** Messages of type `signal` carry a `to` field. The hub forwards them **only to that peer**, not to the whole room. That's all the Go code here does.

#### Tasks
- [ ] `getUserMedia` + local preview
- [ ] Camera / mic device picker
- [ ] Go signaling: route offer / answer / ICE to target peer via hub

### Day 16: 1:1 call

#### 📘 Concepts
- **Glare.** Both peers send an offer at the same time and both get confused. **Perfect negotiation** fixes this: one peer is "polite" (say, the one who joined second). On a collision, the polite peer drops its own offer and accepts the other one. Follow MDN's "Perfect negotiation" example closely; it's a small, well-known code pattern.
- **`onnegotiationneeded`** fires whenever you add or remove tracks. Create and send an offer from there.
- **Mute vs stop.** `track.enabled = false` mutes instantly and the camera light stays on. `track.stop()` releases the device. Use `enabled` for the mute buttons.
- **`connectionState`** goes `connecting` → `connected` → `disconnected`/`failed`. Show it in the UI; `failed` is what triggers an ICE restart (Day 17).

#### Tasks
- [ ] Peer connection established between two browsers
- [ ] Perfect negotiation pattern (handles glare)
- [ ] Mute / camera toggles
- [ ] Connection state indicator

### Day 17: NAT traversal

#### 📘 Concepts
- **NAT.** Most devices sit behind a router that shares one public IP. STUN lets a browser learn that IP and is often enough, but strict NATs (corporate networks, some mobile carriers) block direct connections. **About 10–20 % of calls need a TURN relay.** Without one, those calls simply never connect.
- **coturn** is the standard open-source TURN server. It listens on port `3478` and relays media over a range of UDP ports, which must be open in the firewall.
- **Short-lived credentials (the "TURN REST API" convention).** Don't hardcode a TURN password in the frontend. Go generates credentials that expire, signed with a secret shared with coturn (`use-auth-secret` + `static-auth-secret` in `turnserver.conf`).
  ```go
  func turnCreds(secret, userID string, ttl time.Duration) (user, pass string) {
      user = fmt.Sprintf("%d:%s", time.Now().Add(ttl).Unix(), userID)
      mac := hmac.New(sha1.New, []byte(secret))
      mac.Write([]byte(user))
      return user, base64.StdEncoding.EncodeToString(mac.Sum(nil))
  }
  ```
  **HMAC** = a hash keyed with a secret. Only someone who knows the secret can produce a valid one, and coturn checks it the same way.
- **ICE restart.** When the connection fails (e.g. Wi-Fi switched to mobile data), call `pc.restartIce()`. It gathers new candidates and renegotiates without tearing down the call.
- **Verify TURN works:** set `iceTransportPolicy: "relay"` temporarily. If the call still connects, TURN is working.

#### Tasks
- [ ] coturn added to Docker Compose
- [ ] Go endpoint issuing short-lived TURN credentials (HMAC)
- [ ] ICE restart on connection drop
- [ ] Test across different networks (e.g. mobile hotspot)

### Day 18: Extras

#### 📘 Concepts
- **Screen share.** `getDisplayMedia()` returns a screen track. `sender.replaceTrack(screenTrack)` swaps it in place of the camera **without renegotiating**, so it's instant.
- **Mesh scaling.** With P2P, every pair of people needs its own connection: n(n−1)/2 connections. That's 1 for 2 people and 3 for 3 people, which is fine. Beyond ~4 people you'd need an SFU, a server that forwards streams (e.g. built with Pion in Go). That's out of scope for v1.

#### Tasks
- [ ] Screen share (`replaceTrack`)
- [ ] Observer as third participant (mesh)

### Day 19: Timer

#### 📘 Concepts
- **Why the server owns the timer.** Clients' clocks differ, a page refresh would reset a client-side timer, and a candidate could tamper with it. The server is the single source of truth.
- **Store timestamps, not a ticking counter.** Store `started_at`, `duration`, `paused_total`, `status` (and `paused_at` while paused). Then:
  `remaining = duration − (now − started_at − paused_total)`.
  Every client computes this itself every frame, so the server **only broadcasts when something changes** (start, pause, +5 min), not every second.
- **Go time types.** `time.Time` is a moment; `time.Duration` is a length (`5 * time.Minute`); `t2.Sub(t1)` gives a `Duration`; `time.Since(t)` = `time.Now().Sub(t)`.
- **Clock offset (simple NTP).** The client records `t0`, asks the server for the time, gets back `ts`, and records `t1` on arrival.
  `offset = ts − (t0 + t1) / 2`
  After that, the client uses `Date.now() + offset` as "server now".
- **Time-up event.** `time.AfterFunc(remaining, func() { hub.send(timeUp) })`. Call `.Stop()` and create a new one whenever the timer is paused or extended. Send the event *to the hub's channel*; don't touch hub state from the callback, because it runs in a different goroutine.
- **Authorization per message type.** In the hub, a `timer` message from someone who isn't the interviewer is rejected. Never trust the client to hide buttons.

#### Tasks
- [ ] Server-authoritative state: `started_at`, `duration`, `paused_total`, `status`
- [ ] Interviewer controls: start / pause / reset / +5 min
- [ ] Broadcast timer state on change and on join
- [ ] Client clock offset correction
- [ ] 5-minute warning
- [ ] Time-up event (optional: lock editor)

### Day 20: Interviewer notes

#### 📘 Concepts
- **Private data stays out of shared channels.** Notes go over **REST endpoints with a role check**, never through the room WebSocket broadcast. One mistake there and the candidate sees your feedback. This is the *principle of least privilege*: each user only receives what they need.
- **Debounced autosave.** Don't save on every keystroke. Wait until typing pauses for ~1 s, then save once. On the frontend: reset a `setTimeout` on each change.
- **Upsert.** One query for "insert if new, update if it exists":
  ```sql
  INSERT INTO notes (session_id, author_id, body) VALUES ($1, $2, $3)
  ON CONFLICT (session_id, author_id) DO UPDATE SET body = EXCLUDED.body, updated_at = now();
  ```
- **Optimistic concurrency.** If the interviewer has two tabs open, the older tab could overwrite newer notes. Add a `version` column and use `UPDATE ... WHERE version = $old`. If 0 rows change, someone else saved first, so tell the user.
- **Rubric storage.** Use fixed columns for scores you'll query or average, or `JSONB` if the rubric may change shape. Fixed columns are simpler to start with.

#### Tasks
- [ ] Notes panel visible to interviewer only
- [ ] Server-side authorization; notes never go through room broadcast
- [ ] Markdown editor
- [ ] Debounced autosave
- [ ] Notes timestamped against the timer
- [ ] Rubric scores: problem solving, code quality, communication

### Day 21: Buffer / milestone

#### 📘 Concepts
- **Dogfooding.** Run a real 45-minute mock interview. Write down every bug and annoyance, then sort them into *must fix* / *nice to have*. This list drives Week 4.

#### Tasks
- [ ] Full mock interview dry run with a friend
- [ ] Bug list captured and triaged
- [ ] **Milestone: every feature works end to end**

---

## Week 4: Session lifecycle, hardening, deploy

### Day 22: Session end and report

#### 📘 Concepts
- **State machine.** A session moves `scheduled → live → ended`, and only valid transitions are allowed (you can't go `ended → live`). Put this in one function that every code path uses.
  ```go
  var allowed = map[Status][]Status{
      Scheduled: {Live},
      Live:      {Ended},
  }
  func canTransition(from, to Status) bool { return slices.Contains(allowed[from], to) }
  ```
- **Snapshot at the end.** Save the final code, submissions, notes and rubric in **one transaction**, so the report is never half-written.
- **DTOs per role.** Build separate response structs for the interviewer and the candidate (`InterviewerReport`, `CandidateReport`) instead of one struct with "hidden" fields. It's much harder to leak data by accident.

#### Tasks
- [ ] "End interview" action (interviewer only)
- [ ] Save final code snapshot, submissions, notes, rubric
- [ ] Report page for interviewer
- [ ] Candidate view hides private data

### Day 23: Dashboard

#### 📘 Concepts
- **Pagination.**
  - *Offset* (`LIMIT 20 OFFSET 40`) is simple but slows down on big tables.
  - *Keyset* (`WHERE created_at < $last LIMIT 20`) stays fast at any size.

  Either is fine at this scale; keyset is a good habit.
- **Time zones.** Store everything in UTC (`timestamptz`), send it as ISO-8601 (`time.RFC3339`), and convert to local time only in the browser.
- **Join window.** Allow joining from `scheduled_at − 10 min` onward; check this on the server.

#### Tasks
- [ ] Past sessions list
- [ ] Scheduled interviews (`scheduled_at`)
- [ ] Join window enforcement

### Day 24: Reliability

#### 📘 Concepts
- **Graceful shutdown.** When the app is told to stop (SIGTERM on deploy), finish in-flight requests, save room state, then exit.
  ```go
  ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
  defer stop()
  go srv.ListenAndServe()
  <-ctx.Done() // wait for the signal

  shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
  defer cancel()
  srv.Shutdown(shutdownCtx)
  ```
  ⚠️ `Shutdown` does **not** close WebSocket connections (they've left normal HTTP handling). Cancel your hubs' context yourself so they persist their snapshots and close their clients.
- **Idle room cleanup.** When the last client leaves, start a timer (e.g. 5 min). If nobody rejoins, persist and stop the hub goroutine, and remove it from the registry.
- **`pprof`.** `import _ "net/http/pprof"` adds `/debug/pprof/` (bind it only to localhost). `/debug/pprof/goroutine?debug=1` lists every goroutine. If the count keeps growing after users leave, you have a leak.
- **`recover` in goroutines.** A panic in any goroutine crashes the **whole server**. Wrap risky goroutines:
  ```go
  defer func() {
      if r := recover(); r != nil { logger.Error("hub panic", "err", r) }
  }()
  ```

#### Tasks
- [ ] All channels reconnect cleanly
- [ ] Rooms survive server restart
- [ ] Graceful shutdown
- [ ] Idle room cleanup
- [ ] Goroutine leak check with `pprof`

### Day 25: Security pass

#### 📘 Concepts
- **Check permissions on every message, not just at connect time.** Make a table `messageType → allowed roles` in the hub and check every incoming message against it.
- **Origin check (CSWSH).** Browsers send cookies with WebSocket requests from *any* site, so an evil page could open a socket to your server as the logged-in user (Cross-Site WebSocket Hijacking). Only accept your own origin; `websocket.AcceptOptions.OriginPatterns` does this.
- **Size limits.** `conn.SetReadLimit(1 << 20)` (1 MB) for WebSocket messages and `http.MaxBytesReader` for request bodies. Without them, one huge message can exhaust memory.
- **CORS.** Allow only your frontend's origin, never `*` combined with credentials.
- **Rate limits on login** slow down password guessing (per IP + per email).
- **Secrets.** Keep them in env vars or a `.env` file that's in `.gitignore`. If a secret was ever committed, change it.
- **Quick OWASP Top 10 skim.** It's the industry checklist of the most common web vulnerabilities; you'll recognize most items now.

#### Tasks
- [ ] Permission check on every WebSocket message type
- [ ] Candidate cannot control timer or read notes (tested)
- [ ] WebSocket Origin check
- [ ] Message / payload size limits
- [ ] CORS config
- [ ] Rate limits on auth + run endpoints
- [ ] Secrets out of the repo

### Day 26: Tests

#### 📘 Concepts
- **Testing pyramid.** Many fast unit tests, fewer integration tests (real DB), a handful of end-to-end tests (real browsers).
- **Interfaces for testability.** Accept interfaces where you depend on slow or external things, so tests can pass a fake:
  ```go
  type Runner interface {
      Run(ctx context.Context, j Job) (Result, error)
  }
  // prod: DockerRunner; tests: fakeRunner that returns canned results
  ```
  Go idiom: *define the interface where it's used* (in the hub/judge package), not next to the implementation.
- **`testcontainers-go`** starts a real Postgres in Docker for a test and throws it away afterwards. This tests your actual SQL, not a mock.
- **Race detector.** `go test -race ./...`. Treat any reported race as a bug, even if tests pass.
- **Playwright** drives real browsers. Open two pages (interviewer and candidate), type in one, and assert the text appears in the other.

#### Tasks
- [ ] Unit tests: hub
- [ ] Unit tests: judge verdicts
- [ ] Unit tests: timer math
- [ ] Integration tests with `testcontainers-go`
- [ ] Playwright two-user smoke test

### Day 27: Observability

#### 📘 Concepts
- **Logs vs metrics vs traces.**
  - *Logs* are events (what happened).
  - *Metrics* are numbers over time (how much, how fast).
  - *Traces* follow one request across services; skip them for now.
- **Prometheus** *pulls* (scrapes) your `/metrics` endpoint every few seconds. Metric types:
  - **Counter**: only goes up (`submissions_total`).
  - **Gauge**: up and down (`rooms_active`, `ws_connections`).
  - **Histogram**: a distribution of values (`run_duration_seconds`), from which you get p50/p95.
  ```go
  var roomsActive = promauto.NewGauge(prometheus.GaugeOpts{
      Name: "rooms_active", Help: "Number of active rooms",
  })
  // roomsActive.Inc() when a hub starts, roomsActive.Dec() when it stops
  mux.Handle("/metrics", promhttp.Handler())
  ```

#### Tasks
- [ ] Prometheus metrics endpoint
- [ ] Metric: active rooms
- [ ] Metric: open WebSocket connections
- [ ] Metric: judge queue depth
- [ ] Metric: run latency

### Day 28: Deploy

#### 📘 Concepts
- **Static Go binary + multi-stage Docker build.** Stage 1 uses the Go image to compile with `CGO_ENABLED=0 go build -o /app ./cmd/devroom`. Stage 2 copies only that binary into a tiny image (`gcr.io/distroless/static` or `alpine`). The result is about 20 MB instead of about 1 GB.
- **Reverse proxy (Caddy).** Caddy sits in front of Go, gets free HTTPS certificates from Let's Encrypt automatically, and forwards requests, including WebSocket upgrades, to Go. The whole `Caddyfile` can be two lines:
  ```
  interview.example.com {
      reverse_proxy app:8080
  }
  ```
  HTTPS isn't optional: without it browsers won't give you the camera.
- **coturn in production** needs your server's **public IP** set in its config (`external-ip`), with ports `3478` and the relay UDP range open in the firewall.
- **Isolate the judge.** Run the worker as a separate service that has access to the Docker socket. The public-facing API service should not have it, so a bug in the API can't take over the host. Better still, put it on a separate VM later.
- **Backups.** A nightly `pg_dump`, copied off the server. Do one test restore so you know it works.

#### Tasks
- [ ] VPS provisioned
- [ ] Docker Compose in production
- [ ] Caddy with automatic HTTPS
- [ ] coturn on public IP with UDP port range open
- [ ] Judge worker as separate service (Docker socket isolated)
- [ ] Backups for Postgres

### Day 29: Polish

#### 📘 Concepts
- **A good README** has: what the project is, an architecture diagram, how to run it locally (`docker compose up`), and the key design decisions with your reasons (Yjs relay, P2P mesh, Docker sandbox). This is what recruiters and interviewers read.
- **Error states matter.** Every network call can fail. Show a clear message and a retry button rather than a blank screen.

#### Tasks
- [ ] Loading and empty states
- [ ] Error toasts
- [ ] README with architecture diagram
- [ ] Demo video

### Day 30: Launch

#### 📘 Concepts
- **Write up what you learned**: the hardest bug, a trade-off you made, what you'd do differently. That makes great interview material for *your own* interviews.

#### Tasks
- [ ] Real mock interview on production
- [ ] Fix remaining bugs
- [ ] Launch / write-up

---

## If behind schedule, cut in this order
1. Observer role and screen share
2. Dashboard and scheduling
3. Metrics
4. Extra languages (keep Python + C++)

**Never cut:** sandbox hardening (Day 10) and permission checks (Day 25).

**Riskiest days:** 6 (Yjs relay sync), 10 (sandbox security), 17 (TURN on real networks).

## Go references worth bookmarking
- *Tour of Go* concurrency section (goroutines, channels, `select`): go.dev/tour
- *Effective Go*: go.dev/doc/effective_go
- `context` package docs + blog post "Go Concurrency Patterns: Context"
- MDN: "WebRTC API" and "Perfect negotiation"
- Yjs docs: docs.yjs.dev