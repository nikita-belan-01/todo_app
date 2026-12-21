package service

import (
	"path/filepath"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

type Repository interface {
	ReadFile(path string) (domain.File, error)
}

type Service struct {
	repository Repository
	indexPath  string
}

func New(repository Repository, projectRoot string) Service {
	return Service{
		repository: repository,
		indexPath:  filepath.Join(projectRoot, "public", "index.html"),
	}
}

func (s Service) Index() (domain.File, error) {
	return s.repository.ReadFile(s.indexPath)
}
