package config_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/AustinGallegos/Parimutuel/backend/config"
)

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()

	keys := []string{
		"DB_USER",
		"DB_PASSWORD",
		"DB_HOST",
		"DB_PORT",
		"DB_NAME",
		"DB_SSLMODE",
		"DB_SSLROOTCERT",
		"CORS_ALLOWED_ORIGINS",
		"CORS_ALLOWED_HEADERS",
		"BASE_URL",
		"SECURE_COOKIES",
		"DOMAIN",
		"GIN_MODE",
		"TWITCH_CLIENT_ID",
		"TWITCH_CLIENT_SECRET",
		"TWITCH_REDIRECT_URI",
		"TWITCH_REWARD_CHANNEL_LOGIN",
		"SPOTIFY_CLIENT_ID",
		"SPOTIFY_CLIENT_SECRET",
		"AUTH_REDIRECT_URL",
		"GRACEFUL_SHUTDOWN_TIMEOUT",
	}

	for _, key := range keys {
		t.Setenv(key, "")
	}

	// Required by current config loader.
	t.Setenv("TWITCH_CLIENT_ID", "cid")
	t.Setenv("TWITCH_CLIENT_SECRET", "csecret")
	t.Setenv("TWITCH_REDIRECT_URI", "http://localhost:8080/auth/twitch/callback")
	t.Setenv("TWITCH_REWARD_CHANNEL_LOGIN", "auzzywaffles")

	for k, v := range env {
		t.Setenv(k, v)
	}
}

