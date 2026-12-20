package auth

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"github.com/Avikshit28/DevRoom/internal/config"
	"github.com/Avikshit28/DevRoom/internal/db"
	"github.com/Avikshit28/DevRoom/internal/token"
)

const (
	stateCookie    = "oauth_state"
	verifierCookie = "oauth_verifier"
)

type Handler struct {
	log         *slog.Logger
	pool        *pgxpool.Pool
	queries     *db.Queries
	providers   map[string]*oauth2.Config
	jwtSecret   []byte
	frontendURL string
	secure      bool
}

// NewHandler now takes the whole Config (like NewProviders does) rather than a
// lengthening list of parameters: Part C needs the JWT secret and the frontend
// URL as well as the cookie Secure flag.
func NewHandler(log *slog.Logger, pool *pgxpool.Pool, providers map[string]*oauth2.Config, cfg config.Config) *Handler {
	return &Handler{
		log:         log,
		pool:        pool,
		queries:     db.New(pool),
		providers:   providers,
		jwtSecret:   []byte(cfg.JWTSecret),
		frontendURL: cfg.FrontendURL,
		secure:      cfg.Env == "prod",
	}
}

func (h *Handler) setTempCookie(w http.ResponseWriter, name, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/api/auth",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearTempCookie(w http.ResponseWriter, name string) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/api/auth",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	cfg, ok := h.providers[provider]
	if !ok {
		http.NotFound(w, r)
		return
	}
	state, err := token.Random(32)
	if err != nil {
		h.log.Error("generate oauth state", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	verifier := oauth2.GenerateVerifier()

	h.setTempCookie(w, stateCookie, state)
	h.setTempCookie(w, verifierCookie, verifier)

	authURL := cfg.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	cfg, ok := h.providers[provider]
	if !ok {
		http.NotFound(w, r)
		return
	}
	q := r.URL.Query()

	// Read the one-shot cookies, then expire them before anything can fail:
	// Set-Cookie has to be written before the response body, so clearing
	// after an http.Error would be too late.
	stateC, stateErr := r.Cookie(stateCookie)
	verifierC, verifierErr := r.Cookie(verifierCookie)
	h.clearTempCookie(w, stateCookie)
	h.clearTempCookie(w, verifierCookie)

	// The user clicked "cancel" (or the provider reported a problem).
	if q.Get("error") != "" {
		http.Error(w, "login was cancelled", http.StatusBadRequest)
		return
	}
	// Check State against the cookie.
	if stateErr != nil || q.Get("state") == "" || q.Get("state") != stateC.Value {
		http.Error(w, "invalid login state, please try again", http.StatusBadRequest)
		return
	}
	if verifierErr != nil {
		http.Error(w, "login session expired, please try again", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	//Swap the code for the provider's access token (back channel)
	token, err := cfg.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(verifierC.Value))
	if err != nil {
		h.log.Error("oauth code exchange failed", "provider", provider, "err", err)
		http.Error(w, "could not complete login", http.StatusBadGateway)
		return
	}

	//Ask the provider who is this
	profile, err := fetchProfile(ctx, provider, cfg.Client(ctx, token))
	if err != nil {
		h.log.Error("fetch oauth profile failed", "provider", provider, "err", err)
		http.Error(w, "could not read your profile", http.StatusBadGateway)
		return
	}

	//Find, link or create the DevRoom user
	user, err := h.findOrCreateUser(ctx, provider, profile)
	if err != nil {
		h.log.Error("find or create user failed", "provider", provider, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	// Start the DevRoom session: only the refresh token goes in a cookie. The
	// access token is fetched by the frontend from /api/auth/refresh, so no
	// token is ever put in a URL, where it would leak via history and Referer.
	if err := h.issueRefreshToken(ctx, w, user.ID); err != nil {
		h.log.Error("issue refresh token failed", "user_id", user.ID, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	h.log.Info("user logged in", "user_id", user.ID, "provider", provider)
	http.Redirect(w, r, h.frontendURL+"/auth/callback", http.StatusFound)
}
