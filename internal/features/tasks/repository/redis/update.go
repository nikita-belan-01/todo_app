package redis

import (
	"context"
	"errors"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

func (r *TasksRepository) UpdateTask(ctx context.Context, task *domain.Task) (int, error) {
	version, err := r.mainRepository.UpdateTask(ctx, task)
	if err != nil {
		if errors.Is(err, domain.ErrVersionConflict) || errors.Is(err, domain.ErrTaskNotFound) {
			r.invalidateTasks(ctx, task.UserID, &task.ID)
		}

		return 0, err
	}

	r.invalidateTasks(ctx, task.UserID, &task.ID)

	return version, nil
}
