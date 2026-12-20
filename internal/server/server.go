package server

import (
	"context"
	"github.com/Avikshit28/DevRoom/internal/auth"
	"github.com/Avikshit28/DevRoom/internal/db"
	"github.com/Avikshit28/DevRoom/internal/httpx"
	"github.com/Avikshit28/DevRoom/internal/room"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"time"
)

type Server struct {
	log     *slog.Logger
	pool    *pgxpool.Pool
	queries *db.Queries
	auth    *auth.Handler
	room    *room.Handler
}

func New(log *slog.Logger, pool *pgxpool.Pool, authHandler *auth.Handler, roomHandler *room.Handler) *Server {
	return &Server{
		log:     log,
		pool:    pool,
		queries: db.New(pool),
		auth:    authHandler,
		room:    roomHandler,
	}
}
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		s.log.Error("database ping failed", "error", err)
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unavailable"})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("GET /api/auth/{provider}/login", s.auth.Login)
	mux.HandleFunc("GET /api/auth/{provider}/callback", s.auth.Callback)
	mux.HandleFunc("POST /api/auth/refresh", s.auth.Refresh)
	mux.HandleFunc("POST /api/auth/logout", s.auth.Logout)

	// Protected routes: RequireAuth wraps the handler, so the mux only ever
	// reaches Me with a verified user id in the request context.
	mux.Handle("GET /api/me", s.auth.RequireAuth(http.HandlerFunc(s.auth.Me)))

	// Rooms and invites. protected keeps the RequireAuth wrapping in one place.
	protected := func(h http.HandlerFunc) http.Handler { return s.auth.RequireAuth(h) }
	mux.Handle("POST /api/rooms", protected(s.room.Create))
	mux.Handle("GET /api/rooms", protected(s.room.List))
	mux.Handle("GET /api/rooms/{id}", protected(s.room.Get))
	mux.Handle("POST /api/rooms/{id}/invites", protected(s.room.CreateInvite))
	mux.Handle("POST /api/invites/{token}/accept", protected(s.room.AcceptInvite))

	return s.logRequests(mux)
}
