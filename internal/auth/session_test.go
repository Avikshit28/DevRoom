package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestBearerToken(t *testing.T) {
	cases := []struct {
		header    string
		wantToken string
		wantOK    bool
	}{
		{"Bearer abc123", "abc123", true},
		{"bearer abc123", "abc123", true}, // scheme is case-insensitive
		{"BEARER abc123", "abc123", true},
		{"Bearer  abc123 ", "abc123", true},
		{"", "", false},
		{"abc123", "", false}, // no scheme
		{"Basic abc123", "", false},
		{"Bearer ", "", false},
		{"Bearer", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.header, func(t *testing.T) {
			token, ok := bearerToken(tc.header)
			if ok != tc.wantOK || token != tc.wantToken {
				t.Errorf("bearerToken(%q) = (%q, %v), want (%q, %v)",
					tc.header, token, ok, tc.wantToken, tc.wantOK)
			}
		})
	}
}

func TestRequireAuth(t *testing.T) {
	h := testHandler()
	userID := uuid.New()
	valid, _, err := h.issueAccessToken(userID)
	if err != nil {
		t.Fatalf("issueAccessToken: %v", err)
	}

	// The protected handler records what RequireAuth put in the context.
	var seen uuid.UUID
	var reached bool
	protected := h.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		seen, _ = UserIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	t.Run("valid token reaches the handler", func(t *testing.T) {
		reached = false
		r := httptest.NewRequest(http.MethodGet, "/api/me", nil)
		r.Header.Set("Authorization", "Bearer "+valid)
		w := httptest.NewRecorder()

		protected.ServeHTTP(w, r)

		if w.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", w.Code)
		}
		if !reached {
			t.Fatal("handler was not reached")
		}
		if seen != userID {
			t.Errorf("context user id = %v, want %v", seen, userID)
		}
	})

	rejected := []struct {
		name   string
		header string
	}{
		{"no header", ""},
		{"not bearer", "Basic " + valid},
		{"garbage token", "Bearer not.a.token"},
		{"empty token", "Bearer "},
	}

	for _, tc := range rejected {
		t.Run(tc.name+" is 401", func(t *testing.T) {
			reached = false
			r := httptest.NewRequest(http.MethodGet, "/api/me", nil)
			if tc.header != "" {
				r.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()

			protected.ServeHTTP(w, r)

			if w.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", w.Code)
			}
			if reached {
				t.Error("handler was reached despite a bad token")
			}
			if got := w.Header().Get("WWW-Authenticate"); got == "" {
				t.Error("401 is missing a WWW-Authenticate header")
			}
		})
	}
}

// Me behind RequireAuth cannot be reached without a token, and on its own it
// refuses a request whose context carries no user id.
func TestMeWithoutContextUserID(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	w := httptest.NewRecorder()

	testHandler().Me(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

// No refresh cookie means no session to refresh: 401 before any DB call.
func TestRefreshWithoutCookie(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/auth/refresh", nil)
	w := httptest.NewRecorder()

	testHandler().Refresh(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

// Logout without a cookie still clears and returns 204: it is idempotent and
// must not touch the database.
func TestLogoutWithoutCookie(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	w := httptest.NewRecorder()

	testHandler().Logout(w, r)

	if w.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204", w.Code)
	}
	var cleared bool
	for _, c := range w.Result().Cookies() {
		if c.Name == refreshCookie && c.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Errorf("%s was not cleared", refreshCookie)
	}
}
