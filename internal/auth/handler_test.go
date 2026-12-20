package auth

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

const testSecret = "test-secret-at-least-32-characters-long"

func testHandler() *Handler {
	return &Handler{
		log:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		providers:   map[string]*oauth2.Config{"github": {}},
		jwtSecret:   []byte(testSecret),
		frontendURL: "http://localhost:5173",
	}
}

// clearedCookies reports which one-shot cookies the response expires.
func clearedCookies(resp *http.Response) map[string]bool {
	cleared := map[string]bool{}
	for _, c := range resp.Cookies() {
		if c.MaxAge < 0 {
			cleared[c.Name] = true
		}
	}
	return cleared
}

// A failed callback must spend the one-shot state/verifier cookies, or they
// stay replayable in the browser for their full 10-minute lifetime.
func TestCallbackClearsCookiesOnFailure(t *testing.T) {
	cases := []struct {
		name  string
		query string
	}{
		{"state mismatch", "?code=x&state=bogus"},
		{"provider error", "?error=access_denied"},
		{"missing state", "?code=x"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/api/auth/github/callback"+tc.query, nil)
			r.SetPathValue("provider", "github")
			r.AddCookie(&http.Cookie{Name: stateCookie, Value: "real-state"})
			r.AddCookie(&http.Cookie{Name: verifierCookie, Value: "real-verifier"})

			w := httptest.NewRecorder()
			testHandler().Callback(w, r)
			resp := w.Result()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", resp.StatusCode)
			}
			cleared := clearedCookies(resp)
			if !cleared[stateCookie] {
				t.Errorf("%s not cleared", stateCookie)
			}
			if !cleared[verifierCookie] {
				t.Errorf("%s not cleared", verifierCookie)
			}
		})
	}
}

// An unknown provider is a 404 and must not touch cookies at all.
func TestCallbackUnknownProvider(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/auth/twitter/callback", nil)
	r.SetPathValue("provider", "twitter")
	w := httptest.NewRecorder()

	testHandler().Callback(w, r)

	if w.Result().StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Result().StatusCode)
	}
	if n := len(w.Result().Cookies()); n != 0 {
		t.Errorf("set %d cookies, want 0", n)
	}
}
