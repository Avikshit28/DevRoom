package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Avikshit28/DevRoom/internal/httpx"
	"github.com/Avikshit28/DevRoom/internal/token"
)

// userIDKey is an unexported type so no other package can collide with our
// context key, even by using the same string.
type userIDKey struct{}

// UserIDFromContext returns the authenticated user id stored by RequireAuth.
func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey{}).(uuid.UUID)
	return id, ok
}

// ContextWithUserID puts an authenticated user id in a context. RequireAuth
// does this for real requests; it is exported so other packages' tests can
// build an authenticated request without minting a token.
func ContextWithUserID(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

// RequireAuth rejects anything without a valid Bearer access token and puts
// the user id in the request context for the wrapped handler.
func (h *Handler) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		raw, ok := bearerToken(header)
		if !ok {
			httpx.Unauthorized(w)
			return
		}

		userID, err := h.parseAccessToken(raw)
		if err != nil {
			// Expected for expired tokens, so this is not an error-level event.
			h.log.Debug("rejected access token", "err", err)
			httpx.Unauthorized(w)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// bearerToken pulls the token out of an "Authorization: Bearer <token>"
// header. The scheme is case-insensitive per RFC 7235.
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

// Refresh exchanges the refresh cookie for a new access token, rotating the
// refresh token itself. Every refresh token is single-use.
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(refreshCookie)
	if err != nil {
		httpx.Unauthorized(w)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	hash := token.Hash(cookie.Value)

	// ConsumeRefreshToken revokes and returns the owner in one statement, so
	// two simultaneous requests cannot both succeed with the same token.
	userID, err := h.queries.ConsumeRefreshToken(ctx, hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.handleUnusableRefreshToken(ctx, hash)
			h.clearRefreshCookie(w)
			httpx.Unauthorized(w)
			return
		}
		h.log.Error("consume refresh token failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Rotation: the old token is spent, so issue a fresh one.
	if err := h.issueRefreshToken(ctx, w, userID); err != nil {
		h.log.Error("rotate refresh token failed", "user_id", userID, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	access, expires, err := h.issueAccessToken(userID)
	if err != nil {
		h.log.Error("issue access token failed", "user_id", userID, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"access_token": access,
		"expires_in":   int(time.Until(expires).Seconds()),
	})
}

// handleUnusableRefreshToken decides whether an unusable token was merely
// expired or is evidence of theft. A token that still exists but could not be
// consumed was already used (or revoked), and since every token is single-use,
// a second presentation means someone else has a copy: revoke the whole family
// so both the thief and the victim have to log in again.
func (h *Handler) handleUnusableRefreshToken(ctx context.Context, hash string) {
	userID, err := h.queries.GetRefreshTokenOwner(ctx, hash)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			h.log.Error("look up refresh token owner failed", "err", err)
		}
		return // unknown token: nothing to revoke
	}

	h.log.Warn("refresh token reuse detected, revoking all sessions", "user_id", userID)
	if err := h.queries.RevokeAllRefreshTokensForUser(ctx, userID); err != nil {
		h.log.Error("revoke all refresh tokens failed", "user_id", userID, "err", err)
	}
}

// Logout revokes the current refresh token and clears the cookie. It is
// deliberately idempotent: logging out twice is not an error.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(refreshCookie); err == nil {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		if err := h.queries.RevokeRefreshToken(ctx, token.Hash(cookie.Value)); err != nil {
			h.log.Error("revoke refresh token failed", "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}

	h.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the authenticated user. It must sit behind RequireAuth.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		httpx.Unauthorized(w)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	user, err := h.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// The token is valid but the account is gone (deleted mid-session).
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		h.log.Error("get user by id failed", "user_id", userID, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"user": user})
}
