package redis

import (
	"context"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

func (r *TasksRepository) CreateTask(ctx context.Context, task *domain.Task) (uuid.UUID, error) {
	id, err := r.mainRepository.CreateTask(ctx, task)
	if err != nil {
		return uuid.Nil, err
	}

	r.refreshTask(ctx, id)
	r.invalidateTasks(ctx, task.UserID, nil)

	return id, nil
}
