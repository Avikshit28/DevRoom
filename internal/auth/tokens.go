package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/Avikshit28/DevRoom/internal/db"
	"github.com/Avikshit28/DevRoom/internal/token"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
	tokenIssuer     = "devroom"
	refreshCookie   = "refresh_token"
)

// issueAccessToken returns a signed HS256 token for the user and its expiry.
// Roles are deliberately absent: they are per room, so they live in the
// participants table and are checked on each request, not baked into a token
// that stays valid for 15 minutes.
func (h *Handler) issueAccessToken(userID uuid.UUID) (string, time.Time, error) {
	now := time.Now()
	expires := now.Add(accessTokenTTL)

	claims := jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    tokenIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expires),
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(h.jwtSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, expires, nil
}

// parseAccessToken verifies a token and returns the user id it names.
// WithValidMethods pins the algorithm to HS256: without it, a token could
// name a different alg and the library would verify it that way.
func (h *Handler) parseAccessToken(raw string) (uuid.UUID, error) {
	var claims jwt.RegisteredClaims

	_, err := jwt.ParseWithClaims(raw, &claims,
		func(*jwt.Token) (any, error) { return h.jwtSecret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parse access token: %w", err)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, fmt.Errorf("access token subject %q is not a uuid: %w", claims.Subject, err)
	}
	return userID, nil
}

func (h *Handler) setRefreshCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/api/auth",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    "",
		Path:     "/api/auth",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// issueRefreshToken mints a refresh token, stores only its hash, and sets the
// cookie. The raw value exists in the response and nowhere else.
func (h *Handler) issueRefreshToken(ctx context.Context, w http.ResponseWriter, userID uuid.UUID) error {
	raw, hash, err := token.New()
	if err != nil {
		return fmt.Errorf("generate refresh token: %w", err)
	}
	expires := time.Now().Add(refreshTokenTTL)

	err = h.queries.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: hash,
		ExpiresAt: expires,
	})
	if err != nil {
		return fmt.Errorf("store refresh token: %w", err)
	}

	h.setRefreshCookie(w, raw, expires)
	return nil
}
