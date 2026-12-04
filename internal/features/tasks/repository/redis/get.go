package redis

import (
	"context"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

func (r *TasksRepository) GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, error) {
	if task, ok := r.getCachedTask(ctx, taskID); ok {
		return task, nil
	}

	task, err := r.mainRepository.GetTask(ctx, taskID)
	if err != nil {
		return nil, err
	}

	r.cacheTaskIfMissing(ctx, task)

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

	tasks, err := r.mainRepository.SearchTasks(ctx, tasksFilter)
	if err != nil {
		return nil, err
	}

	r.cacheTasks(ctx, key, field, tasks)

	return tasks, nil
}
