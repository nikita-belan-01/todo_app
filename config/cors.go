package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/nikita-belan-01/todo_app/pkg/default_env"
)

var (
	ErrWildcardOrigin = errors.New("wildcard origin is not allowed, list origins explicitly")
	ErrInvalidOrigin  = errors.New("origin must be scheme://host[:port] with http or https scheme")
)

type CORS struct {
	AllowedOrigins []string
}

func newCORS() (CORS, error) {
	raw := default_env.GetString("CORS_ALLOWED_ORIGINS", "")

	origins, err := parseOrigins(raw)
	if err != nil {
		return CORS{}, fmt.Errorf("CORS_ALLOWED_ORIGINS: %w", err)
	}

	return CORS{AllowedOrigins: origins}, nil
}

func parseOrigins(raw string) ([]string, error) {
	var origins []string

	for item := range strings.SplitSeq(raw, ",") {
		origin := strings.TrimSpace(item)
		if origin == "" {
			continue
		}

		if err := validateOrigin(origin); err != nil {
			return nil, fmt.Errorf("%q: %w", origin, err)
		}

		origins = append(origins, origin)
	}

	return origins, nil
}

func validateOrigin(origin string) error {
	if strings.Contains(origin, "*") {
		return ErrWildcardOrigin
	}

	u, err := url.Parse(origin)
	if err != nil {
		return ErrInvalidOrigin
	}

	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" ||
		strings.HasSuffix(origin, "?") || strings.HasSuffix(origin, "#") {
		return ErrInvalidOrigin
	}

	return nil
}
