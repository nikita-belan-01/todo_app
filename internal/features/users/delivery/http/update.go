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

// @Summary     Patch user
// @Description Updates only the fields present in the body. The version field is required: it is the current user version used for optimistic locking.
// @Description A stale version results in 409. Fields cannot be set to null.
// @Tags        users
// @Accept      json
// @Produce     json
// @Param       user_id path     string                 true "User ID" Format(uuid)
// @Param       request body     patchUserRequest       true "Fields to change and the current version"
// @Success     200     {object} userPatchResponse      "User ID and new version"
// @Failure     400     {object} response.ErrorResponse "Invalid user ID or request body"
// @Failure     404     {object} response.ErrorResponse "User not found"
// @Failure     409     {object} response.ErrorResponse "Version conflict or phone number already exists"
// @Failure     413     {object} response.ErrorResponse "Request body too large"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /users/{user_id} [patch]
func (h UsersHTTPHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke PatchUser handler")

	userID, err := utils.GetUUIDPathValue(r, userIDPathKey)
	if err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	patch, err := request.Decode[patchUserRequest](r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("decode patch user request: %w", err))
		return
	}

	version, err := h.usersService.PatchUser(
		ctx, userID, &patch)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("patch user: %w", err))
		return
	}

	responseHandler.JSONResponse(userPatchResponse{ID: userID, Version: version}, http.StatusOK)
}
