package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/utils"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

// @Summary     Delete task
// @Description Deletes a task by ID.
// @Tags        tasks
// @Produce     json
// @Param       task_id path     string                 true "Task ID" Format(uuid)
// @Success     204     "Task deleted"
// @Failure     400     {object} response.ErrorResponse "Invalid task ID"
// @Failure     404     {object} response.ErrorResponse "Task not found"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /tasks/{task_id} [delete]
func (h TasksHTTPHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke DeleteTask handler")

	taskID, err := utils.GetUUIDPathValue(r, taskIDPathKey)
	if err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	if err := h.tasksService.DeleteTask(ctx, taskID); err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("delete task: %w", err))
		return
	}

	responseHandler.JSONResponse(nil, http.StatusNoContent)
}
