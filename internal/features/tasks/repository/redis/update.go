package redis

import (
	"context"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

func (r *TasksRepository) UpdateTask(ctx context.Context, task *domain.Task) (int, error) {
	version, err := r.mainRepository.UpdateTask(ctx, task)
	if err != nil {
		r.invalidateTasks(ctx, task.UserID, &task.ID)

		return 0, err
	}

	r.refreshTask(ctx, task.ID)
	r.invalidateTasks(ctx, task.UserID, nil)

	return version, nil
}
