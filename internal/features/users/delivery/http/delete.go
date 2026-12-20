package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/utils"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

// @Summary     Delete user
// @Description Deletes a user by ID.
// @Tags        users
// @Produce     json
// @Param       user_id path     string                 true "User ID" Format(uuid)
// @Success     204     "User deleted"
// @Failure     400     {object} response.ErrorResponse "Invalid user ID"
// @Failure     404     {object} response.ErrorResponse "User not found"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /users/{user_id} [delete]
func (h *UsersHTTPHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke DeleteUser handler")

	userID, err := utils.GetUUIDPathValue(r, userIDPathKey)
	if err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	if err := h.usersService.DeleteUser(ctx, userID); err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("delete user: %w", err))
		return
	}

	responseHandler.JSONResponse(nil, http.StatusNoContent)
}
