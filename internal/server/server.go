package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
	"github.com/Avikshit28/DevRoom/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)
type Server struct {
	log     *slog.Logger
	pool    *pgxpool.Pool
	queries *db.Queries
}
func New(log *slog.Logger, pool *pgxpool.Pool) *Server {
	return &Server{
		log:     log,
		pool:    pool,
		queries: db.New(pool),
	}
}
func writeJSON(w http.ResponseWriter, status int, v any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request){
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) handleReady(w http.ResponseWriter, r *http.Request){
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err!= nil{
		s.log.Error("database ping failed", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}
func (s *Server) Routes() http.Handler{
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	return s.logRequests(mux)
}
