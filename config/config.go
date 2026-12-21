package config

import (
	"fmt"
	"path/filepath"

	"github.com/nikita-belan-01/todo_app/pkg/default_env"
)

type Config struct {
	Logger      Logger
	HTTPServer  HTTPServer
	CORS        CORS
	Handler     Handler
	Postgres    Postgres
	LocalTime   string
	ProjectRoot string
}

func New(confPath string) (*Config, error) {
	if err := loadEnv(confPath); err != nil {
		return nil, fmt.Errorf("load env by path: %s: %w", confPath, err)
	}

	projectRoot := default_env.GetString("PROJECT_ROOT", "")
	if !filepath.IsAbs(projectRoot) {
		return nil, fmt.Errorf("PROJECT_ROOT must be an absolute path")
	}

	logger, err := newLogger()
	if err != nil {
		return nil, err
	}

	httpServer, err := newHTTPServer()
	if err != nil {
		return nil, err
	}

	cors, err := newCORS()
	if err != nil {
		return nil, err
	}

	handler, err := newHandler()
	if err != nil {
		return nil, err
	}

	postgres, err := newPostgres()
	if err != nil {
		return nil, err
	}

	localTime := default_env.GetString("LOCAL_TIME", "UTC")

	return &Config{
		Logger:      logger,
		HTTPServer:  httpServer,
		CORS:        cors,
		Handler:     handler,
		Postgres:    postgres,
		LocalTime:   localTime,
		ProjectRoot: projectRoot,
	}, nil
}
