package redis

import (
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
)

type taskModel struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	Version     int        `json:"version"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at"`
}

func domainToModel(task *domain.Task) taskModel {
	return taskModel{
		ID:          task.ID,
		UserID:      task.UserID,
		Version:     task.Version,
		Title:       task.Title,
		Description: task.Description,
		CreatedAt:   task.CreatedAt,
		Completed:   task.Completed,
		CompletedAt: task.CompletedAt,
	}
}

func modelToDomain(model *taskModel) domain.Task {
	return domain.Task{
		ID:          model.ID,
		UserID:      model.UserID,
		Version:     model.Version,
		Title:       model.Title,
		Description: model.Description,
		CreatedAt:   model.CreatedAt,
		Completed:   model.Completed,
		CompletedAt: model.CompletedAt,
	}
}

func domainsToModels(tasks []domain.Task) []taskModel {
	models := make([]taskModel, 0, len(tasks))
	for i := range tasks {
		models = append(models, domainToModel(&tasks[i]))
	}

	return models
}

func modelsToDomains(models []taskModel) []domain.Task {
	if len(models) == 0 {
		return nil
	}

	tasks := make([]domain.Task, 0, len(models))
	for i := range models {
		tasks = append(tasks, modelToDomain(&models[i]))
	}

	return tasks
}
