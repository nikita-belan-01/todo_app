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

// @Summary     Create task
// @Description Creates a new task for an existing user.
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       request body     createTaskRequest      true "New task data"
// @Success     201     {object} taskIDResponse         "Created task ID"
// @Header      201     {string} Location               "URL of the created task"
// @Failure     400     {object} response.ErrorResponse "Invalid request body"
// @Failure     413     {object} response.ErrorResponse "Request body too large"
// @Failure     422     {object} response.ErrorResponse "Referenced user does not exist"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /tasks [post]
func (h TasksHTTPHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke CreateTask handler")

	task, err := request.Decode[createTaskRequest](r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("decode create task request: %w", err))
		return
	}

	id, err := h.tasksService.CreateTask(ctx, &task)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("create task: %w", err))
		return
	}

	responseHandler.CreatedResponse(utils.CreatedLocation(r, id.String()), taskIDResponse{ID: id})
}
