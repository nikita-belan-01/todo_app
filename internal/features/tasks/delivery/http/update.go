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

// @Summary     Patch task
// @Description Updates only the fields present in the body. The version field is required: it is the current task version used for optimistic locking.
// @Description A stale version results in 409. Only description accepts null, which clears it.
// @Tags        tasks
// @Accept      json
// @Produce     json
// @Param       task_id path     string                 true "Task ID" Format(uuid)
// @Param       request body     patchTaskRequest       true "Fields to change and the current version"
// @Success     200     {object} taskPatchResponse      "Task ID and new version"
// @Failure     400     {object} response.ErrorResponse "Invalid task ID or request body"
// @Failure     404     {object} response.ErrorResponse "Task not found"
// @Failure     409     {object} response.ErrorResponse "Version conflict"
// @Failure     413     {object} response.ErrorResponse "Request body too large"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /tasks/{task_id} [patch]
func (h TasksHTTPHandler) PatchTask(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke PatchTask handler")

	taskID, err := utils.GetUUIDPathValue(r, taskIDPathKey)
	if err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	patch, err := request.Decode[patchTaskRequest](r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("decode patch task request: %w", err))
		return
	}

	version, err := h.tasksService.PatchTask(
		ctx, taskID, &patch)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("patch task: %w", err))
		return
	}

	responseHandler.JSONResponse(taskPatchResponse{ID: taskID, Version: version}, http.StatusOK)
}
