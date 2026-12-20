package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Profile is the provider-independent view of a signed in person
type Profile struct {
	ProviderUserID string
	Email          string
	Name           string
	AvatarUrl      string
}

func fetchProfile(ctx context.Context, provider string, client *http.Client) (Profile, error) {
	switch provider {
	case "github":
		return fetchGitHubProfile(ctx, client)
	case "google":
		return fetchGoogleProfile(ctx, client)
	default:
		return Profile{}, fmt.Errorf("unknown provider %q", provider)
	}
}

func getJSON(ctx context.Context, client *http.Client, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("new request %s: %w", url, err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: unexpected status %d", url, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(dst)
}

func fetchGitHubProfile(ctx context.Context, client *http.Client) (Profile, error) {
	var u struct {
		ID        int64  `json:"id"`
		Login     string `json:"login"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := getJSON(ctx, client, "https://api.github.com/user", &u); err != nil {
		return Profile{}, fmt.Errorf("github user: %w", err)
	}

	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := getJSON(ctx, client, "https://api.github.com/user/emails", &emails); err != nil {
		return Profile{}, fmt.Errorf("github emails: %w", err)
	}

	p := Profile{
		ProviderUserID: strconv.FormatInt(u.ID, 10),
		Name:           u.Name,
		AvatarUrl:      u.AvatarURL,
	}
	if p.Name == "" {
		p.Name = u.Login // many people never set a display name
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			p.Email = strings.ToLower(strings.TrimSpace(e.Email))
			break
		}
	}
	if p.Email == "" {
		return Profile{}, errors.New("github account has no verified primary email")
	}
	return p, nil
}

func fetchGoogleProfile(ctx context.Context, client *http.Client) (Profile, error) {
	var u struct {
		Sub           string `json:"sub"`
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}
	if err := getJSON(ctx, client, "https://openidconnect.googleapis.com/v1/userinfo", &u); err != nil {
		return Profile{}, fmt.Errorf("google userinfo: %w", err)
	}
	if u.Email == "" || !u.EmailVerified {
		return Profile{}, errors.New("google account has no verified email")
	}

	name := u.Name
	if name == "" {
		name = u.Email
	}
	return Profile{
		ProviderUserID: u.Sub,
		Email:          strings.ToLower(strings.TrimSpace(u.Email)),
		Name:           name,
		AvatarUrl:      u.Picture,
	}, nil
}
