package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
)
type Server struct{
	log *slog.Logger
}
func New(log *slog.Logger) *Server{
	return &Server{log: log}
}
func writeJSON(w http.ResponseWriter, status int, v any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request){
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (s *Server) Routes() http.Handler{
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	return s.logRequests(mux)
}
