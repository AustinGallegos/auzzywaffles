package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUser                   string
	DBPassword               string
	DBHost                   string
	DBPort                   string
	DBName                   string
	DBSSLMode                string
	DBSSLRootCert            string
	CORSAllowedOrigins       []string
	CORSAllowedHeaders       []string
	BaseURL                  string
	SecureCookies            bool
	Domain                   string
	GinMode                  string
	TwitchClientID           string
	TwitchClientSecret       string
	TwitchRedirectURI        string
	TwitchRewardChannelLogin string
	SpotifyClientID          string
	SpotifyClientSecret      string
	AuthRedirectURL          string
	ShutdownTimeout          time.Duration
}

func Load() (*Config, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("failed to call runtime.Caller")
	}
	backendRoot := filepath.Join(filepath.Dir(file), "..") // construct path to backend/
	envPath := filepath.Join(backendRoot, ".env")

	_ = godotenv.Load(envPath)

	sslMode := os.Getenv("DB_SSLMODE")
	if sslMode == "" {
		sslMode = "require"
	}

	cfg := &Config{
		DBUser:                   os.Getenv("DB_USER"),
		DBPassword:               os.Getenv("DB_PASSWORD"),
		DBHost:                   os.Getenv("DB_HOST"),
		DBPort:                   os.Getenv("DB_PORT"),
		DBName:                   os.Getenv("DB_NAME"),
		DBSSLMode:                sslMode,
		DBSSLRootCert:            os.Getenv("DB_SSLROOTCERT"),
		BaseURL:                  os.Getenv("BASE_URL"),
		GinMode:                  os.Getenv("GIN_MODE"),
		TwitchClientID:           strings.TrimSpace(os.Getenv("TWITCH_CLIENT_ID")),
		TwitchClientSecret:       strings.TrimSpace(os.Getenv("TWITCH_CLIENT_SECRET")),
		TwitchRedirectURI:        strings.TrimSpace(os.Getenv("TWITCH_REDIRECT_URI")),
		TwitchRewardChannelLogin: strings.TrimSpace(os.Getenv("TWITCH_REWARD_CHANNEL_LOGIN")),
		SpotifyClientID:          strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_ID")),
		SpotifyClientSecret:      strings.TrimSpace(os.Getenv("SPOTIFY_CLIENT_SECRET")),
		AuthRedirectURL:          strings.TrimSpace(os.Getenv("AUTH_REDIRECT_URL")),
		ShutdownTimeout:          25 * time.Second,
	}

	shutdownTimeoutEnv := strings.TrimSpace(os.Getenv("GRACEFUL_SHUTDOWN_TIMEOUT"))
	if shutdownTimeoutEnv != "" {
		d, err := time.ParseDuration(shutdownTimeoutEnv)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("invalid GRACEFUL_SHUTDOWN_TIMEOUT: %q", shutdownTimeoutEnv)
		}
		cfg.ShutdownTimeout = d
	}

	missing := []string{}
	if cfg.DBUser == "" {
		missing = append(missing, "DB_USER")
	}
	if cfg.DBPassword == "" {
		missing = append(missing, "DB_PASSWORD")
	}
	if cfg.DBHost == "" {
		missing = append(missing, "DB_HOST")
	}
	if cfg.DBPort == "" {
		missing = append(missing, "DB_PORT")
	}
	if cfg.DBName == "" {
		missing = append(missing, "DB_NAME")
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	allowedOriginsEnv := os.Getenv("CORS_ALLOWED_ORIGINS")
	if allowedOriginsEnv != "" {
		for _, origin := range strings.Split(allowedOriginsEnv, ",") {
			origin = strings.TrimSpace(origin)
			if origin != "" && origin != "*" {
				cfg.CORSAllowedOrigins = append(cfg.CORSAllowedOrigins, origin)
			}
		}
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		cfg.CORSAllowedOrigins = []string{"http://localhost:5173"}
	}

	allowedHeadersEnv := os.Getenv("CORS_ALLOWED_HEADERS")
	if allowedHeadersEnv != "" {
		for _, header := range strings.Split(allowedHeadersEnv, ",") {
			header = strings.TrimSpace(header)
			if header != "" && header != "*" {
				cfg.CORSAllowedHeaders = append(cfg.CORSAllowedHeaders, header)
			}
		}
	}
	if len(cfg.CORSAllowedHeaders) == 0 {
		cfg.CORSAllowedHeaders = []string{"Content-Type", "X-CSRF-Token"}
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "http://localhost:8080"
	}

	secureCookiesEnv := strings.ToLower(strings.TrimSpace(os.Getenv("SECURE_COOKIES")))
	switch secureCookiesEnv {
	case "1", "true", "t", "yes", "y", "on":
		cfg.SecureCookies = true
	case "0", "false", "f", "no", "n", "off":
		cfg.SecureCookies = false
	default:
		if strings.HasPrefix(strings.ToLower(cfg.BaseURL), "https://") {
			cfg.SecureCookies = true
		}
	}

	cfg.Domain = os.Getenv("DOMAIN")

	if cfg.TwitchClientID == "" {
		missing = append(missing, "TWITCH_CLIENT_ID")
	}
	if cfg.TwitchClientSecret == "" {
		missing = append(missing, "TWITCH_CLIENT_SECRET")
	}
	if cfg.TwitchRedirectURI == "" {
		missing = append(missing, "TWITCH_REDIRECT_URI")
	}
	if cfg.TwitchRewardChannelLogin == "" {
		missing = append(missing, "TWITCH_REWARD_CHANNEL_LOGIN")
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	if cfg.AuthRedirectURL == "" {
		cfg.AuthRedirectURL = cfg.CORSAllowedOrigins[0]
	}

	return cfg, nil
}
