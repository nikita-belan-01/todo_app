package http

import (
	"net/http"

	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/response"
	"github.com/nikita-belan-01/todo_app/internal/core/delivery/http/server"
	"github.com/nikita-belan-01/todo_app/internal/core/domain"
	"github.com/nikita-belan-01/todo_app/pkg/logger"
)

type Service interface {
	Index() (domain.File, error)
}

type Handler struct {
	service Service
}

func New(service Service) Handler {
	return Handler{service: service}
}

func (h Handler) Routes() []server.Route {
	return []server.Route{
		{Method: http.MethodGet, Path: "/{$}", Handler: h.index},
	}
}

func (h Handler) index(w http.ResponseWriter, r *http.Request) {
	handler := response.NewHTTPResponseHandler(logger.FromContext(r.Context()), w)

	page, err := h.service.Index()
	if err != nil {
		handler.ErrorResponse(err)
		return
	}

	handler.HTMLResponse(page)
}
