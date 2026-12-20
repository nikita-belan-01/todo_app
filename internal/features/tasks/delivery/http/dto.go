package http

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/request"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/types"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/pkg/strutil"
)

type createTaskRequest struct {
	UserID      string  `json:"user_id" format:"uuid" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
	Title       string  `json:"title" example:"Buy groceries" minLength:"3" maxLength:"100"`
	Description *string `json:"description" example:"Milk, bread and eggs" minLength:"3" maxLength:"1000" extensions:"x-nullable"`
} // @name CreateTaskRequest

func (r createTaskRequest) BuildDomain() (domain.Task, error) {
	var v domain.Validation

	userID, err := uuid.Parse(r.UserID)
	if err != nil && r.UserID != "" {
		v.AddWithCause("user_id", domain.ErrInvalidUUID, "%q is not a valid uuid", strutil.Shorten(r.UserID, request.MaxEchoedValue))
	}

	if err := v.Err(); err != nil {
		return domain.Task{}, err
	}

	return domain.Task{
		UserID:      userID,
		Title:       r.Title,
		Description: r.Description,
	}, nil
}

type taskIDResponse struct {
	ID uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"5d1c9a7e-3b2f-4e8a-9c6d-1f0e2b3a4c5d"`
} // @name TaskIDResponse

type searchTasksRequest struct {
	UserIDs     []string `json:"user_ids" maxItems:"100" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
	Page        *int     `json:"page" minimum:"1" maximum:"1000000" default:"1" example:"1"`
	Limit       *int     `json:"limit" minimum:"1" maximum:"100" default:"10" example:"10"`
	IsCompleted *bool    `json:"is_completed" example:"false"`
} // @name SearchTasksRequest

func (r searchTasksRequest) BuildDomain() (domain.TasksFilter, error) {
	var (
		v       domain.Validation
		userIDs uuid.UUIDs
	)

	if r.UserIDs != nil {
		if len(r.UserIDs) > domain.UserIDsMaxCount {
			return domain.TasksFilter{}, domain.NewAppError(
				domain.KindInvalidArgument,
				fmt.Sprintf("user_ids: must contain at most %d ids, got %d", domain.UserIDsMaxCount, len(r.UserIDs)),
				domain.ErrTooManyUserIDs)
		}
		userIDs = make(uuid.UUIDs, 0, len(r.UserIDs))

		for i, value := range r.UserIDs {
			parsed, err := uuid.Parse(value)
			if err != nil && value != "" {
				v.AddWithCause(fmt.Sprintf("user_ids.%d", i), domain.ErrInvalidUUID, "%q is not a valid uuid", strutil.Shorten(value, request.MaxEchoedValue))
			}

			userIDs = append(userIDs, parsed)
		}
	}

	if err := v.Err(); err != nil {
		return domain.TasksFilter{}, err
	}

	filter := domain.TasksFilter{
		UserIDs:     userIDs,
		IsCompleted: r.IsCompleted,
		Pagination: domain.Pagination{
			Page:  domain.PageDefaultValue,
			Limit: domain.LimitDefaultValue,
		},
	}

	if r.Page != nil {
		filter.Pagination.Page = *r.Page
	}

	if r.Limit != nil {
		filter.Pagination.Limit = *r.Limit
	}

	return filter, nil
}

type taskResponse struct {
	ID          uuid.UUID  `json:"id" swaggertype:"string" format:"uuid" example:"5d1c9a7e-3b2f-4e8a-9c6d-1f0e2b3a4c5d"`
	UserID      uuid.UUID  `json:"user_id" swaggertype:"string" format:"uuid" example:"0b6f3c2e-9f4a-4d1e-8c3b-2a7d5e9f1c40"`
	Title       string     `json:"title" example:"Buy groceries"`
	Description *string    `json:"description" example:"Milk, bread and eggs" extensions:"x-nullable"`
	CreatedAt   time.Time  `json:"created_at" example:"2026-11-27T10:00:00Z"`
	Completed   bool       `json:"completed" example:"true"`
	CompletedAt *time.Time `json:"completed_at" example:"2026-11-27T12:30:00Z" extensions:"x-nullable"`
	Version     int        `json:"version" example:"2"`
} // @name TaskResponse

func buildTaskResponse(task *domain.Task) taskResponse {
	return taskResponse{
		ID:          task.ID,
		UserID:      task.UserID,
		Title:       task.Title,
		Description: task.Description,
		CreatedAt:   task.CreatedAt,
		Completed:   task.Completed,
		CompletedAt: task.CompletedAt,
		Version:     task.Version,
	}
}

func buildTasksResponse(tasks []domain.Task) []taskResponse {
	response := make([]taskResponse, 0, len(tasks))
	for _, task := range tasks {
		response = append(response, buildTaskResponse(&task))
	}

	return response
}

type patchTaskRequest struct {
	Version     int                    `json:"version" example:"1" minimum:"1"`
	Title       types.Nullable[string] `json:"title" swaggertype:"string" example:"Buy groceries and fruit" minLength:"3" maxLength:"100"`
	Description types.Nullable[string] `json:"description" swaggertype:"string" example:"Milk, bread, eggs and apples" minLength:"3" maxLength:"1000" extensions:"x-nullable"`
	Completed   types.Nullable[bool]   `json:"completed" swaggertype:"boolean" example:"true"`
} // @name PatchTaskRequest

func (r patchTaskRequest) BuildDomain() (domain.TaskNullable, error) {
	return domain.TaskNullable{
		Version:     r.Version,
		Title:       r.Title.Nullable,
		Description: r.Description.Nullable,
		Completed:   r.Completed.Nullable,
	}, nil
}

type taskPatchResponse struct {
	ID      uuid.UUID `json:"id" swaggertype:"string" format:"uuid" example:"5d1c9a7e-3b2f-4e8a-9c6d-1f0e2b3a4c5d"`
	Version int       `json:"version" example:"2"`
} // @name TaskPatchResponse
