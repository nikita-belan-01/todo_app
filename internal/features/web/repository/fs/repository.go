package fs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

var errPageNotFound = errors.New("page not found")

type Repository struct{}

func (Repository) ReadFile(path string) (domain.File, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return domain.File{}, domain.NewNotFoundError(errPageNotFound)
	}
	if err != nil {
		return domain.File{}, fmt.Errorf("read page: %w", err)
	}

	return domain.File{Content: content}, nil
}
