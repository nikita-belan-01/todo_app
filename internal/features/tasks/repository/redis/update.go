package redis

import (
	"context"
	"errors"

	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
	"go.uber.org/zap"
)

func (r *TasksRepository) UpdateTask(ctx context.Context, task *domain.Task) (int, error) {
	version, err := r.mainRepository.UpdateTask(ctx, task)

	switch {
	case err == nil, errors.Is(err, domain.ErrVersionConflict):
		r.refreshTask(ctx, task)
	case errors.Is(err, domain.ErrTaskNotFound):
		r.invalidateTasks(ctx, task.UserID, &task.ID)
	}

	if err != nil {
		return 0, err
	}

	return version, nil
}

func (r *TasksRepository) refreshTask(ctx context.Context, task *domain.Task) {
	r.invalidateTasks(ctx, task.UserID, &task.ID)

	if _, err := r.loadTask(ctx, task.ID); err != nil {
		logger.FromContext(ctx).Error(
			"reload task for cache",
			zap.String("cache_key", taskKey(task.ID)),
			logger.ErrorField(err))
	}
}
