package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Every 401 in the API must carry the challenge header. This lives here
// because having two copies of this helper is what let them drift apart.
func TestUnauthorizedCarriesChallenge(t *testing.T) {
	w := httptest.NewRecorder()
	Unauthorized(w)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
	if got := w.Header().Get("WWW-Authenticate"); got != `Bearer realm="devroom"` {
		t.Errorf("WWW-Authenticate = %q", got)
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	WriteJSON(w, http.StatusCreated, map[string]string{"hello": "world"})

	if w.Code != http.StatusCreated {
		t.Errorf("status = %d, want 201", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	if body := w.Body.String(); body != "{\"hello\":\"world\"}\n" {
		t.Errorf("body = %q", body)
	}
}
