package config

import (
	"strings"
	"testing"
)

func TestLoadRequiresLongJWTSecret(t *testing.T) {
	const validURL = "postgres://localhost:5432/devroom"

	cases := []struct {
		name      string
		secret    string
		wantError string
	}{
		{"empty", "", "JWT_SECRET"},
		{"too short", strings.Repeat("a", 31), "JWT_SECRET"},
		{"long enough", strings.Repeat("a", 32), ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", validURL)
			t.Setenv("JWT_SECRET", tc.secret)

			_, err := Load()

			switch {
			case tc.wantError == "" && err != nil:
				t.Errorf("Load() = %v, want no error", err)
			case tc.wantError != "" && err == nil:
				t.Errorf("Load() succeeded, want an error mentioning %q", tc.wantError)
			case tc.wantError != "" && !strings.Contains(err.Error(), tc.wantError):
				t.Errorf("Load() = %v, want it to mention %q", err, tc.wantError)
			}
		})
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))

	if _, err := Load(); err == nil {
		t.Error("Load() succeeded without DATABASE_URL")
	}
}

// Unset optional variables fall back to their development defaults; this is
// what makes BASE_URL match the registered OAuth callback URLs locally.
func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/devroom")
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.BaseURL != "http://localhost:8080" {
		t.Errorf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.FrontendURL != "http://localhost:5173" {
		t.Errorf("FrontendURL = %q", cfg.FrontendURL)
	}
	if cfg.Env != "dev" {
		t.Errorf("Env = %q", cfg.Env)
	}
}
