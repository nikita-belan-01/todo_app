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

// @Summary     Create user
// @Description Creates a new user. The phone number must be unique.
// @Tags        users
// @Accept      json
// @Produce     json
// @Param       request body     createUserRequest      true "New user data"
// @Success     201     {object} userIDResponse         "Created user ID"
// @Header      201     {string} Location               "URL of the created user"
// @Failure     400     {object} response.ErrorResponse "Invalid request body"
// @Failure     409     {object} response.ErrorResponse "Phone number already exists"
// @Failure     413     {object} response.ErrorResponse "Request body too large"
// @Failure     500     {object} response.ErrorResponse "Internal server error"
// @Failure     503     {object} response.ErrorResponse "Service unavailable or request timed out"
// @Router      /users [post]
func (h UsersHTTPHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.config.RequestTimeout)
	defer cancel()

	log := logger.FromContext(ctx)
	responseHandler := response.NewHTTPResponseHandler(log, w)

	log.Debug("invoke CreateUser handler")

	user, err := request.Decode[createUserRequest](r)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("decode create user request: %w", err))
		return
	}

	id, err := h.usersService.CreateUser(ctx, &user)
	if err != nil {
		responseHandler.ErrorResponse(fmt.Errorf("create user: %w", err))
		return
	}

	responseHandler.CreatedResponse(utils.CreatedLocation(r, id.String()), userIDResponse{ID: id})
}
