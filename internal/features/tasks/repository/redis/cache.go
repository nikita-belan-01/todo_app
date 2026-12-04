package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/internal/core/repository/redis/pool"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
	"go.uber.org/zap"
)

func (r *TasksRepository) getCachedTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, bool) {
	key := taskKey(taskID)
	log := logger.FromContext(ctx).With(zap.String("cache_key", key))

	data, err := r.pool.Get(ctx, key)
	if err != nil {
		logReadError(log, err)

		return nil, false
	}

	var model taskModel
	if err := json.Unmarshal(data, &model); err != nil {
		log.Error("decode task from cache", logger.ErrorField(err))

		return nil, false
	}

	log.Debug("task cache hit")

	task := modelToDomain(&model)

	return &task, true
}

func (r *TasksRepository) cacheTaskIfMissing(ctx context.Context, task *domain.Task) {
	r.writeTask(ctx, task, r.pool.SetNX)
}

func (r *TasksRepository) cacheTask(ctx context.Context, task *domain.Task) {
	r.writeTask(ctx, task, r.pool.Set)
}

func (r *TasksRepository) writeTask(
	ctx context.Context,
	task *domain.Task,
	set func(ctx context.Context, key string, value any, ttl time.Duration) error,
) {
	key := taskKey(task.ID)
	log := logger.FromContext(ctx).With(zap.String("cache_key", key))

	data, err := json.Marshal(domainToModel(task))
	if err != nil {
		log.Error("encode task for cache", logger.ErrorField(err))

		return
	}

	if err := set(ctx, key, data, r.pool.TTL()); err != nil {
		log.Error("write task to cache", logger.ErrorField(err))
	}
}

func (r *TasksRepository) getCachedTasks(ctx context.Context, key, field string) ([]domain.Task, bool) {
	log := logger.FromContext(ctx).With(zap.String("cache_key", key), zap.String("cache_field", field))

	data, err := r.pool.HGet(ctx, key, field)
	if err != nil {
		logReadError(log, err)

		return nil, false
	}

	var models []taskModel
	if err := json.Unmarshal(data, &models); err != nil {
		log.Error("decode tasks from cache", logger.ErrorField(err))

		return nil, false
	}

	log.Debug("tasks cache hit")

	return modelsToDomains(models), true
}

func (r *TasksRepository) cacheTasks(ctx context.Context, key, field string, tasks []domain.Task) {
	log := logger.FromContext(ctx).With(zap.String("cache_key", key), zap.String("cache_field", field))

	data, err := json.Marshal(domainsToModels(tasks))
	if err != nil {
		log.Error("encode tasks for cache", logger.ErrorField(err))

		return
	}

	if err := r.pool.HSet(ctx, key, field, data, r.pool.TTL()); err != nil {
		log.Error("write tasks to cache", logger.ErrorField(err))
	}
}

func (r *TasksRepository) invalidateTasks(ctx context.Context, userID uuid.UUID, taskID *uuid.UUID) {
	keys := []string{tasksListKey(nil), tasksListKey(&userID)}
	if taskID != nil {
		keys = append(keys, taskKey(*taskID))
	}

	if err := r.pool.Del(context.WithoutCancel(ctx), keys...); err != nil {
		logger.FromContext(ctx).Error(
			"invalidate tasks cache",
			zap.Strings("cache_keys", keys),
			logger.ErrorField(err))
	}
}

func (r *TasksRepository) refreshTask(ctx context.Context, taskID uuid.UUID) {
	task, err := r.mainRepository.GetTask(ctx, taskID)
	if err != nil {
		logger.FromContext(ctx).Error("reload task for cache", logger.ErrorField(err))
		if err = r.pool.Del(context.WithoutCancel(ctx), taskKey(taskID)); err != nil {
			logger.FromContext(ctx).Error(
				"delete task from cache",
				zap.String("cache_key", taskKey(taskID)),
				logger.ErrorField(err))
		}

		return
	}

	r.cacheTask(ctx, task)
}

func logReadError(log *logger.Logger, err error) {
	if errors.Is(err, pool.ErrNotFound) {
		log.Debug("cache miss")

		return
	}

	log.Error("read from cache", logger.ErrorField(err))
}
