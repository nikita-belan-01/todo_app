package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/request"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/utils"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

// @Summary     Search tasks
// @Description Returns a page of tasks matching the filter from the request body. All filter fields are optional
// @Description and the body itself may be omitted. Query parameters are rejected.
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       request body     searchTasksRequest     false "Filter and pagination"
// @Success     200     {array}  taskResponse           "Tasks"
// @Failure     400     {object} response.ErrorResponse "Invalid filter or query parameters passed"
// @Failure     413     {object} response.ErrorResponse "Request body too large"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /tasks/search [post]
func (h TasksHTTPHandler) SearchTasks(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke SearchTasks handler")

	if err := utils.RejectQueryParams(r, "search parameters must be passed in the request body"); err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	tasksFilter, err := request.DecodeOptional[searchTasksRequest](r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("decode search tasks request: %w", err))
		return
	}

	tasks, err := h.tasksService.SearchTasks(ctx, &tasksFilter)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("search tasks: %w", err))
		return
	}

	responseHandler.JSONResponse(buildTasksResponse(tasks), http.StatusOK)
}

// @Summary     Get task
// @Description Returns a task by ID.
// @Tags        tasks
// @Produce     json
// @Param       task_id path     string                 true "Task ID" Format(uuid)
// @Success     200     {object} taskResponse           "Task"
// @Failure     400     {object} response.ErrorResponse "Invalid task ID"
// @Failure     404     {object} response.ErrorResponse "Task not found"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /tasks/{task_id} [get]
func (h TasksHTTPHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke GetTask handler")

	taskID, err := utils.GetUUIDPathValue(r, taskIDPathKey)
	if err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	task, err := h.tasksService.GetTask(ctx, taskID)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("get task: %w", err))
		return
	}

	responseHandler.JSONResponse(buildTaskResponse(task), http.StatusOK)
}
