package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

const defaultHTTPAddr = ":8080"

type Config struct {
	HTTPAddr           string
	DatabaseURL        string
	CookieSecure       bool
	CORSAllowedOrigins []string
}

func Load() (Config, error) {

	httpAddr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if httpAddr == "" {
		httpAddr = defaultHTTPAddr
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	cookieSecure := false
	if value := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); value != "" {
		parsed, err := strconv.ParseBool(value)
		if err != nil {
			return Config{}, errors.New("COOKIE_SECURE must be a boolean")
		}
		cookieSecure = parsed
	}
	corsAllowedOrigins, err := parseCORSAllowedOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if err != nil {
		return Config{}, err
	}
	return Config{
		HTTPAddr:           httpAddr,
		DatabaseURL:        databaseURL,
		CookieSecure:       cookieSecure,
		CORSAllowedOrigins: corsAllowedOrigins,
	}, nil
}

func parseCORSAllowedOrigins(value string) ([]string, error) {
	parts := strings.Split(value, ",")
	origins := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))

	for _, part := range parts {
		origin := strings.TrimSpace(part)
		if origin == "" {
			continue
		}
		if origin == "*" {
			return nil, errors.New("CORS_ALLOWED_ORIGINS cannot contain * when credentials are enabled")
		}
		if _, ok := seen[origin]; ok {
			continue
		}

		seen[origin] = struct{}{}
		origins = append(origins, origin)
	}

	return origins, nil
}
