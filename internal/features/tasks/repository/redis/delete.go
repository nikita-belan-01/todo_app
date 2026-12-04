package redis

import (
	"context"

	"github.com/google/uuid"
)

func (r *TasksRepository) DeleteTask(ctx context.Context, taskID uuid.UUID) error {
	userID, err := r.taskOwner(ctx, taskID)
	if err != nil {
		return err
	}

	err = r.mainRepository.DeleteTask(ctx, taskID)

	r.invalidateTasks(ctx, userID, &taskID)

	return err
}

func (r *TasksRepository) taskOwner(ctx context.Context, taskID uuid.UUID) (uuid.UUID, error) {
	if task, ok := r.getCachedTask(ctx, taskID); ok {
		return task.UserID, nil
	}

	task, err := r.mainRepository.GetTask(ctx, taskID)
	if err != nil {
		return uuid.Nil, err
	}

	return task.UserID, nil
}
