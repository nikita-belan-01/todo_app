package http

import (
	"context"
	"fmt"
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/utils"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

// @Summary     List users
// @Description Returns a page of users.
// @Tags        users
// @Produce     json
// @Param       page  query    int                    false "Page number" minimum(1) maximum(1000000) default(1)
// @Param       limit query    int                    false "Page size"   minimum(1) maximum(100)     default(10)
// @Param       offset query   int                    false "Number of users to skip. Overrides page." minimum(0)
// @Success     200   {array}  userResponse           "Users"
// @Failure     400   {object} response.ErrorResponse "Invalid pagination parameters"
// @Failure     500   {object} response.ErrorResponse "Internal server error"
// @Failure     503   {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /users [get]
func (h UsersHTTPHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke GetUsers handler")

	pagination, err := utils.GetPagination(r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("pagination: %w", err))
		return
	}

	data, err := h.usersService.GetUsers(ctx, &pagination)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("get users: %w", err))
		return
	}

	responseHandler.JSONResponse(buildUsersResponse(data), http.StatusOK)
}

// @Summary     Get user
// @Description Returns a user by ID.
// @Tags        users
// @Produce     json
// @Param       user_id path     string                 true "User ID" Format(uuid)
// @Success     200     {object} userResponse           "User"
// @Failure     400     {object} response.ErrorResponse "Invalid user ID"
// @Failure     404     {object} response.ErrorResponse "User not found"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /users/{user_id} [get]
func (h *UsersHTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke GetUser handler")

	userID, err := utils.GetUUIDPathValue(r, userIDPathKey)
	if err != nil {
		responseHandler.ErrorResponse(err)
		return
	}

	user, err := h.usersService.GetUser(ctx, userID)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("get user: %w", err))
		return
	}

	responseHandler.JSONResponse(buildUserResponse(user), http.StatusOK)
}