func assertConfig(t *testing.T, got, want *config.Config) {
	t.Helper()

	if got.DBUser != want.DBUser || got.DBPassword != want.DBPassword || got.DBHost != want.DBHost ||
		got.DBPort != want.DBPort || got.DBName != want.DBName || got.DBSSLMode != want.DBSSLMode ||
		got.DBSSLRootCert != want.DBSSLRootCert {
		t.Fatalf("unexpected db config: %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(got.CORSAllowedOrigins, want.CORSAllowedOrigins) {
		t.Fatalf("origins = %v, want %v", got.CORSAllowedOrigins, want.CORSAllowedOrigins)
	}
	if !reflect.DeepEqual(got.CORSAllowedHeaders, want.CORSAllowedHeaders) {
		t.Fatalf("headers = %v, want %v", got.CORSAllowedHeaders, want.CORSAllowedHeaders)
	}
	if got.BaseURL != want.BaseURL {
		t.Fatalf("base url = %s, want %s", got.BaseURL, want.BaseURL)
	}
	if got.SecureCookies != want.SecureCookies {
		t.Fatalf("secure cookies = %v, want %v", got.SecureCookies, want.SecureCookies)
	}
	if got.Domain != want.Domain {
		t.Fatalf("domain = %q, want %q", got.Domain, want.Domain)
	}
	if got.GinMode != want.GinMode {
		t.Fatalf("gin mode = %s, want %s", got.GinMode, want.GinMode)
	}
	if got.SpotifyClientID != want.SpotifyClientID {
		t.Fatalf("spotify client id = %q, want %q", got.SpotifyClientID, want.SpotifyClientID)
	}
	if got.SpotifyClientSecret != want.SpotifyClientSecret {
		t.Fatalf("spotify client secret = %q, want %q", got.SpotifyClientSecret, want.SpotifyClientSecret)
	}
	wantTimeout := want.ShutdownTimeout
	if wantTimeout == 0 {
		wantTimeout = 25 * time.Second
	}
	if got.ShutdownTimeout != wantTimeout {
		t.Fatalf("shutdown timeout = %v, want %v", got.ShutdownTimeout, wantTimeout)
	}
}

func TestLoad(t *testing.T) {
	defaults := &config.Config{
		DBUser:             "user",
		DBPassword:         "pass",
		DBHost:             "localhost",
		DBPort:             "5432",
		DBName:             "db",
		DBSSLMode:          "require",
		DBSSLRootCert:      "",
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
		BaseURL:            "http://localhost:8080",
		SecureCookies:      false,
		Domain:             "",
		GinMode:            "",
	}

	cases := []struct {
		name        string
		env         map[string]string
		want        *config.Config
		wantErr     bool
		errContains []string
	}{
		{
			name: "defaults",
			env: map[string]string{
				"DB_USER":     "user",
				"DB_PASSWORD": "pass",
				"DB_HOST":     "localhost",
				"DB_PORT":     "5432",
				"DB_NAME":     "db",
			},
			want: defaults,
		},
		{
			name: "custom origins",
			env: map[string]string{
				"DB_USER":              "user",
				"DB_PASSWORD":          "pass",
				"DB_HOST":              "localhost",
				"DB_PORT":              "5432",
				"DB_NAME":              "db",
				"CORS_ALLOWED_ORIGINS": "http://a.com, *, http://b.com,",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://a.com", "http://b.com"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SecureCookies:      false,
				Domain:             "",
				GinMode:            "",
			},
		},
		{
			name: "custom headers",
			env: map[string]string{
				"DB_USER":              "user",
				"DB_PASSWORD":          "pass",
				"DB_HOST":              "localhost",
				"DB_PORT":              "5432",
				"DB_NAME":              "db",
				"CORS_ALLOWED_HEADERS": "Authorization, X-Requested-With, *,",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Authorization", "X-Requested-With"},
				BaseURL:            "http://localhost:8080",
				SecureCookies:      false,
				Domain:             "",
				GinMode:            "",
			},
		},
		{
			name: "custom ssl",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"DB_SSLMODE":     "verify-full",
				"DB_SSLROOTCERT": "/certs/ca.crt",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "verify-full",
				DBSSLRootCert:      "/certs/ca.crt",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SecureCookies:      false,
				Domain:             "",
				GinMode:            "",
			},
		},
		{
			name: "auto secure cookies from https base",
			env: map[string]string{
				"DB_USER":     "user",
				"DB_PASSWORD": "pass",
				"DB_HOST":     "localhost",
				"DB_PORT":     "5432",
				"DB_NAME":     "db",
				"BASE_URL":    "https://app.example.com",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "https://app.example.com",
				SecureCookies:      true,
				Domain:             "",
				GinMode:            "",
			},
		},
		{
			name: "secure cookies explicitly disabled",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"BASE_URL":       "https://app.example.com",
				"SECURE_COOKIES": "false",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "https://app.example.com",
				SecureCookies:      false,
				Domain:             "",
				GinMode:            "",
			},
		},
		{
			name: "secure cookies explicitly enabled",
			env: map[string]string{
				"DB_USER":        "user",
				"DB_PASSWORD":    "pass",
				"DB_HOST":        "localhost",
				"DB_PORT":        "5432",
				"DB_NAME":        "db",
				"SECURE_COOKIES": "true",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SecureCookies:      true,
				Domain:             "",
				GinMode:            "",
			},
		},
		{
			name: "custom graceful shutdown timeout",
			env: map[string]string{
				"DB_USER":                   "user",
				"DB_PASSWORD":               "pass",
				"DB_HOST":                   "localhost",
				"DB_PORT":                   "5432",
				"DB_NAME":                   "db",
				"GRACEFUL_SHUTDOWN_TIMEOUT": "40s",
			},
			want: &config.Config{
				DBUser:             "user",
				DBPassword:         "pass",
				DBHost:             "localhost",
				DBPort:             "5432",
				DBName:             "db",
				DBSSLMode:          "require",
				DBSSLRootCert:      "",
				CORSAllowedOrigins: []string{"http://localhost:5173"},
				CORSAllowedHeaders: []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:            "http://localhost:8080",
				SecureCookies:      false,
				Domain:             "",
				GinMode:            "",
				ShutdownTimeout:    40 * time.Second,
			},
		},
		{
			name: "spotify credentials",
			env: map[string]string{
				"DB_USER":               "user",
				"DB_PASSWORD":           "pass",
				"DB_HOST":               "localhost",
				"DB_PORT":               "5432",
				"DB_NAME":               "db",
				"SPOTIFY_CLIENT_ID":     "spotify-id",
				"SPOTIFY_CLIENT_SECRET": "spotify-secret",
			},
			want: &config.Config{
				DBUser:              "user",
				DBPassword:          "pass",
				DBHost:              "localhost",
				DBPort:              "5432",
				DBName:              "db",
				DBSSLMode:           "require",
				DBSSLRootCert:       "",
				CORSAllowedOrigins:  []string{"http://localhost:5173"},
				CORSAllowedHeaders:  []string{"Content-Type", "X-CSRF-Token"},
				BaseURL:             "http://localhost:8080",
				SecureCookies:       false,
				Domain:              "",
				GinMode:             "",
				SpotifyClientID:     "spotify-id",
				SpotifyClientSecret: "spotify-secret",
			},
		},
		{
			name: "missing env",
			env: map[string]string{
				"DB_USER":     "",
				"DB_PASSWORD": "",
				"DB_HOST":     "",
				"DB_PORT":     "",
				"DB_NAME":     "",
			},
			wantErr:     true,
			errContains: []string{"DB_USER", "DB_PASSWORD", "DB_HOST", "DB_PORT", "DB_NAME"},
		},
		{
			name: "missing reward channel login",
			env: map[string]string{
				"DB_USER":                     "user",
				"DB_PASSWORD":                 "pass",
				"DB_HOST":                     "localhost",
				"DB_PORT":                     "5432",
				"DB_NAME":                     "db",
				"TWITCH_REWARD_CHANNEL_LOGIN": "",
			},
			wantErr:     true,
			errContains: []string{"TWITCH_REWARD_CHANNEL_LOGIN"},
		},
		{
			name: "invalid graceful shutdown timeout",
			env: map[string]string{
				"DB_USER":                   "user",
				"DB_PASSWORD":               "pass",
				"DB_HOST":                   "localhost",
				"DB_PORT":                   "5432",
				"DB_NAME":                   "db",
				"GRACEFUL_SHUTDOWN_TIMEOUT": "abc",
			},
			wantErr:     true,
			errContains: []string{"GRACEFUL_SHUTDOWN_TIMEOUT"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setEnv(t, tc.env)

			cfg, err := config.Load()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				for _, substr := range tc.errContains {
					if !strings.Contains(err.Error(), substr) {
						t.Fatalf("error %v missing substring %s", err, substr)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("Load returned error: %v", err)
			}

			assertConfig(t, cfg, tc.want)
		})
	}
}
