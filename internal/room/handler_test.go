package room

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Avikshit28/DevRoom/internal/auth"
)

func testHandler() *Handler {
	return &Handler{
		log:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		frontendURL: "http://localhost:5173",
	}
}

// withUser builds a request carrying an authenticated user, the way
// RequireAuth would have left it.
func withUser(method, target string, body string, userID uuid.UUID) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	return r.WithContext(auth.ContextWithUserID(r.Context(), userID))
}

// Every handler sits behind RequireAuth, but each must still refuse a request
// that somehow arrives without a user rather than acting on uuid.Nil.
func TestHandlersRejectMissingUser(t *testing.T) {
	h := testHandler()
	cases := []struct {
		name    string
		handler http.HandlerFunc
		req     *http.Request
	}{
		{"create", h.Create, httptest.NewRequest(http.MethodPost, "/api/rooms", strings.NewReader(`{"title":"x"}`))},
		{"list", h.List, httptest.NewRequest(http.MethodGet, "/api/rooms", nil)},
		{"get", h.Get, httptest.NewRequest(http.MethodGet, "/api/rooms/"+uuid.NewString(), nil)},
		{"accept invite", h.AcceptInvite, httptest.NewRequest(http.MethodPost, "/api/invites/abc/accept", nil)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler(w, tc.req)
			if w.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want 401", w.Code)
			}
		})
	}
}

// A blank or oversized title is bad input, caught before the database.
func TestCreateValidatesTitle(t *testing.T) {
	h := testHandler()
	cases := []struct {
		name string
		body string
	}{
		{"empty body", ""},
		{"not json", "{"},
		{"missing title", `{"language":"go"}`},
		{"blank title", `{"title":"   "}`},
		{"title too long", `{"title":"` + strings.Repeat("a", 200) + `"}`},
		{"unknown language", `{"title":"ok","language":"malbolge"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.Create(w, withUser(http.MethodPost, "/api/rooms", tc.body, uuid.New()))
			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
		})
	}
}

// Room ids come from the URL, so a malformed one must not reach the database.
func TestGetRejectsBadRoomID(t *testing.T) {
	h := testHandler()
	r := withUser(http.MethodGet, "/api/rooms/not-a-uuid", "", uuid.New())
	r.SetPathValue("id", "not-a-uuid")

	w := httptest.NewRecorder()
	h.Get(w, r)

	// 404, not 400: an unparseable id is indistinguishable from one that does
	// not exist, and saying which would help someone probe for rooms.
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", w.Code)
	}
}

// Only candidate and observer can be invited; the database CHECK forbids
// interviewer, but the handler should say so clearly first.
func TestCreateInviteValidatesRole(t *testing.T) {
	h := testHandler()
	for _, role := range []string{"interviewer", "admin", "", "CANDIDATE "} {
		t.Run("role="+role, func(t *testing.T) {
			r := withUser(http.MethodPost, "/api/rooms/x/invites", `{"role":"`+role+`"}`, uuid.New())
			r.SetPathValue("id", uuid.NewString())

			w := httptest.NewRecorder()
			h.CreateInvite(w, r)

			if w.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", w.Code)
			}
		})
	}
}

// The room package used to have its own 401 helper that omitted the
// WWW-Authenticate header the auth package sets. Both now go through httpx.
func TestRoomUnauthorizedCarriesChallenge(t *testing.T) {
	w := httptest.NewRecorder()
	testHandler().List(w, httptest.NewRequest(http.MethodGet, "/api/rooms", nil))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if got := w.Header().Get("WWW-Authenticate"); got == "" {
		t.Error("401 from the room package is missing WWW-Authenticate")
	}
}
