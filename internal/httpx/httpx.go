// Package httpx holds the small HTTP helpers every handler package needs.
// They live here rather than in internal/server because server imports the
// handler packages, so they cannot import it back.
package httpx

import (
	"encoding/json"
	"net/http"
)

// WriteJSON sends v as the response body with the given status.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Unauthorized is the single 401 for the whole API, so every one of them
// carries the WWW-Authenticate challenge.
func Unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="devroom"`)
	http.Error(w, "unauthenticated", http.StatusUnauthorized)
}

// NotFound is also used where the real answer is "forbidden", to keep ids
// unprobeable: see the rooms handlers.
func NotFound(w http.ResponseWriter) {
	http.Error(w, "not found", http.StatusNotFound)
}
