package redis

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/internal/core/repository/redis/pool"
	"github.com/nikita-belan-01/todo_app/internal/features/tasks/service"
)

const (
	taskKeyPrefix      = "task:"
	tasksListKeyPrefix = "tasks:"
	tasksListAllKey    = tasksListKeyPrefix + "all"
)

type TasksRepository struct {
	pool           pool.Pool
	mainRepository service.TasksRepository
}

func NewTasksRepository(pool pool.Pool, mainRepository service.TasksRepository) *TasksRepository {
	return &TasksRepository{
		pool:           pool,
		mainRepository: mainRepository,
	}
}

func taskKey(taskID uuid.UUID) string {
	return taskKeyPrefix + taskID.String()
}

func tasksListKey(userID *uuid.UUID) string {
	if userID == nil {
		return tasksListAllKey
	}

	return tasksListKeyPrefix + userID.String()
}

func tasksListKeyForFilter(filter *domain.TasksFilter) (string, bool) {
	switch {
	case filter.UserIDs == nil:
		return tasksListKey(nil), true
	case len(filter.UserIDs) == 1:
		return tasksListKey(&filter.UserIDs[0]), true
	default:
		return "", false
	}
}

func tasksListField(filter *domain.TasksFilter) string {
	limit := filter.Pagination.Limit
	offset := (filter.Pagination.Page - 1) * limit

	isCompleted := "nil"
	if filter.IsCompleted != nil {
		isCompleted = fmt.Sprint(*filter.IsCompleted)
	}

	return fmt.Sprintf("%d:%d:%s", limit, offset, isCompleted)
}
