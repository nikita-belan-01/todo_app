package redis

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
	"go.uber.org/zap"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, error) {
	if task, ok := r.getCachedTask(ctx, taskID); ok {
		return task, nil
	}

	return r.loadTask(ctx, taskID)
}

func (r *TasksRepository) loadTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, error) {
	var (
		task    *domain.Task
		readErr error
		loaded  bool
	)

	key := taskKey(taskID)
	cacheErr := r.pool.FillCache(ctx, key, "", func() ([]byte, error) {
		loaded = true
		task, readErr = r.mainRepository.GetTask(ctx, taskID)
		if readErr != nil {
			return nil, readErr
		}

		return json.Marshal(domainToModel(task))
	})

	if readErr != nil {
		return nil, readErr
	}

	if cacheErr != nil {
		logger.FromContext(ctx).Error("fill task cache", zap.String("cache_key", key), logger.ErrorField(cacheErr))
	}

	if !loaded {
		return r.mainRepository.GetTask(ctx, taskID)
	}

	return task, nil
}

func (r *TasksRepository) SearchTasks(ctx context.Context, tasksFilter *domain.TasksFilter) ([]domain.Task, error) {
	key, cacheable := tasksListKeyForFilter(tasksFilter)
	if !cacheable {
		return r.mainRepository.SearchTasks(ctx, tasksFilter)
	}

	field := tasksListField(tasksFilter)

	if tasks, ok := r.getCachedTasks(ctx, key, field); ok {
		return tasks, nil
	}

	var (
		tasks   []domain.Task
		readErr error
		loaded  bool
	)

	cacheErr := r.pool.FillCache(ctx, key, field, func() ([]byte, error) {
		loaded = true
		tasks, readErr = r.mainRepository.SearchTasks(ctx, tasksFilter)
		if readErr != nil {
			return nil, readErr
		}

		return json.Marshal(domainsToModels(tasks))
	})

	if readErr != nil {
		return nil, readErr
	}

	if cacheErr != nil {
		logger.FromContext(ctx).Error(
			"fill tasks cache",
			zap.String("cache_key", key),
			zap.String("cache_field", field),
			logger.ErrorField(cacheErr))
	}

	if !loaded {
		return r.mainRepository.SearchTasks(ctx, tasksFilter)
	}

	return tasks, nil
}
