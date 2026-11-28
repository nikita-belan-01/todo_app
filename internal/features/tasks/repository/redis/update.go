package redis

import (
	"context"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

func (r *TasksRepository) UpdateTask(ctx context.Context, task *domain.Task) (int, error) {
	version, err := r.mainRepository.UpdateTask(ctx, task)

	r.invalidateTasks(ctx, task.UserID, &task.ID)

	if err != nil {
		return 0, err
	}

	return version, nil
}
