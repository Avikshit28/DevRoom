package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestAccessTokenRoundTrip(t *testing.T) {
	h := testHandler()
	want := uuid.New()

	token, expires, err := h.issueAccessToken(want)
	if err != nil {
		t.Fatalf("issueAccessToken: %v", err)
	}

	got, err := h.parseAccessToken(token)
	if err != nil {
		t.Fatalf("parseAccessToken: %v", err)
	}
	if got != want {
		t.Errorf("subject = %v, want %v", got, want)
	}

	if d := time.Until(expires); d > accessTokenTTL || d < accessTokenTTL-time.Minute {
		t.Errorf("expiry %v is not ~%v away", expires, accessTokenTTL)
	}
}

// The classic JWT vulnerability: a token that names a weaker algorithm, or
// none at all, must be refused rather than verified on its own terms.
func TestParseAccessTokenRejectsOtherAlgorithms(t *testing.T) {
	h := testHandler()
	claims := jwt.RegisteredClaims{
		Subject:   uuid.New().String(),
		Issuer:    tokenIssuer,
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenTTL)),
	}

	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).
		SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("sign with alg=none: %v", err)
	}
	if _, err := h.parseAccessToken(none); err == nil {
		t.Error("accepted a token signed with alg=none")
	}

	hs512, err := jwt.NewWithClaims(jwt.SigningMethodHS512, claims).SignedString(h.jwtSecret)
	if err != nil {
		t.Fatalf("sign with HS512: %v", err)
	}
	if _, err := h.parseAccessToken(hs512); err == nil {
		t.Error("accepted an HS512 token")
	}
}

func TestParseAccessTokenRejectsBadTokens(t *testing.T) {
	h := testHandler()
	userID := uuid.New()
	valid, _, err := h.issueAccessToken(userID)
	if err != nil {
		t.Fatalf("issueAccessToken: %v", err)
	}

	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    tokenIssuer,
		IssuedAt:  jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
	}).SignedString(h.jwtSecret)
	if err != nil {
		t.Fatalf("sign expired: %v", err)
	}

	noExpiry, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject: userID.String(),
		Issuer:  tokenIssuer,
	}).SignedString(h.jwtSecret)
	if err != nil {
		t.Fatalf("sign without expiry: %v", err)
	}

	wrongIssuer, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    "somebody-else",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(h.jwtSecret)
	if err != nil {
		t.Fatalf("sign wrong issuer: %v", err)
	}

	notAUUID, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "not-a-uuid",
		Issuer:    tokenIssuer,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(h.jwtSecret)
	if err != nil {
		t.Fatalf("sign bad subject: %v", err)
	}

	otherSecret := &Handler{jwtSecret: []byte("a-completely-different-secret-value")}
	foreign, _, err := otherSecret.issueAccessToken(userID)
	if err != nil {
		t.Fatalf("issue with other secret: %v", err)
	}

	cases := []struct {
		name  string
		token string
	}{
		{"empty", ""},
		{"garbage", "not.a.token"},
		{"expired", expired},
		{"no expiry claim", noExpiry},
		{"wrong issuer", wrongIssuer},
		{"subject not a uuid", notAUUID},
		{"signed with another secret", foreign},
		{"tampered payload", tamper(valid)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := h.parseAccessToken(tc.token); err == nil {
				t.Errorf("accepted %s", tc.name)
			}
		})
	}
}

// tamper flips a character in the token's payload segment, leaving the
// signature in place, so the signature no longer matches.
func tamper(token string) string {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return token
	}
	payload := []byte(parts[1])
	if payload[0] == 'e' {
		payload[0] = 'f'
	} else {
		payload[0] = 'e'
	}
	parts[1] = string(payload)
	return strings.Join(parts, ".")
}
